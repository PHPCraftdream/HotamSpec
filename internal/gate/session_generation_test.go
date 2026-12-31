package gate

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func markingGraph(root string, tests ...string) *ontology.Graph {
	g := &ontology.Graph{DomainDir: root}
	for _, test := range tests {
		g.Requirements = append(g.Requirements, ontology.Requirement{ID: "R-" + test, VerifiedBy: []string{markingTest + ":" + test}})
	}
	return g
}

func passedIn(t *testing.T, snapshot *AtomExecutionSnapshot, test string) bool {
	t.Helper()
	run, ok := snapshot.PackageRuns["model"]
	if !ok || run.PackageErr() != nil || run.CompileFailed {
		t.Fatalf("no run of the package: %+v", snapshot.PackageRuns)
	}
	return run.ForTest(test).Passed
}

// The files change between the fingerprint and the build. The collection is refused,
// and what it built must not answer for the files as they were.
func TestRefusedSnapshotLeavesNoBuildBehind(t *testing.T) {
	root, _ := markingFixture(t)
	impl := filepath.Join(root, "model", "impl.go")
	rewrite(t, impl, refusingSrc)
	session, looks := sessionForTest(t), 0
	session.readInputs = func(root string) (string, error) {
		hash, err := readModuleInputs(root)
		if looks++; looks == 1 {
			rewrite(t, impl, acceptingSrc)
		}
		return hash, err
	}
	g := markingGraph(root, "TestA")
	if _, err := session.CollectAtomExecutionSnapshotForPackages(g, nil); err == nil || !strings.Contains(err.Error(), "changed while collecting") {
		t.Fatalf("the change must be noticed: %v", err)
	}
	rewrite(t, impl, refusingSrc)
	snapshot, err := session.CollectAtomExecutionSnapshotForPackages(g, nil)
	if err != nil {
		t.Fatal(err)
	}
	if passedIn(t, snapshot, "TestA") {
		t.Error("the code refuses; the pass came from a build of other code")
	}
}

// A request from outside a phase is about the files now, not when the phase began.
func TestSnapshotOutsideAPhaseLooksForItself(t *testing.T) {
	root, _ := markingFixture(t)
	session, g, worked := sessionForTest(t), markingGraph(root, "TestA"), 0
	err := session.WithSteadyInputs(func(in *ExecutionSession) {
		if worked++; worked > 1 {
			return
		}
		before, err := in.CollectAtomExecutionSnapshotForPackages(g, nil)
		if err != nil || !passedIn(t, before, "TestA") {
			t.Errorf("the phase sees the right code: %v", err)
		}
		rewrite(t, filepath.Join(root, "model", "impl.go"), refusingSrc)
		outside, err := session.CollectAtomExecutionSnapshotForPackages(g, nil)
		if err != nil || passedIn(t, outside, "TestA") {
			t.Errorf("a request outside got the old pass: %v", err)
		}
	})
	if err != nil || worked != 2 {
		t.Errorf("the phase worked %d times: %v", worked, err)
	}
}

func TestAChangeInALocalModuleAsksForANewRun(t *testing.T) {
	const lib = "package lib\n\nfunc Accept() bool { return "
	for name, link := range map[string]func(t *testing.T, root, lib string){
		"replace": func(t *testing.T, root, _ string) {
			rewrite(t, filepath.Join(root, "go.mod"), "module steady-fixture\n\ngo 1.21\n\nrequire example.org/lib v0.0.0\n\nreplace (\n\texample.org/lib => ./lib // beside it\n)\n")
		},
		"workspace": func(t *testing.T, root, lib string) {
			rewrite(t, filepath.Join(root, "go.mod"), "module steady-fixture\n\ngo 1.21\n")
			work := filepath.Join(t.TempDir(), "go.work")
			rewrite(t, work, "go 1.21\n\nuse (\n\t"+filepath.ToSlash(root)+"\n\t"+filepath.ToSlash(lib)+"\n)\n")
			t.Setenv("GOWORK", work)
		},
	} {
		t.Run(name, func(t *testing.T) {
			root, _ := markingFixture(t)
			dir := filepath.Join(root, "lib")
			rewrite(t, filepath.Join(dir, "go.mod"), "module example.org/lib\n\ngo 1.21\n")
			rewrite(t, filepath.Join(root, "model", "impl.go"), "package model\n\nimport \"example.org/lib\"\n\nfunc Accept() bool { return lib.Accept() }\n")
			link(t, root, dir)
			session := sessionForTest(t)
			for _, accept := range []bool{true, false, true} {
				rewrite(t, filepath.Join(dir, "lib.go"), lib+map[bool]string{true: "1 == 1", false: "1 == 2"}[accept]+" }\n")
				if run := session.RunLinkedTest(root, markingTest, "TestA", nil); run.Err != nil || run.CompileFailed || run.Passed != accept {
					t.Errorf("the library accepts: %v, the run: %+v", accept, run.TestRunResult)
				}
			}
		})
	}
}

