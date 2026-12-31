package gate

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func elsewhere() string {
	if runtime.GOOS == "windows" {
		return "linux"
	}
	return "windows"
}

// The tags may come from the environment or from what go env -w wrote.
func TestBuildsHereKnowsTheTagsOfTheUser(t *testing.T) {
	dir := t.TempDir()
	tagged, untagged, foreign := filepath.Join(dir, "a.go"), filepath.Join(dir, "b.go"), filepath.Join(dir, "c_"+elsewhere()+".go")
	rewrite(t, tagged, "//go:build team && !old\n\npackage a\n")
	rewrite(t, untagged, "//go:build !team\n\npackage a\n")
	rewrite(t, foreign, "package a\n")
	settings := filepath.Join(dir, "settings")
	for name, c := range map[string]struct {
		flags, file string
		team        bool
	}{
		"none":                 {"", "", false},
		"in the environment":   {"-mod=mod -tags=other,team", "", true},
		"the last ones count":  {"-tags=team -tags=old", "", false},
		"written by go env":    {"", "GOFLAGS=--tags=team\n", true},
		"the environment wins": {"-mod=mod", "GOFLAGS=-tags=team\n", false},
	} {
		rewrite(t, settings, c.file)
		t.Setenv("GOENV", settings)
		t.Setenv("GOFLAGS", c.flags)
		for path, want := range map[string]bool{tagged: c.team, untagged: !c.team, foreign: false} {
			if got, err := BuildsHere(path); err != nil || got != want {
				t.Errorf("%s: %s is built: %v (%v), want %v", name, filepath.Base(path), got, err, want)
			}
		}
	}
	rewrite(t, settings, "GOOS="+elsewhere()+"\n")
	t.Setenv("GOFLAGS", "")
	if got, err := BuildsHere(foreign); err != nil || !got {
		t.Errorf("the user builds for %s: %v (%v)", elsewhere(), got, err)
	}
}

// Go finds a test by its name in the package: the graph may name the file it was in.
func TestSnapshotNamesTheFileThatHoldsTheTest(t *testing.T) {
	root, _ := markingFixture(t)
	test := filepath.Join(root, "model", "impl_test.go")
	text, err := os.ReadFile(test)
	if err != nil {
		t.Fatal(err)
	}
	rewrite(t, filepath.Join(root, "model", "moved_test.go"), string(text))
	rewrite(t, test, "package model\n")
	rewrite(t, filepath.Join(root, "model", "other_"+elsewhere()+"_test.go"), string(text))
	for _, atoms := range []bool{false, true} {
		g := markingGraph(root, "TestA")
		if atoms {
			g.SelfExecutingAtoms, g.SelfExecutingAtomPackages, g.AtomRecorderImportPath = true, []string{"model"}, "steady-fixture/hotamspec"
		}
		snapshot, err := sessionForTest(t).CollectAtomExecutionSnapshotForPackages(g, nil)
		if err != nil || snapshot.DiscoveryErr != nil || snapshot.SourceErr != nil {
			t.Fatalf("%v %+v", err, snapshot)
		}
		if got := snapshot.TestFiles["model"]["TestA"]; got != "model/moved_test.go" {
			t.Errorf("atoms %v: TestA is in %q", atoms, got)
		}
	}
}

// One atom test per system is one test; two that are both built are not.
func TestAtomTestOfAnotherSystemIsNoDuplicate(t *testing.T) {
	t.Parallel()
	const text = "package model\n\nimport (\n\t\"testing\"\n\n\t\"bare/hotamspec\"\n)\n\nfunc TestA(t *testing.T) { hotamspec.Fact(t, nil, 1) }\n"
	for second, refused := range map[string]bool{"a_" + elsewhere() + "_test.go": false, "z_" + elsewhere() + "_test.go": false, "z_test.go": true} {
		root := bareModule(t)
		rewrite(t, filepath.Join(root, "model", "impl_test.go"), text)
		rewrite(t, filepath.Join(root, "model", second), text)
		snapshot := &AtomExecutionSnapshot{PackageFiles: map[string]string{}, TestFiles: map[string]map[string]string{}}
		err := discoverSnapshotAtomTests(root, []string{"model"}, snapshot)
		if (err != nil) != refused || err != nil && !strings.Contains(err.Error(), "duplicate test TestA") {
			t.Errorf("%s: %v", second, err)
		}
		if got := snapshot.TestFiles["model"]["TestA"]; !refused && got != "model/impl_test.go" {
			t.Errorf("%s: TestA is in %q", second, got)
		}
	}
}

func TestResolveSpecTest_ReadsTheNamesOfTheImports(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	put := func(imports, body string) SpecTestResult {
		t.Helper()
		rewrite(t, filepath.Join(root, "a_test.go"), "package a\n\nimport (\n"+imports+"\n)\n\n"+body+"\n")
		result, err := ResolveSpecTest(root, "a_test.go", "TestA", "example.org/recorder/canon")
		if err != nil {
			t.Fatal(err)
		}
		return result
	}
	if !put(`tt "testing"`, "func TestA(t *tt.T) { t.Fatal() }").Found {
		t.Error("testing under another name is testing")
	}
	if put(`testing "example.org/other"`, "func TestA(t *testing.T) { t.Fatal() }").Found {
		t.Error("another package's T is no test")
	}
	if got := put("\"testing\"\n\"example.org/recorder/canon\"", `func TestA(t *testing.T) { hotamspec.Fact(t, nil, 1) }`); !got.HasScenario || !got.HasTeeth {
		t.Errorf("the recorder is package hotamspec wherever it lies: %+v", got)
	}
	if got := put("\"testing\"\nstory \"example.org/recorder/canon\"", `func TestA(t *testing.T) { story.NewScenario(t, "R-a", "a") }`); !got.HasScenario {
		t.Errorf("a renamed recorder tells stories too: %+v", got)
	}
}

func TestReferenceIntoAMissingPackageStays(t *testing.T) {
	t.Parallel()
	snapshot := &AtomExecutionSnapshot{PackageFiles: map[string]string{}, TestFiles: map[string]map[string]string{}}
	addSnapshotTestReference(snapshot, "gone/a_test.go:TestA/x")
	placeDeclaredTests(t.TempDir(), snapshot)
	if got := snapshot.TestFiles["gone"]["TestA"]; got != "gone/a_test.go" {
		t.Errorf("a package that is not there keeps the reference: %q", got)
	}
}
