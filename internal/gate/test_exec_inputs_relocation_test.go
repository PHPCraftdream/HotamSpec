package gate

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// The fingerprint of a domain's executable inputs is stamped into every
// evidence case journal. A project checked out at another path (a CI clone, a
// colleague's machine) has byte-identical inputs and must get the byte-identical
// fingerprint; hashing the absolute module path made every such checkout report
// its committed journals as stale.
func TestExecutionInputsFingerprintIsIndependentOfTheCheckoutPath(t *testing.T) {
	build := func(parent string) *ontology.Graph {
		domain := filepath.Join(parent, "proj", "domains", "main")
		spec := filepath.Join(domain, "spec", "model")
		if err := os.MkdirAll(spec, 0o755); err != nil {
			t.Fatal(err)
		}
		files := map[string]string{
			filepath.Join(domain, "spec", "go.mod"): "module main-spec\n\ngo 1.22\n",
			filepath.Join(spec, "model.go"):         "package model\n\nconst Revision = 1\n",
		}
		for path, text := range files {
			if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		return &ontology.Graph{DomainDir: domain}
	}
	first, err := ExecutionInputsFingerprint(build(t.TempDir()))
	if err != nil {
		t.Fatal(err)
	}
	second, err := ExecutionInputsFingerprint(build(filepath.Join(t.TempDir(), "another", "checkout-q")))
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("identical inputs at different paths must fingerprint identically:\n  %s\n  %s", first, second)
	}
	// And the fingerprint still moves when an input really changes.
	changed := build(t.TempDir())
	if err := os.WriteFile(filepath.Join(changed.DomainDir, "spec", "model", "model.go"), []byte("package model\n\nconst Revision = 2\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	third, err := ExecutionInputsFingerprint(changed)
	if err != nil {
		t.Fatal(err)
	}
	if third == first {
		t.Fatal("a changed input file must change the fingerprint")
	}
}
