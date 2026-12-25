//go:build !unix && !windows

package gate

import "os/exec"

// processTree: no way to name the tree here, only the command itself is killed.
type processTree struct{}

func newProcessTree(*exec.Cmd) *processTree { return &processTree{} }

func (*processTree) started() {}
func (*processTree) kill()    {}
func (*processTree) close()   {}
