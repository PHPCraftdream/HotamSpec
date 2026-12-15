package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// A domain that has been run under discipline "full" cannot go back: the lock
// remembers it. Before this guard `sync-domain` previewed "clear", wrote the
// graph and the docs, found the broken ratchet afterwards and rolled back
// into a tree that no longer matched what it started from.
func TestSyncDomain_ADowngradedDisciplineIsRefusedBeforeAnythingIsWritten(t *testing.T) {
	if testing.Short() {
		t.Skip("external e2e: builds a real binary and runs go test + several hotam subprocesses; skipped in -short")
	}
	t.Parallel()
	files := corpusSpecFiles(t, filepath.Join(corpusRoot, "library", "spec"))
	foreignLibraryModel := files["model/library.go"]
	h := newForeignProject(t, "library", `"conformance": {"rule_cases": true}`, files)
	h.land()

	manifest := h.domain + "/manifest.json"
	raw, err := os.ReadFile(manifest)
	if err != nil {
		t.Fatal(err)
	}
	downgraded := strings.Replace(string(raw), "{", `{"discipline": "soft",`, 1)
	if err := os.WriteFile(manifest, []byte(downgraded), 0o644); err != nil {
		t.Fatal(err)
	}
	edited := strings.Replace(foreignLibraryModel, "// Late fee in cents\n", "// Late fee in cents, per day late\n", 1)
	if err := os.WriteFile(h.file("model/library.go"), []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	before := treeDigest(t, h.proj)

	dry, err := h.runIn(h.proj, h.bin, "sync-domain", "--domain", h.domain)
	if err != nil {
		t.Fatalf("a dry run reports, it does not fail: %v\n%s", err, dry)
	}
	if !strings.Contains(dry, "[10 ratchets] BLOCKED") || !strings.Contains(dry, "check_discipline_ratchet") {
		t.Fatalf("the preview must show the broken one-way door:\n%s", dry)
	}
	hash := regexp.MustCompile(`diff-hash: ([0-9a-f]{64})`).FindStringSubmatch(dry)
	if hash == nil {
		t.Fatalf("no diff-hash:\n%s", dry)
	}
	out, err := h.runIn(h.proj, h.bin, "sync-domain", "--domain", h.domain, "--today", "2026-12-14", "--confirm-hash", hash[1])
	if err == nil || !strings.Contains(out+err.Error(), "nothing changed") {
		t.Fatalf("the write must be refused up front: %v\n%s", err, out)
	}
	after := treeDigest(t, h.proj)
	for path, digest := range before {
		if after[path] != digest {
			t.Errorf("a refused sync changed %s", path)
		}
	}
	for path := range after {
		if _, ok := before[path]; !ok {
			t.Errorf("a refused sync created %s", path)
		}
	}
}
