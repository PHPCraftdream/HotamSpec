package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/diagnose"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/proposal"
)

// landAckOptions carries the human-decision evidence that can override a
// matching unresolved formal Conflict carrier.
//
// AckConflict must name one of the carriers whose members include both the
// candidate requirement ID and another conflict member. DecisionRef records a
// human decision reference on the landed requirement. Neither option turns
// lexical or metadata-linked suspicions into blockers.
type landAckOptions struct {
	AckConflict string
	DecisionRef string
}

// newLandAckOptions takes the two flags. A value of spaces names no decision, and
// an empty script variable must not pass for one.
func newLandAckOptions(ackConflict, decisionRef string) (landAckOptions, error) {
	o := landAckOptions{AckConflict: strings.TrimSpace(ackConflict), DecisionRef: strings.TrimSpace(decisionRef)}
	for _, flag := range []struct{ name, given, kept string }{{"--ack-conflict", ackConflict, o.AckConflict}, {"--decision-ref", decisionRef, o.DecisionRef}} {
		if flag.given != "" && flag.kept == "" {
			return o, fmt.Errorf("%s holds only spaces: name the decision, or leave the flag out", flag.name)
		}
	}
	return o, nil
}

func (o landAckOptions) String() string {
	var parts []string
	if o.AckConflict != "" {
		parts = append(parts, "--ack-conflict "+o.AckConflict)
	}
	if o.DecisionRef != "" {
		parts = append(parts, "--decision-ref "+o.DecisionRef)
	}
	return strings.Join(parts, ", ")
}

// hasAck reports whether either form of human-decision evidence was supplied.
func (o landAckOptions) hasAck() bool {
	return o.AckConflict != "" || o.DecisionRef != ""
}

// hasOverride reports whether EITHER a landAckOptions flag (--ack-conflict /
// --decision-ref) OR a typed ProposedRequirement.Signoff (task #335,
// R4F-req-signoff) was supplied — the full set of evidence forms that can
// override semanticConflictGate's refusal. A typed, Stakeholder-resolved
// signoff is strictly stronger evidence than free text (its decided_by is
// mechanically verified against the domain's declared Stakeholders at
// mutate time, and check_history_signoff_has_provenance /
// check_history_signoff_decided_by_is_known_stakeholder keep it honest going
// forward), so it is accepted on par with the CLI flags: a resolver who
// already recorded a typed signoff on the requirement itself should not also
// have to pass --decision-ref to get past this gate.
func hasOverride(o landAckOptions, p proposal.Proposal) bool {
	if o.hasAck() {
		return true
	}
	if pr, ok := p.(proposal.ProposedRequirement); ok && pr.Signoff != nil {
		return true
	}
	return false
}

// semanticConflictGate blocks only when an explicit unresolved Conflict node
// names both the candidate requirement ID and at least one other member ID.
// Confront's lexical markers, token overlap, implementation/source links, and
// relations are emitted as suspicions for review; none establishes semantic
// contradiction or gates a landing.
//
// The formal carrier is checked regardless of lexical score or marker text.
// DETECTED and ACKNOWLEDGED carriers are unresolved per ontology.Conflict's
// lifecycle contract. DECIDED, HELD, and REVISIT_WHEN carriers are not hard
// blockers. This gate does not create, resolve, or infer Conflict records.
//
// The gate runs before transactional snapshot/apply in landProposalValue, so a
// refusal leaves graph and docs untouched. It applies to land and propose
// --land through their shared pipeline. Batch paths use the same
// ConfrontRequirement/IsBlockingHit contract via batchConflictChecker, but
// have no per-item decision override.
//
// Returns hadConflict=true iff at least one matching unresolved carrier was
// found, regardless of whether the operator recorded an override. The caller
// uses this to avoid writing false conflict-acknowledgment history when flags
// were supplied for a candidate with no formal blocker.
func semanticConflictGate(g *ontology.Graph, p proposal.Proposal, ackOpts landAckOptions) (hadConflict bool, err error) {
	pr, ok := p.(proposal.ProposedRequirement)
	if !ok {
		return false, nil // gate applies only to requirement claims
	}

	// Validate existence first so a typo'd C-id cannot be treated as a
	// citation. Once formal blockers are known below, the supplied ID must
	// also match one of their ConflictIDs.
	if ackOpts.AckConflict != "" {
		found := false
		for _, c := range g.Conflicts {
			if c.ID == ackOpts.AckConflict {
				found = true
				break
			}
		}
		if !found {
			return false, fmt.Errorf(
				"--ack-conflict %q does not match any Conflict node in the graph — "+
					"provide an existing C-... id (create one via `hotam apply-proposal <conflict.json>` first)",
				ackOpts.AckConflict)
		}
	}

	result := diagnose.ConfrontRequirement(g, requirementFromProposal(pr))

	var blockers []diagnose.ConfrontHit
	for _, h := range result.FormalConflicts {
		if diagnose.IsBlockingHit(h) {
			blockers = append(blockers, h)
		}
	}
	if len(blockers) == 0 {
		return false, nil
	}

	// As in a sync, one cited conflict answers only for its own members.
	if ackOpts.AckConflict != "" {
		for _, h := range blockers {
			if !slices.Contains(h.ConflictIDs, ackOpts.AckConflict) {
				return true, fmt.Errorf(
					"--ack-conflict %q does not cover the unresolved Conflict between this requirement and %s (%s); a decision about all of them is recorded with --decision-ref",
					ackOpts.AckConflict, h.ID, strings.Join(h.ConflictIDs, ", "))
			}
		}
	}

	if hasOverride(ackOpts, pr) {
		return true, nil
	}

	var b strings.Builder
	fmt.Fprintf(&b, "refusing to land %s: an unresolved formal Conflict names this requirement and %d other member(s):\n", pr.ID, len(blockers))
	for _, h := range blockers {
		fmt.Fprintf(&b, "  - %s: %q\n     conflicts: [%s]\n",
			h.ID, h.Claim, strings.Join(h.ConflictIDs, ", "))
	}
	b.WriteString("a human decision must be recorded before this can land. Use one of:\n")
	b.WriteString("  'signoff' on the proposal itself   attach a typed, Stakeholder-resolved signoff to this update\n")
	b.WriteString("  --ack-conflict <C-id>               cite the unresolved Conflict node that covers every member listed above\n")
	b.WriteString("  --decision-ref <text>               record a reference to where the decision was made\n")
	b.WriteString("\nLexical markers, shared subjects, and metadata links are advisory only; they do not establish a semantic contradiction.")
	return true, fmt.Errorf("%s", b.String())
}

