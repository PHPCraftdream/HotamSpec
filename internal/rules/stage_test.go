package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestPostponementIsExplained(t *testing.T) {
	reason := Postponement{State: "DEFERRED", Reason: "waits for the load test"}
	conflict := Postponement{State: "DEFERRED", Reason: "blocked by C-0e8eb1bb", Conflicts: []string{"C-0e8eb1bb"}}
	passed := Postponement{State: "SIGNED"}
	silent := Postponement{State: "DEFERRED", Reason: " "}
	ghost := Postponement{State: "DEFERRED", Reason: "blocked by C-00000001", Conflicts: []string{"C-0e8eb1bb"}}
	canon.Holds(t, reason.IsExplained, yes("postponed-with-reason", reason)...)
	canon.Holds(t, conflict.IsExplained, yes("postponed-by-conflict", conflict)...)
	canon.Holds(t, passed.IsExplained, yes("postponed-not-at-all", passed)...)
	canon.Holds(t, silent.IsExplained, no("postponed-silently", silent)...)
	canon.Holds(t, ghost.IsExplained, no("postponed-by-missing-conflict", ghost)...)
}

func TestPassageIsSigned(t *testing.T) {
	known := []string{"alice", "carol"}
	signed := Passage{"SIGNED", "carol", "Approved.", []string{"docs/review.md"}, known}
	postponed := Passage{State: "DEFERRED"}
	nobody := Passage{"SIGNED", "", "Approved.", []string{"docs/review.md"}, known}
	wordless := Passage{"SIGNED", "carol", "", []string{"docs/review.md"}, known}
	unproven := Passage{"SIGNED", "carol", "Approved.", []string{" "}, known}
	stranger := Passage{"SIGNED", "mallory", "Approved.", []string{"docs/review.md"}, known}
	canon.Holds(t, signed.IsSigned, yes("passage-signed", signed)...)
	canon.Holds(t, postponed.IsSigned, yes("passage-postponed", postponed)...)
	canon.Holds(t, nobody.IsSigned, no("passage-by-nobody", nobody)...)
	canon.Holds(t, wordless.IsSigned, no("passage-without-words", wordless)...)
	canon.Holds(t, unproven.IsSigned, no("passage-without-evidence", unproven)...)
	canon.Holds(t, stranger.IsSigned, no("passage-by-stranger", stranger)...)
}

func TestStepIsInOrder(t *testing.T) {
	order := []string{"draft", "review", "release"}
	first := Step{Stage: "draft", Order: order}
	next := Step{Stage: "review", Order: order, Passed: []string{"draft"}}
	jump := Step{Stage: "release", Order: order, Passed: []string{"draft"}}
	canon.Holds(t, first.IsInOrder, yes("step-first", first)...)
	canon.Holds(t, next.IsInOrder, yes("step-next", next)...)
	canon.Holds(t, jump.IsInOrder, no("step-skips-review", jump)...)
}

func TestGatePlaceTreatment(t *testing.T) {
	order := []string{"draft", "review"}
	declared := GatePlace{Stage: "review", Order: order}
	accepted := GatePlace{Stage: "acceptance", Order: []string{"draft", "acceptance"}}
	aside := GatePlace{Stage: "acceptance", Order: order}
	typo := GatePlace{Stage: "reveiw", Order: order}
	canon.Fact(t, declared.Treatment, "ordered", yes("gate-place-declared", declared)...)
	canon.Fact(t, accepted.Treatment, "ordered", yes("gate-place-acceptance-declared", accepted)...)
	canon.Fact(t, aside.Treatment, "signal", yes("gate-place-acceptance-outside", aside)...)
	canon.Fact(t, typo.Treatment, "undeclared", yes("gate-place-typo", typo)...)
}
