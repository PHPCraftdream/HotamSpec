package proposal

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/rules"
)

func defaultStr(v, def string) string {
	if v == "" {
		return def
	}
	return v
}

func coalesceStr(newVal, defaultVal, oldVal string) string {
	if newVal == defaultVal {
		return oldVal
	}
	return newVal
}

func coalesceSlice(newVal, oldVal []string) []string {
	if len(newVal) == 0 {
		return oldVal
	}
	cp := make([]string, len(newVal))
	copy(cp, newVal)
	return cp
}

// clearSentinel is the explicit opt-in marker a proposal author writes to mean
// "clear this field to empty" — exactly "<clear>" (or, for a slice field, the
// single-element slice ["<clear>"]). It exists because both coalesceSlice and
// coalesceStr treat an empty incoming value as "leave the old value alone"
// (partial-update / patch semantics, asserted by
// TestApply_Requirement_UpdateAppendsHistory), so without an explicit signal
// there is no way for a ProposedRequirement UPDATE to empty an already-set
// field. The wave-2 enforced_by rebind NEEDS that for enforced_by: downgrading
// a requirement from ENFORCED to PROSE/STRUCTURAL must be able to drop its
// (now-misleading) stale enforcer list, and the convention for
// PROSE/STRUCTURAL requirements in this graph is enforced_by == []. The
// wave-6 blocked_on close-the-loop fix reuses the SAME literal for
// blocked_on: once a requirement is marked feature-blocked debt, clearing
// blocked_on back to "" (once the blocking feature ships) needs the same
// escape from patch semantics — one reserved literal for the whole proposal
// system is simpler to remember than a family of near-identical sentinels.
// The sentinel is consumed during apply (it never reaches graph.json); for
// enforced_by, a proposal that pairs it with other entries is rejected by
// validateEnforcedByClearSentinel.
const clearSentinel = "<clear>"

// resolveEnforcedBy is the enforced_by-specific coalesce: a single-element
// ["<clear>"] clears to an empty slice; any other non-empty value replaces;
// empty preserves the old value (patch semantics).
func resolveEnforcedBy(newVal, oldVal []string) []string {
	if len(newVal) == 1 && newVal[0] == clearSentinel {
		return []string{}
	}
	return coalesceSlice(newVal, oldVal)
}

// resolveImplementedBy is the implemented_by-specific coalesce, mirroring
// resolveEnforcedBy exactly: a single-element ["<clear>"] clears to an empty
// slice; any other non-empty value replaces; empty preserves the old value
// (patch semantics). implemented_by carries path-qualified `file:symbol`
// entries pointing into the domain's authored spec/ layer (see
// internal/ontology/requirement.go).
func resolveImplementedBy(newVal, oldVal []string) []string {
	if len(newVal) == 1 && newVal[0] == clearSentinel {
		return []string{}
	}
	return coalesceSlice(newVal, oldVal)
}

// resolveVerifiedBy is the verified_by-specific coalesce, mirroring
// resolveEnforcedBy exactly: a single-element ["<clear>"] clears to an empty
// slice; any other non-empty value replaces; empty preserves the old value
// (patch semantics). verified_by carries path-qualified `file:test` entries
// (see internal/ontology/requirement.go).
func resolveVerifiedBy(newVal, oldVal []string) []string {
	if len(newVal) == 1 && newVal[0] == clearSentinel {
		return []string{}
	}
	return coalesceSlice(newVal, oldVal)
}

func coalesceSourceLinks(newVal, oldVal []ontology.SourceLink) []ontology.SourceLink {
	if len(newVal) == 0 {
		return oldVal
	}
	cp := make([]ontology.SourceLink, len(newVal))
	copy(cp, newVal)
	return cp
}

func cloneCoverageDeclaration(coverage *ontology.CoverageDeclaration) *ontology.CoverageDeclaration {
	if coverage == nil {
		return nil
	}
	copy := *coverage
	return &copy
}

// resolveBlockedOn is the blocked_on-specific coalesce, mirroring
// resolveEnforcedBy's shape for a scalar string field: the sentinel
// "<clear>" clears to ""; any other non-empty value replaces; empty
// preserves the old value (patch semantics). This is what lets an UPDATE
// proposal close the feature-blocked -> closeable-now lifecycle loop once
// the blocking feature ships — see IsCloseableDebtNow / IsFeatureBlockedDebt
// in internal/ontology/requirement.go.
func resolveBlockedOn(newVal, oldVal string) string {
	if newVal == clearSentinel {
		return ""
	}
	return coalesceStr(newVal, "", oldVal)
}

func resolveMetadataString(newVal, oldVal string) string {
	if newVal == clearSentinel {
		return ""
	}
	return coalesceStr(newVal, "", oldVal)
}

func isClaimTextsClear(texts ontology.LocalizedText) bool {
	return len(texts) == 1 && texts[clearSentinel] == ""
}
func coalesceRelations(newVal, oldVal []ontology.Relation) []ontology.Relation {
	if len(newVal) == 0 {
		return oldVal
	}
	cp := make([]ontology.Relation, len(newVal))
	copy(cp, newVal)
	return cp
}

func findRequirementIndex(g *ontology.Graph, id string) int {
	for i, r := range g.Requirements {
		if r.ID == id {
			return i
		}
	}
	return -1
}

func findConflictIndex(g *ontology.Graph, id string) int {
	for i, c := range g.Conflicts {
		if c.ID == id {
			return i
		}
	}
	return -1
}

func findAssumptionIndex(g *ontology.Graph, id string) int {
	for i, a := range g.Assumptions {
		if a.ID == id {
			return i
		}
	}
	return -1
}

func findOperatorIndex(g *ontology.Graph, id string) int {
	for i, op := range g.Operators {
		if op.ID == id {
			return i
		}
	}
	return -1
}

func findEntityTypeIndex(g *ontology.Graph, slug string) int {
	for i, et := range g.EntityTypes {
		if et.Slug == slug {
			return i
		}
	}
	return -1
}

func findProcessIndex(g *ontology.Graph, id string) int {
	for i, p := range g.Processes {
		if p.ID == id {
			return i
		}
	}
	return -1
}

func containsRelation(rels []ontology.Relation, target ontology.Relation) bool {
	for _, r := range rels {
		if r.Kind == target.Kind && r.Target == target.Target {
			return true
		}
	}
	return false
}

// resolveHistorySignoff validates s.DecidedBy against the domain's declared
// Stakeholder ids (task #335, R4F-req-signoff) and returns the
// ontology.Signoff to attach to a new HistoryEntry, with Date/Instrument
// defaulted when omitted (Date -> today, Instrument ->
// ontology.SignoffInstrumentPersonal, the same default
// ProposedConflictTransition.mutate/ProposedAssumptionTransition.mutate
// already use for a personal/manual signoff).
//
// Deliberately UNGATED: unlike ProposedConflict.mutate's resolver check
// (`if len(g.Stakeholders) > 0`, which lets a domain with zero declared
// Stakeholders skip resolver validation entirely), this lookup always runs.
// A typed History signoff is per-proposal OPT-IN — nothing forces an author
// to set it — so a domain choosing to use it has, by that very choice,
// committed to naming its humans; there is no honest "this domain hasn't
// adopted Stakeholders yet" escape hatch the way there is for a Conflict's
// resolver (which every Conflict must have, whether or not the domain has
// opted into Stakeholder-typed provenance yet). An unresolvable decided_by
// here always errors, in every domain, at every graph state.
func resolveHistorySignoff(g *ontology.Graph, s *ontology.Signoff, today string) (*ontology.Signoff, error) {
	if s == nil {
		return nil, nil
	}
	decidedBy := strings.TrimSpace(s.DecidedBy)
	if _, ok := ontology.StakeholderIDs(g)[decidedBy]; !ok {
		return nil, validationError(
			"signoff.decided_by %q is not a known Stakeholder in this domain — land a "+
				"ProposedStakeholder for this person first, then retry.", decidedBy)
	}
	return &ontology.Signoff{
		DecidedBy:  decidedBy,
		Date:       defaultStr(s.Date, today),
		Verbatim:   s.Verbatim,
		Instrument: defaultStr(s.Instrument, ontology.SignoffInstrumentPersonal),
	}, nil
}

