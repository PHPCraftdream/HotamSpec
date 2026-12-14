package generator

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// What an AI reads at boot must include the tensions that are still open and
// the assumptions that no longer hold; a decided conflict is history, not an
// alarm, and a clean domain's crystal stays as it was.
func TestConsumerCrystal_ShowsOpenTensionsAndRiskyAssumptions(t *testing.T) {
	g := consumerTestGraph(3, "")
	g.Stakeholders = []ontology.Stakeholder{{ID: "director"}}
	g.Conflicts = []ontology.Conflict{
		{ID: "C-open", Axis: "a-vs-b", Context: "x", Members: []string{"R-item-000", "R-item-001"}, Resolver: "director", Lifecycle: ontology.ConflictDETECTED, DeclOrder: 1},
		{ID: "C-done", Axis: "c-vs-d", Context: "y", Members: []string{"R-item-001", "R-item-002"}, Resolver: "director", Lifecycle: "DECIDED(settled)", DeclOrder: 2},
	}
	g.Assumptions = []ontology.Assumption{
		{ID: "A-dead", Statement: "Load stays\nunder 30 rps", Status: ontology.AssumptionDEAD, Owner: "director", DeclOrder: 1},
		{ID: "A-fine", Statement: "Users read", Status: ontology.AssumptionHOLDS, Owner: "director", DeclOrder: 2},
	}
	out := renderConsumerForTest(t, g)
	for _, want := range []string{
		"## Open tensions", "`C-open` a-vs-b — `R-item-000`, `R-item-001` — resolver `director` (DETECTED)",
		"## Assumptions at risk", "`A-dead` DEAD — Load stays under 30 rps",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("crystal must contain %q:\n%s", want, out)
		}
	}
	for _, unwanted := range []string{"C-done", "A-fine"} {
		if strings.Contains(out, unwanted) {
			t.Errorf("crystal must not list %s", unwanted)
		}
	}
}

func TestConsumerCrystal_NoTensionsBlockForACleanDomain(t *testing.T) {
	out := renderConsumerForTest(t, consumerTestGraph(3, ""))
	if strings.Contains(out, "Open tensions") || strings.Contains(out, "Assumptions at risk") || strings.Contains(out, "TENSIONS") {
		t.Fatalf("a domain without open tensions must not grow a block:\n%s", out)
	}
}

func TestConsumerCrystal_TensionsAreCapped(t *testing.T) {
	g := consumerTestGraph(3, "")
	for i := 0; i < consumerTensionCap+3; i++ {
		g.Conflicts = append(g.Conflicts, ontology.Conflict{
			ID: "C-" + strings.Repeat("x", i+1), Axis: "a", Members: []string{"R-item-000"}, Resolver: "director",
			Lifecycle: ontology.ConflictDETECTED, DeclOrder: i,
		})
	}
	out := renderConsumerForTest(t, g)
	if !strings.Contains(out, "and 3 more") {
		t.Fatalf("the list must stop at the cap and say how many more:\n%s", out)
	}
}
