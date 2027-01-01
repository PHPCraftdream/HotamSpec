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
		"a word in quotes":     {"-mod=mod '-tags=other,team'", "", true},
		"tags by spaces":       {"'-tags=other team'", "", true},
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
		// What the run shows is about the test where it is, not where the graph has it.
		for link, misplaced := range map[string]bool{"model/impl_test.go:TestA": true, "model/impl_test.go:TestA/x": true, "model/moved_test.go:TestA": false, "model/moved_test.go:TestA/x": false} {
			g.Requirements[0].VerifiedBy = []string{link}
			if got := snapshot.Misplaced(link); (got != "") != misplaced {
				t.Errorf("atoms %v: %s: %q", atoms, link, got)
			}
			for _, outcome := range CollectSpecRowsFromSnapshot(g, snapshot)[g.Requirements[0].ID].outcomes {
				if misplaced && (outcome.passed || !strings.Contains(outcome.problem, "moved_test.go")) {
					t.Errorf("atoms %v: %s is shown as %+v", atoms, link, outcome)
				}
			}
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

// go adds tags of its own, and leaves out what needs C where there is no cgo.
func TestBuildsHereFollowsTheModeOfTheBuild(t *testing.T) {
	dir := t.TempDir()
	raced, plain, native := filepath.Join(dir, "a.go"), filepath.Join(dir, "b.go"), filepath.Join(dir, "c.go")
	rewrite(t, raced, "//go:build race\n\npackage a\n")
	rewrite(t, plain, "//go:build !race\n\npackage a\n")
	rewrite(t, native, "package a\n\nimport \"C\"\n")
	t.Setenv("GOENV", "off")
	for flags, race := range map[string]bool{"": false, "-race": true, "-race=true": true, "-race -race=false": false, "-tags=x -race": true} {
		for _, cgo := range []string{"0", "1"} {
			t.Setenv("GOFLAGS", flags)
			t.Setenv("CGO_ENABLED", cgo)
			for path, want := range map[string]bool{raced: race, plain: !race, native: cgo == "1"} {
				if got, err := BuildsHere(path); err != nil || got != want {
					t.Errorf("%q, cgo %s: %s is built: %v (%v)", flags, cgo, filepath.Base(path), got, err)
				}
			}
		}
	}
}

// A run is asked by name: the link has to name the one file the test can come from.
func TestTestRunsFrom(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	const test = "package a\n\nimport \"testing\"\n\nfunc TestA(t *testing.T) {}\n"
	put := func(name, text string) { rewrite(t, filepath.Join(dir, name), text) }
	put("helper.go", test)
	put("a_test.go", test)
	put("empty_test.go", "package a\n")
	put("ignored_test.go", "//go:build ignore\n\n"+test)
	for name, want := range map[string]string{"helper.go": "no test file", "a_test.go": "", "empty_test.go": "declared in a_test.go", "ignored_test.go": "not built here", "gone_test.go": ""} {
		if err := testRunsFrom(filepath.Join(dir, name), "TestA/x"); (err != nil) != (want != "") || err != nil && !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v", name, err)
		}
	}
	put("outside_test.go", strings.Replace(test, "package a", "package a_test", 1))
	if err := testRunsFrom(filepath.Join(dir, "a_test.go"), "TestA"); err == nil || !strings.Contains(err.Error(), "outside_test.go too") {
		t.Errorf("two tests of one name: %v", err)
	}
}

// What is not built here adds neither tests nor options nor methods.
func TestFilesThatAreNotBuiltDoNotCount(t *testing.T) {
	t.Parallel()
	root := bareModule(t)
	rewrite(t, filepath.Join(root, "model", "z_test.go"), "//go:build ignore\n\npackage model\n\nimport (\n\t\"testing\"\n\n\t\"bare/hotamspec\"\n)\n\nfunc TestB(t *testing.T) { hotamspec.Fact(t, nil, 1, hotamspec.WithCase(nil)) }\n")
	snapshot := &AtomExecutionSnapshot{PackageFiles: map[string]string{}, TestFiles: map[string]map[string]string{}, SourceIndex: &AtomSourceIndex{RecorderImportPath: "bare/hotamspec"}}
	if err := discoverSnapshotAtomTests(root, []string{"model"}, snapshot); err != nil || snapshot.TestFiles["model"]["TestB"] != "" {
		t.Errorf("%v %v", err, snapshot.TestFiles)
	}
}