func (p ProposedRequirement) mutate(g *ontology.Graph, today string) error {
	idx := findRequirementIndex(g, p.ID)
	if idx >= 0 {
		existing := g.Requirements[idx]
		old := snapshotFrom(existing)

		applied := existing
		applied.Claim = p.Claim
		applied.Owner = p.Owner
		metadata := ontology.CloneRequirementMetadata(ontology.Requirement{
			ClaimTexts: p.ClaimTexts, Cases: p.Cases, ClauseLinks: p.ClauseLinks,
			Applicability: p.Applicability, Precedence: p.Precedence,
		})
		if p.ClaimTexts != nil {
			if isClaimTextsClear(p.ClaimTexts) {
				applied.ClaimTexts = nil
			} else {
				applied.ClaimTexts = metadata.ClaimTexts
			}
		}
		applied.AtomKind = resolveMetadataString(p.AtomKind, existing.AtomKind)
		if p.Cases != nil {
			applied.Cases = metadata.Cases
		}
		if p.ClauseLinks != nil {
			applied.ClauseLinks = metadata.ClauseLinks
		}
		if p.Strength == clearSentinel {
			applied.Strength = ""
		} else {
			applied.Strength = resolveMetadataString(p.Strength, existing.Strength)
		}
		if p.Applicability != nil {
			applied.Applicability = metadata.Applicability
		}
		if p.Precedence != nil {
			applied.Precedence = metadata.Precedence
		}
		applied.Status = p.Status
		applied.Why = coalesceStr(p.Why, "", existing.Why)
		applied.Assumptions = coalesceSlice(p.Assumptions, existing.Assumptions)
		// Enforcement coalesce: an empty incoming value preserves the old
		// (patch semantics); any explicit value — including PROSE, the
		// CREATE-path default — REPLACES. The previous form
		// coalesceStr(defaultStr(p.Enforcement, PROSE), PROSE, old) made PROSE
		// unreachable on UPDATE (it was indistinguishable from "omitted", both
		// collapsed to the default and preserved the old value), so a
		// downgrade ENFORCED -> PROSE was impossible. Passing "" as the
		// defaultVal keeps "omitted == preserve" while letting an explicit
		// PROSE/STRUCTURAL/ENFORCED take effect.
		applied.Enforcement = coalesceStr(p.Enforcement, "", existing.Enforcement)
		applied.EnforcedBy = resolveEnforcedBy(p.EnforcedBy, existing.EnforcedBy)
		applied.ImplementedBy = resolveImplementedBy(p.ImplementedBy, existing.ImplementedBy)
		applied.VerifiedBy = resolveVerifiedBy(p.VerifiedBy, existing.VerifiedBy)
		applied.SourceLinks = coalesceSourceLinks(p.SourceLinks, existing.SourceLinks)
		if p.Coverage != nil {
			applied.Coverage = cloneCoverageDeclaration(p.Coverage)
		}
		applied.Relations = coalesceRelations(p.Relations, existing.Relations)
		// Enforceability coalesce: same asymmetry bug the Enforcement field
		// above was already fixed for (see that field's comment). The old
		// form wrapped p.Enforceability in defaultStr(..., ENFORCEABLE)
		// before coalescing against the ENFORCEABLE sentinel, so an explicit
		// "ENFORCEABLE" (the CREATE-path default value) was
		// indistinguishable from "omitted" and always collapsed to
		// preserving the old value — an UPDATE proposal could never flip
		// INHERENTLY_PROSE -> ENFORCEABLE (found by task W4.2, acme batch 1:
		// R-agent-mode-four-typed and 3 siblings could not actually flip via
		// `hotam apply-proposal`). Passing p.Enforceability raw with ""
		// as the omitted-sentinel keeps "omitted == preserve" while letting
		// an explicit ENFORCEABLE/INHERENTLY_PROSE/NOT_APPLICABLE take effect.
		applied.Enforceability = coalesceStr(p.Enforceability, "", existing.Enforceability)
		applied.MTag = coalesceStr(p.MTag, "", existing.MTag)
		applied.Summary = coalesceStr(p.Summary, "", existing.Summary)
		applied.CreatedAt = coalesceStr(p.CreatedAt, "", existing.CreatedAt)
		// settled_at records WHEN the requirement was first decided SETTLED --
		// it must be stamped once, on the DRAFT/other -> SETTLED transition,
		// and otherwise preserved. An UPDATE proposal always resends the
		// current status (validation requires a non-empty status), so
		// "p.Status == SETTLED" alone can't distinguish a real transition
		// from a content-only edit of an already-SETTLED requirement;
		// checking existing.Status too is what makes that distinction.
		if p.SettledAt != "" {
			applied.SettledAt = p.SettledAt
		} else if p.Status == ontology.StatusSETTLED && existing.Status != ontology.StatusSETTLED {
			applied.SettledAt = today
		}
		if err := checkReviewDates(existing, p.LastReviewedAt, p.ReviewAfter, today); err != nil {
			return err
		}
		applied.LastReviewedAt = coalesceStr(p.LastReviewedAt, "", existing.LastReviewedAt)
		applied.ReviewAfter = coalesceStr(p.ReviewAfter, "", existing.ReviewAfter)
		applied.Evidence = coalesceSlice(p.Evidence, existing.Evidence)
		applied.SourceRefs = coalesceSlice(p.SourceRefs, existing.SourceRefs)
		applied.BlockedOn = resolveBlockedOn(p.BlockedOn, existing.BlockedOn)
		applied.Topic = resolveMetadataString(p.Topic, existing.Topic)
		if err := validateRequirementLocalizedClaim(g, applied); err != nil {
			return err
		}

		resolvedSignoff, err := resolveHistorySignoff(g, p.Signoff, today)
		if err != nil {
			return err
		}

		summary := summarizeFieldDiff(old, snapshotFrom(applied))
		// A non-nil Signoff appends its HistoryEntry UNCONDITIONALLY, even
		// when the field-diff summary is empty — mirroring
		// ProposedAssumptionRewrite.mutate's "History entry appended
		// unconditionally" discipline (task #306) so a signoff-bearing
		// update can never silently skip its own audit trail. When Signoff
		// is nil, this is byte-identical to the pre-#335 behavior: only
		// append when summary is non-empty.
		if resolvedSignoff != nil {
			if summary == "" {
				summary = "(no field changes) — signoff recorded"
			}
			applied.History = append(applied.History, ontology.HistoryEntry{
				At:        today,
				Summary:   summary,
				DecidedBy: resolvedSignoff.DecidedBy,
				Signoff:   resolvedSignoff,
			})
		} else if summary != "" {
			applied.History = append(applied.History, ontology.HistoryEntry{
				At:      today,
				Summary: summary,
			})
		}
		g.Requirements[idx] = applied
		return nil
	}

	// blocked_on's clear-sentinel presumes an EXISTING value to clear; a
	// brand-new requirement has nothing to clear, so the sentinel here is not
	// a harmless no-op — it is either a copy-pasted UPDATE proposal
	// misapplied as a CREATE, or an operator who misunderstands the
	// convention and would otherwise get the literal string "<clear>"
	// silently written into blocked_on. mutate() (not validate()) is the
	// right place for this check: validate() is a pure proposal-shape check
	// with no graph access, so it cannot tell create from update; only here,
	// having just taken the idx < 0 (create) branch, do we know for certain.
	if p.BlockedOn == clearSentinel {
		return validationError(
			"blocked_on is %q (the clear-sentinel) on a CREATE proposal for %q — "+
				"a new requirement has no existing blocked_on to clear; omit "+
				"blocked_on or set a real value.", clearSentinel, p.ID)
	}

	// A typed History signoff records a decision about an EXISTING
	// requirement's change (task #335, R4F-req-signoff) — a brand-new
	// requirement has no prior state to decide ON, and CREATE-time signoff
	// is explicitly out of scope for this task. Reject outright rather than
	// silently ignore, mirroring the blocked_on clear-sentinel rejection
	// immediately above.
	if p.Signoff != nil {
		return validationError(
			"'signoff' is set on a CREATE proposal for %q — a typed signoff records a decision "+
				"about an existing requirement's UPDATE; CREATE-time signoff is not supported. "+
				"Land the requirement first, then land a separate UPDATE proposal carrying the "+
				"signoff.", p.ID)
	}
	if p.AtomKind == clearSentinel || p.Strength == clearSentinel || isClaimTextsClear(p.ClaimTexts) {
		return validationError("clear sentinels are only valid when updating an existing requirement.")
	}

	if err := checkReviewDates(ontology.Requirement{ID: p.ID}, p.LastReviewedAt, p.ReviewAfter, today); err != nil {
		return err
	}
	created := defaultStr(p.CreatedAt, today)
	settledAt := p.SettledAt
	if p.Status == ontology.StatusSETTLED && settledAt == "" {
		settledAt = today
	}
	newReq := ontology.Requirement{
		ID:             p.ID,
		Claim:          p.Claim,
		Owner:          p.Owner,
		Status:         p.Status,
		Why:            p.Why,
		Assumptions:    append([]string(nil), p.Assumptions...),
		Relations:      append([]ontology.Relation(nil), p.Relations...),
		Enforcement:    defaultStr(p.Enforcement, ontology.EnforcementPROSE),
		EnforcedBy:     append([]string(nil), p.EnforcedBy...),
		ImplementedBy:  append([]string(nil), p.ImplementedBy...),
		VerifiedBy:     append([]string(nil), p.VerifiedBy...),
		SourceLinks:    append([]ontology.SourceLink(nil), p.SourceLinks...),
		Coverage:       cloneCoverageDeclaration(p.Coverage),
		MTag:           p.MTag,
		Enforceability: defaultStr(p.Enforceability, ontology.EnforceabilityENFORCEABLE),
		Summary:        p.Summary,
		CreatedAt:      created,
		SettledAt:      settledAt,
		LastReviewedAt: p.LastReviewedAt,
		ReviewAfter:    p.ReviewAfter,
		Evidence:       append([]string(nil), p.Evidence...),
		SourceRefs:     append([]string(nil), p.SourceRefs...),
		BlockedOn:      p.BlockedOn,
		Topic:          p.Topic,
		ClaimTexts:     p.ClaimTexts,
		AtomKind:       p.AtomKind,
		Cases:          p.Cases,
		ClauseLinks:    p.ClauseLinks,
		Strength:       p.Strength,
		Applicability:  p.Applicability,
		Precedence:     p.Precedence,
	}
	newReq = ontology.CloneRequirementMetadata(newReq)
	if err := validateRequirementLocalizedClaim(g, newReq); err != nil {
		return err
	}
	g.Requirements = append(g.Requirements, newReq)
	return nil
}
func validateRequirementLocalizedClaim(g *ontology.Graph, r ontology.Requirement) error {
	if g.Languages == nil {
		if r.ClaimTexts != nil {
			return validationError("claim_texts requires an explicit languages declaration.")
		}
		return nil
	}
	if len(g.Languages) == 0 {
		return validationError("languages must contain at least one supported language.")
	}
	defaultLanguage := g.DefaultLanguage
	if defaultLanguage == "" && len(g.Languages) == 1 {
		defaultLanguage = g.Languages[0]
	}
	if len(g.Languages) > 1 && defaultLanguage == "" {
		return validationError("default_language is required when multiple languages are declared.")
	}
	if r.ClaimTexts == nil {
		if len(g.Languages) > 1 {
			return validationError("claim_texts must cover every declared language.")
		}
		return nil
	}
	for _, issue := range ontology.ValidateLocalizedText(r.ClaimTexts) {
		return validationError("claim_texts[%q]: %s.", issue.ID, issue.Message)
	}
	declared := make(map[string]struct{}, len(g.Languages))
	for _, language := range g.Languages {
		declared[language] = struct{}{}
		text, ok := r.ClaimTexts[language]
		if !ok || strings.TrimSpace(text) == "" {
			return validationError("claim_texts must include non-empty text for %q.", language)
		}
	}
	for language := range r.ClaimTexts {
		if _, ok := declared[language]; !ok {
			return validationError("claim_texts language %q is not declared.", language)
		}
	}
	if defaultLanguage != "" && r.ClaimTexts[defaultLanguage] != r.Claim {
		return validationError("claim must exactly match claim_texts[%q].", defaultLanguage)
	}
	return nil
}

