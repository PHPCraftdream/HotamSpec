package proposal

import (
	"errors"
	"fmt"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/selfspec"
)

// ConflictChecker is injected by cmd/hotam so internal/proposal does not
// import the periphery diagnosis package. It receives the full candidate
// Requirement, including ID and authored links, and returns a non-nil error
// only when an explicit unresolved Conflict carrier covers the candidate and
// another member.
type ConflictChecker func(g *ontology.Graph, candidate ontology.Requirement) error

// ProvenanceChecker is injected by the caller (cmd/hotam) so ApplyBatch can
// enforce the opt-in provenance gate (require_provenance in manifest.json —
// see internal/loader.ResolveRequireProvenance and
// cmd/hotam/provenance_gate.go) on the batch path with the SAME logic the
// single-file path (cmd/hotam's provenanceGate) runs, closing the class of
// "single-file protected, batch bypassed" gap task #155 closed for
// ConflictChecker. It is called for each ProposedRequirement BEFORE
// applyToGraph mutates g, against the ROLLING in-memory graph (so it reflects
// proposals already applied earlier in the same batch), and returns a
// non-nil, ready-to-surface error naming the missing provenance field(s), or
// nil if the requirement's simulated post-merge result satisfies the gate (or
// the gate is not opted into for this domain). checkProvenance may be nil, in
// which case no provenance checking is performed (used by
// callers/tests that don't need the gate).
type ProvenanceChecker func(g *ontology.Graph, today string, p ProposedRequirement) error

func errNotFound(label, id string) error {
	return fmt.Errorf("%s %q not found in the graph. No changes made.", label, id)
}

func errDuplicate(kind, id string) error {
	return fmt.Errorf("%s %q already exists — a duplicate is a re-declaration, not a new node.", kind, id)
}

func errNotDeclared(label, id string) error {
	return fmt.Errorf("%s %q is not declared in the graph.", label, id)
}

func errResolverOwnsMember(resolver, member string) error {
	return fmt.Errorf("resolver %q owns member %q — the resolver must not own any member.", resolver, member)
}

func errTooFewMembers(conflictID string, count int) error {
	return fmt.Errorf(
		"ConflictMemberUpdate on %q would leave %d distinct member(s); "+
			"requires >= 2. Refusing to write.", conflictID, count)
}

// errFieldAlreadyExists is returned by ProposedEntityType.mutate's UPDATE
// path (an EntityType proposal whose slug already exists in the graph) when
// one of the incoming p.Fields names a field the target EntityType already
// has. UPDATE mode only APPENDS new fields -- it never redefines or silently
// overwrites an existing one; a proposal author who wants to change an
// existing field's kind/required/ref_target must do so through a separate,
// explicit path (not yet implemented), not by resubmitting the same name.
func errFieldAlreadyExists(slug, fieldName string) error {
	return fmt.Errorf(
		"EntityType %q already has a field named %q -- an EntityType UPDATE "+
			"proposal may only APPEND new fields, never redefine an existing "+
			"one. Rename the new field or drop it from 'fields'.", slug, fieldName)
}

// errEntityTypeUpdateShape is returned by ProposedEntityType.mutate's UPDATE
// path when the incoming proposal (targeting an already-existing slug) also
// carries a non-empty states/transitions/description/why/model_symbol --
// fields that only make sense for CREATE. This is a deliberate first-
// iteration scope limit (see ProposedEntityType.mutate doc comment), not a
// bug: UPDATE currently supports ONLY appending new fields, not editing
// lifecycle/description/why/model_symbol of an already-landed EntityType.
func errEntityTypeUpdateShape(slug string) error {
	return fmt.Errorf(
		"EntityType %q already exists, so this proposal is an UPDATE -- but "+
			"UPDATE currently supports ONLY appending new 'fields'. "+
			"'states'/'transitions'/'description'/'why'/'model_symbol' must be "+
			"empty on an UPDATE proposal (this is a first-iteration scope "+
			"limit, not a bug); drop them, or omit 'fields' entirely if you "+
			"meant to re-create %q (which will fail as a duplicate).", slug, slug)
}

