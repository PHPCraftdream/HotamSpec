package loader

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestCRLFCheckoutOfGraphKeepsTheLockAndAllowsWriting(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "graph.json")
	if err := WriteGraph(path, &ontology.Graph{}); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, bytes.ReplaceAll(data, []byte("\n"), []byte("\r\n")), 0o644); err != nil {
		t.Fatal(err)
	}
	if ok, err := VerifyLock(path); err != nil || !ok {
		t.Fatalf("VerifyLock: %v, %v", ok, err)
	}
	g, err := LoadGraph(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteGraph(path, g); err != nil {
		t.Fatalf("write over a CRLF checkout: %v", err)
	}
}