// cloneGraph deep-copies serialized graph content plus runtime configuration
// loaded from manifest.json. The graph's invocation-local render selection
// and source metadata must survive simulations without sharing mutable slices.
func cloneGraph(g *ontology.Graph) (*ontology.Graph, error) {
	data, err := json.Marshal(g)
	if err != nil {
		return nil, fmt.Errorf("clone graph: marshal: %w", err)
	}
	out := *g
	out.InvocationState = nil
	out.Axes = nil
	out.Stakeholders = nil
	out.Assumptions = nil
	out.Requirements = nil
	out.Conflicts = nil
	out.Operators = nil
	out.Processes = nil
	out.Goals = nil
	out.EntityTypes = nil
	out.Entities = nil
	if g.Languages != nil {
		out.Languages = make([]string, len(g.Languages))
		copy(out.Languages, g.Languages)
	}
	if g.SpecificationSources != nil {
		out.SpecificationSources = make([]ontology.SpecificationSource, len(g.SpecificationSources))
		copy(out.SpecificationSources, g.SpecificationSources)
	}
	if g.Conformance != nil {
		conformanceData, err := json.Marshal(g.Conformance)
		if err != nil {
			return nil, fmt.Errorf("clone graph: marshal conformance: %w", err)
		}
		var conformance ontology.ConformanceConfig
		if err := json.Unmarshal(conformanceData, &conformance); err != nil {
			return nil, fmt.Errorf("clone graph: unmarshal conformance: %w", err)
		}
		out.Conformance = &conformance
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return nil, fmt.Errorf("clone graph: unmarshal: %w", err)
	}
	return &out, nil
}

// SimulateRequirementResult predicts what a ProposedRequirement's target
// requirement will look like AFTER mutate() applies it, WITHOUT touching g or
// disk. It exists so a gate can inspect the POST-MERGE field values (what
// will actually land) rather than the raw incoming proposal — which matters
// because mutate()'s coalesce* helpers treat an empty field on an UPDATE as
// "leave the existing value unchanged", not "clear it": naively checking p's
// raw fields for emptiness would misjudge an UPDATE that omits an
// already-set field on purpose.
//
// It deep-copies g (cloneGraph), applies the SAME mutate() logic this file
// already uses for a real apply to the copy, and returns the resulting
// ontology.Requirement looked up by p.ID. It deliberately skips the
// invariant-diff/violation-checking machinery applyToGraph wraps around
// mutate() — callers that need SimulateRequirementResult only need the
// post-merge field values, not a validity verdict, so running the heavier
// invariant sweep here would be wasted work.
func SimulateRequirementResult(g *ontology.Graph, today string, p ProposedRequirement) (ontology.Requirement, error) {
	cp, err := cloneGraph(g)
	if err != nil {
		return ontology.Requirement{}, err
	}
	if err := p.mutate(cp, today); err != nil {
		return ontology.Requirement{}, fmt.Errorf("simulate requirement result: %w", err)
	}
	idx := findRequirementIndex(cp, p.ID)
	if idx < 0 {
		return ontology.Requirement{}, fmt.Errorf("simulate requirement result: %q not found in simulated graph after mutate", p.ID)
	}
	return cp.Requirements[idx], nil
}

