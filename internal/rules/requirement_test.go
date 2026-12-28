package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestRequirementStageIsKnown(t *testing.T) {
	draft, settled, rejected := RequirementStage{"DRAFT"}, RequirementStage{"SETTLED"}, RequirementStage{"REJECTED"}
	open, unasked, unknown := RequirementStage{"OPEN(who pays?)"}, RequirementStage{"OPEN"}, RequirementStage{"DONE"}
	canon.Holds(t, draft.IsKnown, yes("requirement-draft", draft)...)
	canon.Holds(t, settled.IsKnown, yes("requirement-settled", settled)...)
	canon.Holds(t, open.IsKnown, yes("requirement-open", open)...)
	canon.Holds(t, unasked.IsKnown, yes("requirement-open-without-question", unasked)...)
	canon.Holds(t, rejected.IsKnown, yes("requirement-rejected", rejected)...)
	canon.Holds(t, unknown.IsKnown, no("requirement-unknown-status", unknown)...)
}

func TestQuestionIsStated(t *testing.T) {
	stated, settled := Question{"OPEN(who pays?)"}, Question{"SETTLED"}
	silent, blank := Question{"OPEN"}, Question{"OPEN( )"}
	canon.Holds(t, stated.IsStated, yes("question-stated", stated)...)
	canon.Holds(t, settled.IsStated, yes("question-not-needed", settled)...)
	canon.Holds(t, silent.IsStated, no("question-missing", silent)...)
	canon.Holds(t, blank.IsStated, no("question-blank", blank)...)
}

func TestEnforcementIsKnown(t *testing.T) {
	enforced, structural, prose, unknown := Enforcement{"ENFORCED"}, Enforcement{"STRUCTURAL"}, Enforcement{"PROSE"}, Enforcement{"MAYBE"}
	canon.Holds(t, enforced.IsKnown, yes("enforcement-enforced", enforced)...)
	canon.Holds(t, structural.IsKnown, yes("enforcement-structural", structural)...)
	canon.Holds(t, prose.IsKnown, yes("enforcement-prose", prose)...)
	canon.Holds(t, unknown.IsKnown, no("enforcement-unknown", unknown)...)
	unsaid := Enforcement{""}
	canon.Holds(t, unsaid.IsKnown, no("enforcement-unsaid", unsaid)...)
}

func TestEnforceabilityIsKnown(t *testing.T) {
	byCheck, byPerson, unknown := Enforceability{"ENFORCEABLE"}, Enforceability{"INHERENTLY_PROSE"}, Enforceability{""}
	canon.Holds(t, byCheck.IsKnown, yes("enforceability-check", byCheck)...)
	canon.Holds(t, byPerson.IsKnown, yes("enforceability-person", byPerson)...)
	canon.Holds(t, unknown.IsKnown, no("enforceability-unsaid", unknown)...)
}

func TestProofIsReal(t *testing.T) {
	check := Proof{Enforcement: "ENFORCED", Checks: []string{"check_open_has_question"}}
	authored := Proof{Enforcement: "ENFORCED", Code: []string{"spec/model/risk.go:Risk.Owner"}, Tests: []string{"spec/model/risk_test.go:TestRiskOwner"}}
	prose := Proof{Enforcement: "PROSE"}
	codeOnly := Proof{Enforcement: "ENFORCED", Code: []string{"spec/model/risk.go:Risk.Owner"}}
	nothing := Proof{Enforcement: "ENFORCED"}
	testOnly := Proof{Enforcement: "ENFORCED", Tests: []string{"spec/model/risk_test.go:TestRiskOwner"}}
	blank := Proof{Enforcement: "ENFORCED", Checks: []string{" "}}
	canon.Holds(t, check.IsReal, yes("proof-check", check)...)
	canon.Holds(t, authored.IsReal, yes("proof-code-and-test", authored)...)
	canon.Holds(t, prose.IsReal, yes("proof-not-promised", prose)...)
	canon.Holds(t, codeOnly.IsReal, no("proof-code-without-test", codeOnly)...)
	canon.Holds(t, testOnly.IsReal, no("proof-test-without-code", testOnly)...)
	canon.Holds(t, blank.IsReal, no("proof-blank-check", blank)...)
	canon.Holds(t, nothing.IsReal, no("proof-nothing", nothing)...)
}

func TestDecisionTagHasForm(t *testing.T) {
	first := DecisionTag{Tag: "M1"}
	later := DecisionTag{Tag: "M12"}
	zero := DecisionTag{Tag: "M0"}
	padded := DecisionTag{Tag: "M012"}
	absent := DecisionTag{}
	canon.Holds(t, first.HasForm, yes("tag-first", first)...)
	canon.Holds(t, later.HasForm, yes("tag-two-digits", later)...)
	canon.Holds(t, zero.HasForm, no("tag-zero", zero)...)
	canon.Holds(t, padded.HasForm, no("tag-leading-zero", padded)...)
	canon.Holds(t, absent.HasForm, no("tag-empty", absent)...)
}

func TestDecisionTagIsFree(t *testing.T) {
	free := DecisionTag{Tag: "M12"}
	twice := DecisionTag{Tag: "M12", TakenBy: []string{"R-refund"}}
	canon.Holds(t, free.IsFree, yes("tag-free", free)...)
	canon.Holds(t, twice.IsFree, no("tag-taken", twice)...)
}

func TestDecisionTagIsOnOpen(t *testing.T) {
	open := DecisionTag{Tag: "M12", Status: "OPEN(who pays?)"}
	settled := DecisionTag{Tag: "M12", Status: "SETTLED"}
	canon.Holds(t, open.IsOnOpen, yes("tag-on-open", open)...)
	canon.Holds(t, settled.IsOnOpen, no("tag-on-settled", settled)...)
}

func TestAttestationIsGiven(t *testing.T) {
	given := Attestation{Evidence: []string{" ", "re-read with the owner, docs/review.md"}}
	blank, none := Attestation{Evidence: []string{" "}}, Attestation{}
	canon.Holds(t, given.IsGiven, yes("review-evidence", given)...)
	canon.Holds(t, blank.IsGiven, no("review-blank-evidence", blank)...)
	canon.Holds(t, none.IsGiven, no("review-no-evidence", none)...)
}
