package gate

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

const boundedRoleEnv = "HOTAM_TEST_BOUNDED_ROLE"

// boundedChild is this test binary re-executed: "parent" leaves a child
// holding its stdout; "stuck-parent" does the same and hangs too; "hang" never
// returns by itself.
func boundedChild(args ...string) *exec.Cmd {
	cmd := exec.Command(os.Args[0], "-test.run=^TestRunBoundedChild$")
	cmd.Env = append(os.Environ(), args...)
	return cmd
}

func TestRunBoundedChild(t *testing.T) {
	switch os.Getenv(boundedRoleEnv) {
	case "parent", "stuck-parent":
		child := boundedChild(boundedRoleEnv + "=hang")
		child.Stdout = os.Stdout
		if err := child.Start(); err != nil {
			t.Fatal(err)
		}
		fmt.Printf("child=%d\n", child.Process.Pid)
		if os.Getenv(boundedRoleEnv) == "stuck-parent" {
			time.Sleep(2 * time.Minute)
		}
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

// The child holds the write end of a pipe, so the read end reaches EOF exactly
// when the child is gone.
func TestRunBoundedLeavesNoChildRunning(t *testing.T) {
	for role, wantErr := range map[string]bool{"parent": false, "stuck-parent": true} {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestRunBoundedChild$")
		cmd.Env = append(os.Environ(), boundedRoleEnv+"="+role)
		cmd.Stdout = w
		err = RunBounded(cmd)
		cancel()
		_ = w.Close()
		if (err != nil) != wantErr {
			t.Errorf("%s: err = %v, want an error: %v", role, err, wantErr)
		}
		out := make(chan string, 1)
		go func() {
			data, _ := io.ReadAll(r)
			out <- string(data)
		}()
		select {
		case text := <-out:
			if !strings.Contains(text, "child=") {
				t.Errorf("%s: no child was started: %q", role, text)
			}
		case <-time.After(30 * time.Second):
			t.Errorf("%s: a child outlived the command", role)
		}
		_ = r.Close()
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
	recorded := make(chan RecordingResult)
	go func() { recorded <- RunVerifiedByTestRecording(root, "model/impl_test.go", "TestOK", "") }()
	for name, run := range map[string]RecordingResult{
		"atom":      RunAtomPackageRecording(root, "model/impl_test.go"),
		"recording": <-recorded,
	} {
		got := run.ForTest("TestOK")
		if got.Passed || got.Err == nil || !strings.Contains(got.Err.Error(), "did not finish") {
			t.Errorf("%s run = %+v, want an execution-limit error", name, got)
		}
	}
}