// checkMove holds the transition to the lifecycle of a conflict
// (ontology.ConflictLifecycle). A move within one state amends its record.
func (p ProposedConflictTransition) checkMove(c ontology.Conflict) error {
	lifecycle := ontology.ConflictLifecycle
	to, known := lifecycle.Matches(strings.TrimSpace(p.NewLifecycle))
	if !known {
		return validationError("new_lifecycle %q is no state of a conflict.", p.NewLifecycle)
	}
	from, _ := lifecycle.Matches(c.Lifecycle)
	if from.Name != "" && from.Name != to.Name && !lifecycle.CanTransition(from.Name, to.Name) {
		var next []string
		for _, move := range lifecycle.Transitions {
			if move.Src == from.Name {
				next = append(next, move.Dst)
			}
		}
		return validationError("conflict %s is %s and cannot go to %s; from there it goes to %s.", c.ID, from.Name, to.Name, strings.Join(next, " or "))
	}
	if to.Name == ontology.ConflictREVISITPrefix && strings.TrimSpace(p.RevisitMarker) == "" && conditionOf(p.NewLifecycle) == "" {
		return validationError("a parked conflict needs the condition to come back on: new_lifecycle \"REVISIT_WHEN(<condition>)\" or 'revisit_marker'.")
	}
	if !(rules.Stage{Conflict: strings.TrimSpace(p.NewLifecycle)}).IsConflictStage() {
		return validationError("new_lifecycle %q opens a parenthesis and does not close it.", p.NewLifecycle)
	}
	if !signedState(to.Name) && (len(trimNonEmpty(p.Derived)) > 0 || strings.TrimSpace(p.RevisitMarker) != "" || strings.TrimSpace(p.ChosenVariant) != "") {
		return validationError("conflict %s goes to %s, which is no decision: 'derived', 'revisit_marker' and 'chosen_variant' belong to the decision itself. The old ones stay in the history.", c.ID, to.Name)
	}
	if from.Name == ontology.ConflictHELDPrefix && signedState(to.Name) {
		if len(p.Variants) > 0 && !slices.Equal(p.Variants, c.Variants) {
			return validationError("conflict %s is held open between its variants: choose one of them. To change them, reopen it as DETECTED first.", c.ID)
		}
	}
	if from.Name == ontology.ConflictHELDPrefix && to.Name == ontology.ConflictDECIDEDPrefix {
		if named := variantsNamed(c, p.ChosenVariant); len(named) != 1 {
			return validationError("conflict %s is held open between its variants: 'chosen_variant' must name one of them, got %q (%d by that id).", c.ID, p.ChosenVariant, len(named))
		}
	}
	return nil
}

// signedState: a conflict enters it by a person's word.
func signedState(name string) bool { return (ontology.Conflict{Lifecycle: name}).IsSigned() }

func variantsNamed(c ontology.Conflict, id string) []ontology.Variant {
	var named []ontology.Variant
	for _, v := range c.Variants {
		if v.ID == id {
			named = append(named, v)
		}
	}
	return named
}

// record is the standing decision of c as an entry of its history, with what it was
// about: the live fields may change after it.
func record(c ontology.Conflict, event, today string) ontology.HistoryEntry {
	parts := []string{fmt.Sprintf("%s; it was %s between %s", event, c.Lifecycle, strings.Join(c.Members, ", "))}
	if c.RevisitMarker != "" {
		parts = append(parts, "to revisit when "+c.RevisitMarker)
	}
	if len(c.Derived) > 0 {
		parts = append(parts, "led to "+strings.Join(c.Derived, ", "))
	}
	if len(c.SourceRefs) > 0 {
		parts = append(parts, "based on "+strings.Join(c.SourceRefs, ", "))
	}
	for _, v := range c.Variants {
		verb := "not chosen"
		if c.Signoff != nil && v.ID == c.Signoff.ChosenVariant {
			verb = "chose"
		} else if c.IsHeld() {
			verb = "left open"
		}
		text := fmt.Sprintf("%s %s: %s", verb, v.ID, v.Behavior)
		if v.Implies != "" {
			text += ", implies " + v.Implies
		}
		if v.Costs != "" {
			text += ", costs " + v.Costs
		}
		parts = append(parts, text)
	}
	if c.Signoff == nil && c.DecidedAt != "" {
		parts = append(parts, "decided on "+c.DecidedAt)
	}
	return ontology.HistoryEntry{At: today, Summary: strings.Join(parts, "; "), DecidedBy: c.DecidedBy, Signoff: c.Signoff}
}

// conditionOf is what stands in the parentheses of a lifecycle.
func conditionOf(lifecycle string) string {
	_, rest, _ := strings.Cut(strings.TrimSpace(lifecycle), "(")
	return strings.TrimSpace(strings.TrimSuffix(rest, ")"))
}

func (p ProposedConflictTransition) mutate(g *ontology.Graph, today string) error {
	idx := findConflictIndex(g, p.ConflictID)
	if idx < 0 {
		return errNotFound("conflict_id", p.ConflictID)
	}
	c := g.Conflicts[idx]
	if err := p.checkMove(c); err != nil {
		return err
	}
	before := c
	c.Lifecycle = strings.TrimSpace(p.NewLifecycle)
	c.DecidedBy = strings.TrimSpace(p.DecidedBy)
	c.RevisitMarker = p.RevisitMarker
	if before.IsSigned() && !c.IsSigned() {
		// What justified the old decision does not justify the next one.
		c.Signoff, c.DecidedAt, c.Derived = nil, "", nil
	}
	if strings.TrimSpace(p.SharedAssumption) != "" {
		sa := strings.TrimSpace(p.SharedAssumption)
		c.SharedAssumption = &sa
	}
	if len(p.Derived) > 0 {
		c.Derived = append([]string(nil), p.Derived...)
	}
	if len(p.Variants) > 0 {
		c.Variants = append([]ontology.Variant(nil), p.Variants...)
	}
	if len(p.SourceRefs) > 0 {
		c.SourceRefs = append([]string(nil), p.SourceRefs...)
	}
	isDecision := strings.HasPrefix(c.Lifecycle, ontology.ConflictDECIDEDPrefix) ||
		strings.HasPrefix(c.Lifecycle, ontology.ConflictREVISITPrefix) ||
		strings.HasPrefix(c.Lifecycle, ontology.ConflictHELDPrefix)
	if isDecision && c.DecidedBy != "" {
		date := defaultStr(p.Date, today)
		c.Signoff = &ontology.Signoff{
			DecidedBy:     c.DecidedBy,
			Date:          date,
			Verbatim:      p.Verbatim,
			Instrument:    defaultStr(p.Instrument, ontology.SignoffInstrumentPersonal),
			ChosenVariant: p.ChosenVariant,
		}
		c.DecidedAt = date
	}
	// A decision that no longer stands goes into the history.
	switch {
	case !before.IsSigned():
	case !c.IsSigned():
		c.History = append(slices.Clone(c.History), record(before, "reopened as "+c.Lifecycle, today))
	case !sameDecision(before, c):
		c.History = append(slices.Clone(c.History), record(before, "replaced by "+c.Lifecycle, today))
	}
	g.Conflicts[idx] = c
	return nil
}

// sameDecision: the same people said the same about the same sides and ways out.
func sameDecision(a, b ontology.Conflict) bool {
	sameSignoff := a.Signoff == b.Signoff || a.Signoff != nil && b.Signoff != nil && *a.Signoff == *b.Signoff
	return sameSignoff && a.Lifecycle == b.Lifecycle && a.DecidedBy == b.DecidedBy && a.DecidedAt == b.DecidedAt &&
		a.RevisitMarker == b.RevisitMarker && textOf(a.SharedAssumption) == textOf(b.SharedAssumption) &&
		slices.Equal(a.Derived, b.Derived) && slices.Equal(a.Variants, b.Variants) && slices.Equal(a.SourceRefs, b.SourceRefs)
}

func textOf(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

func (p ProposedRejection) mutate(g *ontology.Graph, today string) error {
	idx := findRequirementIndex(g, p.RequirementID)
	if idx < 0 {
		return errNotFound("requirement_id", p.RequirementID)
	}
	r := g.Requirements[idx]
	edgeOnly := r.Status == ontology.StatusREJECTED && normDash(r.Why) == normDash(p.Reason)
	if !edgeOnly {
		r.Status = ontology.StatusREJECTED
		newWhy := p.Reason
		if r.Why != "" {
			newWhy = p.Reason + " — (was: " + r.Why + ")"
		}
		r.Why = newWhy
		g.Requirements[idx] = r
	}
	for _, succID := range p.ReplacedBy {
		sid := strings.TrimSpace(succID)
		if sid == "" {
			continue
		}
		sidx := findRequirementIndex(g, sid)
		if sidx < 0 {
			return errNotFound("replaced_by successor", sid)
		}
		succ := g.Requirements[sidx]
		edge := ontology.Relation{Kind: "replaces", Target: p.RequirementID}
		if !containsRelation(succ.Relations, edge) {
			succ.Relations = append(succ.Relations, edge)
			g.Requirements[sidx] = succ
		}
	}
	return nil
}

func normDash(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(s, "--", "—"))
}

