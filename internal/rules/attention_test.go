package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestDoubtThreshold(t *testing.T) { canon.Fact(t, Doubt{}.Threshold, 5) }

func TestDoubtNeedsResolver(t *testing.T) {
	enough, few, certain := Doubt{"UNCERTAIN", 5}, Doubt{"UNCERTAIN", 4}, Doubt{"HOLDS", 9}
	canon.Holds(t, enough.NeedsResolver, yes("doubt-under-many", enough)...)
	canon.Holds(t, few.NeedsResolver, no("doubt-under-few", few)...)
	canon.Holds(t, certain.NeedsResolver, no("doubt-none", certain)...)
}

func TestFootingIsStale(t *testing.T) {
	stale := Footing{Enforcement: "ENFORCED", Rests: []Belief{{"HOLDS"}, {"DEAD"}}}
	alive := Footing{Enforcement: "ENFORCED", Rests: []Belief{{"HOLDS"}}}
	unenforced := Footing{Enforcement: "PROSE", Rests: []Belief{{"DEAD"}}}
	canon.Holds(t, stale.IsStale, yes("footing-dead", stale)...)
	canon.Holds(t, alive.IsStale, no("footing-alive", alive)...)
	canon.Holds(t, unenforced.IsStale, no("footing-unenforced", unenforced)...)
}
