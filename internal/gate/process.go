package gate

import (
	"errors"
	"os/exec"
	"time"
)

// processWaitDelay bounds how long a killed or finished process may keep its
// output pipes open through a child it left behind.
var processWaitDelay = 10 * time.Second

// RunBounded is cmd.Run that does not block on a leftover child and ends those within
// its reach: every descendant on Windows (a job object), the process group of the
// command on Unix, where a child that made a group of its own lives on, and the command
// alone elsewhere. A process that itself succeeded stays successful.
func RunBounded(cmd *exec.Cmd) error {
	cmd.WaitDelay = processWaitDelay
	tree, err := newProcessTree(cmd)
	if err != nil {
		return err
	}
	if cmd.Cancel != nil {
		cmd.Cancel = func() error {
			tree.kill()
			return cmd.Process.Kill()
		}
	}
	if err := cmd.Start(); err != nil {
		tree.close()
		return err
	}
	if err := tree.started(); err != nil {
		// Nothing of it ran, or it runs out of our reach: end it.
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
		tree.close()
		return err
	}
	err = cmd.Wait()
	tree.kill()
	tree.close()
	if errors.Is(err, exec.ErrWaitDelay) {
		return nil
	}
	return err
}
