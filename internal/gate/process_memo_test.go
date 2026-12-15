package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestProcessMemoReusesAnExecutionOnlyWhileItsInputsAreUnchanged proves the
// test-process memo: a second session reuses the first session's verdict
// while the module is unchanged, a changed test file is executed afresh and
// gives its own verdict, and with the memo off every session executes.
// Not parallel: the memo is process-wide.
func TestProcessMemoReusesAnExecutionOnlyWhileItsInputsAreUnchanged(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs real test binaries; skipped in -short")
	}
	t.Cleanup(ForgetRememberedExecutions)
	root := writeModuleFixture(t, "example.com/memo", "model", twoTestImplSrc, twoTestTestSrc)
	run := func(t *testing.T) TestRunResult {
		t.Helper()
		session := NewExecutionSession()
		defer func() {
			if err := session.Close(); err != nil {
				t.Error(err)
			}
		}()
		result := session.RunVerifiedByTest(root, "model/impl_test.go", "TestIsPositive_RejectsZero")
		if result.Err != nil {
			t.Fatalf("infrastructure error: %v", result.Err)
		}
		return result
	}

	RememberExecutionsInThisTestProcess()
	before := ProcessMemoRunCount()
	if first := run(t); !first.Passed {
		t.Fatalf("first run should pass: %+v", first)
	}
	walks := inputWalks.Load()
	if second := run(t); !second.Passed {
		t.Fatalf("remembered run should pass: %+v", second)
	}
	if executed := ProcessMemoRunCount() - before; executed != 1 {
		t.Fatalf("an unchanged module should execute once across two sessions, executed %d times", executed)
	}
	if taken := inputWalks.Load() - walks; taken != 1 {
		t.Fatalf("a remembered request should fingerprint the module once and share it, took %d fingerprints", taken)
	}

	testFile := filepath.Join(root, "model", "impl_test.go")
	broken := strings.Replace(twoTestTestSrc, "if IsPositive(0) {", "if !IsPositive(0) {", 1)
	if err := os.WriteFile(testFile, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	if third := run(t); third.Passed {
		t.Fatalf("a changed test must be executed afresh and fail, got %+v", third)
	}
	if executed := ProcessMemoRunCount() - before; executed != 2 {
		t.Fatalf("a changed module should execute again, executed %d times in all", executed)
	}

	t.Run("a test that counts executions gets real ones", func(t *testing.T) {
		ExecuteAfreshDuring(t)
		held := ProcessMemoRunCount()
		run(t)
		run(t)
		if counted := ProcessMemoRunCount() - held; counted != 0 {
			t.Fatalf("while a test holds fresh execution nothing goes through the memo, counted %d", counted)
		}
	})
	if counted := ProcessMemoRunCount(); run(t).Passed || ProcessMemoRunCount() != counted {
		t.Fatalf("after the hold ends the memo answers again (the broken test still fails, from memory)")
	}

	ForgetRememberedExecutions()
	afterOff := ProcessMemoRunCount()
	run(t)
	run(t)
	if counted := ProcessMemoRunCount() - afterOff; counted != 0 {
		t.Fatalf("with the memo off nothing goes through it, counted %d", counted)
	}
}

// TestProcessMemoRemembersRecordModeRunsByTheirOwnKind: a record-mode run with
// coverage is remembered like any execution, a plain run of the same test is
// not answered by it, each caller gets its own copy of the coverage profile,
// and a changed test is recorded afresh. Not parallel: the memo is
// process-wide.
func TestProcessMemoRemembersRecordModeRunsByTheirOwnKind(t *testing.T) {
	if testing.Short() {
		t.Skip("builds and runs real test binaries; skipped in -short")
	}
	t.Cleanup(ForgetRememberedExecutions)
	root := writeModuleFixture(t, "example.com/memorecord", "model", twoTestImplSrc, twoTestTestSrc)
	const testName = "TestIsPositive_RejectsZero"
	session := func(t *testing.T) *ExecutionSession {
		t.Helper()
		s := NewExecutionSession()
		t.Cleanup(func() {
			if err := s.Close(); err != nil {
				t.Error(err)
			}
		})
		return s
	}
	record := func(t *testing.T) RecordingResult {
		t.Helper()
		result := session(t).RunVerifiedByTestRecording(root, "model/impl_test.go", testName, "model/impl.go")
		if result.Err != nil {
			t.Fatalf("infrastructure error: %v", result.Err)
		}
		return result
	}

	RememberExecutionsInThisTestProcess()
	before := ProcessMemoRunCount()
	first := record(t)
	if !first.Passed || len(first.CoverProfile) == 0 {
		t.Fatalf("first record-mode run should pass with a coverage profile: %+v", first.TestRunResult)
	}
	first.CoverProfile[0] ^= 0xff
	second := record(t)
	if executed := ProcessMemoRunCount() - before; executed != 1 {
		t.Fatalf("an unchanged module should be recorded once across two sessions, executed %d times", executed)
	}
	if !second.Passed || second.CoverProfile[0] == first.CoverProfile[0] {
		t.Fatalf("the remembered run must give each caller its own coverage profile")
	}

	if plain := session(t).RunVerifiedByTest(root, "model/impl_test.go", testName); plain.Err != nil || !plain.Passed {
		t.Fatalf("plain run: %+v", plain)
	}
	if executed := ProcessMemoRunCount() - before; executed != 2 {
		t.Fatalf("a plain run is its own kind and executes, executed %d times in all", executed)
	}

	testFile := filepath.Join(root, "model", "impl_test.go")
	broken := strings.Replace(twoTestTestSrc, "if IsPositive(0) {", "if !IsPositive(0) {", 1)
	if err := os.WriteFile(testFile, []byte(broken), 0o644); err != nil {
		t.Fatal(err)
	}
	if third := record(t); third.Passed {
		t.Fatalf("a changed test must be recorded afresh and fail, got %+v", third.TestRunResult)
	}
	if executed := ProcessMemoRunCount() - before; executed != 3 {
		t.Fatalf("a changed module should be recorded again, executed %d times in all", executed)
	}
}
