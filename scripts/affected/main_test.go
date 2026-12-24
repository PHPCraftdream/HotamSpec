package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func fixture() []pkg {
	m := modulePath
	return []pkg{
		{ImportPath: m + "/internal/ontology"},
		{ImportPath: m + "/internal/gate", Imports: []string{m + "/internal/ontology"}},
		{ImportPath: m + "/internal/invariants", Imports: []string{m + "/internal/gate"}},
		{ImportPath: m + "/internal/query", TestImports: []string{m + "/internal/ontology"}},
		{ImportPath: m + "/internal/paths"},
		{ImportPath: m + "/cmd/hotam", Imports: []string{m + "/internal/invariants"}},
		{ImportPath: m + "/internal/loader"},
		{ImportPath: m + "/internal/diagnose"},
		{ImportPath: m + "/internal/generator"},
		{ImportPath: m + "/internal/selfspec"},
		{ImportPath: m + "/internal/repohygiene"},
	}
}

func TestChangedPackageSelectsItsReverseDependencyClosure(t *testing.T) {
	got, _ := selectPackages(fixture(), "", []string{"internal/gate/spec.go"})
	want := []string{"./cmd/hotam", "./internal/gate", "./internal/invariants"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func TestTestOnlyImportCountsAsADependency(t *testing.T) {
	got, _ := selectPackages(fixture(), "", []string{"internal/ontology/x.go"})
	for _, need := range []string{"./internal/query", "./internal/gate", "./cmd/hotam"} {
		if !contains(got, need) {
			t.Fatalf("%s missing from %v", need, got)
		}
	}
	if contains(got, "./internal/paths") {
		t.Fatalf("an unrelated package must not be selected: %v", got)
	}
}

func TestDomainFilesSelectPackagesThatReadRealDomains(t *testing.T) {
	got, reason := selectPackages(fixture(), "", []string{"domains/hotam-spec-self/graph.json"})
	if reason == "" || !contains(got, "./internal/invariants") || !contains(got, "./cmd/hotam") || contains(got, "./internal/paths") {
		t.Fatalf("got %v (%q)", got, reason)
	}
	// Readers re-run, but their importers do not: no code of theirs changed.
	if !contains(got, "./internal/gate") || contains(got, "./internal/query") {
		t.Fatalf("a domain-file change must select readers only, got %v", got)
	}
}

func TestBuildDefinitionChangeSelectsEverything(t *testing.T) {
	got, _ := selectPackages(fixture(), "", []string{"go.mod"})
	if len(got) != len(fixture()) {
		t.Fatalf("got %d packages, want all %d", len(got), len(fixture()))
	}
}

func TestNoRelevantChangeSelectsNothing(t *testing.T) {
	if got, _ := selectPackages(fixture(), "", []string{"README.txt"}); len(got) != 0 {
		t.Fatalf("got %v, want none", got)
	}
}

func contains(set []string, v string) bool {
	for _, s := range set {
		if s == v {
			return true
		}
	}
	return false
}

// Every selected entry is handed to `go test` as-is, so each must be a
// package pattern ("./cmd/hotam"), never a bare import-like path ("cmd/hotam",
// which go resolves against the standard library and refuses).
func TestEverySelectionIsAGoPackagePattern(t *testing.T) {
	for name, files := range map[string][]string{
		"build definition (everything)": {"Makefile"},
		"one changed package":           {"internal/ontology/x.go"},
	} {
		got, _ := selectPackages(fixture(), "", files)
		if len(got) == 0 {
			t.Fatalf("%s: selected nothing", name)
		}
		for _, entry := range got {
			if entry != "./" && !strings.HasPrefix(entry, "./") {
				t.Errorf("%s: %q is not a ./ package pattern", name, entry)
			}
		}
	}
}

// A package's own data (a fixture under testdata, a file beside its code) is
// read by its own tests: the package re-runs, its importers do not.
func TestPackageDataSelectsItsPackage(t *testing.T) {
	got, _ := selectPackages(fixture(), "", []string{"internal/gate/testdata/corpus/parcels/corpus.json"})
	if !contains(got, "./internal/gate") || contains(got, "./internal/invariants") {
		t.Fatalf("got %v", got)
	}
}

// Both sides of a rename are changes: the old name's users must re-run too.
func TestRenameReportsBothNames(t *testing.T) {
	dir := t.TempDir()
	run := func(args ...string) {
		cmd := exec.Command("git", append([]string{"-c", "user.name=t", "-c", "user.email=t@example.invalid", "-c", "commit.gpgsign=false"}, args...)...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	run("init", "-q")
	if err := os.WriteFile(filepath.Join(dir, "old.go"), []byte("package p\n\nfunc F() {}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	run("add", "old.go")
	run("commit", "-qm", "base")
	run("tag", "base")
	run("mv", "old.go", "new.go")
	run("commit", "-qm", "rename")
	t.Chdir(dir)
	got, err := changedFiles("base")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, []string{"new.go", "old.go"}) {
		t.Fatalf("got %v", got)
	}
}
