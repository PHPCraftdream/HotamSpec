package selfspec

import "testing"

const requirementStateSkippedTestSrc = `package model

import "testing"

func TestBrdPackage_SignOff_Skipped(t *testing.T) { t.Skip("not ready") }
`

// PROVEN needs every verified_by test to have run and passed itself.
func TestRequirementState_UnverifiedWithoutTheTestsOwnPass(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	root := writeClaimDeriveFixtureModule(t, map[string]string{
		"impl_test.go": claimDeriveFixturePlainTestSrc,
		"skip_test.go": requirementStateSkippedTestSrc,
	})
	const (
		passing = "model/impl_test.go:TestBrdPackage_SignOff_Plain"
		renamed = "model/impl_test.go:TestBrdPackage_SignOff_RenamedAway"
		skipped = "model/skip_test.go:TestBrdPackage_SignOff_Skipped"
	)
	for name, verifiedBy := range map[string][]string{
		"renamed":           {renamed},
		"skipped":           {skipped},
		"one of two absent": {passing, renamed},
		"one of two skips":  {passing, skipped},
		"one malformed":     {passing, "not-a-reference"},
	} {
		r := requirementStateFixtureReq("R-state-verdict", "some claim", verifiedBy)
		if got := RequirementState(r, root, false, nil); got != "UNVERIFIED" {
			t.Errorf("%s: RequirementState = %q, want UNVERIFIED", name, got)
		}
	}
}
