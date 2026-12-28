package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestReadingHasReaderKind(t *testing.T) {
	person := Reading{ReviewerKind: "human"}
	model := Reading{ReviewerKind: "llm"}
	engine := Reading{ReviewerKind: "engine"}
	canon.Holds(t, person.HasReaderKind, yes("reading-by-person", person)...)
	canon.Holds(t, model.HasReaderKind, yes("reading-by-model", model)...)
	canon.Holds(t, engine.HasReaderKind, no("reading-by-engine", engine)...)
}

func TestReadingHasReader(t *testing.T) {
	named := Reading{Reviewer: "carol"}
	nobody := Reading{Reviewer: " "}
	canon.Holds(t, named.HasReader, yes("reading-named-reader", named)...)
	canon.Holds(t, nobody.HasReader, no("reading-by-nobody", nobody)...)
}

func TestReadingHasVerdict(t *testing.T) {
	matches := Reading{Verdict: "matches"}
	partial := Reading{Verdict: "partial"}
	mismatch := Reading{Verdict: "mismatch"}
	unjudged := Reading{Verdict: "cannot_judge"}
	vague := Reading{Verdict: "fine"}
	canon.Holds(t, matches.HasVerdict, yes("reading-matches", matches)...)
	canon.Holds(t, partial.HasVerdict, yes("reading-partial", partial)...)
	canon.Holds(t, mismatch.HasVerdict, yes("reading-mismatch", mismatch)...)
	canon.Holds(t, unjudged.HasVerdict, yes("reading-cannot-judge", unjudged)...)
	canon.Holds(t, vague.HasVerdict, no("reading-unknown-verdict", vague)...)
}

func TestReadingHasReason(t *testing.T) {
	reasoned := Reading{Rationale: "The edge is shown."}
	silent := Reading{Rationale: " "}
	canon.Holds(t, reasoned.HasReason, yes("reading-with-reason", reasoned)...)
	canon.Holds(t, silent.HasReason, no("reading-without-reason", silent)...)
}

func TestQualificationIsAuthored(t *testing.T) {
	unsupported := Qualification{Status: "unsupported_recommendation"}
	unreachable := Qualification{Status: "unreachable"}
	unverified := Qualification{Status: "unverified"}
	claimed := Qualification{Status: "verified", Rationale: "trust me"}
	canon.Holds(t, unsupported.IsAuthored, yes("qualified-unsupported", unsupported)...)
	canon.Holds(t, unreachable.IsAuthored, yes("qualified-unreachable", unreachable)...)
	canon.Holds(t, unverified.IsAuthored, yes("qualified-unverified", unverified)...)
	canon.Holds(t, claimed.IsAuthored, no("qualified-as-verified", claimed)...)
}

func TestQualificationHasRationale(t *testing.T) {
	reasoned := Qualification{Status: "unverified", Rationale: "no device to test on"}
	silent := Qualification{Status: "unverified", Rationale: " "}
	canon.Holds(t, reasoned.HasRationale, yes("qualified-with-reason", reasoned)...)
	canon.Holds(t, silent.HasRationale, no("qualified-without-reason", silent)...)
}

func TestQualificationNamesProfile(t *testing.T) {
	profiled := Qualification{Status: "unreachable", Profile: "wasm32"}
	other := Qualification{Status: "unverified"}
	bare := Qualification{Status: "unreachable", Profile: " "}
	canon.Holds(t, profiled.NamesProfile, yes("qualified-with-profile", profiled)...)
	canon.Holds(t, other.NamesProfile, yes("qualified-needs-no-profile", other)...)
	canon.Holds(t, bare.NamesProfile, no("qualified-without-profile", bare)...)
}

func TestQualificationNamesSource(t *testing.T) {
	sourced := Qualification{Status: "unsupported_recommendation", Sources: 1}
	other := Qualification{Status: "unverified"}
	unsupported := Qualification{Status: "unsupported_recommendation"}
	unreachable := Qualification{Status: "unreachable"}
	verified := Qualification{Status: "verified"}
	canon.Holds(t, sourced.NamesSource, yes("qualified-with-source", sourced)...)
	canon.Holds(t, other.NamesSource, yes("qualified-needs-no-source", other)...)
	canon.Holds(t, verified.NamesSource, yes("qualified-verified-needs-no-source", verified)...)
	canon.Holds(t, unsupported.NamesSource, no("qualified-without-source", unsupported)...)
	canon.Holds(t, unreachable.NamesSource, no("qualified-unreachable-without-source", unreachable)...)
}

func TestIntroductionHasPurpose(t *testing.T) {
	stated := Introduction{Purpose: "a lending library"}
	blank := Introduction{Purpose: " ", Director: "alice"}
	canon.Holds(t, stated.HasPurpose, yes("introduction-with-purpose", stated)...)
	canon.Holds(t, blank.HasPurpose, no("introduction-no-purpose", blank)...)
}

func TestIntroductionHasGoal(t *testing.T) {
	stated := Introduction{Goals: []string{"no book is lost"}}
	blank := Introduction{Goals: []string{" "}}
	none := Introduction{Purpose: "a lending library"}
	canon.Holds(t, stated.HasGoal, yes("introduction-with-goal", stated)...)
	canon.Holds(t, blank.HasGoal, no("introduction-blank-goal", blank)...)
	canon.Holds(t, none.HasGoal, no("introduction-no-goal", none)...)
}

func TestIntroductionHasDirector(t *testing.T) {
	stated := Introduction{Director: "alice"}
	blank := Introduction{Purpose: "a lending library", Director: " "}
	canon.Holds(t, stated.HasDirector, yes("introduction-with-director", stated)...)
	canon.Holds(t, blank.HasDirector, no("introduction-no-director", blank)...)
}

func TestMarkedPairState(t *testing.T) {
	same := MarkedPair{Marked: true, Read: "a1", Now: "a1"}
	edited := MarkedPair{Marked: true, Read: "a1", Now: "b2"}
	unread := MarkedPair{Now: "a1"}
	canon.Fact(t, same.State, "CURRENT", yes("reading-state-same-pair", same)...)
	canon.Fact(t, edited.State, "STALE", yes("reading-state-edited-pair", edited)...)
	canon.Fact(t, unread.State, "NONE", yes("reading-state-unread", unread)...)
}

func TestAcceptanceStanding(t *testing.T) {
	held := Acceptance{State: "SIGNED", Named: "a1", Now: "a1"}
	outdated := Acceptance{State: "SIGNED", Named: "a1", Now: "b2"}
	nameless := Acceptance{State: "SIGNED", Now: "a1"}
	declined := Acceptance{State: "DEFERRED", Named: "a1", Now: "a1"}
	absent := Acceptance{Now: "a1"}
	canon.Fact(t, held.Standing, "accepted", yes("acceptance-same-pair", held)...)
	canon.Fact(t, outdated.Standing, "changed since accepted", yes("acceptance-edited-pair", outdated)...)
	canon.Fact(t, nameless.Standing, "changed since accepted", yes("acceptance-names-no-pair", nameless)...)
	canon.Fact(t, declined.Standing, "not accepted", yes("acceptance-declined", declined)...)
	canon.Fact(t, absent.Standing, "not accepted", yes("acceptance-none", absent)...)
}
