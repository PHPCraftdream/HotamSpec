package repohygiene

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// check-gen.sh offers a patch only when a further run would add nothing to it.
func TestCheckGenOffersOnlyAFinalPatch(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("bash on the path may be another system's")
	}
	t.Parallel()
	script, err := os.ReadFile(filepath.Join("..", "..", "scripts", "check-gen.sh"))
	if err != nil {
		t.Fatal(err)
	}
	const doc = "domains/hotam-spec-self/docs/gen/live-state.md"
	const head = "<!-- hotam-publication-date: 2026-01-01 -->\n"
	for name, c := range map[string]struct {
		generate string // what gen-spec does to $doc
		code     int
		patch    string
	}{
		"fresh":         {`:`, 0, ""},
		"stale once":    {`printf '%s\nnew\n' "$head" > "$doc"`, 3, "+new"},
		"never settles": {`echo again >> "$doc"`, 1, ""},
		"fails":         {`exit 7`, 1, ""},
	} {
		dir := t.TempDir()
		put := func(name, text string, mode os.FileMode) {
			t.Helper()
			path := filepath.Join(dir, filepath.FromSlash(name))
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(text), mode); err != nil {
				t.Fatal(err)
			}
		}
		put("scripts/check-gen.sh", string(script), 0o755)
		put(doc, head, 0o644)
		tool := filepath.Join(t.TempDir(), "hotam")
		if err := os.WriteFile(tool, []byte("#!/usr/bin/env bash\nset -e\ndoc="+doc+"\nhead='"+strings.TrimSpace(head)+"'\n"+
			"case $1 in\nsync-self) echo 'no differences: x' ;;\ngen-spec) "+c.generate+" ;;\nesac\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		patch := filepath.Join(t.TempDir(), "regen.patch")
		if err := os.WriteFile(patch, []byte("left by an earlier run"), 0o644); err != nil {
			t.Fatal(err)
		}
		for _, args := range [][]string{{"init", "-q"}, {"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@example.org", "commit", "-qm", "x"}} {
			cmd := exec.Command("git", args...)
			cmd.Dir = dir
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("git %v: %v\n%s", args, err, out)
			}
		}
		cmd := exec.Command("bash", "scripts/check-gen.sh")
		cmd.Dir, cmd.Env = dir, append(os.Environ(), "HOTAM="+tool, "PATCH_OUT="+patch)
		out, err := cmd.CombinedOutput()
		code := 0
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			code = exit.ExitCode()
		} else if err != nil {
			t.Fatal(err)
		}
		// Any failure of the tool is a failure: only 3 promises a patch.
		if (code == 3) != (c.code == 3) || (code == 0) != (c.code == 0) {
			t.Errorf("%s: exit %d, want %d\n%s", name, code, c.code, out)
		}
		data, err := os.ReadFile(patch)
		if (err == nil) != (c.patch != "") || !strings.Contains(string(data), c.patch) {
			t.Errorf("%s: patch %q (%v)", name, data, err)
		}
	}
}
