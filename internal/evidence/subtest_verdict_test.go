package evidence

import "testing"

func TestPassingSubtestDoesNotPromoteParentWithoutVerdict(t *testing.T) {
	result := RequirementResult{Tests: []TestEvidence{{Reference: "model/a_test.go:TestA", Verdict: VerdictUnverified}}}
	appendAtomTest(&result, ArtifactEvidence{Test: "model/a_test.go:TestA/sub", Verdict: VerdictPass})
	if got := result.Tests[0].Verdict; got != VerdictUnverified {
		t.Fatalf("parent verdict = %q, want %q", got, VerdictUnverified)
	}
}