func TestLocalModules(t *testing.T) {
	t.Setenv("GOWORK", "off")
	root := t.TempDir()
	rewrite(t, filepath.Join(root, "go.mod"), `module "example.org/shop" // the shop
require example.org/a v1.0.0
replace example.org/a => ../a
replace example.org/b v1.2.3 => example.org/fork v1.0.0
replace (
	example.org/c v1.0.0 => ./c
	"example.org/d" => "./d"
)
`)
	outer, err := outerInputsOf(root)
	dirs := outer.dirs
	want := []string{filepath.Join(filepath.Dir(root), "a"), filepath.Join(root, "c"), filepath.Join(root, "d")}
	slices.Sort(want)
	if err != nil || strings.Join(dirs, "|") != strings.Join(want, "|") {
		t.Errorf("local modules %v (%v), want %v", dirs, err, want)
	}
	for text, want := range map[string]string{
		"module example.org/shop\n": "example.org/shop", "module\t\"example.org/shop\" // the shop\r\n": "example.org/shop",
		"// module old\nmodule shop\n": "shop", "go 1.25\n": "",
	} {
		if got, ok := ModulePath([]byte(text)); got != want || ok != (want != "") {
			t.Errorf("%q: module %q, %v", text, got, ok)
		}
	}
}

// The run under way read the document before it was written: whoever asks after
// ForgetRuns gets a run of its own, and the old one is not kept.
func TestForgottenRunAnswersNobodyNew(t *testing.T) {
	t.Parallel()
	session := sessionForTest(t)
	key := cacheKey{testName: "TestA"}
	started, release, old := make(chan struct{}), make(chan struct{}), make(chan string)
	answer := func(text string) RecordingResult {
		return RecordingResult{TestRunResult: TestRunResult{Output: text}}
	}
	go func() {
		old <- session.singleflightRun(key, "same", func() RecordingResult {
			close(started)
			<-release
			return answer("old")
		}).Output
	}()
	<-started
	session.ForgetRuns()
	if got := session.singleflightRun(key, "same", func() RecordingResult { return answer("new") }).Output; got != "new" {
		t.Errorf("asked after the change and got the %s run", got)
	}
	close(release)
	if got := <-old; got != "old" {
		t.Errorf("who asked before got the %s run", got)
	}
	if got := session.singleflightRun(key, "same", func() RecordingResult { return answer("third") }).Output; got != "new" {
		t.Errorf("the run kept is the %s one", got)
	}
}

func TestCloseWaitsForAPhase(t *testing.T) {
	t.Parallel()
	root, session := bareModule(t), NewExecutionSession()
	closed := make(chan error, 1)
	err := session.WithSteadyInputs(func(in *ExecutionSession) {
		go func() { closed <- session.Close() }()
		for { // until Close has begun
			if err := session.begin(); err != nil {
				break
			}
			session.users.Done()
			time.Sleep(time.Millisecond)
		}
		if err := in.begin(); err != nil {
			t.Errorf("an admitted phase finishes its work: %v", err)
		} else {
			in.users.Done()
		}
		in.ForgetRuns()
		if _, err := in.inputsOf(root); err != nil {
			t.Error(err)
		}
		select {
		case <-closed:
			t.Error("closed under a running phase")
		default:
		}
	})
	if err != nil {
		t.Error(err)
	}
	if err := <-closed; err != nil {
		t.Error(err)
	}
	if err := session.WithSteadyInputs(func(*ExecutionSession) { t.Error("worked in a closed session") }); err == nil {
		t.Error("a closed session admits no phase")
	}
}

// A crash is no verdict. The checks of one phase read it once; the next request
// tries again although nothing changed.
func TestSnapshotOfACrashIsNotKept(t *testing.T) {
	root, ran := markingFixture(t)
	session, g := sessionForTest(t), markingGraph(root, "TestCrashesOnce")
	err := session.WithSteadyInputs(func(in *ExecutionSession) {
		first, err := in.CollectAtomExecutionSnapshotForPackages(g, nil)
		second, again := in.CollectAtomExecutionSnapshotForPackages(g, nil)
		if err != nil || again != nil || first != second {
			t.Errorf("one phase, one result: %v, %v", err, again)
		}
		if first.PackageRuns["model"].PackageErr() == nil {
			t.Error("the crash must be seen")
		}
	})
	if err != nil || ran("TestCrashesOnce") != 1 {
		t.Errorf("ran %d times: %v", ran("TestCrashesOnce"), err)
	}
	for range 2 {
		snapshot, err := session.CollectAtomExecutionSnapshotForPackages(g, nil)
		if err != nil || !passedIn(t, snapshot, "TestCrashesOnce") {
			t.Errorf("after the crash: %v", err)
		}
	}
	if got := ran("TestCrashesOnce"); got != 2 {
		t.Errorf("ran %d times, want the crash and one more", got)
	}
}

