package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestReadingIsComplete(t *testing.T) {
	person := Reading{"human", "carol", "matches", "The edge is shown."}
	model := Reading{"llm", "a model", "cannot_judge", "The rule depends on a file."}
	engine := Reading{"engine", "hotam", "matches", "The test passed."}
	nobody := Reading{"human", " ", "matches", "The edge is shown."}
	vague := Reading{"human", "carol", "fine", "The edge is shown."}
	silent := Reading{"human", "carol", "matches", ""}
	canon.Holds(t, person.IsComplete, yes("reading-by-person", person)...)
	canon.Holds(t, model.IsComplete, yes("reading-by-model", model)...)
	canon.Holds(t, engine.IsComplete, no("reading-by-engine", engine)...)
	canon.Holds(t, nobody.IsComplete, no("reading-by-nobody", nobody)...)
	canon.Holds(t, vague.IsComplete, no("reading-unknown-verdict", vague)...)
	canon.Holds(t, silent.IsComplete, no("reading-without-reason", silent)...)
}

func TestQualificationIsJustified(t *testing.T) {
	unsupported := Qualification{Status: "unsupported_recommendation", Rationale: "the recommendation needs a printer", Sources: 1}
	unreachable := Qualification{Status: "unreachable", Rationale: "32-bit only", Profile: "wasm32", Sources: 1}
	unverified := Qualification{Status: "unverified", Rationale: "no device to test on"}
	claimed := Qualification{Status: "verified", Rationale: "trust me"}
	noReason := Qualification{Status: "unverified"}
	noProfile := Qualification{Status: "unreachable", Rationale: "32-bit only", Sources: 1}
	noSource := Qualification{Status: "unsupported_recommendation", Rationale: "the recommendation needs a printer"}
	canon.Holds(t, unsupported.IsJustified, yes("qualified-unsupported", unsupported)...)
	canon.Holds(t, unreachable.IsJustified, yes("qualified-unreachable", unreachable)...)
	canon.Holds(t, unverified.IsJustified, yes("qualified-unverified", unverified)...)
	canon.Holds(t, claimed.IsJustified, no("qualified-as-verified", claimed)...)
	canon.Holds(t, noReason.IsJustified, no("qualified-without-reason", noReason)...)
	canon.Holds(t, noProfile.IsJustified, no("qualified-without-profile", noProfile)...)
	canon.Holds(t, noSource.IsJustified, no("qualified-without-source", noSource)...)
}

func TestIntroductionIsComplete(t *testing.T) {
	full := Introduction{Purpose: "a lending library", Goals: []string{"no book is lost"}, Director: "alice"}
	noPurpose := Introduction{Goals: []string{"no book is lost"}, Director: "alice"}
	noGoal := Introduction{Purpose: "a lending library", Goals: []string{" "}, Director: "alice"}
	noDirector := Introduction{Purpose: "a lending library", Goals: []string{"no book is lost"}}
	canon.Holds(t, full.IsComplete, yes("introduction-full", full)...)
	canon.Holds(t, noPurpose.IsComplete, no("introduction-no-purpose", noPurpose)...)
	canon.Holds(t, noGoal.IsComplete, no("introduction-no-goal", noGoal)...)
	canon.Holds(t, noDirector.IsComplete, no("introduction-no-director", noDirector)...)
}
