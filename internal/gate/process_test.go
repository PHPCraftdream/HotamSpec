package gate

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

const boundedRoleEnv = "HOTAM_TEST_BOUNDED_ROLE"

// boundedChild is this test binary re-executed: "parent" leaves a child
// holding its stdout; "hang" never returns by itself.
func boundedChild(args ...string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], "-test.run=^TestRunBoundedChild$")
	cmd.Env = append(os.Environ(), args...)
	return cmd
}

func TestRunBoundedChild(t *testing.T) {
	switch os.Getenv(boundedRoleEnv) {
	case "parent":
		child := boundedChild(boundedRoleEnv + "=hang")
		child.Stdout = os.Stdout
		if err := child.Start(); err != nil {
			t.Fatal(err)
		}
		fmt.Printf("child=%d\n", child.Process.Pid)
	case "hang":
		time.Sleep(2 * time.Minute)
	}
}

func TestRunBoundedReturnsDespiteALeftoverChild(t *testing.T) {
	previous := processWaitDelay
	processWaitDelay = time.Second
	t.Cleanup(func() { processWaitDelay = previous })

	cmd := boundedChild(boundedRoleEnv + "=parent")
	var out bytes.Buffer
	cmd.Stdout = &out
	start := time.Now()
	err := RunBounded(cmd)
	elapsed := time.Since(start)
	for _, line := range strings.Split(out.String(), "\n") {
		if pid, ok := strings.CutPrefix(strings.TrimSpace(line), "child="); ok {
			if n, convErr := strconv.Atoi(pid); convErr == nil {
				if child, findErr := os.FindProcess(n); findErr == nil {
					_ = child.Kill()
				}
			}
		}
	}
	if err != nil || elapsed > time.Minute {
		t.Fatalf("err = %v after %s, output %q", err, elapsed, out.String())
	}
}

func TestRunBoundedReportsAKilledProcess(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestRunBoundedChild$")
	cmd.Env = append(os.Environ(), boundedRoleEnv+"=hang")
	if err := RunBounded(cmd); err == nil {
		t.Fatal("a killed process must be an error")
	}
}

func TestHangingTestMainEndsWithTheExecutionLimit(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	root := writeVerdictFixture(t, `package model

import (
	"testing"
	"time"
)

func TestMain(m *testing.M) { time.Sleep(10 * time.Minute) }

func TestOK(t *testing.T) {}
`)
	t.Setenv(testExecTimeoutEnv, "3s")
	for name, run := range map[string]RecordingResult{
		"atom":      RunAtomPackageRecording(root, "model/impl_test.go"),
		"recording": RunVerifiedByTestRecording(root, "model/impl_test.go", "TestOK", ""),
	} {
		got := run.ForTest("TestOK")
		if got.Passed || got.Err == nil || !strings.Contains(got.Err.Error(), "did not finish") {
			t.Errorf("%s run = %+v, want an execution-limit error", name, got)
		}
	}
}
