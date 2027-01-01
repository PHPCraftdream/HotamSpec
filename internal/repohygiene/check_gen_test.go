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
		"fails with 3":  {`exit 3`, 1, ""},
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

const checkGenDoc = "domains/hotam-spec-self/docs/gen/live-state.md"

// checkGenRepo is a repository with the two scripts and one generated document; tool is
// a hotam whose gen-spec runs generate over $doc.
func checkGenRepo(t *testing.T, generate string) (dir, tool string) {
	t.Helper()
	dir, tool = t.TempDir(), filepath.Join(t.TempDir(), "hotam")
	for _, name := range []string{"check-gen.sh", "branch-patch.sh"} {
		script, err := os.ReadFile(filepath.Join("..", "..", "scripts", name))
		if err != nil {
			t.Fatal(err)
		}
		writeUnder(t, dir, "scripts/"+name, string(script))
	}
	writeUnder(t, dir, checkGenDoc, "<!-- hotam-publication-date: 2026-01-01 -->\nbase\n")
	if err := os.WriteFile(tool, []byte("#!/usr/bin/env bash\nset -e\ndoc="+checkGenDoc+"\ncase $1 in\nsync-self) echo 'no differences: x' ;;\ngen-spec) "+generate+" ;;\nesac\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, dir, "init", "-q")
	commitIn(t, dir)
	return dir, tool
}

func writeUnder(t *testing.T, dir, name, text string) {
	t.Helper()
	path := filepath.Join(dir, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
}

func gitIn(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.org"}, args...)...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
	return strings.TrimSpace(string(out))
}

func commitIn(t *testing.T, dir string) string {
	t.Helper()
	gitIn(t, dir, "add", "-A")
	gitIn(t, dir, "commit", "-qm", "x")
	return gitIn(t, dir, "rev-parse", "HEAD")
}

func runScript(t *testing.T, dir string, env []string, args ...string) (int, string) {
	t.Helper()
	cmd := exec.Command("bash", args...)
	cmd.Dir, cmd.Env = dir, append(os.Environ(), env...)
	out, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return exit.ExitCode(), string(out)
	}
	if err != nil {
		t.Fatal(err)
	}
	return 0, string(out)
}

// A git command that fails while the tree is recorded leaves an old index behind: that
// is a failure, not a fresh tree.
func TestCheckGenFailsWhenTheTreeCannotBeRecorded(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("bash on the path may be another system's")
	}
	t.Parallel()
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	for _, broken := range []string{"add", "read-tree", "write-tree"} {
		dir, tool := checkGenRepo(t, `echo again > "$doc"`)
		bin, patch := t.TempDir(), filepath.Join(t.TempDir(), "regen.patch")
		// Only for the index of the script, and only from its second use on.
		writeUnder(t, bin, "git", "#!/usr/bin/env bash\nif [ -n \"${GIT_INDEX_FILE:-}\" ] && [ \"$1\" = "+broken+" ]; then\n"+
			"\tif [ -e "+bin+"/once ]; then exit 1; fi\n\ttouch "+bin+"/once\nfi\nexec "+realGit+" \"$@\"\n")
		code, out := runScript(t, dir, []string{"HOTAM=" + tool, "PATCH_OUT=" + patch, "PATH=" + bin + ":" + os.Getenv("PATH")}, "scripts/check-gen.sh")
		if code == 0 || code == 3 || strings.Contains(out, "changes nothing") {
			t.Errorf("git %s failed: exit %d\n%s", broken, code, out)
		}
		if _, err := os.Stat(patch); !os.IsNotExist(err) {
			t.Errorf("git %s failed, yet there is a patch", broken)
		}
	}
}

// What fails after the difference was found leaves no patch and promises none.
func TestCheckGenPromisesAPatchOnlyWhenItIsThere(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("bash on the path may be another system's")
	}
	t.Parallel()
	realGit, err := exec.LookPath("git")
	if err != nil {
		t.Fatal(err)
	}
	dir, tool := checkGenRepo(t, `echo again > "$doc"`)
	bin, patch := t.TempDir(), filepath.Join(t.TempDir(), "regen.patch")
	writeUnder(t, bin, "git", "#!/usr/bin/env bash\nif [ \"$1 $2\" = 'diff --name-status' ]; then exit 3; fi\nexec "+realGit+" \"$@\"\n")
	code, out := runScript(t, dir, []string{"HOTAM=" + tool, "PATCH_OUT=" + patch, "PATH=" + bin + ":" + os.Getenv("PATH")}, "scripts/check-gen.sh")
	if code == 0 || code == 3 {
		t.Errorf("exit %d\n%s", code, out)
	}
	if _, err := os.Stat(patch); !os.IsNotExist(err) {
		t.Error("there is a patch of a run that failed")
	}
}

// A branch is offered a patch that fits it or none.
func TestBranchPatchFitsTheBranch(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("bash on the path may be another system's")
	}
	t.Parallel()
	const append2 = `grep -q "$(cat extra 2>/dev/null || echo base)" "$doc" || cat extra >> "$doc"`
	for name, c := range map[string]struct {
		branch map[string]string // on top of the base
		merge  map[string]string // on top of the branch: what the base gained
		lost   bool              // the branch commit cannot be fetched
		code   int
		want   string // in the patch; "" is no patch
	}{
		"one tree":           {map[string]string{"extra": "mine\n"}, nil, false, 0, "OF THE MERGE"},
		"a branch behind":    {map[string]string{"extra": "mine\n"}, map[string]string{"extra": "theirs\n"}, false, 0, "+mine"},
		"fresh by itself":    {nil, map[string]string{"extra": "theirs\n"}, false, 0, ""},
		"no such commit":     {map[string]string{"extra": "mine\n"}, map[string]string{"extra": "theirs\n"}, true, 1, ""},
		"cannot be rendered": {map[string]string{"extra": "mine\n", "scripts/check-gen.sh": "exit 1\n"}, map[string]string{"extra": "theirs\n"}, false, 1, ""},
	} {
		dir, tool := checkGenRepo(t, append2)
		for file, text := range c.branch {
			writeUnder(t, dir, file, text)
		}
		head := gitIn(t, dir, "rev-parse", "HEAD")
		if len(c.branch) > 0 {
			head = commitIn(t, dir)
		}
		for file, text := range c.merge {
			writeUnder(t, dir, file, text)
		}
		if len(c.merge) > 0 {
			commitIn(t, dir)
		}
		origin := filepath.Join(t.TempDir(), "origin.git")
		gitIn(t, dir, "clone", "-q", "--bare", dir, origin)
		gitIn(t, dir, "remote", "add", "origin", origin)
		if c.lost {
			head = strings.Repeat("0", 39) + "1"
		}
		files := t.TempDir()
		merged, out := filepath.Join(files, "merged.patch"), filepath.Join(files, "regen.patch")
		writeUnder(t, files, "merged.patch", "OF THE MERGE\n")
		writeUnder(t, files, "regen.patch", "left by an earlier run\n")
		code, log := runScript(t, dir, []string{"HOTAM=" + tool}, "scripts/branch-patch.sh", head, merged, out)
		if (code == 0) != (c.code == 0) {
			t.Errorf("%s: exit %d\n%s", name, code, log)
		}
		patch, err := os.ReadFile(out)
		if (err == nil) != (c.want != "") || !strings.Contains(string(patch), c.want) {
			t.Errorf("%s: patch %q (%v)\n%s", name, patch, err, log)
		}
		if err == nil && c.want == "+mine" {
			gitIn(t, dir, "checkout", "-q", head)
			gitIn(t, dir, "apply", out)
		}
	}
}
