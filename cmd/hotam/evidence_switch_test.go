package main

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
)

// The setting decides, not the pages an earlier run left on disk.
func TestEvidencePagesFollowTheSetting(t *testing.T) {
	if testing.Short() {
		t.Skip("generates a consumer's documents several times; skipped in -short")
	}
	t.Parallel()
	w := newConsumerWay(t, bothWaysSettings())
	if err := w.confirm(t, extractDiffHash(t, w.show(t))); err != nil {
		t.Fatal(err)
	}
	gen := filepath.Join(w.domainDir, "docs", "gen")
	notes := map[string]string{"evidence/cases/notes.md": "# Written by the author\n", "EVIDENCE.es.md": "# Notas del autor\n"}
	for name, text := range notes {
		if err := os.WriteFile(filepath.Join(gen, filepath.FromSlash(name)), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	set := func(value string) {
		mergeCorpusManifest(t, filepath.Join(w.domainDir, "manifest.json"), map[string]json.RawMessage{
			"conformance": json.RawMessage(`{"rule_cases": true` + value + `}`),
		})
	}
	generate := func() map[string][]byte {
		t.Helper()
		if _, _, err := genSpec(w.domainDir, resolveClaudeMDPath(w.domainDir, ""), bothWaysToday, "", true); err != nil {
			t.Fatal(err)
		}
		return listFilesWithBytes(t, gen)
	}
	pages := func(files map[string][]byte) []string {
		var names []string
		for name := range files {
			_, authored := notes[name]
			if !authored && (strings.HasPrefix(name, "evidence") || strings.HasPrefix(name, "EVIDENCE") || strings.HasPrefix(name, "FINDINGS")) {
				names = append(names, name)
			}
		}
		slices.Sort(names)
		return names
	}
	clean := func(when string) {
		t.Helper()
		violations, err := allViolationsIn(nil, w.domainDir, bothWaysToday)
		if err != nil {
			t.Fatal(err)
		}
		for _, v := range violations {
			t.Errorf("%s: %s %s: %s", when, v.Check, v.ID, v.Message)
		}
	}

	on := generate()
	if len(pages(on)) < 8 {
		t.Fatalf("a domain with rule cases publishes evidence, got %v", pages(on))
	}
	set(`, "evidence_pages": false`)
	if violations, err := allViolationsIn(nil, w.domainDir, bothWaysToday); err != nil || !slices.ContainsFunc(violations, isObsoletePage) {
		t.Errorf("pages left after the switch must be reported until gen-spec runs: %v %v", violations, err)
	}
	for range 2 {
		off := generate()
		if left := pages(off); len(left) != 0 {
			t.Fatalf("switched off, gen-spec still leaves %v", left)
		}
		for name, text := range notes {
			if string(off[name]) != text {
				t.Errorf("the author's %s was changed: %q", name, off[name])
			}
		}
		if page := string(off["spec/ru/model.md"]); page == "" || strings.Contains(page, "evidence/") {
			t.Errorf("a rule page links to evidence that is not published:\n%s", page)
		}
	}
	clean("switched off")
	if err := cmdEvidence([]string{"--domain", w.domainDir, "--write"}); err == nil || !strings.Contains(err.Error(), "evidence_pages") {
		t.Errorf("--write must say that the pages are switched off, got: %v", err)
	}

	set(`, "evidence_pages": true`)
	orphan := "evidence/cases/" + strings.Repeat("0", 64) + ".md" // a page of a case that is gone
	if err := os.WriteFile(filepath.Join(gen, filepath.FromSlash(orphan)), on[pages(on)[0]], 0o644); err != nil {
		t.Fatal(err)
	}
	again := generate()
	if !reflect.DeepEqual(pages(again), pages(on)) {
		t.Errorf("switched on again: %v, want %v", pages(again), slices.Sorted(maps.Keys(on)))
	}
	clean("switched on again")
}

func isObsoletePage(v invariants.Violation) bool {
	return v.Check == "check_language_outputs_current" && strings.Contains(v.Message, "obsolete")
}
