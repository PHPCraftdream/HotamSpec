package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/generator"
	"github.com/PHPCraftdream/HotamSpec/internal/paths"
)

// A domain that is not the active one gets crystals of its own, in every language and
// at once. What the first publication wrote is current, and the check sees each file.
func TestLocalCrystalsOfTwoLanguages(t *testing.T) {
	t.Parallel()
	const today = "2026-12-31"
	for _, languages := range []string{`["en","ru"]`, `["ru","en"]`} {
		for _, profile := range []string{"consumer", "full"} {
			root := t.TempDir()
			marker := filepath.Join(root, paths.MarkerFilename)
			if err := paths.WriteActiveDomain(marker, "a"); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"a", "b"} {
				if _, err := initDomain(filepath.Join(root, "domains", name), name, today); err != nil {
					t.Fatal(err)
				}
			}
			b := filepath.Join(root, "domains", "b")
			manifest := func(crystals string) {
				t.Helper()
				text := `{"self_hosting":false,"parent":null,"gen_profile":"` + profile + `","languages":` + languages + `,"default_language":"en"` + crystals + "}\n"
				if err := os.WriteFile(filepath.Join(b, "manifest.json"), []byte(text), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			publish := func() {
				t.Helper()
				if _, _, err := genSpec(b, resolveClaudeMDPath(b, ""), today, "", false); err != nil {
					t.Fatal(err)
				}
			}
			stale := func() []string {
				t.Helper()
				violations, err := allViolations(b)
				if err != nil {
					t.Fatal(err)
				}
				var files []string
				for _, v := range violations {
					if v.Check == "check_language_outputs_current" {
						files = append(files, filepath.Base(v.ID))
					}
				}
				slices.Sort(files)
				return files
			}
			at := func(name string) string { return filepath.Join(b, name) }
			edit := func(name string, change func(string) string) {
				t.Helper()
				text, err := os.ReadFile(at(name))
				if err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(at(name), []byte(change(string(text))), 0o644); err != nil {
					t.Fatal(err)
				}
			}

			manifest("")
			publish()
			for _, name := range []string{"CLAUDE.md", "CLAUDE.ru.md"} {
				if text, err := os.ReadFile(at(name)); err != nil || !strings.Contains(string(text), "`domains/b/CLAUDE.md`") {
					t.Errorf("%s %s: %s does not name the crystal of its domain (%v)", languages, profile, name, err)
				}
			}
			if got := stale(); len(got) != 0 {
				t.Errorf("%s %s: stale right after the first publication: %v", languages, profile, got)
			}
			before := treeBytes(t, root)
			publish()
			assertSameTree(t, before, treeBytes(t, root))

			// The main crystal is the author's, or there is none: the others are still ours.
			above := func(text string) string { return "changed\n" + text }
			edit("AGENTS.md", above)
			edit("CLAUDE.ru.md", above)
			edit("GEMINI.md", func(text string) string { return text + "my notes\n" })
			want := []string{"AGENTS.md", "CLAUDE.ru.md"}
			edit("CLAUDE.md", func(string) string { return "# Mine\n" })
			if got := stale(); !slices.Equal(got, want) {
				t.Errorf("%s %s: a main crystal by hand: %v, want %v", languages, profile, got, want)
			}
			if err := os.Remove(at("CLAUDE.md")); err != nil {
				t.Fatal(err)
			}
			if got := stale(); !slices.Equal(got, want) {
				t.Errorf("%s %s: no main crystal: %v, want %v", languages, profile, got, want)
			}

			// A language that no longer has a crystal leaves none behind but the notes.
			publish()
			edit("CLAUDE.ru.md", func(text string) string { return text + "мои заметки\n" })
			manifest(`,"crystal_languages":["en"]`)
			if got := stale(); !slices.Contains(got, "CLAUDE.ru.md") {
				t.Errorf("%s %s: the retired crystal is not reported: %v", languages, profile, got)
			}
			publish()
			if text, err := os.ReadFile(at("CLAUDE.ru.md")); err != nil || string(text) != generator.DurableNotesMarkerLine+"\nмои заметки\n" {
				t.Errorf("%s %s: the notes became %q (%v)", languages, profile, text, err)
			}
			if got := stale(); len(got) != 0 {
				t.Errorf("%s %s: after the cleanup: %v", languages, profile, got)
			}
		}
	}
}
