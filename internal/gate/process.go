package gate

import (
	"errors"
	"os/exec"
	"time"
)

// processWaitDelay bounds how long a killed or finished process may keep its
// output pipes open through a child it left behind.
var processWaitDelay = 10 * time.Second

// RunBounded is cmd.Run that neither blocks on a leftover child nor leaves one
// running: when it returns, the whole process tree is gone. A process that
// itself succeeded stays successful.
func RunBounded(cmd *exec.Cmd) error {
	cmd.WaitDelay = processWaitDelay
	tree := newProcessTree(cmd)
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
	tree.started()
	err := cmd.Wait()
	tree.kill()
	tree.close()
	if errors.Is(err, exec.ErrWaitDelay) {
		return nil
	}
	return err
}
