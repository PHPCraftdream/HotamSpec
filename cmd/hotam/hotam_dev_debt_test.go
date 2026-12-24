package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/diagnose"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/proposal"
)

// The hotam-dev debt signal is real only for what could be enforced today: the
// blocked_on proposals apply cleanly and leave no P0 enforcement-gradient.
// Applying them again after they are landed changes nothing.
func TestHotamDevHasNoFalseEnforcementDebt(t *testing.T) {
	t.Parallel()
	root := repoRootForTest(t)
	batch, err := loadBatchDir(filepath.Join(root, "proposals", "task102-hotam-dev-blocked-on"))
	if err != nil {
		t.Fatal(err)
	}
	domain := filepath.Join(t.TempDir(), "domains", "hotam-dev")
	if err := os.MkdirAll(domain, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"graph.json", "graph.lock", "manifest.json"} {
		data, err := os.ReadFile(filepath.Join(root, "domains", "hotam-dev", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(domain, name), data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	graphPath := graphPathForDomain(domain)
	if err := proposal.ApplyBatch(graphPath, "2026-12-24", batch, nil, nil); err != nil {
		t.Fatal(err)
	}
	g, err := loader.LoadGraph(graphPath)
	if err != nil {
		t.Fatal(err)
	}
	if signals := diagnose.ReflectUnenforcedSettled(g); len(signals) != 0 {
		t.Fatalf("hotam-dev still reports closeable debt: %s", signals[0].Imperative)
	}
}