func (p ProposedConflict) mutate(g *ontology.Graph, today string) error {
	id := ontology.ConflictIdentity(p.Axis, p.Context)
	if findConflictIndex(g, id) >= 0 {
		return errDuplicate("Conflict", id)
	}
	axisSlugs := ontology.AxisSlugs(g)
	if _, ok := axisSlugs[strings.TrimSpace(p.Axis)]; !ok {
		return errNotDeclared("axis", p.Axis)
	}
	members := trimNonEmpty(p.Members)
	idx := ontology.BuildIndex(g)
	for _, m := range members {
		r, ok := idx.RequirementByID[m]
		if !ok {
			return errNotFound("member requirement", m)
		}
		if r.Owner == strings.TrimSpace(p.Resolver) {
			return errResolverOwnsMember(p.Resolver, m)
		}
	}
	if len(g.Stakeholders) > 0 {
		if _, ok := ontology.StakeholderIDs(g)[strings.TrimSpace(p.Resolver)]; !ok {
			return errNotDeclared("resolver", p.Resolver)
		}
	}
	lifecycle := strings.TrimSpace(p.InitialLifecycle)
	if lifecycle == "" {
		lifecycle = ontology.ConflictDETECTED
	}
	if lifecycle != ontology.ConflictDETECTED && !invariants.MayStartDecided(g, members) {
		return validationError("a new conflict starts as DETECTED, is acknowledged and only then decided; it may start DECIDED only between settled requirements of the framework's own spec.")
	}
	c := ontology.Conflict{
		ID:         id,
		Axis:       strings.TrimSpace(p.Axis),
		Context:    p.Context,
		Members:    members,
		Resolver:   strings.TrimSpace(p.Resolver),
		Lifecycle:  lifecycle,
		CreatedAt:  today,
		SourceRefs: append([]string(nil), p.SourceRefs...),
	}
	if strings.TrimSpace(p.DecidedBy) != "" {
		c.DecidedBy = strings.TrimSpace(p.DecidedBy)
	}
	if strings.TrimSpace(p.SharedAssumption) != "" {
		sa := strings.TrimSpace(p.SharedAssumption)
		c.SharedAssumption = &sa
	}
	if strings.HasPrefix(lifecycle, ontology.ConflictDECIDEDPrefix) {
		c.DecidedAt = today
	}
	g.Conflicts = append(g.Conflicts, c)
	return nil
}

func (p ProposedOperatorBudget) mutate(g *ontology.Graph, today string) error {
	idx := findOperatorIndex(g, p.OperatorID)
	if idx < 0 {
		return errNotFound("operator_id", p.OperatorID)
	}
	g.Operators[idx].ContextBudget = ontology.ContextBudget{
		Limit:   p.NewLimit,
		Measure: strings.TrimSpace(p.NewMeasure),
	}
	return nil
}

func findAxisIndex(g *ontology.Graph, slug string) int {
	for i, a := range g.Axes {
		if a.Slug == slug {
			return i
		}
	}
	return -1
}

// mutate implements CREATE for a new Axis (p.Slug not yet in g) and UPDATE
// for an already-existing one -- see ProposedAxis's doc comment in types.go.
func (p ProposedAxis) mutate(g *ontology.Graph, today string) error {
	slug := strings.TrimSpace(p.Slug)
	if idx := findAxisIndex(g, slug); idx >= 0 {
		existing := g.Axes[idx]
		oldDescription := existing.Description
		existing.Description = coalesceStr(p.Description, "", existing.Description)
		if existing.Description != oldDescription {
			existing.History = append(existing.History, ontology.HistoryEntry{
				At:      today,
				Summary: "description: " + abbrev(oldDescription, 150) + "→" + abbrev(existing.Description, 150),
			})
		}
		g.Axes[idx] = existing
		return nil
	}
	if strings.TrimSpace(p.Description) == "" {
		return validationError("'description' is required for a new Axis %q.", slug)
	}
	g.Axes = append(g.Axes, ontology.Axis{
		Slug:        slug,
		Description: p.Description,
	})
	return nil
}

func (p ProposedStakeholder) mutate(g *ontology.Graph, today string) error {
	id := strings.TrimSpace(p.ID)
	if _, ok := ontology.StakeholderIDs(g)[id]; ok {
		return errDuplicate("Stakeholder", id)
	}
	g.Stakeholders = append(g.Stakeholders, ontology.Stakeholder{
		ID:     id,
		Name:   p.Name,
		Domain: p.Domain,
	})
	return nil
}

func (p ProposedAssumption) mutate(g *ontology.Graph, today string) error {
	id := strings.TrimSpace(p.ID)
	if _, ok := ontology.AssumptionIDs(g)[id]; ok {
		return errDuplicate("Assumption", id)
	}
	g.Assumptions = append(g.Assumptions, ontology.Assumption{
		ID:         id,
		Statement:  p.Statement,
		Status:     strings.TrimSpace(p.Status),
		Owner:      strings.TrimSpace(p.Owner),
		CreatedAt:  defaultStr(p.CreatedAt, today),
		SourceRefs: append([]string(nil), p.SourceRefs...),
	})
	return nil
}

// mutate is a CLEAN REWRITE of an existing Assumption's Statement -- see
// ProposedAssumptionRewrite's doc comment in types.go for how this differs
// from ProposedAssumptionTransition (which changes Status and appends a
// suffix onto Statement as a side effect). A HistoryEntry recording the
// before/after Statement (plus Reason) is ALWAYS appended here, unlike the
// summarizeFieldDiff-gated History appends elsewhere in this file --
// validate() already requires NewStatement non-empty (see validate.go), so
// mutate() never reaches this point with a no-op rewrite, and unconditional
// appending is what makes the History trail non-negotiable: a caller cannot
// silently rewrite Statement and have the History write skipped because the
// diff happened to look empty under some future refactor of the diff
// machinery (unlike Requirement/Axis's diff-gated History, which tolerates a
// no-op UPDATE producing no entry).
func (p ProposedAssumptionRewrite) mutate(g *ontology.Graph, today string) error {
	idx := findAssumptionIndex(g, p.AssumptionID)
	if idx < 0 {
		return errNotFound("assumption_id", p.AssumptionID)
	}
	a := g.Assumptions[idx]

	resolvedSignoff, err := resolveHistorySignoff(g, p.Signoff, today)
	if err != nil {
		return err
	}

	oldStatement := a.Statement
	a.Statement = p.NewStatement
	entry := ontology.HistoryEntry{
		At:      today,
		Summary: "statement: " + abbrev(oldStatement, 150) + "→" + abbrev(a.Statement, 150) + "; reason: " + p.Reason,
	}
	if resolvedSignoff != nil {
		entry.DecidedBy = resolvedSignoff.DecidedBy
		entry.Signoff = resolvedSignoff
	}
	a.History = append(a.History, entry)
	g.Assumptions[idx] = a
	return nil
}