// errStepAlreadyExists is returned by ProposedProcess.mutate's UPDATE path
// (a Process proposal whose id already exists in the graph) when one of the
// incoming p.Steps names a step (by Name) the target Process already has.
// UPDATE mode only APPENDS new steps to the end of the existing list -- it
// never redefines, removes, or reorders an existing one; resubmitting an
// existing step's name (whether to edit it or to try to reorder it earlier
// in the list) is rejected here rather than silently accepted, mirroring
// errFieldAlreadyExists's EntityType precedent.
func errStepAlreadyExists(id, stepName string) error {
	return fmt.Errorf(
		"Process %q already has a step named %q -- a Process UPDATE proposal "+
			"may only APPEND new steps to the end of the existing list, never "+
			"redefine, remove, or reorder an existing one. Rename the new step "+
			"or drop it from 'steps'.", id, stepName)
}

// errDrivesEntityAlreadyExists is returned by ProposedProcess.mutate's
// UPDATE path when one of the incoming p.DrivesEntities slugs is already
// present in the target Process's existing drives_entities. UPDATE mode only
// APPENDS new entries -- it never removes or reorders the existing list, so
// resubmitting an already-present slug is rejected rather than silently
// deduplicated (silent dedup would hide a proposal author's mistaken belief
// that this slug is new).
func errDrivesEntityAlreadyExists(id, slug string) error {
	return fmt.Errorf(
		"Process %q already drives entity %q -- a Process UPDATE proposal "+
			"may only APPEND new 'drives_entities' slugs, never redefine, "+
			"remove, or reorder the existing list. Drop %q from "+
			"'drives_entities'.", id, slug, slug)
}

// errSelfHostingRequirementLocked is returned by applyToGraph BEFORE any
// mutation when g.SelfHosting is true and p is a ProposedRequirement
// (CREATE or UPDATE) — task #350/RAC-B3, the third of Phase B's
// (task #346/RAC-B) four sequential steps. Once a domain is self-hosting,
// internal/selfspec.Requirements (the Go registry, RAC-A's task #345) — not
// a hand-authored proposal JSON landed through apply-proposal/land — is the
// SOLE authority for that domain's Requirement nodes; `hotam sync-self`
// (task #349/RAC-B2) is the only sanctioned path to change them. If id is
// already registered, the message names the exact requirements_<topic>.go
// file it lives in (via selfspec.SourceFileFor) so the author edits Go, not
// JSON. If id is not yet registered (a brand-new requirement, not yet
// placed into any thematic file), the message names the package and its
// requirements_<topic>.go filing convention instead of a file that does not
// exist yet.
func errSelfHostingRequirementLocked(id string) error {
	if file, ok := selfspec.SourceFileFor(id); ok {
		return fmt.Errorf(
			"requirement %q is self-hosting-locked: this domain's Requirement "+
				"nodes are authored in Go, not landed via apply-proposal/land. "+
				"%q is registered in internal/selfspec/%s — edit it there and run "+
				"`hotam sync-self` to project the change onto the graph. No "+
				"changes made.", id, id, file)
	}
	return fmt.Errorf(
		"requirement %q is self-hosting-locked: this domain's Requirement "+
			"nodes are authored in Go, not landed via apply-proposal/land. %q "+
			"is not yet registered in the internal/selfspec package — add it to "+
			"a requirements_<topic>.go file there (the thematic-file convention "+
			"internal/selfspec's existing files follow) and run `hotam "+
			"sync-self` to project it onto the graph. No changes made.", id, id)
}

