package repohygiene

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

// Machine-path patterns: private absolute Windows paths of a developer's
// machine must not leak into tracked files (review 2026-10-05, P0-1).
var (
	reWinHome   = regexp.MustCompile(`(?i)C:[/\\]+Users[/\\]+[^\s"'\x60(),;]+`)
	reDevDrives = regexp.MustCompile(`(?i)[Dd]:[/\\]+(dev|ai_dev|system_artefact)(?:$|[^A-Za-z0-9_-])`)
)

// frozenHistoryPath is the one old checkout path kept in signed, append-only graph history.
const frozenHistoryPath = "D:" + "/ai_dev/prat/HotamSpec"

// allowedStrings exempts exact strings in exact files: append-only history (graph
// and its projections) and the review quoting the patterns. Anything else is scanned.
var allowedStrings = map[string][]string{
	"domains/hotam-spec-self/graph.json":                 {frozenHistoryPath},
	"domains/hotam-spec-self/docs/gen/atoms-check.md":    {frozenHistoryPath},
	"domains/hotam-spec-self/docs/gen/atoms-check.ru.md": {frozenHistoryPath},
	"docs/reviews/2026-10-05-framework-review.md":        {"C:" + `\Users\…`, "D:" + `\dev\proj`},
}

var binExt = map[string]bool{
	".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
	".ico": true, ".pdf": true, ".zip": true, ".gz": true, ".exe": true,
}

func repoRoot(t *testing.T) string {
	t.Helper()
	out, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		t.Skipf("git unavailable or not a repo: %v", err)
	}
	return strings.TrimSpace(string(out))
}

func TestNoPrivateMachinePathsInTrackedFiles(t *testing.T) {
	t.Parallel()
	root := repoRoot(t)

	out, err := exec.Command("git", "-C", root, "ls-files", "-z").Output()
	if err != nil {
		t.Fatalf("git ls-files: %v", err)
	}
	tracked := bytes.Split(out, []byte{0})
	// Untracked proposal additions are scanned too, so a new file cannot slip past before staging.
	_ = filepath.WalkDir(filepath.Join(root, "proposals"), func(path string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if rel, relErr := filepath.Rel(root, path); relErr == nil {
				tracked = append(tracked, []byte(filepath.ToSlash(rel)))
			}
		}
		return nil
	})
	for _, name := range tracked {
		path := string(name)
		if path == "" {
			continue
		}
		if binExt[strings.ToLower(filepath.Ext(path))] {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			t.Errorf("%s: read: %v", path, err)
			continue
		}
		if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
			continue // binary
		}
		for i, line := range strings.Split(string(data), "\n") {
			for _, known := range allowedStrings[path] {
				line = strings.ReplaceAll(line, known, "")
			}
			for _, re := range []*regexp.Regexp{reWinHome, reDevDrives} {
				if m := re.FindString(line); m != "" {
					t.Errorf("%s:%d: private machine path %q", path, i+1, m)
				}
			}
		}
	}
}

// The repository's own crystals (CLAUDE.md, AGENTS.md, GEMINI.md and their
// variants, at the root and in each domain) are English for now: the owner's
// word, 2026-12-15, «в репе пока не должно быть русского языка в кристалле».
// A consumer domain that declares another language still gets its crystal in
// that language; this check covers only the crystals committed here.
func TestTrackedCrystalsHaveNoCyrillic(t *testing.T) {
	root := repoRoot(t)
	out, err := exec.Command("git", "-C", root, "ls-files").Output()
	if err != nil {
		t.Skipf("git ls-files: %v", err)
	}
	crystal := regexp.MustCompile(`(^|/)(CLAUDE|AGENTS|GEMINI)[^/]*\.md$`)
	checked := 0
	for _, path := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if !crystal.MatchString(path) || strings.Contains(path, "testdata/") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil {
			t.Fatal(err)
		}
		checked++
		for number, line := range strings.Split(string(data), "\n") {
			for _, r := range line {
				if r >= 0x0400 && r <= 0x04FF {
					t.Errorf("%s:%d carries Cyrillic: %s", path, number+1, line)
					break
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("found no tracked crystal to check")
	}
}
