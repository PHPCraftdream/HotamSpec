package gate

import (
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestAnalystViewOfTheEngineOwnDomain(t *testing.T) {
	t.Parallel()
	atom, hand := ontology.Requirement{ID: "R-atom", AtomDiscovered: true}, ontology.Requirement{ID: "R-hand"}
	for name, c := range map[string]struct {
		reqs []ontology.Requirement
		want bool
	}{
		"atoms only": {[]ontology.Requirement{atom}, true},
		"mixed":      {[]ontology.Requirement{atom, hand}, false},
		"empty":      {nil, false},
	} {
		g := &ontology.Graph{SelfHosting: true, SelfExecutingAtoms: true, Requirements: c.reqs}
		if got := analystView(g); got != c.want {
			t.Errorf("%s: analystView = %v, want %v", name, got, c.want)
		}
	}
}
