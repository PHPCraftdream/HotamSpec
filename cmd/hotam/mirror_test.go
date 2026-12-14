package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var mirrorHashLine = regexp.MustCompile(`pair hash: ([0-9a-f]{64})`)

// Not parallel: captureStdout mutates process-global os.Stdout.
func TestCmdMirror_RecordsReadingAndGoesStaleWhenClaimChanges(t *testing.T) {
	const id = "R-no-hand-edit-graph"
	domainDir := copySelfDomain(t)

	shown := captureStdout(t, func() {
		if err := cmdMirror([]string{"show", id, "--domain", domainDir}); err != nil {
			t.Fatalf("mirror show: %v", err)
		}
	})
	m := mirrorHashLine.FindStringSubmatch(shown)
	if m == nil || !strings.Contains(shown, "IMPLEMENTED_BY") || !strings.Contains(shown, "reading:   NONE") {
		t.Fatalf("show must print the pair, its hash and state NONE, got:\n%s", shown)
	}
	hash := m[1]

	record := func(h, kind string) error {
		return cmdMirror([]string{"record", id, "--domain", domainDir, "--pair-hash", h, "--verdict", "matches",
			"--reviewer-kind", kind, "--reviewer", "tester", "--rationale", "read the pair", "--today", "2026-12-14"})
	}
	if err := record(strings.Repeat("0", 64), "human"); err == nil || !strings.Contains(err.Error(), "changed since it was shown") {
		t.Fatalf("a hash that is not the shown pair must be refused, got %v", err)
	}
	if err := record(hash, "engine"); err == nil {
		t.Fatal("the engine must not be accepted as a reviewer")
	}
	if err := record(hash, "human"); err != nil {
		t.Fatalf("record: %v", err)
	}

	if out := captureStdout(t, func() { _ = cmdMirror([]string{"stale", "--domain", domainDir}) }); !strings.Contains(out, "none stale") {
		t.Fatalf("a fresh reading must not be stale, got:\n%s", out)
	}

	graphPath := filepath.Join(domainDir, "graph.json")
	data, err := os.ReadFile(graphPath)
	if err != nil {
		t.Fatal(err)
	}
	claim := `"claim": "`
	i := strings.Index(string(data), `"id": "`+id+`"`)
	j := strings.Index(string(data)[i:], claim)
	if i < 0 || j < 0 {
		t.Fatalf("could not locate the claim of %s in the copied graph", id)
	}
	at := i + j + len(claim)
	edited := string(data)[:at] + "(edited) " + string(data)[at:]
	if err := os.WriteFile(graphPath, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	if out := captureStdout(t, func() { _ = cmdMirror([]string{"stale", "--domain", domainDir}) }); !strings.Contains(out, id) || !strings.Contains(out, "STALE") {
		t.Fatalf("changing the claim must make the reading STALE, got:\n%s", out)
	}
}
