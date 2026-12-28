package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestAbridgedShort(t *testing.T) {
	summarized := Abridged{Text: "First sentence. Second sentence.", Summary: "The short version"}
	twoSentences := Abridged{Text: "Ship weekly. Verify everything."}
	decimal := Abridged{Text: "The value is 3.14 exactly"}
	abbreviated := Abridged{Text: "Compare e.g. The first release."}
	canon.Fact(t, summarized.Short, "The short version", yes("short-summary", summarized)...)
	canon.Fact(t, twoSentences.Short, "Ship weekly.", yes("short-first-sentence", twoSentences)...)
	canon.Fact(t, decimal.Short, "The value is 3.14 exactly", yes("short-decimal", decimal)...)
	canon.Fact(t, abbreviated.Short, "Compare e.g. The first release.", yes("short-abbreviation", abbreviated)...)
}
