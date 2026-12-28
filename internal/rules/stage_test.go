package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestPostponementHasReason(t *testing.T) {
	reason := Postponement{State: "DEFERRED", Reason: "waits for the load test"}
	passed := Postponement{State: "SIGNED"}
	silent := Postponement{State: "DEFERRED", Reason: " "}
	canon.Holds(t, reason.HasReason, yes("postponed-with-reason", reason)...)
	canon.Holds(t, passed.HasReason, yes("postponed-not-at-all", passed)...)
	canon.Holds(t, silent.HasReason, no("postponed-silently", silent)...)
}

func TestPostponementNamesRealConflict(t *testing.T) {
	real := Postponement{State: "DEFERRED", Reason: "blocked by C-0e8eb1bb", Conflicts: []string{"C-0e8eb1bb"}}
	unnamed := Postponement{State: "DEFERRED", Reason: "waits for the load test"}
	passed := Postponement{State: "SIGNED", Reason: "blocked by C-00000001"}
	ghost := Postponement{State: "DEFERRED", Reason: "blocked by C-00000001", Conflicts: []string{"C-0e8eb1bb"}}
	half := Postponement{State: "DEFERRED", Reason: "blocked by C-0e8eb1bb and C-00000001", Conflicts: []string{"C-0e8eb1bb"}}
	document := Postponement{State: "DEFERRED", Reason: "waits for RFC-20251231"}
	typo := Postponement{State: "DEFERRED", Reason: "blocked by C-0e8eb1b", Conflicts: []string{"C-0e8eb1bb"}}
	part := Postponement{State: "DEFERRED", Reason: "waits for USB-C-2 certification"}
	canon.Holds(t, part.NamesRealConflict, yes("postponed-by-a-part-number", part)...)
	canon.Holds(t, document.NamesRealConflict, yes("postponed-by-a-document", document)...)
	letter := Postponement{State: "DEFERRED", Reason: "blocked by C-0e8eb1bg", Conflicts: []string{"C-0e8eb1bb"}}
	canon.Holds(t, letter.NamesRealConflict, no("postponed-by-a-conflict-with-a-wrong-letter", letter)...)
	canon.Holds(t, typo.NamesRealConflict, no("postponed-by-a-mistyped-conflict", typo)...)
	canon.Holds(t, real.NamesRealConflict, yes("postponed-by-conflict", real)...)
	canon.Holds(t, unnamed.NamesRealConflict, yes("postponed-naming-no-conflict", unnamed)...)
	canon.Holds(t, passed.NamesRealConflict, yes("passed-stage-ignores-the-conflict", passed)...)
	canon.Holds(t, ghost.NamesRealConflict, no("postponed-by-missing-conflict", ghost)...)
	canon.Holds(t, half.NamesRealConflict, no("postponed-by-one-missing-of-two", half)...)
}

func TestPassageNamesSigner(t *testing.T) {
	signed := Passage{State: "SIGNED", DecidedBy: "carol"}
	postponed := Passage{State: "DEFERRED"}
	nobody := Passage{State: "SIGNED", Words: "Approved."}
	blank := Passage{State: "SIGNED", DecidedBy: " "}
	canon.Holds(t, signed.NamesSigner, yes("passage-signed", signed)...)
	canon.Holds(t, postponed.NamesSigner, yes("passage-postponed-needs-no-signer", postponed)...)
	canon.Holds(t, nobody.NamesSigner, no("passage-by-nobody", nobody)...)
	canon.Holds(t, blank.NamesSigner, no("passage-by-a-blank-name", blank)...)
}

func TestPassageKeepsWords(t *testing.T) {
	quoted := Passage{State: "SIGNED", Words: "Approved."}
	postponed := Passage{State: "DEFERRED"}
	wordless := Passage{State: "SIGNED", Words: " "}
	canon.Holds(t, quoted.KeepsWords, yes("passage-with-words", quoted)...)
	canon.Holds(t, postponed.KeepsWords, yes("passage-postponed-needs-no-words", postponed)...)
	canon.Holds(t, wordless.KeepsWords, no("passage-without-words", wordless)...)
}

func TestPassageCarriesEvidence(t *testing.T) {
	proven := Passage{State: "SIGNED", Evidence: []string{"docs/review.md"}}
	postponed := Passage{State: "DEFERRED"}
	unproven := Passage{State: "SIGNED", Evidence: []string{" "}}
	empty := Passage{State: "SIGNED"}
	canon.Holds(t, proven.CarriesEvidence, yes("passage-with-evidence", proven)...)
	canon.Holds(t, postponed.CarriesEvidence, yes("passage-postponed-needs-no-evidence", postponed)...)
	canon.Holds(t, unproven.CarriesEvidence, no("passage-blank-evidence", unproven)...)
	canon.Holds(t, empty.CarriesEvidence, no("passage-without-evidence", empty)...)
}

func TestPassageIsByStakeholder(t *testing.T) {
	known := Passage{State: "SIGNED", DecidedBy: "carol", Stakeholders: []string{"alice", "carol"}}
	postponed := Passage{State: "DEFERRED", DecidedBy: "mallory"}
	unsigned := Passage{State: "SIGNED"}
	stranger := Passage{State: "SIGNED", DecidedBy: "mallory", Stakeholders: []string{"alice", "carol"}}
	canon.Holds(t, known.IsByStakeholder, yes("passage-by-stakeholder", known)...)
	canon.Holds(t, postponed.IsByStakeholder, yes("passage-postponed-by-stranger", postponed)...)
	canon.Holds(t, unsigned.IsByStakeholder, yes("passage-signer-not-named", unsigned)...)
	canon.Holds(t, stranger.IsByStakeholder, no("passage-by-stranger", stranger)...)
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
	canon.Fact(t, aside.Treatment, "outside", yes("gate-place-acceptance-outside", aside)...)
	canon.Fact(t, typo.Treatment, "undeclared", yes("gate-place-typo", typo)...)
}
