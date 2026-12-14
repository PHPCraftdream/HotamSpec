package generator

import (
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// A REJECTED requirement keeps the claim it was rejected with and is never
// authored in any language again; a multilingual evidence view must show that
// claim as written instead of refusing to render (which also left the graph
// rolled back and the sources already renamed after a method rename).
func TestReportClaimRendersARejectedRequirementVerbatimInEveryLanguage(t *testing.T) {
	g := &ontology.Graph{
		Languages:       []string{"en", "ru"},
		DefaultLanguage: "en",
		Requirements: []ontology.Requirement{
			{ID: "R-counter-next", Claim: "Counter next", Status: ontology.StatusREJECTED},
			{ID: "R-counter-successor", Claim: "Counter successor", Status: ontology.StatusSETTLED},
		},
	}
	got, err := reportClaim(g, "ru", "R-counter-next", "Counter next", nil)
	if err != nil || got != "Counter next" {
		t.Fatalf("a REJECTED requirement must render its recorded claim, got %q, %v", got, err)
	}
	if _, err := reportClaim(g, "ru", "R-counter-successor", "Counter successor", nil); err == nil {
		t.Fatal("a live requirement without localized text must still be refused in a multilingual view")
	}
}
