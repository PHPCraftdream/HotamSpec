package selfspec

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/registry"
)

// SyncKind classifies one SyncReport entry: whether SyncGraph created a
// brand-new graph node for a registry ID that had none (SyncKindAdded), or
// replaced structural fields on an already-existing node whose structural
// fields disagreed with the registry (SyncKindChanged). Typed constants,
// not bare strings, so a caller (the future `hotam sync-self` CLI render,
// task #349) can switch on Kind without risking a typo'd literal.
type SyncKind string

const (
	SyncKindAdded   SyncKind = "ADDED"
	SyncKindChanged SyncKind = "CHANGED"
)

// SyncReportEntry is one requirement SyncGraph actually created or changed.
// FieldDiffs is always empty for SyncKindAdded (a brand-new node has no
// "old" value to diff against; its content is in Initial instead) and always non-empty for SyncKindChanged (SyncGraph only records a
// CHANGED entry when StructuralFieldDiffs found at least one differing
// field — see SyncGraph's own doc comment).
type SyncReportEntry struct {
	ID         string
	Kind       SyncKind
	FieldDiffs []FieldDiff
	// Initial is, for SyncKindAdded, every structural field the new node will
	// carry (Old is the zero value). The owner confirms a sync by the hash of
	// this report, so an ADDED node must put its content in it: with only an
	// ID, editing the claim or status of a not-yet-landed requirement between
	// the dry run and the confirm left the hash unchanged.
	Initial []FieldDiff `json:",omitempty"`
}

// SyncReport is SyncGraph's full result: every requirement it actually
// created or changed, in registry iteration order. A requirement whose
// graph node already matched the registry on every structural field is NOT
// included — SyncReport lists only real, actionable sync activity.
type SyncReport struct {
	Entries []SyncReportEntry
	// Reordered lists, by ID, the existing requirements whose DeclOrder moved.
	// A move alone is not a change: the graph takes the new order, with no
	// entry and no History line.
	Reordered []SyncReorder `json:",omitempty"`
}

// SyncReorder is one requirement's move in declaration order.
type SyncReorder struct {
	ID       string
	From, To int
}

// Empty reports that the graph already matches the registry.
func (r *SyncReport) Empty() bool { return len(r.Entries) == 0 && len(r.Reordered) == 0 }

// SyncGraph is Phase B's authority-flip primitive (task #346/RAC-B, this
// step's task #348/RAC-B1): unlike MergeIntoGraph (merge.go), which errors
// on a registered ID absent from g, SyncGraph CREATES a node for it instead.
//
// reg is an explicit parameter (task #366/RAC2 Phase B), for the identical
// reason MergeIntoGraph takes one — see that function's doc comment. Every
// existing caller inside this package/cmd/hotam passes the package-global
// Requirements explicitly (cmd/hotam/sync_self.go is a thin wrapper); this
// refactor changes zero behavior for that caller.
//
// For every ID in reg.All():
//
//   - Absent from g.Requirements: SyncGraph APPENDS a new node built from
//     the registry's structural fields, with every EVENT field empty except
//     a single seed HistoryEntry (At: today, Summary: "created via
//     sync-self") recording the creation itself — an empty History would
//     leave the node's own origin unrecorded, breaking the append-only
//     History discipline internal/proposal/mutate.go already upholds for
//     ordinary proposal-landed nodes (see that package's history.go). The
//     entry carries no DecidedBy/Signoff — CREATE via sync-self is a
//     mechanical mirroring action, not a human decision to attribute.
//
//   - Present in both: the SAME structural-field replacement MergeIntoGraph
//     performs (event fields pass through untouched), but ADDITIONALLY: if
//     StructuralFieldDiffs(reg, existing) is non-empty, SyncGraph APPENDS one
//     HistoryEntry summarizing exactly what changed ("field Claim: <old> ->
//     <new>; field Owner: <old> -> <new>; ..."), because MergeIntoGraph
//     itself deliberately never writes History (it is a read-mostly mirror
//     check's engine, not a landing path) — SyncGraph IS a landing path, so
//     it must uphold the same history-on-mutation discipline
//     internal/proposal/mutate.go's ProposedRequirement.mutate already does
//     for ordinary proposals.
//
//   - Present in graph only (no matching registry ID): left COMPLETELY
//     untouched. Deletion is out of scope for this phase — such a node is
//     drift a future boot invariant (task #351/RAC-B4) will catch, not
//     something this function acts on.
//
// A requirement that already matches the registry on every structural field
// is touched not at all (no field replacement — a no-op replacement is
// still observably a no-op since it copies identical values back — and,
// importantly, no History entry) and does not appear in the returned
// SyncReport.
//
// SyncGraph mutates g IN PLACE and returns a report of every requirement it
// actually created or changed. It never touches disk — writing the result
// through internal/loader.WriteGraph is the caller's job (`hotam sync-self`,
// task #349, and `hotam sync-domain`, task #366).
func SyncGraph(g *ontology.Graph, reg *registry.Registry[ontology.Requirement], today string) (*SyncReport, error) {
	return SyncGraphFrom(g, reg, today, "sync-self")
}

