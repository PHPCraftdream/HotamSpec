package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/diagnose"
	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/registry"
	"github.com/PHPCraftdream/HotamSpec/internal/selfspec"
	"github.com/PHPCraftdream/HotamSpec/internal/writelock"
)

// syncSource is what a sync projects onto the graph. Where it comes from is the
// one difference between the two commands.
type syncSource struct {
	name         string // as messages name it
	pkg          string // the package its Requirement type comes from
	requirements *registry.Registry[ontology.Requirement]
	stakeholders []ontology.Stakeholder
}

// syncRequirements is both sync commands: read gives the requirements in code,
// everything after it is the same for the engine's own domain and a consumer's.
// The report and messages go to stdout, or to stderr under --json, which keeps
// stdout for the one JSON document.
func syncRequirements(cmd, domainHelp string, args []string, stdout, stderr io.Writer, read func(domainDir string) (syncSource, error)) (finalErr error) {
	fs := newFlagSet(cmd)
	domain := fs.String("domain", "", domainHelp)
	today := fs.String("today", "", "date in YYYY-MM-DD format (required in --confirm-hash mode)")
	confirmHash := fs.String("confirm-hash", "", "the diff-hash printed by a run without this flag; supplying it switches "+cmd+" from showing the change to writing it")
	reason := fs.String("reason", "", "free-text reason recorded in the graph.lock note alongside the sync summary (optional)")
	ackConflict := fs.String("ack-conflict", "", "cite an existing Conflict node (C-...) whose members cover a confront-gate hit — overrides the confront-gate refusal")
	decisionRef := fs.String("decision-ref", "", "free-text reference to where a human decision was recorded — overrides the confront-gate refusal and is persisted as a HistoryEntry on each affected requirement")
	asJSON := fs.Bool("json", false, "emit machine-readable JSON")
	if err := parseCommandFlags(fs, args, 0); err != nil {
		return err
	}
	ackOpts, err := newLandAckOptions(*ackConflict, *decisionRef)
	if err != nil {
		return err
	}

	domainDir, err := resolveDomain(*domain)
	if err != nil {
		return err
	}
	if *confirmHash != "" {
		release, err := writelock.Acquire(domainDir)
		if err != nil {
			return err
		}
		defer release()
	}
	source, err := read(domainDir)
	if err != nil {
		return fmt.Errorf("%s: %w", cmd, err)
	}

	gp := graphPathForDomain(domainDir)
	loadGraph := loader.LoadGraph
	manifest, manifestErr := loader.LoadManifest(filepath.Join(domainDir, "manifest.json"))
	if manifestErr == nil && (manifest.SelfHosting || manifest.RequirementsAuthority == loader.RequirementsAuthorityCode) {
		loadGraph = loader.LoadGraphForCodeProjection
	}
	syncToday := *today
	if syncToday == "" {
		syncToday = time.Now().Format("2006-01-02")
	}
	// Two independent loads: the sync changes after in place, while the
	// append-only guard and the violation baseline need an untouched before.
	before, err := loadGraph(gp)
	if err != nil {
		return fmt.Errorf("%s: load pre-sync graph: %w", cmd, err)
	}
	after, err := loadGraph(gp)
	if err != nil {
		return fmt.Errorf("%s: load working graph: %w", cmd, err)
	}
	// One session for the whole command: the same code is compiled once.
	session := gate.NewExecutionSession()
	defer func() { finalErr = closeSession(finalErr, session) }()
	invariants.UseSession(before, session)
	invariants.UseSession(after, session)

	reg, err := mergeAtoms(before, source)
	if err != nil {
		return fmt.Errorf("%s: %w", cmd, err)
	}
	notes, err := deriveScenarioClaims(session, before, reg)
	if err != nil {
		return fmt.Errorf("%s: derive claims: %w", cmd, err)
	}
	// Stakeholders first, so requirement owners added below resolve (gate 8).
	addedStk := appendDomainStakeholders(after, source.stakeholders)
	report, err := selfspec.SyncGraphFrom(after, reg, syncToday, cmd)
	if err != nil {
		return fmt.Errorf("%s: SyncGraph: %w", cmd, err)
	}
	if err := loader.ValidateGraph(after); err != nil {
		return fmt.Errorf("%s: validate projected graph: %w", cmd, err)
	}
	diffHash, err := computeSyncDiffHash(gp, report, addedStk)
	if err != nil {
		return fmt.Errorf("%s: compute diff hash: %w", cmd, err)
	}

	// Gates 7-10: a preview in the dry run, for real otherwise.
	gateReport, gateErr := runSyncGates(before, after, report, ackOpts)
	gateReport.RatchetViolations = domainRatchetViolations(before, syncToday)

	run := &syncRun{
		cmd: cmd, source: source.name,
		session: session, domainDir: domainDir, graphPath: gp, after: after, report: report,
		addedStk: addedStk, notes: notes, diffHash: diffHash,
		gates: gateReport, gateErr: gateErr, ack: ackOpts, out: stdout,
	}
	if *asJSON {
		run.out, run.jsonOut = stderr, stdout
	}
	return run.finish(*confirmHash, *today, *reason)
}

