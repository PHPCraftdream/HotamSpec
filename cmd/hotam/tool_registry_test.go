package main

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/methodology"
)

func TestToolRegistryMatchesCommandTable(t *testing.T) {
	t.Parallel()
	dispatched := map[string]bool{}
	for _, c := range commands {
		name := strings.ReplaceAll(c.name, "-", "_")
		if dispatched[name] {
			t.Errorf("command %q is listed twice", c.name)
		}
		dispatched[name] = true
		if !strings.HasPrefix(c.help, "  "+c.name) || !strings.HasSuffix(c.help, "\n") {
			t.Errorf("command %q: help must be its own `hotam -h` block", c.name)
		}
	}
	implemented := map[string]bool{}
	for _, tool := range methodology.Tools.All() {
		if tool.Status != methodology.Implemented {
			continue
		}
		implemented[tool.Command] = true
		if tool.Run == nil {
			t.Errorf("tool %q is Implemented but has no Run wired", tool.Command)
		}
	}
	for name := range dispatched {
		if !implemented[name] {
			t.Errorf("command %q is in main.go's command table but is not an Implemented tool in the registry", name)
		}
	}
	for name := range implemented {
		if !dispatched[name] {
			t.Errorf("tool %q is Implemented but main.go's command table does not list it", name)
		}
	}
}
