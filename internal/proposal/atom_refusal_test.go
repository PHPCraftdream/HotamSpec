package proposal

import (
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestApply_RefusesWhatTheRulesRefuse(t *testing.T) {
	t.Parallel()
	cid := ontology.ConflictIdentity("cost-vs-flexibility", "shared scenario")
	for name, c := range map[string]struct {
		proposal Proposal
		want     string
	}{
		"one member twice": {ProposedConflict{Axis: "cost-vs-flexibility", Context: "another tension",
			Members: []string{"R-1", "R-1"}, Resolver: "outsider"}, "two DISTINCT"},
		"born decided by nobody": {ProposedConflict{Axis: "cost-vs-flexibility", Context: "another tension",
			Members: []string{"R-1", "R-3"}, Resolver: "outsider", InitialLifecycle: "DECIDED(chosen)"}, "decided_by"},
		"parked by nobody": {ProposedConflictTransition{ConflictID: cid, NewLifecycle: "REVISIT_WHEN(later)"}, "decided_by"},
		"held by nobody":   {ProposedConflictTransition{ConflictID: cid, NewLifecycle: "HELD(wait)"}, "decided_by"},
		"unknown assumption status": {ProposedAssumption{ID: "A-new", Statement: "s", Status: "NOPE", Owner: "sa"},
			"valid assumption state"},
		"unknown new status": {ProposedAssumptionTransition{AssumptionID: "A-base", NewStatus: "NOPE", Reason: "r"},
			"valid assumption state"},
		"members below two": {ProposedConflictMemberUpdate{ConflictID: cid, RemoveMembers: []string{"R-1"}}, "requires >= 2"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			assertApplyFails(t, writeTempGraph(t, baseGraph()), c.proposal, c.want)
		})
	}
}