// mergeAtoms adds the discovered atoms to the requirements written by hand, for a
// domain that has self-executing atoms. A requirement of the graph that lost its
// atom must first be declared REJECTED or moved to its successor.
func mergeAtoms(before *ontology.Graph, source syncSource) (*registry.Registry[ontology.Requirement], error) {
	if !before.SelfExecutingAtoms {
		return source.requirements, nil
	}
	reg, err := selfspec.DiscoverAtomsFor(before, source.requirements)
	if err != nil {
		return nil, fmt.Errorf("discover atoms: %w", err)
	}
	return reg, refuseLostAtoms(before.Requirements, reg, source.pkg)
}

// deriveScenarioClaims replaces, in reg, the claim of every requirement in scope
// with the titles of its scenarios (discipline:"full", see
// selfspec.DeriveClaimsFromScenarios), so a derived claim passes the gates like
// any written one. It returns a note for each claim written by hand that it
// overrode; notes enter neither the diff nor its hash.
func deriveScenarioClaims(session *gate.ExecutionSession, before *ontology.Graph, reg *registry.Registry[ontology.Requirement]) ([]string, error) {
	// An atom's text comes from its phrase, not from a scenario title.
	if before.SelfExecutingAtoms || before.Discipline != loader.DisciplineFull {
		return nil, nil
	}
	written := map[string]string{}
	for _, r := range reg.All() {
		written[r.ID] = r.Claim
	}
	derived, err := selfspec.DeriveClaimsFromScenariosIn(session, reg, gate.SpecRootForGraph(before), before.Discipline)
	if err != nil {
		return nil, err
	}
	sort.Strings(derived)
	var notes []string
	for _, id := range derived {
		if written[id] != "" {
			notes = append(notes, fmt.Sprintf("NOTE %s: registry Claim ignored — under discipline:\"full\" the claim is derived from the scenario title; leave Claim empty in spec/requirements.go", id))
		}
	}
	return notes, nil
}

// domainRatchetViolations returns the one-way-door (`*_ratchet`) violations the
// domain already has on disk. A ratchet compares manifest.json with what
// graph.lock recorded earlier, so syncing requirements can never clear it; the
// post-write check would fail and roll the whole sync back. Reporting it
// before writing keeps the dry run honest and the tree untouched. before is the
// graph as the sync loaded it: a strict load would refuse the very thing the sync
// is about to mend, such as claims not yet in a newly declared language.
func domainRatchetViolations(before *ontology.Graph, today string) []invariants.Violation {
	return invariants.RatchetViolations(before, today)
}

