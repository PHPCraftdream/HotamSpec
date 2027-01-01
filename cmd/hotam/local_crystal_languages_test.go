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

// A domain with fewer crystals than languages is current after one publication, in the
// languages without one too.
func TestFirstPublicationWithFewerCrystals(t *testing.T) {
	t.Parallel()
	const today = "2026-12-31"
	root := t.TempDir()
	if err := paths.WriteActiveDomain(filepath.Join(root, paths.MarkerFilename), "a"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a", "b"} {
		if _, err := initDomain(filepath.Join(root, "domains", name), name, today); err != nil {
			t.Fatal(err)
		}
	}
	b := filepath.Join(root, "domains", "b")
	manifest := `{"self_hosting":false,"parent":null,"gen_profile":"full","languages":["en","ru"],"default_language":"en","crystal_languages":["en"]}`
	if err := os.WriteFile(filepath.Join(b, "manifest.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	publish := func() map[string]string {
		t.Helper()
		if _, _, err := genSpec(b, resolveClaudeMDPath(b, ""), today, "", false); err != nil {
			t.Fatal(err)
		}
		return treeBytes(t, root)
	}
	first := publish()
	violations, err := allViolations(b)
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range violations {
		if v.Check == "check_language_outputs_current" {
			t.Errorf("stale after the first publication: %s: %s", v.ID, v.Message)
		}
	}
	assertSameTree(t, first, publish())
	if _, err := os.Stat(filepath.Join(b, "CLAUDE.ru.md")); !os.IsNotExist(err) {
		t.Errorf("a crystal nobody asked for: %v", err)
	}
}

// Another crystal of the engine says that the project took them up, whatever became of
// the main one; text that quotes the marker, or notes a cleanup left, do not.
func TestCrystalConventionWithoutTheMainCrystal(t *testing.T) {
	t.Parallel()
	generated := "generated\n" + generator.DurableNotesMarkerLine + "\n"
	for name, c := range map[string]struct {
		files map[string]string
		want  bool
	}{
		"nothing":               {nil, false},
		"by hand":               {map[string]string{"CLAUDE.md": "# Mine\n"}, false},
		"by hand, a twin":       {map[string]string{"CLAUDE.md": "# Mine\n", "AGENTS.md": generated}, true},
		"gone, a translation":   {map[string]string{"CLAUDE.ru.md": generated}, true},
		"notes alone":           {map[string]string{"CLAUDE.ru.md": generator.DurableNotesMarkerLine + "\nnotes\n"}, false},
		"a quote of the marker": {map[string]string{"CLAUDE.ru.md": "See `" + generator.DurableNotesMarkerLine + "`\n"}, false},
	} {
		root := t.TempDir()
		for file, text := range c.files {
			if err := os.WriteFile(filepath.Join(root, file), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if got := crystalConventionExists(root); got != c.want {
			t.Errorf("%s: %v", name, got)
		}
		if name != "a quote of the marker" {
			continue
		}
		if removed, err := cleanupStaleLocalizedCrystals(root, nil); err != nil || len(removed) != 0 {
			t.Errorf("the text of the author was cleaned up: %v (%v)", removed, err)
		}
	}
}

// A copy of a published document does not set the date the others are compared by.
func TestGenerationDateComesFromPublishedDocuments(t *testing.T) {
	t.Parallel()
	domain := filepath.Join(t.TempDir(), "shop[1]")
	stamp := func(name, date string) {
		t.Helper()
		if err := writeFileMkdir(filepath.Join(domain, "docs", "gen", name), []byte("<!-- hotam-publication-date: "+date+" -->\n")); err != nil {
			t.Fatal(err)
		}
	}
	stamp("live-state-backup.md", "2020-01-01")
	stamp("live-state.copy.md", "2020-01-02")
	if date, ok := domainGenerationDate(domain); ok {
		t.Errorf("a copy gave the date %s", date)
	}
	stamp("live-state.ru.md", "2026-02-02")
	if date, _ := domainGenerationDate(domain); date != "2026-02-02" {
		t.Errorf("the translation alone: %s", date)
	}
	stamp("live-state.md", "2026-03-03")
	if date, _ := domainGenerationDate(domain); date != "2026-03-03" {
		t.Errorf("the main document: %s", date)
	}
}
