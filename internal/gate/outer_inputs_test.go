package gate

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

const (
	acceptingLib = "package lib\n\nfunc Accept() bool { return 1 == 1 }\n"
	refusingLib  = "package lib\n\nfunc Accept() bool { return 1 == 2 }\n"
)

// usesLib makes the fixture at root ask example.org/lib whether to accept.
func usesLib(t *testing.T, root string) {
	t.Helper()
	rewrite(t, filepath.Join(root, "go.mod"), "module steady-fixture\n\ngo 1.21\n\nrequire example.org/lib v1.0.0\n")
	rewrite(t, filepath.Join(root, "model", "impl.go"), "package model\n\nimport \"example.org/lib\"\n\nfunc Accept() bool { return lib.Accept() }\n")
}

func passes(t *testing.T, s *ExecutionSession, root string) bool {
	t.Helper()
	run := s.RunLinkedTest(root, markingTest, "TestA", nil)
	if run.Err != nil {
		t.Fatalf("no verdict: %v\n%s", run.Err, run.Output)
	}
	return run.Passed && !run.CompileFailed
}

// The directories stay the same and swap their roles: only the text of go.work tells.
func TestSwappedReplacesOfAWorkspaceAskForANewRun(t *testing.T) {
	root, _ := markingFixture(t)
	usesLib(t, root)
	top := t.TempDir()
	for dir, text := range map[string]string{"old": acceptingLib, "new": refusingLib} {
		rewrite(t, filepath.Join(top, dir, "go.mod"), "module example.org/lib\n\ngo 1.21\n")
		rewrite(t, filepath.Join(top, dir, "lib.go"), text)
	}
	work := filepath.Join(top, "go.work")
	arrange := func(first, second string) {
		rewrite(t, work, "go 1.21\n\nuse "+filepath.ToSlash(root)+"\n\nreplace example.org/lib v1.0.0 => ./"+first+"\n\nreplace example.org/lib v1.1.0 => ./"+second+"\n")
	}
	t.Setenv("GOWORK", work)
	t.Setenv("GOFLAGS", "-mod=readonly")
	t.Setenv("GONOSUMDB", "*")
	t.Setenv("GOPROXY", "off")
	session := sessionForTest(t)
	arrange("old", "new")
	before, err := readModuleInputs(root)
	if err != nil {
		t.Fatal(err)
	}
	if !passes(t, session, root) {
		t.Fatal("the old library accepts")
	}
	arrange("new", "old")
	if after, err := readModuleInputs(root); err != nil || after == before {
		t.Errorf("one fingerprint for two builds (%v)", err)
	}
	if passes(t, session, root) {
		t.Error("the new library refuses; the pass is of the old one")
	}
	// The module leaves the workspace.
	arrange("old", "new")
	rewrite(t, work, "go 1.21\n\nreplace example.org/lib v1.0.0 => ./old\n\nreplace example.org/lib v1.1.0 => ./new\n")
	if after, err := readModuleInputs(root); err != nil || after == before {
		t.Errorf("a module in the workspace and out of it look alike (%v)", err)
	}
}

// Every used module is a main module, so go obeys its replaces.
func TestReplacesOfUsedModulesAreInputs(t *testing.T) {
	top := t.TempDir()
	put := func(path, text string) { rewrite(t, filepath.Join(top, filepath.FromSlash(path)), text) }
	put("a/go.mod", "module example.org/a\n")
	put("b/go.mod", "module example.org/b\n\nreplace example.org/c => ../c\n")
	put("c/go.mod", "module example.org/c\n\nreplace example.org/d => ../d\n")
	put("c/lib.go", "package c\n")
	put("d/go.mod", "module example.org/d\n")
	put("go.work", "go 1.21\n\nuse (\n\t./a\n\t./b\n\t./gone\n)\n")
	inputs := func() string {
		t.Helper()
		hash, err := readModuleInputs(filepath.Join(top, "a"))
		if err != nil {
			t.Fatal(err)
		}
		return hash
	}
	t.Setenv("GOWORK", "")
	before := inputs()
	put("d/lib.go", "package d\n")
	if inputs() != before {
		t.Error("c is no main module: its replaces do not hold")
	}
	put("c/lib.go", "package c\n\nconst Changed = 1\n")
	changed := inputs()
	if changed == before {
		t.Error("a change in c was not seen")
	}
	put("vendor/modules.txt", "## workspace\n")
	if inputs() == changed {
		t.Error("the vendor directory of the workspace was not seen")
	}
	for _, sums := range []string{"example.org/lib v1.0.0 h1:a=\n", "example.org/lib v1.0.0 h1:b=\n"} {
		before = inputs()
		put("go.work.sum", sums)
		if inputs() == before {
			t.Error("the sums of the workspace were not seen")
		}
	}
	before = inputs()
	t.Setenv("GOWORK", "auto")
	if inputs() != before {
		t.Error("auto is the search go does without a setting")
	}
	t.Setenv("GOWORK", "off")
	before = inputs()
	put("c/lib.go", "package c\n")
	if inputs() != before {
		t.Error("without the workspace a does not know c")
	}
}