// SyncGraphFrom is SyncGraph with the name of the command that is projecting the
// registry, recorded in the seed History entry of every node it creates
// ("created via <origin>"), so a consumer domain's history does not claim a
// framework-only command.
func SyncGraphFrom(g *ontology.Graph, reg *registry.Registry[ontology.Requirement], today, origin string) (*SyncReport, error) {
	if g == nil {
		return nil, fmt.Errorf("selfspec: SyncGraph: nil graph")
	}
	if reg == nil {
		return nil, fmt.Errorf("selfspec: SyncGraph: nil registry")
	}

	indexByID := make(map[string]int, len(g.Requirements))
	for i, r := range g.Requirements {
		indexByID[r.ID] = i
	}

	report := &SyncReport{}

	for _, id := range registeredIDsSorted(reg) {
		entry, ok := reg.Get(id)
		if !ok {
			// unreachable: id came from reg itself.
			continue
		}
		// Derive Claim from claim_texts[default_language] on a LOCAL COPY
		// (reg is shared — mutating it is never allowed) BEFORE branching and
		// before StructuralFieldDiffs, so the derivation is itself captured in
		// the CHANGED FieldDiffs/History summary, and a created ADDED node
		// already carries a consistent Claim/claim_texts pair for
		// downstream loader.ValidateGraph exact-match validation.
		idx, found := indexByID[id]
		var existing ontology.Requirement
		if found {
			existing = g.Requirements[idx]
		}
		fitted := Fitted(*entry, existing, g)
		entry = &fitted

		if !found {
			created := *entry // structural fields from the registry
			created.LastReviewedAt = ""
			created.ReviewAfter = ""
			created.Evidence = nil
			created.GateSignoffs = nil
			created.History = []ontology.HistoryEntry{
				{At: today, Summary: "created via " + origin},
			}
			g.Requirements = append(g.Requirements, created)
			indexByID[id] = len(g.Requirements) - 1
			report.Entries = append(report.Entries, SyncReportEntry{
				ID:      id,
				Kind:    SyncKindAdded,
				Initial: StructuralFieldDiffs(created, ontology.Requirement{}),
			})
			continue
		}

		diffs := StructuralFieldDiffs(*entry, existing)
		// DeclOrder is a position, not content: one new rule shifts all after it.
		diffs = slices.DeleteFunc(diffs, func(d FieldDiff) bool { return d.Field == "DeclOrder" })
		if existing.DeclOrder != entry.DeclOrder {
			report.Reordered = append(report.Reordered, SyncReorder{ID: id, From: existing.DeclOrder, To: entry.DeclOrder})
		}
		if len(diffs) == 0 {
			g.Requirements[idx].DeclOrder = entry.DeclOrder
			continue
		}

		merged := *entry // copy: structural fields from the registry
		// Event fields pass through untouched from the graph's existing node.
		merged.LastReviewedAt = existing.LastReviewedAt
		merged.ReviewAfter = existing.ReviewAfter
		merged.Evidence = existing.Evidence
		merged.History = append(existing.History, ontology.HistoryEntry{
			At:      today,
			Summary: summarizeSyncFieldDiffs(diffs),
		})
		merged.GateSignoffs = existing.GateSignoffs
		g.Requirements[idx] = merged

		report.Entries = append(report.Entries, SyncReportEntry{
			ID:         id,
			Kind:       SyncKindChanged,
			FieldDiffs: diffs,
		})
	}

	slices.SortFunc(report.Reordered, func(a, b SyncReorder) int { return strings.Compare(a.ID, b.ID) })
	return report, nil
}

// Fitted returns a registry entry as g would hold it, worded for its languages; existing is its
// node in the graph, zero when there is none. An entry written in several
// languages carries no Claim of its own: it takes the one of the default
// language. In a graph that declares no languages it keeps the wording the
// graph already shows, so the texts of other languages are no difference.
// The wording of a REJECTED entry is left as it is. What an entry leaves out
// (an empty list, the defaults of an atom) is no difference from the graph
// either. The registry entry is never changed.
func Fitted(entry, existing ontology.Requirement, g *ontology.Graph) ontology.Requirement {
	if existing.ID != "" {
		entry = withEmptyListsOf(entry, existing)
		if entry.Claim == "" && len(entry.ClaimTexts) == 0 && gate.AtomLinkShaped(entry.ImplementedBy) {
			entry = withAtomDefaults(entry, existing)
		}
	}
	if entry.Claim != "" || entry.Status == ontology.StatusREJECTED {
		return entry
	}
	if len(g.Languages) == 0 && existing.Claim != "" && slices.Contains(slices.Collect(maps.Values(entry.ClaimTexts)), existing.Claim) {
		entry.Claim, entry.ClaimTexts = existing.Claim, nil
		return entry
	}
	if text := entry.ClaimTexts[g.DefaultLanguage]; strings.TrimSpace(text) != "" {
		entry.Claim = text
	}
	return entry
}

// FormatSyncValue renders one FieldDiff value as a pure function of its data.
// A History line is written into graph.json for good, so it must never embed
// what %v prints for a struct that holds pointers (heap addresses that differ on
// every run). Text stays as written; anything else is rendered as JSON, which
// follows pointers, sorts map keys and keeps field order stable.
func FormatSyncValue(v any) string {
	switch typed := v.(type) {
	case nil:
		return "<nil>"
	case string:
		return typed
	}
	encoded, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	return string(encoded)
}

// summarizeSyncFieldDiffs renders diffs (StructuralFieldDiffs' result) into
// the single human-readable History summary line SyncGraph appends for a
// CHANGED requirement — "field Claim: <old> -> <new>; field Owner: <old> ->
// <new>; ...", one clause per differing field, in StructuralFieldDiffs'
// own field order (stable, since that function always builds its field list
// in the same order).
func summarizeSyncFieldDiffs(diffs []FieldDiff) string {
	parts := make([]string, 0, len(diffs))
	for _, d := range diffs {
		parts = append(parts, fmt.Sprintf("field %s: %s -> %s", d.Field, FormatSyncValue(d.Old), FormatSyncValue(d.New)))
	}
	return strings.Join(parts, "; ")
}
