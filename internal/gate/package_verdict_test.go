package gate

import (
	"os"
	"path/filepath"
	"testing"
)

func writeVerdictFixture(t *testing.T, src string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "model"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"go.mod":             "module example.com/verdictmod\n\ngo 1.21\n",
		"model/impl_test.go": src,
	} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(name)), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

// A red `go test` with no failing test (TestMain) must not read as PASS.
func TestPackageExitFailureIsNotAPass(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	root := writeVerdictFixture(t, `package model

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	m.Run()
	os.Exit(3)
}

func TestOK(t *testing.T) {}
`)
	if got := RunVerifiedByTest(root, "model/impl_test.go", "TestOK"); got.Passed || got.Err == nil {
		t.Errorf("verified_by run = %+v, want an error", got)
	}
	if got := RunVerifiedByTestRecording(root, "model/impl_test.go", "TestOK", ""); got.Passed || got.Err == nil {
		t.Errorf("recording run = %+v, want an error", got.TestRunResult)
	}
}

func TestFailingSiblingKeepsPassingVerdict(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	root := writeVerdictFixture(t, `package model

import "testing"

func TestBad(t *testing.T) { t.Fatal("red") }

func TestOK(t *testing.T) {}
`)
	run := RunAtomPackageRecording(root, "model/impl_test.go")
	if got := run.ForTest("TestOK"); !got.Passed || got.Err != nil {
		t.Errorf("TestOK = %+v, want its own pass", got)
	}
	if got := run.ForTest("TestBad"); got.Passed || got.Err != nil {
		t.Errorf("TestBad = %+v, want its own failure", got)
	}
}

// A recorded run that executed nothing is not a PASS.
func TestRecordingWithoutOwnPassIsNotPassed(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	root := writeVerdictFixture(t, `package model

import "testing"

func TestSkipped(t *testing.T) { t.Skip("not ready") }
`)
	for _, name := range []string{"TestAbsent", "TestSkipped"} {
		if got := RunVerifiedByTestRecording(root, "model/impl_test.go", name, ""); got.Passed {
			t.Errorf("%s: recording run = %+v, want not passed", name, got.TestRunResult)
		}
	}
}

func TestPassingSubtestDoesNotProveItsParent(t *testing.T) {
	run := RecordingResult{TestVerdicts: []TestVerdict{{Test: "TestA/sub", Verdict: "pass"}}}
	if got := run.ForTest("TestA"); got.Passed || got.Err == nil {
		t.Fatalf("TestA = %+v, want no verdict", got)
	}
}
