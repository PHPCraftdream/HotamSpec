package invariants_test

import (
	"fmt"
	"os"
	"runtime/debug"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
)

func TestMain(m *testing.M) {
	gate.RememberExecutionsInThisTestProcess()
	debug.SetGCPercent(gate.TestProcessGCPercent)
	code := m.Run()
	if err := gate.CloseExecutionSessions(); err != nil {
		fmt.Fprintf(os.Stderr, "compile-cache cleanup: %v\n", err)
		if code == 0 {
			code = 1
		}
	}
	os.Exit(code)
}
