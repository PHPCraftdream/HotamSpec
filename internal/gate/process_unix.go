//go:build unix

package gate

import (
	"os"
	"os/exec"
	"os/signal"
	"syscall"
)

// processTree is the process group led by the command.
type processTree struct {
	cmd     *exec.Cmd
	signals chan os.Signal
	done    chan struct{}
}

func newProcessTree(cmd *exec.Cmd) (*processTree, error) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.Setpgid = true
	t := &processTree{cmd: cmd, signals: make(chan os.Signal, 1), done: make(chan struct{})}
	signal.Notify(t.signals, os.Interrupt, syscall.SIGTERM)
	return t, nil
}

// started passes on Ctrl+C: the terminal no longer reaches the command, which
// is in a group of its own.
func (t *processTree) started() error {
	pid := t.cmd.Process.Pid
	go func() {
		select {
		case s := <-t.signals:
			signal.Stop(t.signals)
			_ = syscall.Kill(-pid, syscall.SIGKILL)
			_ = syscall.Kill(os.Getpid(), s.(syscall.Signal))
		case <-t.done:
		}
	}()
	return nil
}

func (t *processTree) kill() {
	_ = syscall.Kill(-t.cmd.Process.Pid, syscall.SIGKILL)
}

func (t *processTree) close() {
	signal.Stop(t.signals)
	close(t.done)
}
