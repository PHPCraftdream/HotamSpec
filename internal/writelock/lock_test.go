package writelock

import (
	"bufio"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

const holderEnv = "HOTAM_TEST_LOCK_HOLDER"

func TestAcquire_SecondWriterIsRefusedUntilRelease(t *testing.T) {
	t.Parallel()
	domain := filepath.Join(t.TempDir(), "domains", "a")
	release, err := Acquire(domain)
	if err != nil {
		t.Fatal(err)
	}
	if notice := Interrupted(domain); notice != "" {
		t.Errorf("a live writer reads as interrupted: %s", notice)
	}
	// A sibling domain shares the project lock.
	if _, err := Acquire(filepath.Join(filepath.Dir(domain), "b")); !errors.Is(err, ErrBusy) {
		release()
		t.Fatalf("second writer: want ErrBusy, got %v", err)
	}
	release()
	if notice := Interrupted(domain); notice != "" {
		t.Errorf("a finished write reads as interrupted: %s", notice)
	}
	release, err = Acquire(domain)
	if err != nil {
		t.Fatalf("after release: %v", err)
	}
	release()
}

// TestLockHolderProcess is the child of the crash test below.
func TestLockHolderProcess(t *testing.T) {
	dir := os.Getenv(holderEnv)
	if dir == "" {
		return
	}
	if _, err := Acquire(dir); err != nil {
		t.Fatal(err)
	}
	os.Stdout.WriteString("locked\n")
	_, _ = io.ReadAll(os.Stdin) // held until killed
}

func TestAcquire_KilledHolderReleasesTheLock(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	child := exec.Command(os.Args[0], "-test.run=^TestLockHolderProcess$")
	child.Env = append(os.Environ(), holderEnv+"="+dir)
	stdin, err := child.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	defer stdin.Close()
	stdout, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	waited := false
	defer func() {
		if !waited {
			_ = child.Process.Kill()
			_ = child.Wait()
		}
	}()
	line, err := bufio.NewReader(stdout).ReadString('\n')
	if err != nil || line != "locked\n" {
		t.Fatalf("holder: %q, %v", line, err)
	}
	if _, err := Acquire(dir); !errors.Is(err, ErrBusy) {
		t.Fatalf("while the holder lives: want ErrBusy, got %v", err)
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = child.Wait()
	waited = true
	// The killed writer left its mark, and it stays until someone deletes it.
	if Interrupted(dir) == "" {
		t.Fatal("a killed writer left no trace")
	}
	release, err := Acquire(dir)
	if err != nil {
		t.Fatalf("after the holder was killed: %v", err)
	}
	release()
	if Interrupted(dir) == "" {
		t.Error("the next writer erased the trace")
	}
}
