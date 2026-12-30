package gate

import (
	"testing"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestSlotWaitDoesNotSpendTheExecutionBudget(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	root := writeVerdictFixture(t, `package model

import "testing"

func TestOK(t *testing.T) {}
`)
	// Fill the build cache first, so the budget below pays for the run alone.
	if got := RunAtomTestRecording(root, "model/impl_test.go", "TestOK", "").ForTest("TestOK"); !got.Passed {
		t.Fatalf("first run = %+v, want a pass", got)
	}
	t.Setenv(testExecTimeoutEnv, "5s")
	for range cap(globalExecSlots) {
		globalExecSlots <- struct{}{}
	}
	released := make(chan struct{})
	time.AfterFunc(6*time.Second, func() {
		for range cap(globalExecSlots) {
			<-globalExecSlots
		}
		close(released)
	})
	defer func() { <-released }()

	recorded := make(chan RecordingResult)
	go func() { recorded <- RunVerifiedByTestRecording(root, "model/impl_test.go", "TestOK", "") }()
	atom := RunAtomTestRecording(root, "model/impl_test.go", "TestOK", "")
	if got := atom.ForTest("TestOK"); !got.Passed || got.Err != nil {
		t.Errorf("queued atom run = %+v, want a pass", got)
	}
	if got := <-recorded; !got.Passed || got.Err != nil {
		t.Errorf("queued recording run = %+v, want a pass", got.TestRunResult)
	}
}

// A crash left by one test must not become the verdict of the one running.
func TestCrashIsNotAnotherTestsVerdict(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	root := writeVerdictFixture(t, `package model

import (
	"testing"
	"time"
)

func TestA(t *testing.T) {
	go func() {
		time.Sleep(300 * time.Millisecond)
		panic("left behind by TestA")
	}()
}

func TestB(t *testing.T) { time.Sleep(5 * time.Second) }
`)
	run := RunAtomPackageRecording(root, "model/impl_test.go")
	if got := run.ForTest("TestB"); got.Passed || got.Err == nil {
		t.Errorf("TestB = %+v, want unproven with an error", got)
	}
	if got := run.Verdict("TestB"); got != "" {
		t.Errorf("TestB verdict = %q, want none: it did not finish", got)
	}
}

func TestPanickingTestKeepsItsOwnFailure(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	root := writeVerdictFixture(t, `package model

import "testing"

func TestA(t *testing.T) {}

func TestB(t *testing.T) { t.Run("sub", func(t *testing.T) { panic("own") }) }
`)
	run := RunAtomPackageRecording(root, "model/impl_test.go")
	if got := run.ForTest("TestB"); got.Passed || got.Err != nil {
		t.Errorf("TestB = %+v, want its own failure", got)
	}
	if got := run.ForTest("TestA"); !got.Passed || got.Err != nil {
		t.Errorf("TestA = %+v, want its own pass", got)
	}
}

func TestArtifactSurvivesUnterminatedOutput(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	const modulePath = "example.com/unterminated"
	root := writeRecordingFixture(t, modulePath, "model", scenarioImplSrc, "model", `package model

import (
	"fmt"
	"testing"

	"`+modulePath+`/hotamspec"
)

func TestRequireComplete_Printing(t *testing.T) {
	s := hotamspec.NewScenario(t, "R-printing", "prints without a newline")
	s.Then("an error is returned", RequireComplete(0) != nil)
	fmt.Print("progress...")
}
`)
	run := RunAtomPackageRecording(root, "model/impl_test.go")
	if run.Err != nil || len(run.Artifacts) != 1 {
		t.Fatalf("artifacts = %d, err = %v, want the one recorded scenario", len(run.Artifacts), run.Err)
	}
}

func TestVerdictGapDoesNotDropSiblingOutcomes(t *testing.T) {
	run := markVerdictGaps(RecordingResult{
		TestRunResult: TestRunResult{Passed: true},
		TestVerdicts:  []TestVerdict{{Test: "TestHealthy", Verdict: "pass"}},
	}, []string{"TestHealthy", "TestTypo"})
	req := ontology.Requirement{ID: "R-x"}
	const entry = "model/impl_test.go:TestHealthy"
	if got := atomRecordingOutcome(nil, req, entry, "TestHealthy", run); !got.passed {
		t.Errorf("atom outcome = %+v, want the sibling's own pass", got)
	}
	if got := scenarioRecordingOutcomeFromPackage(&ontology.Graph{}, req, entry, "TestHealthy", run); !got.passed {
		t.Errorf("scenario outcome = %+v, want the sibling's own pass", got)
	}
}
