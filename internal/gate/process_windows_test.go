package gate

import (
	"bytes"
	"errors"
	"strings"
	"syscall"
	"testing"
)

// A process that cannot be taken charge of is ended before it runs: its children
// could not be. Not parallel: it replaces assignToJob.
func TestRunBoundedRunsNothingOutsideItsJob(t *testing.T) {
	refused, assign := errors.New("refused"), assignToJob
	assignToJob = func(syscall.Handle, syscall.Handle) error { return refused }
	cmd := boundedChild(boundedRoleEnv + "=parent")
	var out bytes.Buffer
	cmd.Stdout = &out
	err := RunBounded(cmd)
	assignToJob = assign
	if !errors.Is(err, refused) || out.Len() != 0 {
		t.Errorf("err = %v, output %q; want the refusal and nothing run", err, out.String())
	}
	cmd = boundedChild(boundedRoleEnv + "=")
	cmd.Stdout = &out
	if err := RunBounded(cmd); err != nil || !strings.Contains(out.String(), "PASS") {
		t.Errorf("a process in its job runs to the end: %v, %q", err, out.String())
	}
}