// errSelfHostingRejectionLocked is applyToGraph's self-hosting-lock error for
// a ProposedRejection (task #350/RAC-B3) — same rationale as
// errSelfHostingRequirementLocked, plus a Rejection-specific warning: landing
// a rejection also APPENDS a `replaces` Relation onto the SUCCESSOR
// requirement(s) named in replaced_by (see ProposedRejection.mutate in
// mutate.go) — a structural field on a DIFFERENT node than the one being
// rejected. Migrating a rejection into the Go registry workflow must not
// forget that second edit: the rejected requirement's Status/Why AND the
// successor's Relations both need updating in Go before `hotam sync-self`.
func errSelfHostingRejectionLocked(id string) error {
	base := errSelfHostingRequirementLocked(id).Error()
	return fmt.Errorf(
		"%s Reminder for a Rejection specifically: landing one also adds a "+
			"'replaces' relation onto the SUCCESSOR requirement(s) named in "+
			"replaced_by — when moving this into the Go workflow, remember to "+
			"add that 'replaces' Relation to the successor's own registry "+
			"entry by hand; sync-self will not infer it for you.", base)
}

// errRequirementsAuthorityCodeRequirementLocked is returned by applyToGraph
// BEFORE any mutation when g.RequirementsAuthorityCode is true and p is a
// ProposedRequirement (CREATE or UPDATE) — task #367/RAC2 Phase C, the
// consumer-domain generalization of errSelfHostingRequirementLocked
// (task #350/RAC-B3). SelfHosting's lock is reserved for hotam-spec-self,
// whose Requirement registry is split across internal/selfspec's 27
// thematic requirements_<topic>.go files and so needs
// selfspec.SourceFileFor's per-ID lookup to name the right one. A domain
// that instead declares `"requirements_authority": "code"` in its
// manifest.json (having adopted RAC2's Go-code-only authority path — #365's
// `hotam vendor-ontology` + #366's `hotam sync-domain`) keeps ALL its
// Requirement literals in ONE file, <domain>/spec/requirements.go — there is
// no thematic split and no per-ID file lookup to run, so this message names
// that single fixed path directly, unconditionally (unlike
// errSelfHostingRequirementLocked's known-ID/unknown-ID branch, which exists
// ONLY because SourceFileFor's lookup can fail to resolve a specific file).
func errRequirementsAuthorityCodeRequirementLocked(id string) error {
	return fmt.Errorf(
		"requirement %q is requirements-authority-locked: this domain's "+
			"Requirement nodes are authored in Go, not landed via "+
			"apply-proposal/land. Edit spec/requirements.go and run `hotam "+
			"sync-domain` to project the change onto the graph. No changes "+
			"made.", id)
}

// errRequirementsAuthorityCodeRejectionLocked is applyToGraph's
// requirements-authority lock error for a ProposedRejection (task #367) —
// same rationale as errRequirementsAuthorityCodeRequirementLocked, plus the
// same Rejection-specific 'replaces' Relation warning
// errSelfHostingRejectionLocked carries for hotam-spec-self.
func errRequirementsAuthorityCodeRejectionLocked(id string) error {
	base := errRequirementsAuthorityCodeRequirementLocked(id).Error()
	return fmt.Errorf(
		"%s Reminder for a Rejection specifically: landing one also adds a "+
			"'replaces' relation onto the SUCCESSOR requirement(s) named in "+
			"replaced_by — when moving this into spec/requirements.go, "+
			"remember to add that 'replaces' Relation to the successor's own "+
			"registry entry by hand; sync-domain will not infer it for you.", base)
}