func TestSourcesThatCouldNotBeReadAreReadAgain(t *testing.T) {
	t.Parallel()
	root, session := bareModule(t), sessionForTest(t)
	g := &ontology.Graph{DomainDir: root, SelfExecutingAtoms: true, SelfExecutingAtomPackages: []string{"model"}, AtomRecorderImportPath: "bare/hotamspec"}
	if _, err := session.sourceIndexForGraph(g, "same"); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("no package yet: %v", err)
	}
	rewrite(t, filepath.Join(root, "model", "a.go"), "package model\n")
	if _, err := session.sourceIndexForGraph(g, "same"); err != nil {
		t.Errorf("the failure was remembered: %v", err)
	}
}

// What a test prints is not its verdict.
func TestVerdictIsNotReadFromTheOutput(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	root := writeVerdictFixture(t, `package model

import (
	"fmt"
	"testing"
)

const talk = "FAIL expected input\nFAIL expected input\npanic: test timed out after 1s\n# model\n[build failed]\n"

func TestTalks(t *testing.T) { fmt.Print(talk) }

func TestFails(t *testing.T) {
	fmt.Print("FAIL\n# model\n[build failed]\n")
	t.Fatal("wrong")
}
`)
	for name, run := range map[string]func(test string) RecordingResult{
		"linked": func(test string) RecordingResult {
			return RunVerifiedByTestRecording(root, "model/impl_test.go", test, "")
		},
		"atom": func(test string) RecordingResult {
			return sessionForTest(t).RunAtomTestRecording(root, "model/impl_test.go", test, "")
		},
	} {
		if got := run("TestTalks").ForTest("TestTalks"); !got.Passed || got.Err != nil {
			t.Errorf("%s: a passing test that talks: %+v", name, got)
		}
		if got := run("TestFails").ForTest("TestFails"); got.Passed || got.CompileFailed || got.Err != nil {
			t.Errorf("%s: a failing test is a failing test: %+v", name, got)
		}
	}
}

func TestBuildFailureBlamesTheCodeOrTheMachine(t *testing.T) {
	t.Parallel()
	for output, code := range map[string]bool{
		"# example.org/x/model\nmodel/impl.go:3:7: undefined: missing\n":                     true,
		"model\\impl_test.go:5:2: expected declaration\n":                                    true,
		"go: errors parsing go.mod:\ngo.mod:3: unknown directive: requires\n":                true,
		"model/a.go:4:2: no required module provides package example.org/y\n":                true,
		"# example.org/x/model\nimport cycle not allowed\n":                                  true,
		"go build example.org/x: copying /tmp/b001/_pkg_.a: no space left on device\n":       false,
		"model/impl.go:3:7: write /tmp/go-build1: There is not enough space on the disk.\n":  false,
		"# example.org/x/model\ncompile: signal: killed\n":                                   false,
		"go: example.org/y@v1.0.0: Get \"https://proxy\": dial tcp: lookup proxy: timeout\n": false,
		"exit status 2\n": false,
		"":                false,
	} {
		if got := blamesSources(output); got != code {
			t.Errorf("%q is the fault of the code: %v, want %v", output, got, code)
		}
	}
}

// A fixture past its age is either taken or swept, never both.
func TestAgedFixtureIsTakenUnderTheLockOfTheSweep(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	put := func(name string, age time.Duration) string {
		t.Helper()
		dir := filepath.Join(root, name)
		rewrite(t, filepath.Join(dir, fixtureCacheCompleteMarker), "x")
		at := time.Now().Add(-age)
		if err := os.Chtimes(filepath.Join(dir, fixtureCacheCompleteMarker), at, at); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	taken, left, young := put("taken", 2*fixtureCacheMaxAge), put("left", 2*fixtureCacheMaxAge), put("young", time.Hour)
	if !reuseFixture(taken) || !reuseFixture(young) {
		t.Error("a complete fixture is taken, whatever its age")
	}
	sweepFixtures(root)
	if !fixtureCachePublishedComplete(taken) || !fixtureCachePublishedComplete(young) {
		t.Error("a fixture in use was swept")
	}
	if fixtureCachePublishedComplete(left) || reuseFixture(left) {
		t.Error("a fixture nobody asks for stays")
	}
}

// Two graphs over the same code ask for the same tests: they run once, and again after
// ForgetRuns or a change.
func TestSnapshotsOfTwoGraphsShareTheRuns(t *testing.T) {
	root, ran := markingFixture(t)
	session := sessionForTest(t)
	first, second := markingGraph(root, "TestA"), markingGraph(root, "TestA")
	second.Requirements[0].Why = "worded otherwise"
	collect := func(want int, when string) {
		t.Helper()
		for _, g := range []*ontology.Graph{first, second} {
			snapshot, err := session.CollectAtomExecutionSnapshotForPackages(g, nil)
			if err != nil || !passedIn(t, snapshot, "TestA") {
				t.Fatalf("%s: %v", when, err)
			}
		}
		if got := ran("TestA"); got != want {
			t.Errorf("%s: ran %d times in all, want %d", when, got, want)
		}
	}
	collect(1, "at first")
	session.ForgetRuns()
	collect(2, "after ForgetRuns")
	rewrite(t, filepath.Join(root, "model", "impl.go"), acceptingSrc+"\nconst Added = 1\n")
	collect(3, "after a change")
}
