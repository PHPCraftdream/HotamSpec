package gate

import (
	"strings"
	"testing"
)

const wrappedRuleModel = `package model

type Cache struct{}

// The cache rejects an entry whose key is
// empty or longer than 64 bytes.
//
// Grammar: key = 1*64 octets.
func (c Cache) KeyRule() bool { return true }

// The cache holds at most
// sixty-four entries.
func (c Cache) Limit() int { return 64 }

`

const markedBodyModel = `package model

type Cache struct{}

// >>>>> lang=en
// A fact phrase.
//
// A second paragraph that only a rule may carry.
//
// >>>>> lang=ru
// Фраза факта.
//
// Второй абзац, который может нести только правило.
func (c Cache) Size() int { return 3 }

// >>>>> lang=en
// A holds phrase.
//
// A second paragraph that only a rule may carry.
//
// >>>>> lang=ru
// Фраза отношения.
//
// Второй абзац, который может нести только правило.
func (c Cache) Warm() bool { return true }
`

func wrappedRuleIndex(t *testing.T) *AtomSourceIndex {
	t.Helper()
	root := writeAtomValueFixture(t, map[string]string{"spec/model/cache.go": wrappedRuleModel})
	index, err := newAtomSourceIndex(root, atomSourceOptions{languages: []string{"en"}, defaultLanguage: "en", ruleCases: true})
	if err != nil {
		t.Fatal(err)
	}
	return index
}

// A rule claim is the FIRST PARAGRAPH, not the first physical line: a first
// paragraph wrapped over two lines must not be cut mid-sentence.
func TestRuleClaimIsTheWholeFirstParagraph(t *testing.T) {
	claims, err := wrappedRuleIndex(t).DeriveClaims(AtomArtifact{
		ReqID: "R-cache-key", Mode: "rule", Verdict: "pass", Steps: []AtomStep{{Subject: "model.Cache.KeyRule"}},
		Case: &AtomCaseContext{ID: "c1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	const want = "The cache rejects an entry whose key is empty or longer than 64 bytes."
	if !strings.Contains(claims["en"], want) {
		t.Fatalf("claim = %q, want it to contain the whole first paragraph %q", claims["en"], want)
	}
	if strings.Contains(claims["en"], "Grammar") {
		t.Fatalf("claim = %q leaked the body after the first paragraph", claims["en"])
	}
}

// Only a rule may follow its first paragraph with a body; a fact or holds
// phrase is one short phrase (AUTHORED-SPEC-CONTRACT: rule methods may follow
// with a body).
func TestFactAndHoldsRefuseABodyAfterTheirPhrase(t *testing.T) {
	root := writeAtomValueFixture(t, map[string]string{"spec/model/cache.go": markedBodyModel})
	index, err := newAtomSourceIndex(root, atomSourceOptions{languages: []string{"en", "ru"}, defaultLanguage: "en"})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ mode, subject, value string }{
		{"fact", "model.Cache.Size", "3"},
		{"holds", "model.Cache.Warm", "true"},
	} {
		_, err := index.DeriveClaims(AtomArtifact{
			ReqID: "R-cache", Mode: tc.mode, Verdict: "pass", Steps: []AtomStep{{Subject: tc.subject, Value: tc.value}},
		})
		if err == nil || !strings.Contains(err.Error(), "only rule") {
			t.Fatalf("%s with a body must be refused with an explanation, got %v", tc.mode, err)
		}
	}
}

// A wrapped one-paragraph fact phrase is not cut at the first physical line.
func TestFactPhraseSpansItsWrappedLines(t *testing.T) {
	claims, err := wrappedRuleIndex(t).DeriveClaims(AtomArtifact{
		ReqID: "R-cache-limit", Mode: "fact", Verdict: "pass", Steps: []AtomStep{{Subject: "model.Cache.Limit", Value: "64"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if claims["en"] != "The cache holds at most sixty-four entries — 64." {
		t.Fatalf("claim = %q", claims["en"])
	}
}

// The `not:` negation line directly under a phrase is syntax, not part of it.
func TestFirstParagraphStopsAtNegationAndStructure(t *testing.T) {
	for in, want := range map[string]string{
		"lives by the Torah\nnot: does not live by the Torah": "lives by the Torah",
		"wrapped over\ntwo lines.\n\nSecond paragraph.":       "wrapped over two lines.",
		"phrase line\n- a list item\nmore":                    "phrase line",
		"phrase line\n| a | b |":                              "phrase line",
		"phrase line\n    indented code":                      "phrase line",
		"single":                                              "single",
	} {
		if got := firstParagraph(in); got != want {
			t.Errorf("firstParagraph(%q) = %q, want %q", in, got, want)
		}
	}
}

// A wrapped line may begin with a number; a list item is the number, a dot and a space.
func TestFirstParagraph_NumberAtTheStartOfALine(t *testing.T) {
	t.Parallel()
	for text, want := range map[string]string{
		"Payment is taken until\n18 o'clock. After that a pass is needed.": "Payment is taken until 18 o'clock. After that a pass is needed.",
		"Steps:\n18. Pay":              "Steps:",
		"Steps:\n1. Pay":               "Steps:",
		"It costs\n1.5 a day. Always.": "It costs 1.5 a day. Always.",
	} {
		if got := firstParagraph(text); got != want {
			t.Errorf("%q: %q", text, got)
		}
	}
}
