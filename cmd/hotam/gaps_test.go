package main

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/gaps"
)

func TestRenderGaps(t *testing.T) {
	helperLine := gaps.Hint{Code: gaps.CodeUncovered, Ref: "spec/model/m.go:9", Text: "no example of an atom using helper check reaches this line: `return nil`"}
	rep := gaps.Report{Cards: []gaps.Card{
		{ID: "R-a", Claim: "A", Atom: "spec/model/m.go:T.A", Source: "// A\nfunc (T) A() bool { return check() }",
			Tests: []string{"spec/model/m_test.go:TestA"}, Examples: []gaps.Example{{Case: "a-yes", Value: "true", Pass: true}},
			Hints: []gaps.Hint{helperLine, {Code: gaps.CodeOneAnswer, Text: "every example answers true"}}},
		{ID: "R-b", Claim: "B", Atom: "spec/model/m.go:T.B", Source: "// B\nfunc (T) B() int { return 1 }",
			Tests: []string{"spec/model/m_test.go:TestB"}, Examples: []gaps.Example{{Value: "1", Pass: true}},
			Hints: []gaps.Hint{helperLine}},
		{ID: "R-clean", Claim: "C", Atom: "spec/model/m.go:T.C", Source: "// C\nfunc (T) C() int { return 2 }",
			Tests: []string{"spec/model/m_test.go:TestC"}, Examples: []gaps.Example{{Value: "2", Pass: true}},
			Hints: []gaps.Hint{{Code: gaps.CodeNoInput, Text: "1 of 1 cases carry no hotamspec.WithInput"}}},
	}}

	out := renderGaps(rep, false)
	for _, want := range []string{
		"R-a\n  claim: A\n  atom:  spec/model/m.go:T.A\n    | // A\n",
		"    a-yes: true\n",
		"    uncovered spec/model/m.go:9 — no example of an atom using helper check",
		"    one-answer — every example answers true\n",
		"R-b\n",
		"    (and 1 helper line(s) listed under R-a)\n",
		"3 atom(s) read, 3 hint(s); 1 atom(s) without hints not shown",
		"no-input: the cases of 1 atom(s) do not show what went in",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in:\n%s", want, out)
		}
	}
	if strings.Contains(out, "R-clean\n") || strings.Count(out, "spec/model/m.go:9") != 1 {
		t.Errorf("a card with only no-input is folded, a helper line is printed once:\n%s", out)
	}

	named := renderGaps(gaps.Report{Cards: rep.Cards[2:]}, true)
	if !strings.Contains(named, "R-clean\n") || !strings.Contains(named, "    no-input — 1 of 1 cases") {
		t.Errorf("a named atom shows its whole card, no-input included:\n%s", named)
	}
}
