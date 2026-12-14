package selfspec

import (
	"strings"
	"testing"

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
