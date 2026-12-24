package gate

import (
	"errors"
	"os/exec"
	"time"
)

// processWaitDelay bounds how long a killed or finished process may keep its
// output pipes open through a child it left behind.
var processWaitDelay = 10 * time.Second

// RunBounded is cmd.Run that cannot block on a leftover child. A process that
// itself succeeded stays successful.
func RunBounded(cmd *exec.Cmd) error {
	cmd.WaitDelay = processWaitDelay
	err := cmd.Run()
	if errors.Is(err, exec.ErrWaitDelay) {
		return nil
	}
	return err
}
