package proposal

import (
	"os"
	"strings"
	"testing"
)

func TestApply_RefusesImpossibleDates(t *testing.T) {
	t.Parallel()
	for name, p := range map[string]Proposal{
		"created_at":   ProposedRequirement{ID: "R-new", Claim: "c", Owner: "sa", Status: "DRAFT", Why: "w", CreatedAt: "2026-13-01"},
		"review_after": ProposedRequirement{ID: "R-new", Claim: "c", Owner: "sa", Status: "DRAFT", Why: "w", ReviewAfter: "2027-02-30"},
		"date": ProposedGateSignoffBatch{Entries: []GateSignoffEntry{{RequirementID: "R-1", Stage: "review",
			State: "SIGNED", PipelineRun: "r", DecidedBy: "outsider", Date: "yesterday",
			Verbatim: "ok", Evidence: []string{"seen"}}}},
	} {
		path := writeTempGraph(t, baseGraph())
		before, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		err = Apply(path, today, p)
		if err == nil || !strings.Contains(err.Error(), "'"+name+"'") {
			t.Errorf("%s: want a refusal naming the field, got %v", name, err)
		}
		if after, _ := os.ReadFile(path); string(after) != string(before) {
			t.Errorf("%s: a refused proposal changed the graph", name)
		}
	}
}
