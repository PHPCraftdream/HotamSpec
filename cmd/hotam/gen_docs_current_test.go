package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"testing"

	hotamspec "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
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
		violations, err := allViolationsIn(nil, domainDir, "2026-10-05")
		if err != nil {
			t.Fatalf("allViolationsIn: %v", err)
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
		case "live-state.md", "AGENT-CONTEXT.md":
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

// TestGenDocsCurrent_HandEditAndStaleDocumentAreReported enforces R-drift-structurally-impossible.
func TestGenDocsCurrent_HandEditAndStaleDocumentAreReported(t *testing.T) {
	t.Parallel()
	s := hotamspec.NewScenario(t, "R-drift-structurally-impossible",
		"A hand-edited or outdated document is reported until it is generated again")
	s.In("ru", "О документе, исправленном руками или устаревшем, сообщается, пока его не создадут заново")
	_, domainDir := initDomainUnderRoot(t, "shop", "2026-07-12")
	seedMinimalRequirement(t, domainDir, "shop", "2026-07-12")
	reqPath := filepath.Join(domainDir, "docs", "gen", "REQUIREMENTS.md")
	regenerate := func() {
		if _, _, err := genSpec(domainDir, "", "2026-07-12", "", false); err != nil {
			t.Fatalf("genSpec: %v", err)
		}
	}
	// reported counts the stale documents and says whether the list is among them.
	reported := func() (int, bool) {
		g, err := loadDomainGraph(domainDir)
		if err != nil {
			t.Fatalf("load graph: %v", err)
		}
		violations := checkGenDocsCurrent(g)
		list := false
		for _, v := range violations {
			list = list || filepath.Base(v.ID) == "REQUIREMENTS.md"
		}
		return len(violations), list
	}
	regenerate()
	original, err := os.ReadFile(reqPath)
	if err != nil {
		t.Fatalf("read requirements list: %v", err)
	}
	s.Given("a small domain with one accepted requirement and freshly generated documents")
	s.In("ru", "небольшой домен с одним утверждённым требованием и только что созданными документами")

	count, _ := reported()
	s.When("the documents are compared with the graph")
	s.In("ru", "документы сравнивают с графом")
	s.Then("nothing is reported", count == 0)
	s.In("ru", "ни о чём не сообщается")

	if err := os.WriteFile(reqPath, append(append([]byte{}, original...), "typed by hand\n"...), 0o644); err != nil {
		t.Fatalf("edit requirements list: %v", err)
	}
	s.When("a person adds a line to the requirements list by hand")
	s.In("ru", "человек дописывает строку в список требований руками")
	_, list := reported()
	s.Then("the requirements list is reported as not current", list)
	s.In("ru", "о списке требований сообщается, что он не текущий")

	regenerate()
	s.When("the documents are generated again")
	s.In("ru", "документы создают заново")
	count, _ = reported()
	s.Then("nothing is reported", count == 0)
	s.In("ru", "ни о чём не сообщается")
	restored, err := os.ReadFile(reqPath)
	s.Then("the hand-written line is gone", err == nil && bytes.Equal(restored, original))
	s.In("ru", "написанной руками строки больше нет")

	seedPlaceholderRequirement(t, domainDir, "2026-07-12", "R-second")
	s.When("a second requirement enters the graph and the documents are not generated")
	s.In("ru", "в граф приходит второе требование, а документы не создают")
	_, list = reported()
	s.Then("the outdated requirements list is reported", list)
	s.In("ru", "сообщается об устаревшем списке требований")

	regenerate()
	s.When("the documents are generated again")
	s.In("ru", "документы создают заново")
	count, _ = reported()
	s.Then("nothing is reported", count == 0)
	s.In("ru", "ни о чём не сообщается")
}