// computeSyncDiffHash is gate 5 (the "hash of the diff"): sha256 over the
// canonical JSON of {base_graph_sha256, diff}, where base_graph_sha256 is the
// sha256 of the CURRENT on-disk graph.json (the same algorithm
// internal/loader/lock.go's sha256File uses) and diff is the *SyncReport
// as-is — full, un-truncated FieldDiff.Old/New values, entries sorted by ID
// for determinism (SyncGraph already iterates registeredIDsSorted(), so
// report.Entries is already ID-sorted on entry; this function sorts a COPY
// defensively so the hash's own contract does not silently depend on that
// upstream ordering never changing).
func computeSyncDiffHash(graphPath string, report *selfspec.SyncReport, addedStk []ontology.Stakeholder) (string, error) {
	baseHash, err := sha256HexFile(graphPath)
	if err != nil {
		return "", fmt.Errorf("hash base graph %s: %w", graphPath, err)
	}

	entries := append([]selfspec.SyncReportEntry(nil), report.Entries...)
	sort.Slice(entries, func(i, j int) bool { return entries[i].ID < entries[j].ID })

	payload := struct {
		BaseGraphSHA256 string              `json:"base_graph_sha256"`
		Diff            selfspec.SyncReport `json:"diff"`
		// omitempty: a requirements-only sync hashes byte-identically to before.
		AddedStakeholders []ontology.Stakeholder `json:"added_stakeholders,omitempty"`
	}{
		BaseGraphSHA256:   baseHash,
		Diff:              selfspec.SyncReport{Entries: entries, Reordered: report.Reordered},
		AddedStakeholders: addedStk,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("marshal diff-hash payload: %w", err)
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// sha256HexFile hashes the bytes at path with sha256, hex-encoded — the same
// algorithm internal/loader/lock.go's unexported sha256File uses, duplicated
// here (that helper is unexported and loader has no reason to expose it) so
// computeSyncDiffHash's base_graph_sha256 is computed identically to what a
// future graph.lock re-verification would compute.
func sha256HexFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	return fsio.TextSHA256(data), nil
}

// syncGateReport carries the outcome of gates 7 (confront), 8 (pre/post
// violation diff), and 9 (append-only), so both the dry-run preview render
// and the confirm-mode real gate check share one code path
// (runSyncGates) and therefore can never disagree about what a real run
// would do.
type syncGateReport struct {
	ConfrontBlockers []confrontBlockerDigest `json:"confront_blockers,omitempty"`
	ConfrontAcked    bool                    `json:"confront_acked"`
	// What each gate came to: clear, acknowledged, blocked or not run.
	Confront      gateState              `json:"confront"`
	Violations    gateState              `json:"violations"`
	AppendOnly    gateState              `json:"append_only"`
	NewViolations []invariants.Violation `json:"new_violations,omitempty"`
	// The graph's violations before the sync, so the post-regeneration check
	// fails only on what the sync introduced.
	baseline          invariants.Baseline
	undecided         error // gate 8 reached no verdict
	AppendOnlyChecked bool  `json:"append_only_checked"`
	// One-way-door violations already on disk (domainRatchetViolations): a sync
	// cannot clear them, so a write would be rolled back.
	RatchetViolations []invariants.Violation `json:"ratchet_violations,omitempty"`
}

type gateState string

const (
	gateNotRun  gateState = "not run"
	gateClear   gateState = "clear"
	gateAcked   gateState = "acknowledged"
	gateBlocked gateState = "blocked"
)

// confrontBlockerDigest is the JSON/render-friendly shape of one blocking
// diagnose.ConfrontHit found for one SyncReportEntry.
type confrontBlockerDigest struct {
	EntryID        string   `json:"entry_id"`
	HitID          string   `json:"hit_id"`
	HitClaim       string   `json:"hit_claim"`
	Classification string   `json:"classification"`
	Confidence     string   `json:"confidence"`
	Reasons        []string `json:"reasons"`
	ConflictIDs    []string `json:"conflict_ids"`
}

// runSyncGates runs gates 7-9 against the (before, after) graph pair and
// returns a syncGateReport describing exactly what was found, plus a non-nil
// error IFF a real run would refuse at this point (an un-acked confront
// blocker, a new violation, or an append-only breach). It is called from
// BOTH the dry-run path (as a preview — its error is shown but never fatal to
// the dry-run itself) and the confirm path (where a non-nil error DOES abort
// before any write).
//
// GATE 7 — confront: added and claim-changed requirements are checked with
// their full metadata. Lexical and linked suspicions are advisory; only an
// explicit unresolved Conflict carrier blocks without a recorded decision.
//
// GATE 8 — pre/post violation diff: invariants.AllViolationsForProposalGate
// is computed on `before` (untouched) and on `after` (post-SyncGraph-mutation)
// and any violation present in the latter but not the former blocks.
//
// GATE 9 — append-only: selfspec.VerifyAppendOnly(before, after) — the very
// last check, so it only needs to run once gates 7/8 already found nothing
// blocking (an expensive-to-explain append-only violation is a LAST resort
// diagnostic, not the first thing an operator should see).
func runSyncGates(before, after *ontology.Graph, report *selfspec.SyncReport, ackOpts landAckOptions) (*syncGateReport, error) {
	gr := &syncGateReport{Confront: gateNotRun, Violations: gateNotRun, AppendOnly: gateNotRun}

	// Gate 7: confront.
	var blockers []confrontBlockerDigest
	requirements := syncConfrontRequirements(after, report)
	for _, entry := range report.Entries {
		claim, ok := claimForConfront(requirements, entry)
		if !ok {
			continue
		}
		result := diagnose.ConfrontRequirement(after, syncConfrontCandidate(requirements, entry.ID, claim))
		for _, h := range result.FormalConflicts {
			if !diagnose.IsBlockingHit(h) {
				continue
			}
			if h.ID == entry.ID {
				continue
			}
			blockers = append(blockers, confrontBlockerDigest{
				EntryID:        entry.ID,
				HitID:          h.ID,
				HitClaim:       h.Claim,
				Classification: h.Classification,
				Confidence:     h.Confidence,
				Reasons:        h.Reasons,
				ConflictIDs:    h.ConflictIDs,
			})
		}
	}
	gr.ConfrontBlockers, gr.Confront = blockers, gateClear

	if len(blockers) > 0 {
		gr.Confront = gateBlocked
		if err := validateAckConflict(before, ackOpts); err != nil {
			return gr, err
		}
		if err := validateSyncConflictCoverage(ackOpts, blockers); err != nil {
			return gr, err
		}
		if !ackOpts.hasAck() {
			return gr, formatConfrontBlockersError(blockers)
		}
		gr.ConfrontAcked, gr.Confront = true, gateAcked
	}

	// Gate 8: pre/post violation diff.
	gr.Violations = gateBlocked
	beforeViolations, err := invariants.NewBaseline(invariants.AllViolationsForProposalGate(before))
	if err != nil {
		gr.undecided = fmt.Errorf("the graph before the sync: %w", err)
		return gr, gr.undecided
	}
	afterViolations := invariants.AllViolationsForProposalGate(after)
	if err := invariants.Undecided(afterViolations); err != nil {
		gr.undecided = fmt.Errorf("the graph after the sync: %w", err)
		return gr, gr.undecided
	}
	newViolations := newSyncViolationsSince(beforeViolations, afterViolations)
	gr.NewViolations = newViolations
	gr.baseline = beforeViolations
	if len(newViolations) > 0 {
		return gr, fmt.Errorf("SyncGraph would introduce %d new invariant violation(s):\n%s",
			len(newViolations), formatSyncViolations(newViolations))
	}

	gr.Violations = gateClear

	// Gate 9: append-only (last resort — only reached once 7/8 are clean).
	gr.AppendOnlyChecked, gr.AppendOnly = true, gateBlocked
	if err := selfspec.VerifyAppendOnly(before, after); err != nil {
		return gr, fmt.Errorf("append-only guard: %w", err)
	}
	gr.AppendOnly = gateClear

	return gr, nil
}

func syncConfrontRequirements(g *ontology.Graph, report *selfspec.SyncReport) map[string]ontology.Requirement {
	if len(report.Entries) == 0 {
		return nil
	}
	requirements := make(map[string]ontology.Requirement, len(g.Requirements))
	for _, r := range g.Requirements {
		requirements[r.ID] = r
	}
	return requirements
}

func syncConfrontCandidate(requirements map[string]ontology.Requirement, id, claim string) ontology.Requirement {
	candidate, ok := requirements[id]
	if !ok {
		candidate.ID = id
	}
	candidate.Claim = claim
	return candidate
}

// claimForConfront returns the claim text gate 7 should confront for entry,
// and whether entry is in scope for the confront gate at all: an ADDED entry
// always is (its Claim lives on the freshly created node, not in FieldDiffs —
// SyncGraph's own doc comment: FieldDiffs is always empty for ADDED), and a
// CHANGED entry is in scope only when one of its FieldDiffs names Field ==
// "Claim" (the task brief's exact trigger condition).
func claimForConfront(requirements map[string]ontology.Requirement, entry selfspec.SyncReportEntry) (string, bool) {
	switch entry.Kind {
	case selfspec.SyncKindAdded:
		r, ok := requirements[entry.ID]
		return r.Claim, ok
	case selfspec.SyncKindChanged:
		for _, d := range entry.FieldDiffs {
			if d.Field == "Claim" {
				if s, ok := d.New.(string); ok {
					return s, true
				}
			}
		}
		return "", false
	default:
		return "", false
	}
}

// validateAckConflict mirrors semanticConflictGate's own --ack-conflict
// existence check: a supplied --ack-conflict must name a real Conflict node
// in the domain graph, checked BEFORE it is trusted to override the gate.
func validateAckConflict(g *ontology.Graph, ackOpts landAckOptions) error {
	if ackOpts.AckConflict == "" {
		return nil
	}
	for _, c := range g.Conflicts {
		if c.ID == ackOpts.AckConflict {
			return nil
		}
	}
	return fmt.Errorf("--ack-conflict %q does not match any Conflict node in the graph", ackOpts.AckConflict)
}

func validateSyncConflictCoverage(ackOpts landAckOptions, blockers []confrontBlockerDigest) error {
	if ackOpts.AckConflict == "" {
		return nil
	}
	for _, blocker := range blockers {
		covered := false
		for _, id := range blocker.ConflictIDs {
			if id == ackOpts.AckConflict {
				covered = true
				break
			}
		}
		if !covered {
			return fmt.Errorf("--ack-conflict %q does not cover formal conflict between %s and %s", ackOpts.AckConflict, blocker.EntryID, blocker.HitID)
		}
	}
	return nil
}

func syncConfrontFlaggedEntries(g *ontology.Graph, report *selfspec.SyncReport) map[string]bool {
	flagged := map[string]bool{}
	requirements := syncConfrontRequirements(g, report)
	for _, entry := range report.Entries {
		eligible := entry.Kind == selfspec.SyncKindAdded
		if entry.Kind == selfspec.SyncKindChanged {
			for _, diff := range entry.FieldDiffs {
				if diff.Field == "Claim" {
					eligible = true
					break
				}
			}
		}
		candidate, exists := requirements[entry.ID]
		if !eligible || !exists {
			continue
		}
		result := diagnose.ConfrontRequirement(g, candidate)
		for _, hit := range result.FormalConflicts {
			if diagnose.IsBlockingHit(hit) {
				flagged[entry.ID] = true
				break
			}
		}
	}
	return flagged
}

// formatConfrontBlockersError renders the same "name the specific conflicting
// anchors + suggest remediation" shape semanticConflictGate's own refusal
// uses, adapted for potentially MULTIPLE SyncReportEntry sources instead of
// one ProposedRequirement.
func formatConfrontBlockersError(blockers []confrontBlockerDigest) error {
	var b strings.Builder
	fmt.Fprintf(&b, "refusing to sync: %d requirement pair(s) have an explicit unresolved Conflict carrier:\n", len(blockers))
	for _, h := range blockers {
		fmt.Fprintf(&b, "  - %s vs %s: %q\n     conflict IDs: [%s]; reasons: [%s]\n",
			h.EntryID, h.HitID, h.HitClaim, strings.Join(h.ConflictIDs, ", "), strings.Join(h.Reasons, "; "))
	}
	b.WriteString("a human decision must be recorded before this can sync. Use one of:\n")
	b.WriteString("  --ack-conflict <C-id>       cite an existing Conflict node whose members cover this tension\n")
	b.WriteString("  --decision-ref <text>       record a free-text reference to where the decision was made\n")
	b.WriteString("\nThis gate does not decide correctness — it requires that a decision be RECORDED first ")
	b.WriteString("(R-ai-presents-not-decides, R-decided-needs-human-signoff).")
	return fmt.Errorf("%s", b.String())
}

func newSyncViolationsSince(before invariants.Baseline, after []invariants.Violation) []invariants.Violation {
	var fresh []invariants.Violation
	for _, v := range after {
		if !before.Carries(v) {
			fresh = append(fresh, v)
		}
	}
	return fresh
}

func formatSyncViolations(vs []invariants.Violation) string {
	var b strings.Builder
	for _, v := range vs {
		fmt.Fprintf(&b, "  - %s %s: %s\n", v.Check, v.ID, v.Message)
	}
	return b.String()
}

// syncRun is one computed sync of a requirement registry onto a graph: what
// both the dry run and the write need.
type syncRun struct {
	cmd       string // "sync-self" or "sync-domain"
	source    string // the registry, as messages name it
	session   *gate.ExecutionSession
	domainDir string
	graphPath string
	after     *ontology.Graph
	report    *selfspec.SyncReport
	addedStk  []ontology.Stakeholder
	notes     []string // guidance for the author, in neither the diff nor its hash
	diffHash  string
	gates     *syncGateReport
	gateErr   error
	ack       landAckOptions
	out       io.Writer // messages
	jsonOut   io.Writer // the one JSON document, nil without --json
}

func (r *syncRun) empty() bool { return r.report.Empty() && len(r.addedStk) == 0 }

// finish ends the command: the dry run, or the write --confirm-hash asks for.
func (r *syncRun) finish(confirmHash, today, reason string) error {
	if confirmHash == "" {
		r.renderDryRun()
		return r.printJSON(newSyncResult(r, false, nil))
	}
	if today == "" {
		return fmt.Errorf("%s: --today is required with --confirm-hash (YYYY-MM-DD)", r.cmd)
	}
	if r.empty() {
		return fmt.Errorf("%s: nothing to sync — %s already matches %s", r.cmd, r.source, relPathForDisplay(r.graphPath))
	}
	if confirmHash != r.diffHash {
		return fmt.Errorf(
			"%s: diff changed since PRESENT; run the command again without --confirm-hash to see it — supplied --confirm-hash %s does not match the freshly recomputed diff-hash %s (graph.json on disk changed, or the registry changed, since the run that produced the supplied hash)",
			r.cmd, confirmHash, r.diffHash)
	}
	if r.gateErr != nil {
		return fmt.Errorf("%s: refusing to write: %w", r.cmd, r.gateErr)
	}
	if len(r.gates.RatchetViolations) > 0 {
		return fmt.Errorf("%s: refusing to write, nothing changed: the domain already breaks a one-way door that a sync cannot clear:\n%s", r.cmd, formatSyncViolations(r.gates.RatchetViolations))
	}
	return r.write(today, reason)
}

func (r *syncRun) printJSON(res *syncResult) error {
	if r.jsonOut == nil {
		return nil
	}
	return printJSONTo(r.jsonOut, res)
}

// lockNote is the graph.lock note of this write.
func (r *syncRun) lockNote(reason string) string {
	added, changed := countSyncKinds(r.report)
	note := fmt.Sprintf("%s: %d changed, %d added", r.cmd, changed, added)
	if len(r.addedStk) > 0 {
		note += fmt.Sprintf(", %d stakeholder(s) added", len(r.addedStk))
	}
	note += "; diff-hash " + r.diffHash[:min(12, len(r.diffHash))]
	if n := len(r.report.Reordered); n > 0 {
		note += fmt.Sprintf("; %d reordered", n)
	}
	if reason != "" {
		note += "; reason: " + reason
	}
	return note
}

// write is reached only after every gate has passed, under the write lock the
// command took. It shares land's writeSnapshot, so a failure at any step after
// the write restores the domain to its pre-sync state.
func (r *syncRun) write(today, reason string) error {
	claudeMDPath := resolveClaudeMDPath(r.domainDir, "")
	snapshot, err := snapshotDomain(r.domainDir, claudeMDPath)
	if err != nil {
		return fmt.Errorf("%s: pre-write snapshot failed, nothing synced: %w", r.cmd, err)
	}
	if err := loader.WriteGraphWithNote(r.graphPath, r.after, r.lockNote(reason)); err != nil {
		return snapshot.abort(r.cmd+": write failed", err)
	}
	for _, n := range r.notes {
		fmt.Fprintln(r.out, n)
	}
	added, changed := countSyncKinds(r.report)
	stakeholders := ""
	if r.cmd == "sync-domain" {
		stakeholders = fmt.Sprintf(", %d stakeholder(s) added", len(r.addedStk))
	}
	fmt.Fprintf(r.out, "synced %d changed, %d added requirement(s)%s into %s\n", changed, added, stakeholders, relPathForDisplay(r.graphPath))
	if len(r.report.Reordered) > 0 {
		fmt.Fprintln(r.out, reorderLine(r.report))
	}

	// After the write, before regeneration, so the entry is in the rendered docs.
	if r.ack.hasAck() {
		if err := appendSyncAckHistory(r.graphPath, r.report, today, r.ack); err != nil {
			return snapshot.rollback("ack history append failed", err)
		}
	}

	// includeSpec: SPEC.md embeds the claims this write may have changed, and
	// the check would roll back a stale one.
	_, violations, err := checkWritten(r.session, snapshot, r.gates.baseline, r.domainDir, claudeMDPath, today, true, r.out)
	if err != nil {
		return err
	}
	_, carried := splitCarried(violations, r.gates.baseline)
	fmt.Fprintln(r.out, r.cmd+" landed: graph synced, docs regenerated, "+landedTail(carried))
	r.gates, r.gateErr = nil, nil
	return r.printJSON(newSyncResult(r, true, violations))
}

// appendSyncAckHistory persists a --ack-conflict / --decision-ref audit
// HistoryEntry on every SyncReportEntry that gate 7 actually flagged as a
// confront blocker, mirroring appendAckHistory's shape/placement for `hotam
// land` but fanning out over potentially several affected requirements
// instead of exactly one ProposedRequirement.
func appendSyncAckHistory(graphPath string, report *selfspec.SyncReport, today string, ackOpts landAckOptions) error {
	if len(report.Entries) == 0 {
		return nil
	}
	g, err := loader.LoadGraph(graphPath)
	if err != nil {
		return fmt.Errorf("load graph for sync ack history: %w", err)
	}
	flagged := syncConfrontFlaggedEntries(g, report)
	if len(flagged) == 0 {
		return nil
	}

	var summary string
	switch {
	case ackOpts.AckConflict != "" && ackOpts.DecisionRef != "":
		summary = fmt.Sprintf("semantic conflict acknowledged via Conflict %s; decision ref: %s", ackOpts.AckConflict, ackOpts.DecisionRef)
	case ackOpts.AckConflict != "":
		summary = fmt.Sprintf("semantic conflict acknowledged via Conflict %s", ackOpts.AckConflict)
	default:
		summary = fmt.Sprintf("semantic conflict acknowledged — human decision recorded: %s", ackOpts.DecisionRef)
	}

	touched := false
	for i, r := range g.Requirements {
		if !flagged[r.ID] {
			continue
		}
		g.Requirements[i].History = append(g.Requirements[i].History, ontology.HistoryEntry{
			At:      today,
			Summary: summary,
		})
		touched = true
	}
	if !touched {
		return nil
	}
	if err := loader.WriteGraph(graphPath, g); err != nil {
		return fmt.Errorf("write graph for sync ack history: %w", err)
	}
	return nil
}

func countSyncKinds(report *selfspec.SyncReport) (added, changed int) {
	for _, e := range report.Entries {
		switch e.Kind {
		case selfspec.SyncKindAdded:
			added++
		case selfspec.SyncKindChanged:
			changed++
		}
	}
	return added, changed
}

// renderDryRun writes the PRESENT artifact: one block per entry, what the gates
// would say, and the diff-hash. Values are shortened for display only.
func (r *syncRun) renderDryRun() {
	out := r.out
	fmt.Fprintf(out, "hotam %s — DRY RUN (default mode; pass --confirm-hash <hex> to write)\n\n", r.cmd)
	if r.empty() {
		fmt.Fprintf(out, "no differences: %s already matches the on-disk graph\n", r.source)
	}
	for _, s := range r.addedStk {
		fmt.Fprintf(out, "[ADDED stakeholder] %s\n", s.ID)
		fmt.Fprintf(out, "    name: %s\n    domain: %s\n", abbrevSyncValue(s.Name), abbrevSyncValue(s.Domain))
	}
	for _, entry := range r.report.Entries {
		fmt.Fprintf(out, "[%s] %s\n", entry.Kind, entry.ID)
		for _, d := range entry.Initial {
			fmt.Fprintf(out, "    %s: %s\n", d.Field, abbrevSyncValue(d.New))
		}
		for _, d := range entry.FieldDiffs {
			fmt.Fprintf(out, "    field %s: %s -> %s\n", d.Field, abbrevSyncValue(d.Old), abbrevSyncValue(d.New))
		}
	}
	if len(r.report.Reordered) > 0 {
		fmt.Fprintln(out, reorderLine(r.report))
	}
	fmt.Fprintf(out, "\ngate preview (7-10 — what a real --confirm-hash run would enforce):\n")
	r.renderGates()
	for _, n := range r.notes {
		fmt.Fprintln(out, n)
	}
	fmt.Fprintf(out, "\ndiff-hash: %s\n", r.diffHash)
}

func (r *syncRun) renderGates() {
	out, gates := r.out, r.gates
	const notRun = "not run — an earlier gate refused"
	switch gates.Confront {
	case gateClear:
		fmt.Fprintln(out, "  [7 confront] clear — no unresolved formal conflict carriers")
	case gateAcked:
		fmt.Fprintf(out, "  [7 confront] acknowledged — %s\n", r.ack)
	}
	for _, h := range gates.ConfrontBlockers {
		state := "BLOCKED"
		if gates.Confront == gateAcked {
			state = "acknowledged"
		}
		fmt.Fprintf(out, "  [7 confront] %s: %s vs %s: conflicts: [%s]; reasons: [%s]\n",
			state, h.EntryID, h.HitID, strings.Join(h.ConflictIDs, ", "), strings.Join(h.Reasons, "; "))
	}
	if gates.Confront == gateBlocked && r.ack.hasAck() {
		fmt.Fprintf(out, "  [7 confront] BLOCKED: %v\n", r.gateErr) // what is wrong with the acknowledgement
	}
	switch {
	case gates.undecided != nil:
		fmt.Fprintf(out, "  [8 pre/post-violations] BLOCKED: %v\n", gates.undecided)
	case gates.Violations == gateNotRun:
		fmt.Fprintf(out, "  [8 pre/post-violations] %s\n", notRun)
	case gates.Violations == gateClear:
		fmt.Fprintln(out, "  [8 pre/post-violations] clear — no new invariant violations")
	}
	for _, v := range gates.NewViolations {
		fmt.Fprintf(out, "  [8 pre/post-violations] BLOCKED: [%s] %s: %s\n", v.Check, v.ID, v.Message)
	}
	switch gates.AppendOnly {
	case gateNotRun:
		fmt.Fprintf(out, "  [9 append-only] %s\n", notRun)
	case gateBlocked:
		fmt.Fprintf(out, "  [9 append-only] BLOCKED: %v\n", r.gateErr)
	case gateClear:
		fmt.Fprintln(out, "  [9 append-only] clear")
	}
	if len(gates.RatchetViolations) == 0 {
		fmt.Fprintln(out, "  [10 ratchets] clear — no one-way door is broken on disk")
		return
	}
	for _, v := range gates.RatchetViolations {
		fmt.Fprintf(out, "  [10 ratchets] BLOCKED: [%s] %s: %s\n", v.Check, v.ID, v.Message)
	}
	fmt.Fprintln(out, "  a real run would refuse to write: fix manifest.json (or the lock) first, a sync cannot clear this")
}

// reorderLine is the one line a sync says about moves in declaration order.
func reorderLine(report *selfspec.SyncReport) string {
	ids := make([]string, len(report.Reordered))
	for i, m := range report.Reordered {
		ids[i] = fmt.Sprintf("%s %d->%d", m.ID, m.From, m.To)
	}
	return fmt.Sprintf("[REORDERED] %d requirement(s) moved in declaration order (the graph takes the new order; a move adds no history): %s", len(ids), shortIDList(ids))
}

// abbrevSyncValue renders a FieldDiff.Old/New value (any) for the DISPLAY-ONLY
// dry-run render, truncated to ~150 runes with a trailing ellipsis — never
// used for computeSyncDiffHash, which always hashes the full untruncated
// SyncReport.
func abbrevSyncValue(v any) string {
	s := selfspec.FormatSyncValue(v)
	fields := strings.Join(strings.Fields(s), " ")
	runes := []rune(fields)
	const limit = 150
	if len(runes) > limit {
		return string(runes[:limit-1]) + "…"
	}
	return fields
}

// syncResult is the --json envelope of both sync commands, dry run and write.
type syncResult struct {
	Landed     bool                       `json:"landed"`
	DiffHash   string                     `json:"diff_hash"`
	Added      int                        `json:"added"`
	Changed    int                        `json:"changed"`
	Entries    []selfspec.SyncReportEntry `json:"entries"`
	Reordered  []selfspec.SyncReorder     `json:"reordered,omitempty"`
	GateReport *syncGateReport            `json:"gate_report,omitempty"`
	GateError  string                     `json:"gate_error,omitempty"`
	Violations []invariants.Violation     `json:"violations,omitempty"`
	Notes      []string                   `json:"notes,omitempty"`

	AddedStakeholders []ontology.Stakeholder `json:"added_stakeholders,omitempty"`
}

func newSyncResult(r *syncRun, landed bool, violations []invariants.Violation) *syncResult {
	added, changed := countSyncKinds(r.report)
	res := &syncResult{
		Landed:            landed,
		DiffHash:          r.diffHash,
		Added:             added,
		Changed:           changed,
		Entries:           r.report.Entries,
		Reordered:         r.report.Reordered,
		GateReport:        r.gates,
		Violations:        violations,
		Notes:             r.notes,
		AddedStakeholders: r.addedStk,
	}
	if r.gateErr != nil {
		res.GateError = r.gateErr.Error()
	}
	return res
}