func (p ProposedAssumptionTransition) mutate(g *ontology.Graph, today string) error {
	idx := findAssumptionIndex(g, p.AssumptionID)
	if idx < 0 {
		return errNotFound("assumption_id", p.AssumptionID)
	}
	a := g.Assumptions[idx]
	newStatus, decidedBy := strings.TrimSpace(p.NewStatus), strings.TrimSpace(p.DecidedBy)
	if _, known := ontology.StakeholderIDs(g)[decidedBy]; decidedBy != "" && !known {
		return validationError("decided_by %q is not a known Stakeholder in this domain — land a ProposedStakeholder for this person first, then retry.", decidedBy)
	}
	// The word of whoever decided the old status does not stand for the new one.
	if a.Signoff != nil || a.DecidedAt != "" {
		entry := ontology.HistoryEntry{At: today, Summary: "status: " + a.Status + "→" + newStatus + "; reason: " + p.Reason, Signoff: a.Signoff}
		if a.Signoff != nil {
			entry.DecidedBy = a.Signoff.DecidedBy
		} else {
			entry.Summary += "; decided on " + a.DecidedAt
		}
		a.History = append(slices.Clone(a.History), entry)
		a.Signoff, a.DecidedAt = nil, ""
	}
	a.Statement = a.Statement + " — [" + newStatus + "] " + p.Reason
	a.Status = newStatus
	if decidedBy != "" {
		date := defaultStr(p.Date, today)
		a.Signoff = &ontology.Signoff{
			DecidedBy:  decidedBy,
			Date:       date,
			Verbatim:   p.Verbatim,
			Instrument: defaultStr(p.Instrument, ontology.SignoffInstrumentPersonal),
		}
		a.DecidedAt = date
	}
	g.Assumptions[idx] = a
	return nil
}

func (p ProposedConflictMemberUpdate) mutate(g *ontology.Graph, today string) error {
	idx := findConflictIndex(g, p.ConflictID)
	if idx < 0 {
		return errNotFound("conflict_id", p.ConflictID)
	}
	c := g.Conflicts[idx]
	removeSet := map[string]struct{}{}
	for _, m := range trimNonEmpty(p.RemoveMembers) {
		removeSet[m] = struct{}{}
	}
	var kept []string
	for _, m := range c.Members {
		if _, gone := removeSet[m]; !gone {
			kept = append(kept, m)
		}
	}
	existingAfter := map[string]struct{}{}
	for _, m := range kept {
		existingAfter[m] = struct{}{}
	}
	for _, m := range trimNonEmpty(p.AddMembers) {
		if _, present := existingAfter[m]; !present {
			kept = append(kept, m)
			existingAfter[m] = struct{}{}
		}
	}
	distinct := map[string]struct{}{}
	for _, m := range kept {
		distinct[m] = struct{}{}
	}
	if !(rules.Sides{Members: kept}).AreAtLeastTwo() {
		return errTooFewMembers(p.ConflictID, len(distinct))
	}
	if c.IsSigned() {
		if before, after := slices.Sorted(slices.Values(c.Members)), slices.Sorted(slices.Values(kept)); !slices.Equal(slices.Compact(before), slices.Compact(after)) {
			return validationError("conflict %s is %s between %s: the person who signed did not judge other sides. "+
				"Reopen it with a ConflictTransition to DETECTED, change the members, then decide again.", c.ID, c.Lifecycle, strings.Join(c.Members, ", "))
		}
	}
	c.Members = kept
	g.Conflicts[idx] = c
	return nil
}

// mutate applies every entry of the batch to its own Requirement, appending
// ONE new ontology.GateSignoff to that Requirement's GateSignoffs list per
// entry — all within this single mutate() call, so ApplyBatch/Apply write
// the graph exactly once for the whole wave of transitions (see
// ProposedGateSignoffBatch's doc comment in types.go for why this is its
// own Proposal kind rather than N separate proposals).
//
// Each entry's requirement_id MUST resolve to an EXISTING Requirement —
// unlike ProposedRequirement, a GateSignoffBatch entry never CREATES a
// Requirement; it only records a gate-passage fact against one that already
// exists. A single unresolvable requirement_id aborts the WHOLE mutate()
// call (an error return here means g is left partially mutated for entries
// processed before the failing one — but applyToGraph's caller (Apply/
// ApplyBatch) never persists a graph after mutate() returns an error, so a
// partially-mutated in-memory g is never written to disk; this mirrors
// every other multi-step mutate() in this file, e.g. ProposedRejection's
// per-successor loop, which has the same in-memory-only-on-error property).
//
// A HistoryEntry is appended to each AFFECTED Requirement recording its own
// GateSignoffs diff, via the SAME summarizeFieldDiff/snapshotFrom machinery
// ProposedRequirement.mutate and ProposedReviewMark.mutate already use —
// gate_signoffs is just one more field summarizeFieldDiff now diffs (see
// history.go), so no bespoke history-writing code lives here.
func (p ProposedGateSignoffBatch) mutate(g *ontology.Graph, today string) error {
	for i, e := range p.Entries {
		idx := findRequirementIndex(g, e.RequirementID)
		if idx < 0 {
			return fmt.Errorf("entry %d: %w", i, errNotFound("requirement_id", e.RequirementID))
		}
		r := g.Requirements[idx]
		old := snapshotFrom(r)

		// validate() (task #319) guarantees DecidedBy is non-empty for every
		// SIGNED entry that reaches here, so sp is always populated for
		// SIGNED and stays nil only for a DEFERRED entry with no decision
		// recorded yet.
		var sp *ontology.Signoff
		if strings.TrimSpace(e.DecidedBy) != "" {
			sp = &ontology.Signoff{
				DecidedBy:     strings.TrimSpace(e.DecidedBy),
				Date:          defaultStr(e.Date, today),
				Verbatim:      e.Verbatim,
				Instrument:    defaultStr(e.Instrument, ontology.SignoffInstrumentPersonal),
				ChosenVariant: "",
			}
		}
		r.GateSignoffs = append(r.GateSignoffs, ontology.GateSignoff{
			Stage:          strings.TrimSpace(e.Stage),
			State:          strings.TrimSpace(e.State),
			DeferredReason: e.DeferredReason,
			Evidence:       append([]string(nil), e.Evidence...),
			PipelineRun:    strings.TrimSpace(e.PipelineRun),
			Signoff:        sp,
		})

		summary := summarizeFieldDiff(old, snapshotFrom(r))
		if summary != "" {
			r.History = append(r.History, ontology.HistoryEntry{
				At:      today,
				Summary: summary,
			})
		}
		g.Requirements[idx] = r
	}
	return nil
}

func (p ProposedReviewMark) mutate(g *ontology.Graph, today string) error {
	idx := findRequirementIndex(g, p.RequirementID)
	if idx < 0 {
		return errNotFound("requirement_id", p.RequirementID)
	}
	r := g.Requirements[idx]
	old := snapshotFrom(r)

	reviewed := defaultStr(p.ReviewedAt, today)
	if err := checkReviewDates(r, reviewed, p.ReviewAfter, today); err != nil {
		return err
	}
	r.LastReviewedAt = reviewed
	if strings.TrimSpace(p.ReviewAfter) != "" {
		r.ReviewAfter = p.ReviewAfter
	}
	if len(p.Evidence) > 0 {
		r.Evidence = coalesceSlice(p.Evidence, r.Evidence)
	}

	summary := summarizeFieldDiff(old, snapshotFrom(r))
	if summary != "" {
		r.History = append(r.History, ontology.HistoryEntry{
			At:      today,
			Summary: summary,
		})
	}
	g.Requirements[idx] = r
	return nil
}

