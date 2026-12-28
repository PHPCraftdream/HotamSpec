package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestJurisdictionIsInForce(t *testing.T) {
	own := Jurisdiction{FrameworkOnly: true, SelfHosting: true}
	common := Jurisdiction{}
	foreign := Jurisdiction{FrameworkOnly: true}
	canon.Holds(t, own.IsInForce, yes("jurisdiction-framework", own)...)
	canon.Holds(t, common.IsInForce, yes("jurisdiction-common-check", common)...)
	canon.Holds(t, foreign.IsInForce, no("jurisdiction-business-domain", foreign)...)
}

func TestClaimAuthorityIsBinding(t *testing.T) {
	atoms := ClaimAuthority{Atoms: true}
	scenarios := ClaimAuthority{FullDiscipline: true, ScenarioClaims: true}
	disciplined := ClaimAuthority{FullDiscipline: true}
	soft := ClaimAuthority{ScenarioClaims: true}
	canon.Holds(t, atoms.IsBinding, yes("authority-atoms", atoms)...)
	canon.Holds(t, scenarios.IsBinding, yes("authority-scenarios", scenarios)...)
	canon.Holds(t, disciplined.IsBinding, no("authority-discipline-alone", disciplined)...)
	canon.Holds(t, soft.IsBinding, no("authority-without-discipline", soft)...)
}

func TestBodyFitsStatements(t *testing.T) {
	limit := Body{Statements: 5}
	long := Body{Statements: 6}
	canon.Holds(t, limit.FitsStatements, yes("body-five-statements", limit)...)
	canon.Holds(t, long.FitsStatements, no("body-six-statements", long)...)
}

func TestBodyFitsDepth(t *testing.T) {
	limit := Body{Depth: 1}
	nested := Body{Depth: 2}
	canon.Holds(t, limit.FitsDepth, yes("body-one-branch-level", limit)...)
	canon.Holds(t, nested.FitsDepth, no("body-nested-branch", nested)...)
}

func TestCitationHasRunnableCode(t *testing.T) {
	method := Citation{Status: "SETTLED", FullDiscipline: true, Runnable: 1, Types: 1}
	draft := Citation{Status: "DRAFT", FullDiscipline: true, Types: 1}
	soft := Citation{Status: "SETTLED", Types: 1}
	hollow := Citation{Status: "SETTLED", FullDiscipline: true, Types: 1}
	canon.Holds(t, method.HasRunnableCode, yes("citation-with-method", method)...)
	canon.Holds(t, draft.HasRunnableCode, yes("citation-draft", draft)...)
	canon.Holds(t, soft.HasRunnableCode, yes("citation-soft-discipline", soft)...)
	canon.Holds(t, hollow.HasRunnableCode, no("citation-types-only", hollow)...)
}