// The code changes after it was fingerprinted and before it is compiled, and changes
// back once the answer is given. No phase is there to notice.
func TestARunOutsideAPhaseConfirmsItsCode(t *testing.T) {
	root, _ := markingFixture(t)
	impl := filepath.Join(root, "model", "impl.go")
	for name, run := range map[string]func(s *ExecutionSession) RecordingResult{
		"linked": func(s *ExecutionSession) RecordingResult { return s.RunLinkedTest(root, markingTest, "TestA", nil) },
		"atom": func(s *ExecutionSession) RecordingResult {
			return s.RunAtomTestRecording(root, markingTest, "TestA", "")
		},
	} {
		rewrite(t, impl, refusingSrc)
		session, looks := sessionForTest(t), 0
		session.readInputs = func(root string) (string, error) {
			hash, err := readModuleInputs(root)
			if looks++; looks == 1 {
				rewrite(t, impl, acceptingSrc)
			}
			return hash, err
		}
		if got := run(session); got.Err == nil || got.Passed || !strings.Contains(got.Err.Error(), "changed while the test ran") {
			t.Errorf("%s: the change went unnoticed: %+v", name, got.TestRunResult)
		}
		rewrite(t, impl, refusingSrc)
		if got := run(session); got.ForTest("TestA").Passed {
			t.Errorf("%s: the code refuses; the pass is of other code", name)
		}
	}
}

// Two requests of one phase share the environment or the phase works again.
func TestAPhaseHasOneEnvironment(t *testing.T) {
	root, session := bareModule(t), sessionForTest(t)
	worked := 0
	work := func(times int) func(*ExecutionSession) {
		return func(in *ExecutionSession) {
			if _, err := in.inputsOf(root); err != nil {
				t.Error(err)
			}
			if worked++; worked <= times {
				t.Setenv("HOTAM_SESSION_PROFILE", strings.Repeat("x", 10*times+worked))
			}
		}
	}
	if err := session.WithSteadyInputs(work(1)); err != nil || worked != 2 {
		t.Errorf("changed once: worked %d times, %v", worked, err)
	}
	worked = 0
	if err := session.WithSteadyInputs(work(5)); err == nil || !strings.Contains(err.Error(), "the environment changed") {
		t.Errorf("changed every time: %v", err)
	}
}

// go env -w writes to a file; what it holds is part of the environment.
func TestGoSettingsOfTheUserAreRead(t *testing.T) {
	dir := t.TempDir()
	plain, linking := filepath.Join(dir, "plain"), filepath.Join(dir, "linking")
	rewrite(t, plain, "GOFLAGS=-mod=mod\n")
	rewrite(t, linking, "GOFLAGS=-ldflags=-X=main.v=1\n")
	t.Setenv("GOFLAGS", "") // restored after the test
	if err := os.Unsetenv("GOFLAGS"); err != nil {
		t.Fatal(err)
	}
	profiles := map[string]bool{}
	ask := func(file string, want bool) {
		t.Helper()
		t.Setenv("GOENV", file)
		if got := goFlagsSetLinker(t.Context(), dir); got != want {
			t.Errorf("%s: %v, want %v", filepath.Base(file), got, want)
		}
		profiles[executionProfile()] = true
	}
	ask(plain, false)
	ask(linking, true)
	rewrite(t, linking, "GOFLAGS=-mod=mod\n")
	ask(linking, false)
	if len(profiles) != 3 {
		t.Errorf("%d profiles of 3 settings", len(profiles))
	}
}

