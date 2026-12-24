package invariants

import (
	"errors"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
)

func TestVerdictGapDoesNotDropSiblingAtoms(t *testing.T) {
	gap := errors.New(`test "TestTypo" has no terminal verdict`)
	runs := map[string]gate.RecordingResult{"spec/model": {
		TestRunResult: gate.TestRunResult{Err: gap},
		VerdictGaps:   gap,
		TestVerdicts:  []gate.TestVerdict{{Test: "TestHealthy", Verdict: "pass"}},
		Artifacts: []gate.RecordedArtifact{{RawJSON: []byte(
			`{"req_id":"R-x","test":"TestHealthy","title":"","steps":[],"verdict":"pass","mode":"fact"}`)}},
	}}
	if got := recordedAtoms("spec/model/a_test.go", "TestHealthy", runs); len(got) != 1 {
		t.Fatalf("atoms of the healthy sibling = %d, want 1", len(got))
	}
}
