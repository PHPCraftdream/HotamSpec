package gate

import (
	"context"
	"os/exec"
	"testing"
	"time"
)

func TestGoFlagsSetLinkerRespectsTheUsersOwnFlags(t *testing.T) {
	for flags, want := range map[string]bool{"-mod=mod": false, "-ldflags=-X=main.v=1": true} {
		t.Setenv("GOFLAGS", flags)
		if got := goFlagsSetLinker(t.Context(), t.TempDir()); got != want {
			t.Errorf("GOFLAGS=%q: got %v, want %v", flags, got, want)
		}
	}
}

// The question about the flags is asked within the time of the build. Not parallel:
// it replaces goEnv.
func TestGoFlagsAreAskedWithinTheTimeOfTheBuild(t *testing.T) {
	ask := goEnv
	t.Cleanup(func() { goEnv = ask })
	t.Setenv("GOFLAGS", "-tags=hanging")
	goEnv = func(ctx context.Context, _ string) *exec.Cmd {
		child := boundedChild(boundedRoleEnv + "=hang")
		cmd := exec.CommandContext(ctx, child.Path, child.Args[1:]...)
		cmd.Env = child.Env
		return cmd
	}
	ctx, cancel := context.WithTimeout(t.Context(), 500*time.Millisecond)
	defer cancel()
	start := time.Now()
	if !goFlagsSetLinker(ctx, t.TempDir()) {
		t.Error("flags that are not known are left to the user")
	}
	if took := time.Since(start); took > time.Minute {
		t.Errorf("waited %s", took)
	}
	goEnv = ask
	if goFlagsSetLinker(t.Context(), t.TempDir()) {
		t.Error("a question without an answer was remembered as one")
	}
}