// applyToGraph validates and mutates g in place, then verifies the proposal
// introduces no new invariant violations relative to the graph's pre-mutation
// state. It performs no disk I/O — Apply and ApplyBatch own load/write so a
// batch can apply N proposals to one in-memory graph and write exactly once
// (all-or-nothing). The "before" baseline is captured from g's current state,
// so in a batch each proposal is checked against the state left by the
// previous one — exactly mirroring N sequential single Applies.
//
// SELF-HOSTING LOCK (task #350/RAC-B3): when g.SelfHosting is true, a
// ProposedRequirement or ProposedRejection is refused here, BEFORE
// a.validate()/a.mutate() run — this is the ONE choke point single-file
// apply, --batch, `hotam land`, and `propose --land` all funnel through, so
// gating here closes the self-hosting domain to hand-authored
// Requirement/Rejection proposals on every path at once. Every other
// Proposal kind (Conflict*, Assumption*, EntityType, Process, Axis,
// Stakeholder, OperatorBudget, ReviewMark, GateSignoffBatch) is UNAFFECTED —
// RAC-B only flips authority for Requirement nodes (and Rejection, which
// mutates a Requirement's Status/Why plus a successor's Relations).
//
// REQUIREMENTS-AUTHORITY-CODE LOCK (task #367/RAC2 Phase C): the SAME choke
// point, generalized to any OTHER domain that has opted in via
// manifest.json's `"requirements_authority": "code"` (g.RequirementsAuthorityCode)
// — see errRequirementsAuthorityCodeRequirementLocked's doc comment for how
// this differs from the self-hosting lock (a single spec/requirements.go
// file instead of hotam-spec-self's 27-file thematic split). A domain could
// in principle set both flags; both checks run independently below and
// either one alone is sufficient to refuse.
func applyToGraph(g *ontology.Graph, today string, p Proposal) error {
	_, _, err := applyToGraphFrom(g, today, p, nil, nil)
	return err
}

// Baseline is the invariant violations a graph showed before a write: what
// the write found and may leave in place, as opposed to what it would add
// (which the gate refuses).
type Baseline = invariants.Baseline

// applyToGraphFrom is applyToGraph that also returns the violations before and
// after the proposal. known is the baseline of g when the caller has it: in a
// batch, what the proposal before left. record, if any, adds to the changed graph
// before it is judged.
func applyToGraphFrom(g *ontology.Graph, today string, p Proposal, known Baseline, record func(*ontology.Graph) error) (before, after Baseline, err error) {
	a, ok := p.(actor)
	if !ok {
		return nil, nil, fmt.Errorf("unsupported proposal type %T", p)
	}
	if g.SelfHosting {
		switch pr := p.(type) {
		case ProposedRequirement:
			return nil, nil, errSelfHostingRequirementLocked(pr.ID)
		case ProposedRejection:
			return nil, nil, errSelfHostingRejectionLocked(pr.RequirementID)
		}
	}
	if g.RequirementsAuthorityCode {
		switch pr := p.(type) {
		case ProposedRequirement:
			return nil, nil, errRequirementsAuthorityCodeRequirementLocked(pr.ID)
		case ProposedRejection:
			return nil, nil, errRequirementsAuthorityCodeRejectionLocked(pr.RequirementID)
		}
	}
	if err := a.validate(); err != nil {
		return nil, nil, err
	}
	if err := checkDates(p, today); err != nil {
		return nil, nil, err
	}

	// AllViolationsForProposalGate (not AllViolations): a ComparesOnDiskProjection
	// check (check_spec_md_current, check_domain_claude_md_current) compares
	// the graph against an on-disk artifact regenerated ONLY by `hotam
	// gen-spec` -- never by this in-memory mutation -- so it is structurally
	// unusable as a pre/post-mutation diff signal here: the "after" state
	// below is captured before any gen-spec run, so a committed SPEC.md/
	// CLAUDE.md is guaranteed to disagree with a fresh render immediately
	// after ANY substantive mutation, regardless of whether the proposal
	// itself is sound. See Invariant.ComparesOnDiskProjection's doc comment
	// (internal/invariants/invariant.go) for the full false-positive/
	// false-negative analysis. AllViolations itself is UNCHANGED and keeps
	// reporting this staleness debt for every other caller (`all-violations`,
	// `status`, internal/diagnose).
	if before = known; before == nil {
		if before, err = invariants.NewBaseline(invariants.AllViolationsForProposalGate(g)); err != nil {
			return nil, nil, fmt.Errorf("proposal %s %s cannot be judged against the graph before it: %w", p.Kind(), p.TargetAnchor(), err)
		}
	}

	if err := a.mutate(g, today); err != nil {
		return nil, nil, err
	}
	if record != nil {
		if err := record(g); err != nil {
			return nil, nil, err
		}
	}
	invariants.GraphChanged(g)

	found := invariants.AllViolationsForProposalGate(g)
	if after, err = invariants.NewBaseline(found); err != nil {
		return nil, nil, fmt.Errorf("proposal %s %s cannot be judged by the graph it gives: %w", p.Kind(), p.TargetAnchor(), err)
	}
	newViolations := newViolationsSince(before, found)
	if len(newViolations) > 0 {
		return nil, nil, fmt.Errorf(
			"proposal %s %s would introduce %d new invariant violation(s):\n%s",
			p.Kind(), p.TargetAnchor(), len(newViolations), formatViolations(newViolations))
	}
	return before, after, nil
}