// mutate implements CREATE for a new EntityType (p.Slug not yet in g) and a
// minimal, deliberately narrow UPDATE for an already-existing one.
//
// UPDATE (p.Slug already names an EntityType in g): p.Fields are APPENDED to
// the existing EntityType.Fields -- never replacing or redefining an
// existing field (errFieldAlreadyExists if a name collides). States,
// Transitions, Description, Why, and ModelSymbol must all be empty on an
// UPDATE (errEntityTypeUpdateShape otherwise) -- this first iteration
// intentionally does not support editing lifecycle/description/why/
// model_symbol of an already-landed EntityType, only adding new fields to it
// (e.g. a new reference field pointing at another EntityType). A
// HistoryEntry is appended recording the appended field names, mirroring the
// History-on-mutation pattern ProposedRequirement/ProposedReviewMark already
// use.
//
// CREATE (p.Slug not yet in g): unchanged from before this UPDATE path
// existed -- byte-identical behavior, now additionally carrying ModelSymbol
// straight through onto the landed ontology.EntityType.
func (p ProposedEntityType) mutate(g *ontology.Graph, today string) error {
	slug := strings.TrimSpace(p.Slug)
	if idx := findEntityTypeIndex(g, slug); idx >= 0 {
		if len(p.States) != 0 || len(p.Transitions) != 0 ||
			strings.TrimSpace(p.Description) != "" || strings.TrimSpace(p.Why) != "" ||
			strings.TrimSpace(p.ModelSymbol) != "" {
			return errEntityTypeUpdateShape(slug)
		}
		existing := g.EntityTypes[idx]
		existingNames := make(map[string]struct{}, len(existing.Fields))
		for _, f := range existing.Fields {
			existingNames[f.Name] = struct{}{}
		}
		newFields := make([]ontology.EntityField, 0, len(p.Fields))
		addedNames := make([]string, 0, len(p.Fields))
		for _, f := range p.Fields {
			if _, dup := existingNames[f.Name]; dup {
				return errFieldAlreadyExists(slug, f.Name)
			}
			newFields = append(newFields, ontology.EntityField{
				Name:      f.Name,
				Kind:      f.Kind,
				Required:  f.Required,
				RefTarget: f.RefTarget,
			})
			addedNames = append(addedNames, f.Name)
			existingNames[f.Name] = struct{}{}
		}
		existing.Fields = append(existing.Fields, newFields...)
		if len(addedNames) > 0 {
			existing.History = append(existing.History, ontology.HistoryEntry{
				At:      today,
				Summary: "fields added: [" + strings.Join(addedNames, ", ") + "]",
			})
		}
		g.EntityTypes[idx] = existing
		return nil
	}
	states := make([]ontology.State, 0, len(p.States))
	for _, s := range p.States {
		states = append(states, ontology.State{Name: s.Name, Kind: s.Kind, Why: s.Why})
	}
	transitions := make([]ontology.Transition, 0, len(p.Transitions))
	for _, t := range p.Transitions {
		transitions = append(transitions, ontology.Transition{Src: t.Src, Dst: t.Dst, Event: t.Event})
	}
	fields := make([]ontology.EntityField, 0, len(p.Fields))
	for _, f := range p.Fields {
		fields = append(fields, ontology.EntityField{
			Name:      f.Name,
			Kind:      f.Kind,
			Required:  f.Required,
			RefTarget: f.RefTarget,
		})
	}
	g.EntityTypes = append(g.EntityTypes, ontology.EntityType{
		Slug:        slug,
		Description: p.Description,
		Lifecycle: ontology.Lifecycle{
			Slug:        slug + "-lifecycle",
			States:      states,
			Transitions: transitions,
			Cyclic:      p.Cyclic,
		},
		Fields:      fields,
		Why:         p.Why,
		ModelSymbol: p.ModelSymbol,
	})
	return nil
}

// mutate implements CREATE for a new Process (p.ID not yet in g) and a
// minimal, deliberately narrow UPDATE for an already-existing one (mirrors
// ProposedEntityType's UPDATE mode, ffa4977).
//
// UPDATE (p.ID already names a Process in g):
//   - p.Steps are APPENDED to the end of the existing Process.Steps --
//     never redefining, removing, or reordering an existing step
//     (errStepAlreadyExists if a Name collides with an existing step). Each
//     appended step is validated the same way validate() already validates
//     a CREATE's steps (non-empty name/requires_role/why, and
//     requires_role declared in THIS proposal's roles_required) --
//     validate() already runs that check uniformly for both CREATE and
//     UPDATE (see isProcessStepsShapePresent's doc comment in validate.go).
//   - p.RolesRequired (the roles used by the NEWLY appended steps) are
//     UNIONED into the existing Process.RolesRequired, not replaced --
//     check_process_roles_declared (internal/invariants/scope_process.go)
//     checks the FULL post-mutation Process.RolesRequired against the FULL
//     post-mutation Process.Steps (old + new), so a role a pre-existing
//     step already declared must stay declared, and a role a newly
//     appended step declares must become newly declared too. A role
//     already present in the existing list is left as-is (no duplicate).
//   - p.DrivesEntities are APPENDED to the existing Process.DrivesEntities
//     -- never removing or reordering the existing list
//     (errDrivesEntityAlreadyExists if a slug is already present).
//   - p.Why, if non-empty, REPLACES the existing Process.Why (a correction
//     of the process's own rationale, not an append -- coalesceStr's
//     established "empty preserves, non-empty replaces" idiom, the same
//     one ProposedRequirement.mutate already uses for its own Why field).
//     An empty p.Why leaves the existing Why untouched.
//   - A HistoryEntry is appended recording what changed (step names added,
//     drives_entities slugs added, and/or "why updated"), mirroring the
//     History-on-mutation pattern ProposedEntityType's UPDATE mode uses.
//
// drives_entities referential integrity is checked HERE (not in validate()),
// on BOTH CREATE and UPDATE: validate() has no graph access, so it cannot
// know which EntityType slugs are declared in the target domain -- the same
// split ProposedConflict.mutate already uses for its member/resolver lookups.
// Each slug in p.DrivesEntities MUST resolve to a declared EntityType.slug in
// g.entity_types (mirrors check_process_drives_existing_entities,
// internal/invariants/scope_process.go) so a bad slug is rejected here with a
// clear message instead of landing and only being caught later by the
// invariant sweep applyToGraph runs after mutate.
//
// The Process always carries the single shared ontology.ProcessLifecycle --
// see ProposedProcess's doc comment in types.go for why no author-supplied
// lifecycle is accepted (CREATE only; UPDATE never touches Lifecycle).
//
// CREATE (p.ID not yet in g): unchanged from before this UPDATE path
// existed -- byte-identical behavior.
func (p ProposedProcess) mutate(g *ontology.Graph, today string) error {
	id := strings.TrimSpace(p.ID)
	declaredEntityTypes := ontology.EntityTypeSlugs(g)
	for _, slug := range trimNonEmpty(p.DrivesEntities) {
		if _, ok := declaredEntityTypes[slug]; !ok {
			return errNotDeclared("drives_entities EntityType", slug)
		}
	}
	if idx := findProcessIndex(g, id); idx >= 0 {
		existing := g.Processes[idx]

		existingStepNames := make(map[string]struct{}, len(existing.Steps))
		for _, s := range existing.Steps {
			existingStepNames[s.Name] = struct{}{}
		}
		newSteps := make([]ontology.Step, 0, len(p.Steps))
		addedStepNames := make([]string, 0, len(p.Steps))
		for _, s := range p.Steps {
			name := strings.TrimSpace(s.Name)
			if _, dup := existingStepNames[name]; dup {
				return errStepAlreadyExists(id, name)
			}
			newSteps = append(newSteps, ontology.Step{
				Name:         name,
				RequiresRole: strings.TrimSpace(s.RequiresRole),
				Invokes:      s.Invokes,
				Why:          s.Why,
			})
			addedStepNames = append(addedStepNames, name)
			existingStepNames[name] = struct{}{}
		}

		existingEntitySlugs := make(map[string]struct{}, len(existing.DrivesEntities))
		for _, slug := range existing.DrivesEntities {
			existingEntitySlugs[slug] = struct{}{}
		}
		newEntitySlugs := make([]string, 0, len(p.DrivesEntities))
		for _, slug := range trimNonEmpty(p.DrivesEntities) {
			if _, dup := existingEntitySlugs[slug]; dup {
				return errDrivesEntityAlreadyExists(id, slug)
			}
			newEntitySlugs = append(newEntitySlugs, slug)
			existingEntitySlugs[slug] = struct{}{}
		}

		existingRoles := make(map[string]struct{}, len(existing.RolesRequired))
		for _, r := range existing.RolesRequired {
			existingRoles[r] = struct{}{}
		}
		mergedRoles := append([]string{}, existing.RolesRequired...)
		for _, r := range trimNonEmpty(p.RolesRequired) {
			if _, dup := existingRoles[r]; !dup {
				mergedRoles = append(mergedRoles, r)
				existingRoles[r] = struct{}{}
			}
		}

		existing.Steps = append(existing.Steps, newSteps...)
		existing.DrivesEntities = append(existing.DrivesEntities, newEntitySlugs...)
		existing.RolesRequired = mergedRoles

		var changes []string
		if len(addedStepNames) > 0 {
			changes = append(changes, "steps added: ["+strings.Join(addedStepNames, ", ")+"]")
		}
		if len(newEntitySlugs) > 0 {
			changes = append(changes, "drives_entities added: ["+strings.Join(newEntitySlugs, ", ")+"]")
		}
		// why diff summary (task #331, R4-process-why): mirrors
		// ProposedAssumptionRewrite.mutate's audited-rewrite style
		// (old→new, both abbreviated) instead of a bare "why updated" flag
		// -- a Process.Why rewrite is exactly the same "durable prose
		// changed, record what it changed FROM/TO" event an Assumption
		// statement rewrite already is, and the bare flag gave a History
		// reader no way to see what changed without diffing graph.json by
		// hand.
		if strings.TrimSpace(p.Why) != "" && strings.TrimSpace(p.Why) != existing.Why {
			changes = append(changes, "why: "+abbrev(existing.Why, 150)+"→"+abbrev(strings.TrimSpace(p.Why), 150))
		}
		existing.Why = coalesceStr(p.Why, "", existing.Why)
		if len(changes) > 0 {
			existing.History = append(existing.History, ontology.HistoryEntry{
				At:      today,
				Summary: strings.Join(changes, "; "),
			})
		}
		g.Processes[idx] = existing
		return nil
	}
	// CREATE (id not found above): a brand-new Process must have at least
	// one step. validate() cannot enforce this by itself any more -- an
	// empty p.Steps is also the valid shape for an UPDATE that appends only
	// drives_entities (see isProcessStepsShapePresent's doc comment in
	// validate.go) -- so the "steps required" check for a genuine CREATE
	// has to live here, where mutate() already knows (via findProcessIndex
	// above) that id does NOT name an existing Process.
	if len(p.Steps) == 0 {
		return validationError("'steps' must be a non-empty list of steps.")
	}
	steps := make([]ontology.Step, 0, len(p.Steps))
	for _, s := range p.Steps {
		steps = append(steps, ontology.Step{
			Name:         strings.TrimSpace(s.Name),
			RequiresRole: strings.TrimSpace(s.RequiresRole),
			Invokes:      s.Invokes,
			Why:          s.Why,
		})
	}
	g.Processes = append(g.Processes, ontology.Process{
		ID:             id,
		Lifecycle:      ontology.ProcessLifecycle,
		Steps:          steps,
		RolesRequired:  trimNonEmpty(p.RolesRequired),
		DrivesEntities: trimNonEmpty(p.DrivesEntities),
		Why:            p.Why,
	})
	return nil
}

