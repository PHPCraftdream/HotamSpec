package main

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/writelock"
)

// treeBytes reads every file under root except the write lock's own directory.
func treeBytes(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if entry.Name() == writelock.DirName {
				return filepath.SkipDir
			}
			return nil
		}
		data, err := os.ReadFile(path)
		files[path] = string(data)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func assertSameTree(t *testing.T, want, got map[string]string) {
	t.Helper()
	for path, data := range want {
		if now, ok := got[path]; !ok || now != data {
			t.Errorf("not restored: %s", path)
		}
	}
	for path := range got {
		if _, ok := want[path]; !ok {
			t.Errorf("left behind: %s", path)
		}
	}
}

func TestWriteSnapshot_RestoresChangedCreatedAndDeletedFiles(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	domainDir := filepath.Join(root, "domains", "d")
	put := func(data string, parts ...string) string {
		t.Helper()
		path := filepath.Join(append([]string{root}, parts...)...)
		if err := writeFileMkdir(path, []byte(data)); err != nil {
			t.Fatal(err)
		}
		return path
	}
	put("graph", "domains", "d", "graph.json")
	changed := put("old", "domains", "d", "docs", "gen", "REQUIREMENTS.md")
	deleted := put("gone", "framework", "tools", "x.md")
	put("authored", "CLAUDE.md")
	before := treeBytes(t, root)

	snap, err := snapshotDomain(domainDir, filepath.Join(root, "CLAUDE.md"))
	if err != nil {
		t.Fatal(err)
	}
	put("new", "domains", "d", "docs", "gen", "REQUIREMENTS.md")
	put("new", "domains", "d", "docs", "gen", "spec", "shard.md")
	put("new", "domains", "d", "graph.lock")
	put("new", "AGENTS.md")
	put("new", "CLAUDE.md")
	if err := os.Remove(deleted); err != nil {
		t.Fatal(err)
	}
	if err := snap.restore(); err != nil {
		t.Fatal(err)
	}
	assertSameTree(t, before, treeBytes(t, root))
	if _, err := os.Stat(filepath.Join(filepath.Dir(changed), "spec")); !os.IsNotExist(err) {
		t.Errorf("created directory left behind: %v", err)
	}
}

// A rollback must not depend on being able to render: the failure that caused
// it is still there.
func TestCmdLand_RollbackCopiesBytesInsteadOfRendering(t *testing.T) {
	if testing.Short() {
		t.Skip("lands against a full domain with gen-spec regeneration; skipped in -short")
	}
	t.Parallel()
	domainDir := copyNonSelfHostingDomain(t)
	if _, _, err := genSpec(domainDir, "", "2026-07-12", "", false); err != nil {
		t.Fatalf("baseline genSpec: %v", err)
	}
	// Bytes no re-render would reproduce.
	requirements := filepath.Join(domainDir, "docs", "gen", "REQUIREMENTS.md")
	if err := os.WriteFile(requirements, []byte("as committed before the code changed\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	proposalPath := filepath.Join(t.TempDir(), "proposal.json")
	if err := os.WriteFile(proposalPath, []byte(`{"kind":"Requirement","id":"R-rollback-bytes","claim":"leaves no trace","owner":"framework-author","status":"DRAFT","why":"rollback coverage"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	before := treeBytes(t, domainDir)

	err := cmdLand([]string{"--domain", domainDir, "--today", "2026-07-13", "--claude-md", t.TempDir(), proposalPath})
	if err == nil {
		t.Fatal("expected land to fail")
	}
	if !strings.Contains(err.Error(), "rolled back to pre-land state:") {
		t.Errorf("rollback was not complete: %v", err)
	}
	assertSameTree(t, before, treeBytes(t, domainDir))
}

// Every writing command must refuse while another one holds the lock.
func TestWritingCommandsRefuseWhileAnotherWriterHoldsTheLock(t *testing.T) {
	t.Parallel()
	_, domainDir := copyNonSelfHostingDomainUnderRoot(t)
	proposalPath := filepath.Join(t.TempDir(), "proposal.json")
	if err := os.WriteFile(proposalPath, []byte(`{"kind":"Requirement","id":"R-second-writer","claim":"waits its turn","owner":"framework-author","status":"DRAFT","why":"lock coverage"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	release, err := writelock.Acquire(domainDir)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	before := treeBytes(t, domainDir)

	err = cmdApplyProposal([]string{"--domain", domainDir, "--today", "2026-07-13", proposalPath})
	if !errors.Is(err, writelock.ErrBusy) {
		t.Fatalf("apply-proposal: want ErrBusy, got %v", err)
	}
	assertSameTree(t, before, treeBytes(t, domainDir))
}

// A scaffold that fails halfway leaves the target as it was.
func TestScaffoldCommandsUndoAHalfDoneWrite(t *testing.T) {
	t.Parallel()
	// block puts a file (or directory) where a later write needs the other.
	blockFile := func(parts ...string) func(*testing.T, string) {
		return func(t *testing.T, root string) {
			if err := writeFileMkdir(filepath.Join(append([]string{root}, parts...)...), []byte("in the way\n")); err != nil {
				t.Fatal(err)
			}
		}
	}
	cases := map[string]struct {
		block func(*testing.T, string)
		run   func(root string) error
	}{
		"init": {blockFile("docs"), func(root string) error {
			return cmdInit([]string{"--name", "d", "--today", "2026-07-13", root})
		}},
		"init-project": {blockFile("domains", "main", "docs"), func(root string) error {
			return cmdInitProject([]string{"--today", "2026-07-13", root})
		}},
		"vendor-ontology": {func(t *testing.T, root string) {
			blockFile("spec", "go.mod")(t, root)
			blockFile("spec", "hotamontology", "stakeholder.go", "x")(t, root)
		}, func(root string) error {
			_, err := vendorOntology(root)
			return err
		}},
	}
	for name, c := range cases {
		root := t.TempDir()
		c.block(t, root)
		before := treeBytes(t, root)
		if err := c.run(root); err == nil {
			t.Errorf("%s: expected the blocked write to fail", name)
			continue
		}
		assertSameTree(t, before, treeBytes(t, root))
	}
}
