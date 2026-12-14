package generator

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func decidedConflictGraph() *ontology.Graph {
	return &ontology.Graph{
		Stakeholders: []ontology.Stakeholder{{ID: "director"}},
		Requirements: []ontology.Requirement{
			{ID: "R-a", Claim: "A", Status: ontology.StatusSETTLED},
			{ID: "R-b", Claim: "B", Status: ontology.StatusSETTLED},
		},
		Conflicts: []ontology.Conflict{{
			ID: "C-1", Axis: "a-vs-b", Context: "how long", Members: []string{"R-a", "R-b"}, Resolver: "director",
			Lifecycle: "DECIDED(24h stands)",
			Signoff: &ontology.Signoff{
				DecidedBy: "director", Date: "2026-12-14", Instrument: "personal",
				Verbatim: "Booking closes\n24 hours ahead.", ChosenVariant: "B",
			},
		}},
	}
}

// A decided conflict shows who decided it, when, by what instrument and in
// which words, in the two documents a reader opens to learn a decision — not
// only in graph.json.
func TestDecidedConflictShowsItsSignoffInTensionsAndHistory(t *testing.T) {
	g := decidedConflictGraph()
	for name, doc := range map[string]string{"TENSIONS": BuildTensions(g), "HISTORY": BuildHistory(g)} {
		for _, want := range []string{
			"**decided by:** `director` (2026-12-14, personal)",
			"**verbatim:** Booking closes 24 hours ahead.",
			"**chosen variant:** `B`",
		} {
			if !strings.Contains(doc, want) {
				t.Errorf("%s must contain %q:\n%s", name, want, doc)
			}
		}
	}
}

// An undecided conflict has no sign-off to show.
func TestUndecidedConflictShowsNoSignoff(t *testing.T) {
	g := decidedConflictGraph()
	g.Conflicts[0].Lifecycle = "DETECTED"
	g.Conflicts[0].Signoff = nil
	if doc := BuildTensions(g); strings.Contains(doc, "decided by") || strings.Contains(doc, "verbatim") {
		t.Fatalf("an undecided conflict must show no sign-off:\n%s", doc)
	}
}
