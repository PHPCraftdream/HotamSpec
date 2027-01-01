package gaps

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
)

// Two blocks on one line are two: the one nobody ran is shown.
func TestZeroLinesTellsBlocksOfOneLineApart(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for name, text := range map[string]string{
		"go.mod": "module m\n",
		"a.go":   "package m\n\ntype A struct{ x bool }\n\nfunc (a A) N() int { if a.x { return 1 }; return 0 }\n",
	} {
		if err := os.WriteFile(filepath.Join(root, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	pkg, err := gate.LoadPackageFuncs(root, root)
	if err != nil {
		t.Fatal(err)
	}
	pf := pkg.Lookup("A.N")
	first := gate.ParseCoverProfile([]byte("mode: set\nm/a.go:5.21,5.28 1 1\nm/a.go:5.29,5.41 1 1\nm/a.go:5.43,5.51 1 0\n"))
	second := gate.ParseCoverProfile([]byte("mode: set\nm/a.go:5.21,5.28 1 1\nm/a.go:5.29,5.41 1 0\nm/a.go:5.43,5.51 1 1\n"))
	for want, runs := range map[int][]*runOutcome{1: {{blocks: first}}, 0: {{blocks: first}, {blocks: second}}} {
		lines, err := zeroLines(root, pkg, pf, runs)
		if err != nil || len(lines) != want {
			t.Errorf("%d runs: %v (%v), want %d line(s)", len(runs), lines, err, want)
		}
	}
}
