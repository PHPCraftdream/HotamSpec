package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// Every file gen-spec writes is judged by a freshness check, and the document
// check reports exactly the written files no narrower check owns.
func TestFreshnessChecksSeeTheFilesGenSpecWrites(t *testing.T) {
	_, domainDir, crystalPath, _ := p3_12Fixture(t, "one-builder-paths")
	written, _, err := genSpec(domainDir, crystalPath, "2026-10-05", "full", false)
	if err != nil {
		t.Fatalf("genSpec: %v", err)
	}
	ids := func(check string) []string {
		violations, err := allViolationsAsOf(domainDir, "2026-10-05")
		if err != nil {
			t.Fatalf("allViolationsAsOf: %v", err)
		}
		var out []string
		for _, v := range violations {
			if v.Check == check {
				out = append(out, filepath.Clean(v.ID))
			}
		}
		slices.Sort(out)
		return out
	}
	if got := ids(genDocsCurrentCheck); len(got) != 0 {
		t.Fatalf("fresh tree reported stale: %v", got)
	}

	var documents []string
	for _, path := range written {
		content, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		switch filepath.Base(path) {
		case "CLAUDE.md", "AGENTS.md", "GEMINI.md":
			// Above the notes marker, where the crystal check compares.
			content = append([]byte("edited\n"), content...)
		case "live-state.md", "AGENT-CONTEXT.md", "ENGINE-VERSION.md":
			content = append(content, "edited\n"...)
		default:
			content = append(content, "edited\n"...)
			documents = append(documents, filepath.Clean(path))
		}
		if err := os.WriteFile(path, content, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	slices.Sort(documents)
	documents = slices.Compact(documents)

	if got := ids(genDocsCurrentCheck); !slices.Equal(got, documents) {
		t.Errorf("%s reported\n%v\nwant\n%v", genDocsCurrentCheck, got, documents)
	}
	for _, check := range []string{"check_domain_claude_md_current", "check_live_state_md_current", "check_agent_context_md_current"} {
		want := 1
		if check == "check_domain_claude_md_current" {
			want = 3 // CLAUDE.md, AGENTS.md, GEMINI.md
		}
		if got := ids(check); len(got) != want {
			t.Errorf("%s reported %d edited file(s), want %d", check, len(got), want)
		}
	}
}
