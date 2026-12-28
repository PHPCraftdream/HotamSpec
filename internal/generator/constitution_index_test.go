package generator

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// The boot crystal counts settled requirements, AGENT-CONTEXT.md lists them by
// id and flag, and neither repeats a claim (R-constitution-is-index).
func TestConstitutionIsAnIndexNotACatalog(t *testing.T) {
	t.Parallel()
	g := loadFixtureGraph(t)
	block := BuildConstitutionBlock(g, "hotam-spec-self", false)
	context := BuildAgentContext(g, "", 4200, "2026-07-12", false)
	_, index, ok := strings.Cut(context, "## Constitution index")
	if !ok {
		t.Fatal("AGENT-CONTEXT has no constitution index")
	}
	listed := 0
	for _, r := range g.Requirements {
		if r.Status != ontology.StatusSETTLED || isFrameworkPlumbing(r.ID) {
			continue
		}
		listed++
		if !strings.Contains(index, r.ID) {
			t.Errorf("AGENT-CONTEXT does not list %s", r.ID)
		}
		if len(r.Claim) > 40 && (strings.Contains(block, r.Claim) || strings.Contains(index, r.Claim)) {
			t.Errorf("the index repeats the claim of %s", r.ID)
		}
	}
	if listed == 0 {
		t.Fatal("the fixture has no settled requirement to index")
	}
	if !strings.Contains(block, "REQUIREMENTS.md") {
		t.Error("the crystal block does not point at the full claims")
	}
}
