package gate

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestRulePageLinksEvidenceOnlyWhenItIsWritten(t *testing.T) {
	g := analystFixture(t)
	req, row := analystRow("R-one", "A transfer is allowed", "spec/model/model.go:Transfer.Allowed", 1, analystFact(nil, "1", "1"))
	g.Requirements = []ontology.Requirement{req}
	render := func() string {
		doc, err := BuildSpecFromRowsForLanguage(g, map[string]SpecRow{req.ID: row}, "en")
		if err != nil {
			t.Fatal(err)
		}
		return doc
	}
	if doc := render(); strings.Contains(doc, "Technical verification evidence") {
		t.Errorf("atoms-only domain links to a page nobody writes:\n%s", doc)
	}
	g.Conformance = &ontology.ConformanceConfig{RuleCases: true}
	if doc := render(); !strings.Contains(doc, "Technical verification evidence") {
		t.Errorf("conformance domain lost its evidence link:\n%s", doc)
	}
}

func TestLocalizedDocPicksThePageLanguage(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{Languages: []string{"en", "ru"}, DefaultLanguage: "en"}
	marked := ">>>>> lang=en\nA counter.\n\n>>>>> lang=ru\nСчётчик.\n"
	for _, tc := range []struct{ raw, language, want string }{
		{marked, "en", "A counter."},
		{marked, "ru", "Счётчик."},
		{"A plain\ncomment.\n", "en", "A plain comment."},
		{"A plain comment.\n", "ru", ""},
	} {
		got, err := localizedDoc(g, tc.raw, tc.language)
		if err != nil || got != tc.want {
			t.Errorf("localizedDoc(%q, %q) = %q, %v; want %q", tc.raw, tc.language, got, err, tc.want)
		}
	}
	if _, err := localizedDoc(g, ">>>>> lang=en\nOnly English.\n", "ru"); err == nil {
		t.Error("a marked comment missing a declared language must be an error")
	}
}
