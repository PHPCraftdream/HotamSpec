package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestRequirementStageIsKnown(t *testing.T) {
	draft, settled, rejected := RequirementStage{"DRAFT"}, RequirementStage{"SETTLED"}, RequirementStage{"REJECTED"}
	open, unknown := RequirementStage{"OPEN(who pays?)"}, RequirementStage{"DONE"}
	canon.Holds(t, draft.IsKnown, yes("requirement-draft", draft)...)
	canon.Holds(t, settled.IsKnown, yes("requirement-settled", settled)...)
	canon.Holds(t, open.IsKnown, yes("requirement-open", open)...)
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
	canon.Holds(t, check.IsReal, yes("proof-check", check)...)
	canon.Holds(t, authored.IsReal, yes("proof-code-and-test", authored)...)
	canon.Holds(t, prose.IsReal, yes("proof-not-promised", prose)...)
	canon.Holds(t, codeOnly.IsReal, no("proof-code-without-test", codeOnly)...)
	canon.Holds(t, nothing.IsReal, no("proof-nothing", nothing)...)
}

func TestDecisionTagIsWellPlaced(t *testing.T) {
	placed := DecisionTag{Tag: "M12", Status: "OPEN(who pays?)"}
	absent := DecisionTag{Status: "SETTLED"}
	malformed := DecisionTag{Tag: "M0", Status: "OPEN(who pays?)"}
	twice := DecisionTag{Tag: "M12", Status: "OPEN(who pays?)", TakenBy: []string{"R-refund"}}
	settled := DecisionTag{Tag: "M12", Status: "SETTLED"}
	canon.Holds(t, placed.IsWellPlaced, yes("tag-placed", placed)...)
	canon.Holds(t, absent.IsWellPlaced, yes("tag-absent", absent)...)
	canon.Holds(t, malformed.IsWellPlaced, no("tag-malformed", malformed)...)
	canon.Holds(t, twice.IsWellPlaced, no("tag-taken", twice)...)
	canon.Holds(t, settled.IsWellPlaced, no("tag-on-settled", settled)...)
}

func TestAttestationIsGiven(t *testing.T) {
	given := Attestation{Evidence: []string{" ", "re-read with the owner, docs/review.md"}}
	blank, none := Attestation{Evidence: []string{" "}}, Attestation{}
	canon.Holds(t, given.IsGiven, yes("review-evidence", given)...)
	canon.Holds(t, blank.IsGiven, no("review-blank-evidence", blank)...)
	canon.Holds(t, none.IsGiven, no("review-no-evidence", none)...)
}
