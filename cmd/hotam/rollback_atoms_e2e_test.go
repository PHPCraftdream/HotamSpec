package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestExternal_RollbackWhenNewCodeNoLongerRenders is the atoms-profile
// rollback on a real consumer domain: an atom is renamed in code but not
// synced, so the old state cannot be rendered again. A land that fails at
// regeneration must still put every file back byte for byte.
func TestExternal_RollbackWhenNewCodeNoLongerRenders(t *testing.T) {
	if testing.Short() {
		t.Skip("external e2e: builds a real binary and runs a consumer project; skipped in -short")
	}
	t.Parallel()
	dir := filepath.Join(corpusRoot, "parcels")
	raw, err := os.ReadFile(filepath.Join(dir, "corpus.json"))
	if err != nil {
		t.Fatal(err)
	}
	var c corpusCase
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatal(err)
	}
	h := newForeignProject(t, "parcels", "", corpusSpecFiles(t, filepath.Join(dir, "spec")))
	mergeCorpusManifest(t, filepath.Join(h.domain, "manifest.json"), c.Manifest)
	h.land()

	for _, rel := range []string{"model/parcel.go", "model/parcel_test.go"} {
		src, err := os.ReadFile(h.file(rel))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(src), "TooHeavy") {
			t.Fatalf("%s no longer names TooHeavy", rel)
		}
		if err := os.WriteFile(h.file(rel), []byte(strings.ReplaceAll(string(src), "TooHeavy", "TooBig")), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	proposalPath := filepath.Join(t.TempDir(), "stakeholder.json")
	if err := os.WriteFile(proposalPath, []byte(`{"kind":"Stakeholder","id":"courier","name":"Courier","domain":"parcels","why":"rollback coverage"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	before := treeDigest(t, h.proj)

	out, err := h.runIn(h.proj, h.bin, "land", proposalPath, "--domain", h.domain, "--today", "2026-12-15")
	if err == nil || !strings.Contains(out, "doc regeneration failed") || !strings.Contains(out, "rolled back to pre-land state:") {
		t.Fatalf("want a land rolled back at regeneration: %v\n%s", err, out)
	}
	if after := treeDigest(t, h.proj); !maps.Equal(before, after) {
		for path, sum := range after {
			if before[path] != sum {
				t.Errorf("changed or left behind: %s", path)
			}
		}
		for path := range before {
			if _, ok := after[path]; !ok {
				t.Errorf("not restored: %s", path)
			}
		}
	}
}