func Apply(graphPath string, today string, p Proposal) error {
	_, err := ApplyWithBaseline(nil, graphPath, today, p, nil, nil)
	return err
}

// ApplyWithBaseline is Apply that also returns the violations the graph
// showed before the proposal (its Baseline), so a caller's post-write check
// can tell what the write introduced from what it found. The checks run in the
// command's session, if it has one. gate judges the very graph that is then changed;
// record adds to it what the decision leaves behind. Either may be nil.
func ApplyWithBaseline(session *gate.ExecutionSession, graphPath string, today string, p Proposal, gate, record func(*ontology.Graph) error) (Baseline, error) {
	return judgeAndWrite(session, graphPath, p.Kind()+" "+p.TargetAnchor()+" applied", func(g *ontology.Graph) (Baseline, error) {
		if gate != nil {
			if err := gate(g); err != nil {
				return nil, err
			}
		}
		before, _, err := applyToGraphFrom(g, today, p, nil, record)
		return before, err
	})
}

// judgeAndWrite loads the graph, lets judge change it and writes it if judge
// agrees. All checks on the way share one session, so the code they run is
// compiled once.
func judgeAndWrite(session *gate.ExecutionSession, graphPath, note string, judge func(*ontology.Graph) (Baseline, error)) (Baseline, error) {
	g, err := loader.LoadGraph(graphPath)
	if err != nil {
		return nil, fmt.Errorf("load graph: %w", err)
	}
	owned := session == nil
	if owned {
		session = gate.NewExecutionSession()
	}
	invariants.UseSession(g, session)
	baseline, err := judge(g)
	if owned {
		err = errors.Join(err, session.Close())
	}
	if err != nil {
		return nil, err
	}
	// What cannot be loaded again must not be written.
	if err := loader.ValidateGraph(g); err != nil {
		return nil, fmt.Errorf("nothing was written: %w", err)
	}
	if err := loader.WriteGraphWithNote(graphPath, g, note); err != nil {
		return nil, err
	}
	return baseline, nil
}

// ApplyBatch applies a sequence of proposals to a single graph atomically: it
// loads the graph once, applies every proposal to the same in-memory graph
// (each checked against a rolling invariant baseline via applyToGraph —
// proposal i must not introduce violations relative to the state after
// proposal i-1, exactly mirroring N sequential Apply calls), and writes the
// graph to disk exactly once, only if every proposal succeeded. If any
// proposal fails validation, mutation, or introduces new invariant
// violations, ApplyBatch returns an error naming the offending proposal and
// the graph on disk (graph.json + graph.lock) is left untouched.
//
// SEMANTIC-CONFLICT GATE (batch path): for each ProposedRequirement, BEFORE
// applyToGraph mutates g, ApplyBatch invokes the injected checkConflict against
// the ROLLING in-memory graph. The caller owns classification and blocks only
// when an explicit unresolved Conflict carrier names both the candidate ID and
// another member ID. Lexical markers, token overlap, source links, and
// relations may produce advisory findings but are not blockers. A refusal
// returns before WriteGraph/WriteLock, so the entire batch remains atomic.
// There is no per-item decision override in batch mode; a blocked item must be
// applied individually with a recorded decision. checkConflict may be nil when
// the caller does not require this gate.
//
// PROVENANCE GATE (batch path): mirrors the semantic-conflict gate's shape
// and placement. For each ProposedRequirement, BEFORE applyToGraph mutates g,
// ApplyBatch invokes the injected checkProvenance (a ProvenanceChecker)
// against the ROLLING in-memory graph and refuses the ENTIRE batch if it
// reports a missing-provenance error — same rolling-graph semantics as
// checkConflict (catches proposals against pre-existing state AND against an
// earlier item of the same batch). checkProvenance may be nil, in which case
// no provenance checking is performed.
func ApplyBatch(graphPath string, today string, ps []Proposal, checkConflict ConflictChecker, checkProvenance ProvenanceChecker) error {
	_, err := ApplyBatchWithBaseline(nil, graphPath, today, ps, checkConflict, checkProvenance)
	return err
}