func TestServersAndPermissionsAreNoFaultOfTheCode(t *testing.T) {
	t.Parallel()
	for output, code := range map[string]bool{
		"model/a.go:4:2: example.org/lib@v1.0.0: reading https://proxy/lib.mod: 503 Service Unavailable\nFAIL example.org/app [setup failed]\n": false,
		"model/a.go:4:2: open /src/lib/a.go: permission denied\n":                                                                               false,
		"model\\a.go:4:2: open C:\\src\\a.go: Access is denied.\r\n":                                                                            false,
		"go: example.org/lib@v1.0.0: reading https://proxy/lib.mod: 403 Forbidden\n":                                                            false,
		"model/a.go:4:2: example.org/lib@v9.0.0: reading https://proxy/lib.mod: 404 Not Found\n":                                                true,
		"model/a.go:4:9: cannot use \"503 Service Unavailable\" as int value\n":                                                                 true,
		"model/a.go:4:2: example.org/lib@v1.0.0: reading https://proxy/lib.zip: unexpected EOF\nFAIL example.org/app [setup failed]\n":          false,
		"model/a.go:4:2: example.org/lib@v1.0.0: Get \"https://proxy/lib.mod\": unexpected EOF\n":                                               false,
		"model/a.go:9:2: syntax error: unexpected EOF, expected }\nFAIL example.org/app [setup failed]\n":                                       true,
		"model/a.go:503:9: undefined: missing\n":                                                                                                true,
	} {
		if got := blamesSources(output); got != code {
			t.Errorf("%q is the fault of the code: %v, want %v", output, got, code)
		}
	}
}

// One test prints the words of a time-out, another fails: nobody ran out of time.
func TestPrintedTimeoutIsNoTimeout(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	root := writeVerdictFixture(t, `package model

import (
	"fmt"
	"testing"
	"time"
)

func TestTalks(t *testing.T) { fmt.Print("panic: test timed out after 1s\n") }

func TestFails(t *testing.T) {
	fmt.Print("panic: test timed out after 1s\n")
	t.Fatal("wrong")
}

func TestHangs(t *testing.T) { time.Sleep(time.Hour) }
`)
	session := sessionForTest(t)
	both := session.runAtomRecording(root, "model/impl_test.go", "^(TestTalks|TestFails)$", nil, "", nil)
	if got := both.ForTest("TestTalks"); !got.Passed || got.Err != nil {
		t.Errorf("the one that talks: %+v", got)
	}
	if got := both.ForTest("TestFails"); got.Passed || got.Err != nil {
		t.Errorf("the one that fails: %+v", got)
	}
	if got := session.RunLinkedTest(root, "model/impl_test.go", "TestFails", nil); got.Passed || got.Err != nil {
		t.Errorf("alone: %+v", got.TestRunResult)
	}
	t.Setenv(testExecTimeoutEnv, (2 * time.Second).String())
	if got := session.RunLinkedTest(root, "model/impl_test.go", "TestHangs", nil); got.Err == nil || !strings.Contains(got.Err.Error(), "did not finish within") {
		t.Errorf("the one that hangs: %+v", got.TestRunResult)
	}
}

func TestCutEventsAreNoVerdicts(t *testing.T) {
	t.Parallel()
	const whole = `{"Action":"pass","Test":"TestA"}` + "\n"
	for _, c := range []struct {
		text string
		cut  bool
	}{{whole, false}, {whole, true}, {whole + `{"Action":"fa`, true}} {
		text, cut := c.text, c.cut
		events := &limitedExecutionBuffer{overflow: cut}
		events.buffer.WriteString(text)
		_, verdicts, err := wholeEvents(events)
		if cut && (err == nil || verdicts != nil || !strings.Contains(err.Error(), "exceed")) || !cut && (err != nil || len(verdicts) != 1) {
			t.Errorf("%q, cut %v: %v %v", text, cut, verdicts, err)
		}
	}
}

