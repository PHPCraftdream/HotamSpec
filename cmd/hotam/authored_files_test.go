package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/docbundle"
	"github.com/PHPCraftdream/HotamSpec/internal/generator"
	"github.com/PHPCraftdream/HotamSpec/internal/paths"
)

const authoredText = "# my own instructions\n"

func writeTestFile(t *testing.T, path, content string) {
	t.Helper()
	if err := writeFileMkdir(path, []byte(content)); err != nil {
		t.Fatal(err)
	}
}

func assertFileContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil || string(got) != want {
		t.Errorf("%s = %q (err %v), want %q", path, got, err, want)
	}
}

func assertAbsent(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("%s must not exist (stat err %v)", path, err)
	}
}

func TestGenSpec_EachCrystalKeepsItsOwnNotes(t *testing.T) {
	t.Parallel()
	root, domainDir := initDomainUnderRoot(t, "d", "2026-07-13")
	claude := filepath.Join(root, "CLAUDE.md")
	if _, _, err := genSpec(domainDir, claude, "2026-07-13", "", false); err != nil {
		t.Fatal(err)
	}
	notes := map[string]string{"CLAUDE.md": "claude notes\n", "AGENTS.md": "agents notes\n", "GEMINI.md": "gemini notes\r\n"}
	for name, note := range notes {
		path := filepath.Join(root, name)
		generated, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		content := string(generated) + note
		if name == "GEMINI.md" {
			content = strings.ReplaceAll(string(generated), "\n", "\r\n") + note
		}
		writeTestFile(t, path, content)
	}
	if _, _, err := genSpec(domainDir, claude, "2026-07-13", "", false); err != nil {
		t.Fatal(err)
	}
	for name, note := range notes {
		got, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		if _, tail, _ := generator.SplitAtDurableNotesMarker(string(got)); tail != note {
			t.Errorf("%s notes = %q, want %q", name, tail, note)
		}
	}
}

func TestInitProject_RefusesHandWrittenCrystalBeforeWriting(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"CLAUDE.md", "AGENTS.md", "GEMINI.md"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			writeTestFile(t, filepath.Join(dir, name), authoredText)
			_, err := initProject(dir, "main", "2026-07-13", false, true, "owner")
			if err == nil || !strings.Contains(err.Error(), name) || !strings.Contains(err.Error(), generator.DurableNotesMarkerLine) {
				t.Fatalf("want a refusal naming %s and the marker line, got %v", name, err)
			}
			assertFileContent(t, filepath.Join(dir, name), authoredText)
			assertAbsent(t, filepath.Join(dir, "domains"))
			assertAbsent(t, filepath.Join(dir, paths.MarkerFilename))
		})
	}
}

func TestInitProject_RefusesExistingManifestBeforeWriting(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	manifest := filepath.Join(dir, "domains", "main", "manifest.json")
	writeTestFile(t, manifest, "{\"self_hosting\": false}\n")
	if _, err := initProject(dir, "main", "2026-07-13", false, true, "owner"); err == nil {
		t.Fatal("want a refusal")
	}
	assertFileContent(t, manifest, "{\"self_hosting\": false}\n")
	assertAbsent(t, filepath.Join(dir, "domains", "main", "graph.json"))
}

func TestHandWrittenCrystal_GenSpecRefusesLandLeavesIt(t *testing.T) {
	t.Parallel()
	root, domainDir := initDomainUnderRoot(t, "d", "2026-07-13")
	seedMinimalRequirement(t, domainDir, "d", "2026-07-13")
	claude := filepath.Join(root, "CLAUDE.md")
	writeTestFile(t, claude, authoredText)

	// Without the marker the file is no consent: nothing is created beside it.
	if got := resolveClaudeMDPath(domainDir, ""); got != "" {
		t.Fatalf("resolveClaudeMDPath = %q, want none", got)
	}
	if notes := authoredCrystalNotes("", root); len(notes) != 1 || !strings.Contains(notes[0], claude) {
		t.Errorf("notes = %q, want one naming %s", notes, claude)
	}

	writeTestFile(t, filepath.Join(root, paths.MarkerFilename), "{}")
	err := cmdGenSpec([]string{"--domain", domainDir, "--today", "2026-07-13"})
	if err == nil || !strings.Contains(err.Error(), "refusing to gen-spec") {
		t.Fatalf("gen-spec: want a refusal, got %v", err)
	}
	assertAbsent(t, filepath.Join(root, "AGENTS.md"))
	assertAbsent(t, filepath.Join(domainDir, "docs", "gen", "REQUIREMENTS.md"))

	proposal := filepath.Join(t.TempDir(), "p.json")
	writeTestFile(t, proposal, `{"kind": "Requirement", "id": "R-keeps-authored", "claim": "land keeps a hand-written crystal", "owner": "owner", "status": "DRAFT", "why": "coverage"}`)
	if err := cmdLand([]string{"--domain", domainDir, "--today", "2026-07-13", proposal}); err != nil {
		t.Fatalf("land: %v", err)
	}
	assertFileContent(t, claude, authoredText)
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); err != nil {
		t.Errorf("AGENTS.md (not hand-written) should be generated: %v", err)
	}
}

func TestInitProject_RefusesExistingScaffoldFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	domainDir := filepath.Join(dir, "domains", "main")
	mine := []string{
		filepath.Join(domainDir, "spec", "go.mod"),
		filepath.Join(domainDir, "spec", "requirements.go"),
		filepath.Join(domainDir, "spec", "registrydump", "main.go"),
	}
	for _, path := range mine {
		writeTestFile(t, path, authoredText)
	}
	_, err := initProject(dir, "main", "2026-07-13", false, true, "owner")
	if err == nil {
		t.Fatal("want a refusal")
	}
	for _, path := range mine {
		if !strings.Contains(err.Error(), path) {
			t.Errorf("refusal must list %s, got %v", path, err)
		}
		assertFileContent(t, path, authoredText)
	}
	assertAbsent(t, filepath.Join(domainDir, "graph.json"))
	assertAbsent(t, filepath.Join(dir, paths.MarkerFilename))
}

// Guards scaffoldTargets against drifting from what init-project writes.
func TestInitProject_ScaffoldTargetsCoverSpecFiles(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	written, err := initProject(dir, "main", "2026-07-13", false, true, "owner")
	if err != nil {
		t.Fatal(err)
	}
	domainDir := filepath.Join(dir, "domains", "main")
	listed := map[string]bool{}
	for _, path := range scaffoldTargets(domainDir, false, true) {
		listed[path] = true
		if _, err := os.Stat(path); err != nil {
			t.Errorf("listed scaffold file was not written: %v", err)
		}
	}
	for _, path := range written {
		if strings.HasPrefix(path, filepath.Join(domainDir, "spec")+string(filepath.Separator)) && !listed[path] {
			t.Errorf("written but not listed: %s", path)
		}
	}
}

func TestHandWrittenFrameworkFiles_GenSpecRefusesGenerationLeavesThem(t *testing.T) {
	t.Parallel()
	root, domainDir := initDomainUnderRoot(t, "d", "2026-07-13")
	seedMinimalRequirement(t, domainDir, "d", "2026-07-13")
	glossary := filepath.Join(root, "framework", "GLOSSARY.md")
	tool := filepath.Join(root, "framework", "tools", "land.md")
	writeTestFile(t, glossary, authoredText)
	writeTestFile(t, tool, authoredText)

	err := cmdGenSpec([]string{"--domain", domainDir, "--today", "2026-07-13", "--profile", "full"})
	if err == nil || !strings.Contains(err.Error(), "refusing to gen-spec") {
		t.Fatalf("gen-spec: want a refusal, got %v", err)
	}
	if strings.Contains(err.Error(), generator.DurableNotesMarkerLine) {
		t.Errorf("the marker keeps nothing outside a crystal; do not advise it: %v", err)
	}
	assertAbsent(t, filepath.Join(domainDir, "docs", "gen", "REQUIREMENTS.md"))

	// genSpec is what land and the sync commands run.
	if _, _, err := genSpec(domainDir, "", "2026-07-13", "full", false); err != nil {
		t.Fatal(err)
	}
	assertFileContent(t, glossary, authoredText)
	assertFileContent(t, tool, authoredText)
	if _, err := os.Stat(filepath.Join(root, "framework", "tools", "INDEX.md")); err != nil {
		t.Errorf("other framework files should be generated: %v", err)
	}
}

func TestInit_KeepsExistingReadmeAndManifest(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	readme := filepath.Join(dir, "README.md")
	manifest := filepath.Join(dir, "manifest.json")
	writeTestFile(t, readme, authoredText)
	writeTestFile(t, manifest, "{\"self_hosting\": false}\n")

	if err := cmdInit([]string{"--require-provenance", dir}); err == nil {
		t.Fatal("want a refusal for a flag that would rewrite the manifest")
	}
	assertAbsent(t, filepath.Join(dir, "graph.json"))

	if err := cmdInit([]string{dir}); err != nil {
		t.Fatal(err)
	}
	assertFileContent(t, readme, authoredText)
	assertFileContent(t, manifest, "{\"self_hosting\": false}\n")
}

func TestFrameworkCleanup_RemovesOnlyGeneratedFiles(t *testing.T) {
	t.Parallel()
	layout, err := docbundle.NewLayout(nil, "")
	if err != nil {
		t.Fatal(err)
	}
	generated := generator.Banner + "\r\n\r\n# old page\r\n"
	for _, cleanup := range []func(string) error{
		func(dir string) error { _, err := cleanupStaleProjectFrameworkFiles(dir, nil, layout); return err },
		func(dir string) error { _, err := cleanupStaleDomainFrameworkDir(dir); return err },
	} {
		dir := filepath.Join(t.TempDir(), "framework")
		mine := filepath.Join(dir, "tools", "mine.md")
		stale := filepath.Join(dir, "tools", "stale.md")
		writeTestFile(t, mine, authoredText)
		writeTestFile(t, stale, generated)
		if err := cleanup(dir); err != nil {
			t.Fatal(err)
		}
		assertFileContent(t, mine, authoredText)
		assertAbsent(t, stale)
	}
	dir := filepath.Join(t.TempDir(), "framework")
	glossary := filepath.Join(dir, "GLOSSARY.md")
	writeTestFile(t, glossary, authoredText)
	if _, err := cleanupStaleProjectFrameworkFiles(dir, nil, layout); err != nil {
		t.Fatal(err)
	}
	assertFileContent(t, glossary, authoredText)
}
