package selfspec

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestAtomConflictMessageNamesTheCauseAndTheFix(t *testing.T) {
	a := ontology.Requirement{ID: "R-book-total", Claim: "Total", ImplementedBy: []string{"model/a.go:Book.Total"}}
	b := ontology.Requirement{ID: "R-book-total", Claim: "Total", ImplementedBy: []string{"other/b.go:Book.Total"}}
	got := atomConflictMessage(a, b)
	for _, want := range []string{"R-book-total", "model/a.go:Book.Total", "other/b.go:Book.Total", "rename"} {
		if !strings.Contains(got, want) {
			t.Errorf("two packages deriving one ID must be named in %q (missing %q)", got, want)
		}
	}

	c := a
	c.Claim = "Total of all copies"
	if got := atomConflictMessage(a, c); !strings.Contains(got, "legacy executed values") || !strings.Contains(got, "WithCase") {
		t.Errorf("a changed sentence must name legacy values and the WithCase way out: %q", got)
	}

	d := a
	d.AtomKind = "rule"
	if got := atomConflictMessage(a, d); !strings.Contains(got, "WithCase") {
		t.Errorf("a mixed atom kind must point at WithCase: %q", got)
	}
}

// Two values that read alike are two facts: one sentence cannot stand for both.
func TestSameValueTellsApartWhatReadsAlike(t *testing.T) {
	t.Parallel()
	fact := func(mode, exact string) gate.AtomArtifact {
		return gate.AtomArtifact{ReqID: "R-a", Mode: mode, Steps: []gate.AtomStep{{Value: "[]", Exact: exact}}}
	}
	for name, c := range map[string]struct {
		first, second gate.AtomArtifact
		refused       bool
	}{
		"one value twice":    {fact("fact", "1"), fact("fact", "1"), false},
		"alike but not one":  {fact("fact", "1"), fact("fact", "2"), true},
		"examples of a rule": {fact("rule", "1"), fact("rule", "2"), false},
	} {
		d := &atomDiscovery{factValues: map[string]gate.AtomStep{}}
		if err := d.sameValue(c.first); err != nil {
			t.Errorf("%s: %v", name, err)
		}
		if err := d.sameValue(c.second); (err != nil) != c.refused {
			t.Errorf("%s: %v", name, err)
		}
	}
}