func requirementFromProposal(pr proposal.ProposedRequirement) ontology.Requirement {
	var candidate ontology.Requirement
	candidate.ID = pr.ID
	candidate.Claim = pr.Claim
	candidate.Status = pr.Status
	candidate.Relations = pr.Relations
	candidate.ImplementedBy = pr.ImplementedBy
	candidate.VerifiedBy = pr.VerifiedBy
	candidate.SourceLinks = pr.SourceLinks
	candidate.Coverage = pr.Coverage
	return candidate
}

// singleGates are the gates of one proposal, run twice: before anything is written
// or snapshotted, and on the graph that is then changed, which may be another by then.
type singleGates struct {
	domainDir, today string
	p                proposal.Proposal
	ack              landAckOptions
	hadConflict      bool // of the last judgement
}

func (s *singleGates) judge(g *ontology.Graph) (err error) {
	if s.hadConflict, err = semanticConflictGate(g, s.p, s.ack); err != nil {
		return err
	}
	return provenanceGate(g, s.domainDir, s.today, s.p)
}

func (s *singleGates) judgeStored() error {
	g, err := loadDomainGraph(s.domainDir)
	if err != nil {
		return err
	}
	return s.judge(g)
}

// batchConflictChecker is injected into proposal.ApplyBatch. It receives the
// full candidate Requirement so source links and explicit relations participate
// in advisory output, while only matching unresolved Conflict members block.
func batchConflictChecker(g *ontology.Graph, candidate ontology.Requirement) error {
	result := diagnose.ConfrontRequirement(g, candidate)
	for _, h := range result.FormalConflicts {
		if diagnose.IsBlockingHit(h) {
			return fmt.Errorf(
				"matches unresolved formal Conflict member %s (%s) — "+
					"batch mode has no per-item decision override: pull this item out and land it individually with a recorded decision",
				h.ID, strings.Join(h.ConflictIDs, ", "))
		}
	}
	return nil
}

// recordAck adds the cited decision to the history of the requirement the gate would
// have stopped, on the graph that is then judged and written. A typed signoff on the
// proposal is recorded by the proposal itself; flags that overrode nothing leave no
// entry.
func (s *singleGates) recordAck(g *ontology.Graph) error {
	pr, ok := s.p.(proposal.ProposedRequirement)
	if !ok || !s.hadConflict || !s.ack.hasAck() {
		return nil
	}
	for i := range g.Requirements {
		if r := &g.Requirements[i]; r.ID == pr.ID {
			r.History = append(slices.Clip(r.History), ontology.HistoryEntry{At: s.today, Summary: s.ack.summary()})
			return nil
		}
	}
	return fmt.Errorf("ack history: requirement %s not found in graph after apply", pr.ID)
}

// summary is the history entry of an acknowledged conflict.
func (o landAckOptions) summary() string {
	switch {
	case o.AckConflict != "" && o.DecisionRef != "":
		return fmt.Sprintf("semantic conflict acknowledged via Conflict %s; decision ref: %s", o.AckConflict, o.DecisionRef)
	case o.AckConflict != "":
		return fmt.Sprintf("semantic conflict acknowledged via Conflict %s", o.AckConflict)
	default:
		return fmt.Sprintf("semantic conflict acknowledged — human decision recorded: %s", o.DecisionRef)
	}
}

// refuseInBatch: one decision does not answer for every proposal of a batch.
func (o landAckOptions) refuseInBatch() error {
	if !o.hasAck() {
		return nil
	}
	return fmt.Errorf("%s cannot be used with --batch: a decision answers for one proposal; land that one by itself", o)
}