// mutate creates a Goal (ACTIVE), or, when p.ID already names one, replaces its
// owner, target_state and why. The lifecycle of an existing Goal is kept.
func (p ProposedGoal) mutate(g *ontology.Graph, today string) error {
	id := strings.TrimSpace(p.ID)
	if _, ok := ontology.OperatorIDs(g)[strings.TrimSpace(p.Owner)]; !ok {
		return errNotDeclared("owner Operator", p.Owner)
	}
	goal := ontology.Goal{
		ID:    id,
		Owner: strings.TrimSpace(p.Owner),
		TargetState: ontology.TargetState{
			Kind:      strings.TrimSpace(p.TargetState.Kind),
			Predicate: p.TargetState.Predicate,
			Target:    p.TargetState.Target,
		},
		Lifecycle: goalLifecycleInitialState(),
		Why:       p.Why,
	}
	idx := slices.IndexFunc(g.Goals, func(old ontology.Goal) bool { return old.ID == id })
	if idx < 0 {
		g.Goals = append(g.Goals, goal)
		return nil
	}
	goal.Lifecycle, goal.DeclOrder = g.Goals[idx].Lifecycle, g.Goals[idx].DeclOrder
	goal.Why = defaultStr(p.Why, g.Goals[idx].Why)
	g.Goals[idx] = goal
	return nil
}

// goalLifecycleInitialState returns the Name of ontology.GoalLifecycle's
// single INITIAL state (ACTIVE) -- derived from the lifecycle's own States
// list rather than hardcoding the literal "ACTIVE" a second time, so a future
// edit to GoalLifecycle's initial state cannot silently desync CREATE-time
// stamping from the lifecycle definition itself.
func goalLifecycleInitialState() string {
	for _, s := range ontology.GoalLifecycle.States {
		if s.Kind == ontology.StateKindInitial {
			return s.Name
		}
	}
	return ""
}

// mutate implements CREATE-only for a new EntityInstance (task #392/W0.5's
// resolved JSON-proposal path for §Entity's EntityInstance). p.ID must not
// already name an EntityInstance in g (errDuplicate otherwise -- there is no
// UPDATE mode, see ProposedEntityInstance's doc comment in types.go).
//
// p.EntityType must resolve to a declared EntityType.slug, and p.State must
// be valid in that EntityType's lifecycle -- both checked HERE (not in
// validate()), mirroring ProposedProcess.mutate's drives_entities check:
// validate() has no graph access, so it cannot know which EntityType slugs
// are declared or what states their lifecycles accept. This mirrors
// check_entity_instance_state_in_lifecycle
// (internal/invariants/entity_checks.go) so a bad entity_type/state is
// rejected here with a clear message instead of landing and only being
// caught later by the invariant sweep applyToGraph runs after mutate.
// Required-field completeness (check_entity_instance_required_fields) and
// reference-field resolution (check_entity_instance_refs_resolve) are left to
// that post-mutate invariant sweep, exactly like every other
// invariant-checked shape this package's CREATE paths rely on (e.g.
// ProposedRequirement's Assumption/Relation dangling-id checks) --
// duplicating them here would just be the same check run twice.
func (p ProposedEntityInstance) mutate(g *ontology.Graph, today string) error {
	id := strings.TrimSpace(p.ID)
	if _, ok := ontology.EntityIDs(g)[id]; ok {
		return errDuplicate("EntityInstance", id)
	}
	entityType := strings.TrimSpace(p.EntityType)
	et, ok := entityTypeBySlugLookup(g, entityType)
	if !ok {
		return errNotDeclared("entity_type", entityType)
	}
	state := strings.TrimSpace(p.State)
	if _, ok := et.Lifecycle.Matches(state); !ok {
		return validationError(
			"state %q is not valid in EntityType %q's lifecycle %q.",
			state, entityType, et.Lifecycle.Slug)
	}
	fieldValues := make([][2]string, len(p.FieldValues))
	copy(fieldValues, p.FieldValues)
	g.Entities = append(g.Entities, ontology.EntityInstance{
		ID:          id,
		EntityType:  entityType,
		State:       state,
		FieldValues: fieldValues,
	})
	return nil
}

// entityTypeBySlugLookup finds the EntityType named slug in g, returning
// (EntityType, true) on a hit -- a mutate.go-local counterpart to
// findEntityTypeIndex (which returns an index for in-place g.EntityTypes[idx]
// updates) for callers that only need to read the matched EntityType's
// fields, not mutate it in place.
func entityTypeBySlugLookup(g *ontology.Graph, slug string) (ontology.EntityType, bool) {
	idx := findEntityTypeIndex(g, slug)
	if idx < 0 {
		return ontology.EntityType{}, false
	}
	return g.EntityTypes[idx], true
}

// checkReviewDates refuses a review that has not happened yet, one older than the
// review on record and a next date before the review itself. An old next date stays
// as it is: a proposal that does not name one moves nothing.
func checkReviewDates(r ontology.Requirement, reviewed, next, today string) error {
	switch {
	case reviewed == "":
		if next != "" && next != r.ReviewAfter && next < r.LastReviewedAt {
			return validationError("requirement %s: the next review on %s would come before the last one on %s.", r.ID, next, r.LastReviewedAt)
		}
		return nil
	case reviewed > today:
		return validationError("requirement %s: a review on %s has not happened by %s.", r.ID, reviewed, today)
	case reviewed < r.LastReviewedAt:
		return validationError("requirement %s was reviewed on %s already; %s is an older review.", r.ID, r.LastReviewedAt, reviewed)
	case next != "" && next < reviewed:
		return validationError("requirement %s: the next review on %s would come before this one on %s.", r.ID, next, reviewed)
	}
	return nil
}
