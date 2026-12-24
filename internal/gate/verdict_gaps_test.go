package gate

import (
	"strings"
	"testing"
)

// One admitted test with no terminal verdict (a typo in verified_by, a build
// tag, a rename) is a defect of THAT test. The healthy sibling in the same
// package must keep its own verdict, and the error must name the culprit
// (AUTHORED-SPEC-CONTRACT §12: a passing test remains visible when a sibling
// fails).
func TestVerdictGapIsAttributedOnlyToTheTestWithoutVerdict(t *testing.T) {
	run := RecordingResult{
		TestRunResult: TestRunResult{Passed: true},
		TestVerdicts:  []TestVerdict{{Test: "TestHealthy", Verdict: "pass"}},
	}
	run = markVerdictGaps(run, []string{"TestHealthy", "TestTypo"})

	if run.Err == nil || run.Passed {
		t.Fatalf("a package with an admitted test lacking a verdict must not read as PASS: %+v", run.TestRunResult)
	}
	if run.VerdictGaps == nil || !strings.Contains(run.VerdictGaps.Error(), "TestTypo") || strings.Contains(run.VerdictGaps.Error(), "TestHealthy") {
		t.Fatalf("the gap must name only the culprit, got %v", run.VerdictGaps)
	}
	if healthy := run.ForTest("TestHealthy"); healthy.Err != nil || !healthy.Passed {
		t.Fatalf("the healthy sibling lost its verdict: %+v", healthy)
	}
	if typo := run.ForTest("TestTypo"); typo.Err == nil || !strings.Contains(typo.Err.Error(), "TestTypo") {
		t.Fatalf("the test without a verdict must carry its own error, got %+v", typo)
	}
}

func TestNoVerdictGapLeavesTheRunUntouched(t *testing.T) {
	run := RecordingResult{
		TestRunResult: TestRunResult{Passed: true},
		TestVerdicts:  []TestVerdict{{Test: "TestA", Verdict: "pass"}, {Test: "TestB", Verdict: "pass"}, {Test: "TestB/sub", Verdict: "pass"}},
	}
	got := markVerdictGaps(run, []string{"TestA", "TestB"})
	if got.Err != nil || got.VerdictGaps != nil || !got.Passed {
		t.Fatalf("complete verdicts must change nothing: %+v", got)
	}
}
