package generator

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// The self domain's documents agree on its atoms: every one is counted as an
// atom, and none is shown as a test without teeth or without examples.
func TestSelfDomainCountsItsAtomsAsProof(t *testing.T) {
	t.Parallel()
	g := loadDomainGraph(t)
	specRoot := gate.SpecRootForGraph(g)
	atoms, settled := 0, 0
	for _, r := range g.Requirements {
		if r.Status != ontology.StatusSETTLED {
			continue
		}
		settled++
		way := proofWay(g, specRoot, r)
		if r.AtomDiscovered != (way == provenByAtom) {
			t.Errorf("%s: discovered as an atom = %v, but proven by %q", r.ID, r.AtomDiscovered, way)
		}
		if !r.AtomDiscovered {
			continue
		}
		atoms++
		for _, l := range resolveTraceabilityLinks(g, specRoot, r.VerifiedBy, false) {
			if l.detail != "" || !l.hasScenario {
				t.Errorf("%s: test %s is shown as %q, records examples = %v", r.ID, l.raw, l.detail, l.hasScenario)
			}
		}
	}
	if atoms == 0 || atoms == settled {
		t.Fatalf("%d atoms of %d accepted requirements: the graph or the count is broken", atoms, settled)
	}
	for name, doc := range map[string]string{"COVERAGE.md": BuildCoverage(g), "TRACEABILITY.md": BuildTraceability(g)} {
		if strings.Contains(doc, "no teeth") {
			t.Errorf("%s calls a test of an accepted requirement toothless", name)
		}
	}
}

func TestProofWayNamesOneReason(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{DomainDir: t.TempDir()}
	enforced := func(r ontology.Requirement) ontology.Requirement {
		r.Enforcement, r.Enforceability = ontology.EnforcementENFORCED, ontology.EnforceabilityENFORCEABLE
		return r
	}
	open := ontology.Requirement{Status: ontology.StatusSETTLED, Enforcement: ontology.EnforcementPROSE, Enforceability: ontology.EnforceabilityENFORCEABLE}
	waiting, conduct := open, open
	waiting.BlockedOn = "a scheduler"
	conduct.Enforceability = ontology.EnforceabilityINHERENTLY_PROSE
	for want, r := range map[string]ontology.Requirement{
		provenByAtom:    enforced(ontology.Requirement{AtomDiscovered: true, EnforcedBy: []string{"check_x"}}),
		provenByCheck:   enforced(ontology.Requirement{EnforcedBy: []string{"TestX", "check_x"}}),
		provenByEngine:  enforced(ontology.Requirement{EnforcedBy: []string{"TestX"}}),
		unprovenWaiting: waiting,
		unprovenOpen:    open,
		unprovenConduct: conduct,
	} {
		if got := proofWay(g, g.DomainDir, r); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
}
