package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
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

// framework/ is shared: a sibling domain in another language overwrites it, and
// that must not read as this domain's stale documents.
func TestGenDocsCurrentLeavesFrameworkToASiblingLanguage(t *testing.T) {
	root, domainDir, crystalPath, _ := p3_12Fixture(t, "framework-owner")
	if _, _, err := genSpec(domainDir, crystalPath, "2026-10-05", "full", false); err != nil {
		t.Fatalf("genSpec: %v", err)
	}
	glossary := filepath.Join(root, "framework", "GLOSSARY.md")
	content, err := os.ReadFile(glossary)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(glossary, append(content, "written by the sibling\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
	stale := func() bool {
		violations, err := allViolationsAsOf(domainDir, "2026-10-05")
		if err != nil {
			t.Fatal(err)
		}
		return slices.ContainsFunc(violations, func(v invariants.Violation) bool {
			return v.Check == genDocsCurrentCheck && filepath.Clean(v.ID) == filepath.Clean(glossary)
		})
	}
	for _, tc := range []struct {
		manifest string
		want     bool
	}{
		{`{"gen_profile":"full","languages":["en"]}`, true},
		{`{"gen_profile":"consumer","languages":["ru"]}`, true},
		{`{"gen_profile":"full","languages":["ru"]}`, false},
	} {
		if err := writeFileMkdir(filepath.Join(root, "domains", "sibling", "manifest.json"), []byte(tc.manifest)); err != nil {
			t.Fatal(err)
		}
		if got := stale(); got != tc.want {
			t.Errorf("sibling %s: glossary reported stale = %v, want %v", tc.manifest, got, tc.want)
		}
	}
}