// A test file that could not be read when tests were looked for is looked for again,
// though no input changed.
func TestDiscoveryThatCouldNotReadIsTriedAgain(t *testing.T) {
	t.Parallel()
	root, session := bareModule(t), sessionForTest(t)
	rewrite(t, filepath.Join(root, "model", "a.go"), "package model\n")
	target := filepath.Join(t.TempDir(), "late_test.go")
	if err := os.Symlink(target, filepath.Join(root, "model", "late_test.go")); err != nil {
		t.Skipf("no symbolic links here: %v", err)
	}
	g := &ontology.Graph{DomainDir: root, SelfExecutingAtoms: true, SelfExecutingAtomPackages: []string{"model"}, AtomRecorderImportPath: "bare/hotamspec"}
	first, err := session.CollectAtomExecutionSnapshotForPackages(g, nil)
	if err != nil || first.SourceErr != nil || first.DiscoveryErr == nil {
		t.Fatalf("the file is not there yet: %+v, %v", first, err)
	}
	rewrite(t, target, "package model\n")
	second, err := session.CollectAtomExecutionSnapshotForPackages(g, nil)
	if err != nil || second.DiscoveryErr != nil {
		t.Errorf("the failure was remembered: %+v, %v", second, err)
	}
}

// A build and a test read bytes, an embedded file wherever it lies and the files GOFLAGS
// names; a journal is the same on a checkout with other line endings.
func TestInputsAreWhatABuildReads(t *testing.T) {
	root := t.TempDir()
	put := func(file, text string) { rewrite(t, filepath.Join(root, filepath.FromSlash(file)), text) }
	put("go.mod", "module m\n")
	put("p/p.go", "package p\n\nimport _ \"embed\"\n\n//go:embed .assets/value.txt payload.test\nvar text string\n")
	put("p/.assets/value.txt", "1\n")
	put("p/payload.test", "1\n")
	put("p/.assets/other.txt", "1\n")
	put("p/testdata/input.txt", "a\nb\n")
	put("over/p.go", "package p\n")
	put("over.json", `{"Replace":{"p/p.go":"`+filepath.ToSlash(filepath.Join(root, ".over", "p.go"))+`"}}`)
	put(".over/p.go", "package p\n")
	t.Setenv("GOENV", "off")
	t.Setenv("GOFLAGS", "-overlay=over.json")
	inputs := func(portable bool) string {
		t.Helper()
		hash, err := moduleInputs(root, portable)
		if err != nil {
			t.Fatal(err)
		}
		return hash
	}
	for _, c := range []struct {
		file, text string
		build      bool
		journal    bool
	}{
		{"p/testdata/input.txt", "a\r\nb\r\n", true, false},
		{"p/.assets/value.txt", "2\n", true, true},
		{"p/payload.test", "2\n", true, true},
		{"p/.assets/other.txt", "2\n", false, false},
		{".over/p.go", "package p\n\nconst A = 1\n", true, true},
	} {
		build, journal := inputs(false), inputs(true)
		put(c.file, c.text)
		if got := inputs(false) != build; got != c.build {
			t.Errorf("%s: a build sees the change: %v", c.file, got)
		}
		if got := inputs(true) != journal; got != c.journal {
			t.Errorf("%s: the journal sees the change: %v", c.file, got)
		}
	}
}

// A phase runs code that changed after its fingerprint. Who waits for that run from
// outside, or finds it in the cache, gets no verdict on the code it asked about.
func TestAnswerOfAPhaseIsConfirmedForThoseOutside(t *testing.T) {
	root, _ := markingFixture(t)
	impl := filepath.Join(root, "model", "impl.go")
	rewrite(t, impl, refusingSrc)
	session := sessionForTest(t)
	err := session.WithSteadyInputs(func(in *ExecutionSession) {
		if _, err := in.inputsOf(root); err != nil {
			t.Fatal(err)
		}
		looks := 0
		session.readInputs = func(root string) (string, error) {
			hash, err := readModuleInputs(root)
			if looks++; looks == 1 { // the one outside asks about the code that refuses
				rewrite(t, impl, acceptingSrc)
				in.RunLinkedTest(root, markingTest, "TestA", nil)
			}
			return hash, err
		}
		if got := session.RunLinkedTest(root, markingTest, "TestA", nil); got.Passed || got.Err == nil {
			t.Errorf("a pass of other code: %+v", got.TestRunResult)
		}
		session.readInputs = readModuleInputs
		rewrite(t, impl, refusingSrc)
	})
	if err != nil {
		t.Error(err)
	}
}