// ApplyBatchWithBaseline is ApplyBatch that also returns the Baseline of the
// graph before the first proposal of the batch. The checks run in the command's
// session, if it has one.
func ApplyBatchWithBaseline(session *gate.ExecutionSession, graphPath string, today string, ps []Proposal, checkConflict ConflictChecker, checkProvenance ProvenanceChecker) (Baseline, error) {
	if len(ps) == 0 {
		return nil, fmt.Errorf("batch is empty — supply at least one proposal")
	}

	return judgeAndWrite(session, graphPath, fmt.Sprintf("batch of %d proposals applied", len(ps)), func(g *ontology.Graph) (Baseline, error) {
		return applyEach(g, today, ps, checkConflict, checkProvenance)
	})
}

func applyEach(g *ontology.Graph, today string, ps []Proposal, checkConflict ConflictChecker, checkProvenance ProvenanceChecker) (Baseline, error) {
	var first, last Baseline
	for i, p := range ps {
		// The injected formal-conflict gate runs before mutation against the
		// rolling graph; only a matching unresolved Conflict member can refuse.
		if checkConflict != nil {
			if pr, ok := p.(ProposedRequirement); ok {
				candidate := ontology.Requirement{
					ID:            pr.ID,
					Claim:         pr.Claim,
					Status:        pr.Status,
					Relations:     pr.Relations,
					ImplementedBy: pr.ImplementedBy,
					VerifiedBy:    pr.VerifiedBy,
					SourceLinks:   pr.SourceLinks,
					Coverage:      pr.Coverage,
				}
				if err := checkConflict(g, candidate); err != nil {
					return nil, fmt.Errorf("batch proposal %d of %d (%s %s): %w",
						i+1, len(ps), p.Kind(), p.TargetAnchor(), err)
				}
			}
		}
		// Batch provenance gate: same rolling-graph placement as the
		// semantic-conflict gate above — checked BEFORE applyToGraph so a
		// refusal leaves g unmutated and disk untouched.
		if checkProvenance != nil {
			if pr, ok := p.(ProposedRequirement); ok {
				if err := checkProvenance(g, today, pr); err != nil {
					return nil, fmt.Errorf("batch proposal %d of %d (%s %s): %w",
						i+1, len(ps), p.Kind(), p.TargetAnchor(), err)
				}
			}
		}
		before, after, err := applyToGraphFrom(g, today, p, last, nil)
		if err != nil {
			return nil, fmt.Errorf("batch proposal %d of %d (%s %s): %w",
				i+1, len(ps), p.Kind(), p.TargetAnchor(), err)
		}
		if i == 0 {
			first = before
		}
		last = after
	}
	return first, nil
}

func newViolationsSince(before Baseline, after []invariants.Violation) []invariants.Violation {
	var fresh []invariants.Violation
	for _, v := range after {
		if !before.Carries(v) {
			fresh = append(fresh, v)
		}
	}
	return fresh
}

func formatViolations(vs []invariants.Violation) string {
	var b strings.Builder
	for _, v := range vs {
		fmt.Fprintf(&b, "  - %s %s: %s\n", v.Check, v.ID, v.Message)
	}
	return b.String()
}
