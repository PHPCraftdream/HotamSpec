package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/paths"
)

// referenceInputHash is the fingerprint as it was computed before the walk
// remembered directory listings: filepath.WalkDir, a stat of go.mod and .git
// in every directory, a stat of the project marker beside every crystal, and
// every file read in full. The remembered walk must give the same bytes.
func referenceInputHash(t *testing.T, moduleRoot string) string {
	t.Helper()
	unrelated := func(directory string) bool {
		for _, marker := range []string{"go.mod", ".git"} {
			if _, err := os.Stat(filepath.Join(directory, marker)); err == nil {
				return true
			}
		}
		return false
	}
	published := func(relative, path string) bool {
		if isPublishedSegment(relative) {
			return true
		}
		if !isCrystalName(filepath.Base(path)) {
			return false
		}
		if filepath.Dir(path) == moduleRoot {
			return true
		}
		_, err := os.Stat(filepath.Join(filepath.Dir(path), paths.MarkerFilename))
		return err == nil
	}
	var list []string
	err := filepath.WalkDir(moduleRoot, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, _ := filepath.Rel(moduleRoot, path)
		relative = filepath.ToSlash(relative)
		if entry.IsDir() {
			if path != moduleRoot {
				if entry.Name() == ".git" || !isWholeInput(relative) && (strings.HasPrefix(entry.Name(), ".") || unrelated(path)) {
					return filepath.SkipDir
				}
			}
			return nil
		}
		if !entry.Type().IsRegular() || !isWholeInput(relative) && (isBuildOutputExtension(entry.Name()) || published(relative, path)) {
			return nil
		}
		list = append(list, relative)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(list)
	h := sha256.New()
	for _, relative := range list {
		data, err := os.ReadFile(filepath.Join(moduleRoot, filepath.FromSlash(relative)))
		if err != nil {
			t.Fatal(err)
		}
		sum := sha256.Sum256(data)
		h.Write([]byte(relative + "\x00"))
		h.Write(sum[:])
	}
	return hex.EncodeToString(h.Sum(nil))
}

// TestInputHashRemembersListingsAndMatchesTheFullWalk proves the remembered
// walk gives the fingerprint of the full walk on a tree with every kind of
// boundary, after each kind of change (a file added deep down, rewritten,
// removed, renamed; a directory turned into a nested module), that a walk reads
// a directory once, and that an unchanged tree is walked without reading one
// again.
func TestInputHashRemembersListingsAndMatchesTheFullWalk(t *testing.T) {
	root := t.TempDir()
	put := func(relative, contents string) {
		t.Helper()
		path := filepath.Join(root, filepath.FromSlash(relative))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(contents), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("go.mod", "module example.test/tree\n\ngo 1.22\n")
	put("model/value.go", "package model\n")
	put("model/deep/er/leaf.go", "package er\n")
	put("model/testdata/fixture/go.mod", "module fixture\n")
	put("model/testdata/fixture/f.go", "package fixture\n")
	put("nested/go.mod", "module nested\n")
	put("nested/n.go", "package nested\n")
	put("worktree/.git", "gitdir: elsewhere\n")
	put("worktree/w.go", "package w\n")
	put(".hidden/h.go", "package h\n")
	put("vendor/v/v.go", "package v\n")
	put("vendor/v/.git", "gitdir: a dependency kept as a submodule\n")
	put("internal/vendor/own.go", "package vendor\n")
	put("vendor/v/docs/gen/REQUIREMENTS.md", "a page the dependency embeds")
	put("vendor/v/lib.so", "a library the dependency links")
	put("model/testdata/vendor/data.txt", "data")
	put("model/testdata/answer.test", "data")
	put("model/testdata/.golden/page", "data")
	put("model/testdata/repo/.git/HEAD", "ref: refs/heads/main\n")
	put("model/model.test", "binary")
	put("domains/vendor/docs/gen/REQUIREMENTS.md", "generated for a domain called vendor")
	put("bin/hotam.exe", "binary")
	put("CLAUDE.md", "root crystal")
	put("domains/marked/"+paths.MarkerFilename, "")
	put("domains/marked/CLAUDE.md", "published crystal")
	put("domains/plain/CLAUDE.md", "an authored file named like a crystal")
	put("domains/d/docs/gen/REQUIREMENTS.md", "generated")
	if err := os.Symlink(filepath.Join(root, "model"), filepath.Join(root, "linkdir")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "model", "value.go"), filepath.Join(root, "link.go")); err != nil {
		t.Fatal(err)
	}

	visited := 0
	if err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err == nil && entry.IsDir() {
			if entry.Name() == ".hidden" || entry.Name() == ".git" {
				return filepath.SkipDir
			}
			visited++
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	before := dirReads.Load()
	listed, err := moduleInputPaths(root)
	if err != nil {
		t.Fatal(err)
	}
	if got := dirReads.Load() - before; got != int64(visited) {
		t.Errorf("the first walk read %d directories, want each of the %d once", got, visited)
	}
	// Written out: two walks that leave out the same file agree with each other.
	if want := []string{
		"domains/marked/" + paths.MarkerFilename,
		"domains/plain/CLAUDE.md",
		"go.mod",
		"internal/vendor/own.go",
		"model/deep/er/leaf.go",
		"model/testdata/.golden/page",
		"model/testdata/answer.test",
		"model/testdata/fixture/f.go",
		"model/testdata/fixture/go.mod",
		"model/testdata/vendor/data.txt",
		"model/value.go",
		"vendor/v/.git",
		"vendor/v/docs/gen/REQUIREMENTS.md",
		"vendor/v/lib.so",
		"vendor/v/v.go",
	}; !slices.Equal(listed, want) {
		t.Errorf("inputs:\n%s\nwant:\n%s", strings.Join(listed, "\n"), strings.Join(want, "\n"))
	}

	same := func(step string) string {
		t.Helper()
		got, err := hashPackageInputs(root, root)
		if err != nil {
			t.Fatal(err)
		}
		if want := referenceInputHash(t, root); got != want {
			t.Fatalf("%s: remembered walk %s, full walk %s", step, got, want)
		}
		return got
	}
	first := same("fresh tree")
	reads := dirReads.Load()
	if again := same("unchanged tree"); again != first {
		t.Fatalf("an unchanged tree changed its fingerprint")
	}
	if stamped := func() bool { info, _ := os.Lstat(root); _, ok := stampOf(info); return ok }(); stamped && dirReads.Load() != reads {
		t.Fatalf("an unchanged tree read %d directories again", dirReads.Load()-reads)
	}

	previous := first
	for _, change := range []struct {
		step string
		do   func()
	}{
		{"file added deep down", func() { put("model/deep/er/new.go", "package er\n") }},
		{"file rewritten with the same size", func() { put("model/deep/er/new.go", "package xx\n") }},
		{"file removed", func() { _ = os.Remove(filepath.Join(root, "model", "deep", "er", "new.go")) }},
		{"file renamed", func() {
			_ = os.Rename(filepath.Join(root, "model", "value.go"), filepath.Join(root, "model", "renamed.go"))
		}},
		{"directory became a nested module", func() { put("model/deep/go.mod", "module deep\n") }},
		{"crystal gained a project marker", func() { put("domains/plain/"+paths.MarkerFilename, "") }},
	} {
		change.do()
		got := same(change.step)
		if got == previous {
			t.Fatalf("%s: the fingerprint did not change", change.step)
		}
		previous = got
	}
}

// TestInputHashOfThisModuleMatchesTheFullWalk compares the two walks on the
// real module, with its nested modules, fixtures and published documents.
func TestInputHashOfThisModuleMatchesTheFullWalk(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root, ok := ModuleRoot(wd)
	if !ok {
		t.Fatalf("no module root above %s", wd)
	}
	got, err := hashPackageInputs(root, root)
	if err != nil {
		t.Fatal(err)
	}
	if want := referenceInputHash(t, root); got != want {
		t.Fatalf("remembered walk %s, full walk %s", got, want)
	}
}

// TestInputHashThroughALinkedRootFollowsTheDirectory: a module root reached
// through a symbolic link is fingerprinted like the directory it names, and an
// entry added there is seen although the link itself did not change.
func TestInputHashThroughALinkedRootFollowsTheDirectory(t *testing.T) {
	real := t.TempDir()
	if err := os.WriteFile(filepath.Join(real, "go.mod"), []byte("module example.test/linked\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	linked := filepath.Join(t.TempDir(), "root")
	if err := os.Symlink(real, linked); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	both := func(step string) string {
		t.Helper()
		throughLink, err := hashPackageInputs(linked, linked)
		if err != nil {
			t.Fatal(err)
		}
		direct, err := hashPackageInputs(real, real)
		if err != nil {
			t.Fatal(err)
		}
		if throughLink != direct {
			t.Fatalf("%s: through the link %s, directly %s", step, throughLink, direct)
		}
		return throughLink
	}
	before := both("fresh root")
	if err := os.WriteFile(filepath.Join(real, "added.go"), []byte("package linked\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if both("entry added at the root") == before {
		t.Fatal("an entry added at the linked root did not change the fingerprint")
	}
}
