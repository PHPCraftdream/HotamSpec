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
	volume := Abridged{Text: "See Vol. Two covers it."}
	person := Abridged{Text: "Ask Mrs. Smith first."}
	digit := Abridged{Text: "Ship weekly. 2 reviewers sign each release."}
	shortWord := Abridged{Text: "We say no. Then we stop."}
	canon.Fact(t, summarized.Short, "The short version", yes("short-summary", summarized)...)
	canon.Fact(t, twoSentences.Short, "Ship weekly.", yes("short-first-sentence", twoSentences)...)
	canon.Fact(t, decimal.Short, "The value is 3.14 exactly", yes("short-decimal", decimal)...)
	canon.Fact(t, abbreviated.Short, "Compare e.g. The first release.", yes("short-abbreviation", abbreviated)...)
	canon.Fact(t, volume.Short, "See Vol. Two covers it.", yes("short-listed-abbreviation", volume)...)
	canon.Fact(t, person.Short, "Ask Mrs. Smith first.", yes("short-person-title", person)...)
	canon.Fact(t, digit.Short, "Ship weekly. 2 reviewers sign each release.", yes("short-no-capital-follows", digit)...)
	canon.Fact(t, shortWord.Short, "We say no. Then we stop.", yes("short-two-letter-word", shortWord)...)
}
