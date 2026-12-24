package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

type quickstartBlock struct {
	line int
	kind string // run, output, contains, file, skip
	arg  string
	body []string
}

var quickstartMarkerRe = regexp.MustCompile(`^<!-- quickstart:([a-z]+)(?: (.*?))? -->$`)

// parseQuickstart returns every fenced block with its marker. An unmarked block
// fails the test: it would be a part of the document nothing checks.
func parseQuickstart(t *testing.T, doc string) []quickstartBlock {
	t.Helper()
	var blocks []quickstartBlock
	var marker []string
	var cur *quickstartBlock
	for i, line := range strings.Split(strings.ReplaceAll(doc, "\r\n", "\n"), "\n") {
		switch {
		case cur != nil && line == "```":
			blocks, cur = append(blocks, *cur), nil
		case cur != nil:
			cur.body = append(cur.body, line)
		case strings.HasPrefix(line, "```"):
			if marker == nil {
				t.Fatalf("QUICKSTART line %d: fenced block without a <!-- quickstart:... --> marker", i+1)
			}
			cur, marker = &quickstartBlock{line: i + 1, kind: marker[1], arg: marker[2]}, nil
		default:
			marker = quickstartMarkerRe.FindStringSubmatch(line)
		}
	}
	return blocks
}

// quickstartWords splits one command line: double quotes group, "#" starts a comment.
func quickstartWords(line string) []string {
	var words []string
	var word strings.Builder
	quoted, started := false, false
	flush := func() {
		if started {
			words = append(words, word.String())
		}
		word.Reset()
		started = false
	}
	for _, r := range line {
		switch {
		case r == '"':
			quoted, started = !quoted, true
		case !quoted && (r == ' ' || r == '\t'):
			flush()
		case !quoted && !started && r == '#':
			return words
		default:
			word.WriteRune(r)
			started = true
		}
	}
	flush()
	return words
}

// TestExternal_QuickstartRunsAsWritten executes docs/QUICKSTART-CONSUMER.md:
// its own files, its own commands in its own order, its own promised output.
func TestExternal_QuickstartRunsAsWritten(t *testing.T) {
	if testing.Short() {
		t.Skip("external e2e: builds a real binary + spawns child processes; skipped in -short")
	}
	t.Parallel()

	repoRoot := repoRootForTest(t)
	doc, err := os.ReadFile(filepath.Join(repoRoot, "docs", "QUICKSTART-CONSUMER.md"))
	if err != nil {
		t.Fatal(err)
	}
	binPath := buildSharedHotamBinary(t)
	cwd := t.TempDir()
	if isInsideForTest(cwd, repoRoot) {
		t.Fatalf("test invariant broken: %s is inside the repo", cwd)
	}
	env := filteredEnv(t, "HOTAM_SPEC_PROJECT_ROOT", "HOTAM_SPEC_DOMAINS_ROOT", "HOTAM_DOMAIN")
	today := time.Now().Format("2006-01-02")
	diffHashRe := regexp.MustCompile(`(?m)^diff-hash: ([0-9a-f]+)\r?$`)
	hash, output, ran := "", "", 0

	for _, block := range parseQuickstart(t, string(doc)) {
		switch block.kind {
		case "skip":
			if block.arg == "" {
				t.Fatalf("line %d: a skipped block must say why", block.line)
			}
		case "file":
			path := filepath.Join(cwd, filepath.FromSlash(block.arg))
			if err := writeFileMkdir(path, []byte(strings.Join(block.body, "\n")+"\n")); err != nil {
				t.Fatalf("line %d: %v", block.line, err)
			}
		case "run":
			output = ""
			for _, line := range block.body {
				words := quickstartWords(line)
				if len(words) == 0 {
					continue
				}
				for i, w := range words {
					w = strings.ReplaceAll(w, "<YYYY-MM-DD>", today)
					if w == "<hex>" {
						w = hash
					}
					if w == "" || strings.HasPrefix(w, "<") {
						t.Fatalf("line %d: nothing to put in place of %q in %q", block.line, words[i], line)
					}
					words[i] = w
				}
				var bin string
				switch words[0] {
				case "cd":
					cwd = filepath.Join(cwd, filepath.FromSlash(words[1]))
					continue
				case "hotam":
					bin = binPath
				case "go":
					bin = "go"
				default:
					t.Fatalf("line %d: the test cannot run %q", block.line, line)
				}
				cmd := exec.Command(bin, words[1:]...)
				cmd.Dir, cmd.Env = cwd, env
				out, err := cmd.CombinedOutput()
				if err != nil {
					t.Fatalf("line %d: %q failed: %v\n%s", block.line, line, err, out)
				}
				ran++
				output += string(out)
				if m := diffHashRe.FindStringSubmatch(string(out)); m != nil {
					hash = m[1]
				}
			}
		case "output", "contains":
			got, where := output, "the output of the commands above"
			if block.kind == "contains" {
				data, err := os.ReadFile(filepath.Join(cwd, filepath.FromSlash(block.arg)))
				if err != nil {
					t.Fatalf("line %d: %v", block.line, err)
				}
				got, where = string(data), block.arg
			}
			for _, want := range block.body {
				if !strings.Contains(got, want) {
					t.Fatalf("line %d: %q is not in %s:\n%s", block.line, want, where, got)
				}
			}
		default:
			t.Fatalf("line %d: unknown marker quickstart:%s", block.line, block.kind)
		}
	}
	if ran == 0 {
		t.Fatal("QUICKSTART has no runnable commands")
	}
}
