package proposal

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// Every change of a requirement leaves a line, also one that reads alike.
func TestApply_Requirement_HistorySeesEveryChange(t *testing.T) {
	t.Parallel()
	path := writeTempGraph(t, baseGraph())
	update := func(change func(*ProposedRequirement)) string {
		t.Helper()
		before, _ := findReq(reload(t, path), "R-1")
		p := ProposedRequirement{ID: "R-1", Claim: "claim R-1", Owner: "sa", Status: ontology.StatusSETTLED}
		change(&p)
		if err := Apply(path, today, p); err != nil {
			t.Fatal(err)
		}
		after, _ := findReq(reload(t, path), "R-1")
		if len(after.History) != len(before.History)+1 {
			t.Fatalf("history grew from %d to %d", len(before.History), len(after.History))
		}
		return after.History[len(after.History)-1].Summary
	}
	if got := update(func(p *ProposedRequirement) { p.CreatedAt = "2020-02-03" }); !strings.Contains(got, "created_at") || !strings.Contains(got, "2020-02-03") {
		t.Errorf("history: %q", got)
	}
	update(func(p *ProposedRequirement) { p.Evidence = []string{"act A, act B"} })
	if got := update(func(p *ProposedRequirement) { p.Evidence = []string{"act A", "act B"} }); !strings.Contains(got, `["act A, act B"]→["act A","act B"]`) {
		t.Errorf("history: %q", got)
	}
}
