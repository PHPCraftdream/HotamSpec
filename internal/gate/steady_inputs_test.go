package gate

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

// Each test of the fixture leaves its name in the file HOTAM_SESSION_MARKER names.
const markingTestSrc = `package model

import (
	"os"
	"testing"
)

func mark(t *testing.T) {
	f, err := os.OpenFile(os.Getenv("HOTAM_SESSION_MARKER"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString(t.Name() + "\n")
	f.Close()
}

func TestA(t *testing.T) {
	mark(t)
	if !Accept() {
		t.Fatal("refused")
	}
}

func TestB(t *testing.T) {
	mark(t)
	if !Accept() {
		t.Fatal("refused")
	}
}

func TestCrashesOnce(t *testing.T) {
	seen, _ := os.ReadFile(os.Getenv("HOTAM_SESSION_MARKER"))
	mark(t)
	if len(seen) == 0 {
		os.Exit(3)
	}
	if !Accept() {
		t.Fatal("refused")
	}
}
`

const (
	acceptingSrc = "package model\n\nfunc Accept() bool { return 1 == 1 }\n"
	refusingSrc  = "package model\n\nfunc Accept() bool { return 1 == 2 }\n"
	markingTest  = "model/impl_test.go"
)

func markingFixture(t *testing.T) (root string, ran func(test string) int) {
	t.Helper()
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	ExecuteAfreshDuring(t)
	marker := filepath.Join(t.TempDir(), "ran")
	t.Setenv("HOTAM_SESSION_MARKER", marker)
	return writeModuleFixture(t, "steady-fixture", "model", acceptingSrc, markingTestSrc), func(test string) int {
		data, err := os.ReadFile(marker)
		if err != nil && !os.IsNotExist(err) {
			t.Fatal(err)
		}
		return strings.Count(string(data), test+"\n")
	}
}

func rewrite(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

// Many callers at once get one run of each test, and every kind of change asks
// for a new one: the code, the test itself, the environment.
func TestLinkedRunIsSharedUntilSomethingChanges(t *testing.T) {
	root, ran := markingFixture(t)
	session := sessionForTest(t)
	cover := []string{"model/impl.go"}
	for i, change := range []struct {
		what string
		make func()
	}{
		{"nothing yet", func() {}},
		{"the code", func() { rewrite(t, filepath.Join(root, "model", "impl.go"), acceptingSrc+"\nconst Added = 1\n") }},
		{"the test", func() { rewrite(t, filepath.Join(root, markingTest), markingTestSrc+"\nconst added = 1\n") }},
		{"the environment", func() { t.Setenv("HOTAM_SESSION_PROFILE", "changed") }},
	} {
		change.make()
		compiled := CompileInvocationCount()
		var callers sync.WaitGroup
		for range 6 {
			for _, test := range []string{"TestA", "TestB"} {
				callers.Go(func() {
					if run := session.RunLinkedTest(root, markingTest, test, cover); run.Err != nil || !run.Passed || len(run.CoverProfile) == 0 {
						t.Errorf("%s changed, %s: %+v", change.what, test, run.TestRunResult)
					}
				})
			}
		}
		callers.Wait()
		if got := CompileInvocationCount() - compiled; got != 1 {
			t.Errorf("%s changed: compiled %d times, want 1", change.what, got)
		}
		if a, b := ran("TestA"), ran("TestB"); a != i+1 || b != i+1 {
			t.Errorf("%s changed: TestA ran %d times and TestB %d in all, want %d", change.what, a, b, i+1)
		}
	}
}

// A package called vendor and a test's data, whatever its name, are inputs like
// any other: a change in them alone takes the pass back. A test binary is not.
func TestAChangeInVendorOrTestDataAsksForANewRun(t *testing.T) {
	root, ran := markingFixture(t)
	const own, data, named = "internal/example/vendor/vendor.go", "model/testdata/vendor/answer", "model/testdata/answer.test"
	put := func(file, text string) { rewrite(t, filepath.Join(root, filepath.FromSlash(file)), text) }
	accepting, refusing := strings.Replace(acceptingSrc, "model", "vendor", 1), strings.Replace(refusingSrc, "model", "vendor", 1)
	put(own, accepting)
	put(data, "yes")
	put(named, "yes")
	put("model/impl.go", `package model

import (
	"os"

	"steady-fixture/internal/example/vendor"
)

func Accept() bool {
	answer, _ := os.ReadFile("testdata/vendor/answer")
	named, _ := os.ReadFile("testdata/answer.test")
	return vendor.Accept() && string(answer) == "yes" && string(named) == "yes"
}
`)
	session := sessionForTest(t)
	for i, step := range []struct {
		file, text string
		pass       bool
	}{
		{own, accepting, true},
		{own, refusing, false},
		{own, accepting, true},
		{data, "no", false},
		{data, "yes", true},
		{named, "no", false},
		{named, "yes", true},
	} {
		put(step.file, step.text)
		if run := session.RunLinkedTest(root, markingTest, "TestA", nil); run.Err != nil || run.Passed != step.pass {
			t.Errorf("step %d, %s: %+v, want passed=%t", i, step.file, run.TestRunResult, step.pass)
		}
		if got := ran("TestA"); got != i+1 {
			t.Errorf("step %d, %s: ran %d times in all, want %d", i, step.file, got, i+1)
		}
	}
	ranBefore := ran("TestA")
	put("model/model.test", "a binary go test left behind")
	if run := session.RunLinkedTest(root, markingTest, "TestA", nil); !run.Passed || ran("TestA") != ranBefore {
		t.Errorf("a build output asked for a new run: %+v", run.TestRunResult)
	}
}

// A crash is no verdict: the next caller gets a new run, which is then shared.
func TestLinkedRunIsRetriedAfterACrash(t *testing.T) {
	root, ran := markingFixture(t)
	session := sessionForTest(t)
	if first := session.RunLinkedTest(root, markingTest, "TestCrashesOnce", nil); first.Err == nil || first.Passed {
		t.Fatalf("the crash = %+v, want an error", first.TestRunResult)
	}
	for range 2 {
		if next := session.RunLinkedTest(root, markingTest, "TestCrashesOnce", nil); next.Err != nil || !next.Passed {
			t.Fatalf("after the crash = %+v, want a pass", next.TestRunResult)
		}
	}
	if got := ran("TestCrashesOnce"); got != 2 {
		t.Errorf("ran %d times, want the crash and one more", got)
	}
}

func TestSteadyInputsAreTakenOnceAndConfirmed(t *testing.T) {
	root, _ := markingFixture(t)
	session := sessionForTest(t)
	walks, worked := InputWalkCount(), 0
	confirmed := session.WithSteadyInputs(func(in *ExecutionSession) {
		worked++
		inner := in.WithSteadyInputs(func(in *ExecutionSession) { // shares the fingerprint, confirms its own result
			for _, test := range []string{"TestA", "TestB", "TestA"} {
				if run := in.RunLinkedTest(root, markingTest, test, nil); !run.Passed {
					t.Errorf("%s: %+v", test, run.TestRunResult)
				}
			}
		})
		if inner != nil {
			t.Error(inner)
		}
	})
	if got := InputWalkCount() - walks; got != 3 || worked != 1 || confirmed != nil {
		t.Errorf("%d fingerprints, work ran %d times, %v; want one at the start, one at the end of each phase and one pass", got, worked, confirmed)
	}
}

// The code turns wrong while the phase runs: the pass taken before that must not
// be the answer.
func TestSteadyInputsRepeatTheWorkWhenTheCodeChanged(t *testing.T) {
	root, _ := markingFixture(t)
	session := sessionForTest(t)
	worked, passed := 0, false
	confirmed := session.WithSteadyInputs(func(in *ExecutionSession) {
		worked++
		passed = in.RunLinkedTest(root, markingTest, "TestA", nil).Passed
		if worked == 1 {
			if !passed {
				t.Error("the first pass must see the right code")
			}
			rewrite(t, filepath.Join(root, "model", "impl.go"), refusingSrc)
		}
		passed = in.RunLinkedTest(root, markingTest, "TestA", nil).Passed
	})
	if worked != 2 || passed || confirmed != nil {
		t.Errorf("work ran %d times and ended with passed=%t, %v; want a second pass that fails", worked, passed, confirmed)
	}
}

func bareModule(t *testing.T) (root string) {
	t.Helper()
	root = t.TempDir()
	rewrite(t, filepath.Join(root, "go.mod"), "module bare\n")
	return root
}

// The code changes under the first pass and under the second: neither result
// describes one state of it, and there is no third try.
func TestSteadyInputsGiveUpWhenTheCodeKeepsChanging(t *testing.T) {
	root, session, worked := bareModule(t), sessionForTest(t), 0
	err := session.WithSteadyInputs(func(in *ExecutionSession) {
		worked++
		if _, err := in.inputsOf(root); err != nil {
			t.Error(err)
		}
		rewrite(t, filepath.Join(root, "code.go"), fmt.Sprintf("package bare // %d\n", worked))
	})
	if err == nil || worked != 2 || errors.Is(err, ErrInputsUnread) || !strings.Contains(err.Error(), "kept changing") {
		t.Errorf("work ran %d times, error %v; want two passes and a change", worked, err)
	}
}

// Files that cannot be read again are not files that changed. The module goes
// away after the first look, or for good before the second.
func TestSteadyInputsTellAReadFailureFromAChange(t *testing.T) {
	for name, back := range map[string]bool{"gone after each look": true, "gone for good": false} {
		root, session, worked := bareModule(t), sessionForTest(t), 0
		err := session.WithSteadyInputs(func(in *ExecutionSession) {
			worked++
			if worked > 1 && back {
				rewrite(t, filepath.Join(root, "go.mod"), "module bare\n")
			}
			if _, err := in.inputsOf(root); err != nil && back {
				t.Error(err)
			}
			if err := os.RemoveAll(root); err != nil {
				t.Error(err)
			}
		})
		if !errors.Is(err, ErrInputsUnread) || !errors.Is(err, fs.ErrNotExist) || strings.Contains(err.Error(), "kept changing") || worked != 2 {
			t.Errorf("%s: work ran %d times, error %v; want a read failure with its cause", name, worked, err)
		}
	}
}

// A module that is there and cannot be read at the first look gets a second one; if
// it stays unread, there is no verdict, whatever the other modules say. A module
// that is not there is for the checks to report.
func TestSteadyInputsNeedEveryModuleRead(t *testing.T) {
	broken := errors.New("the disk refused")
	for name, c := range map[string]struct {
		failures int // of the second module
		absent   bool
		worked   int
		unread   bool
	}{
		"read":                     {0, false, 1, false},
		"read at the second look":  {1, false, 2, false},
		"never read":               {99, false, 2, true},
		"a module that is missing": {0, true, 1, false},
	} {
		good, other, session, worked := bareModule(t), bareModule(t), sessionForTest(t), 0
		if c.absent {
			other = filepath.Join(other, "gone")
		}
		session.readInputs = func(root string) (string, error) {
			if root == other && c.failures > 0 {
				c.failures--
				return "", broken
			}
			return readModuleInputs(root)
		}
		err := session.WithSteadyInputs(func(in *ExecutionSession) {
			worked++
			for _, root := range []string{other, good} {
				_, _ = in.inputsOf(root)
			}
		})
		if worked != c.worked || c.unread != errors.Is(err, ErrInputsUnread) || c.unread != errors.Is(err, broken) || !c.unread && err != nil {
			t.Errorf("%s: work ran %d times, error %v; want %d and unread=%t", name, worked, err, c.worked, c.unread)
		}
	}
}

// Two phases of one session overlap. The one that joined later still answers for
// its own module after the first has gone.
func TestOverlappingPhasesConfirmThemselves(t *testing.T) {
	first, second, third, session := bareModule(t), bareModule(t), bareModule(t), sessionForTest(t)
	look := func(in *ExecutionSession, root string) {
		if _, err := in.inputsOf(root); err != nil {
			t.Error(err)
		}
	}
	firstIn, secondIn, firstDone := make(chan struct{}), make(chan struct{}), make(chan struct{})
	firstWorked, secondWorked := 0, 0
	var phases sync.WaitGroup
	phases.Go(func() {
		defer close(firstDone)
		if err := session.WithSteadyInputs(func(in *ExecutionSession) {
			firstWorked++
			look(in, first)
			if firstWorked == 1 {
				close(firstIn)
				<-secondIn
			}
		}); err != nil {
			t.Error(err)
		}
	})
	phases.Go(func() {
		<-firstIn
		if err := session.WithSteadyInputs(func(in *ExecutionSession) {
			secondWorked++
			look(in, second)
			if secondWorked == 1 {
				close(secondIn)
				look(in, third) // while the first phase confirms its inputs
				<-firstDone
				rewrite(t, filepath.Join(second, "code.go"), "package bare\n")
			}
		}); err != nil {
			t.Error(err)
		}
	})
	phases.Wait()
	if firstWorked != 1 || secondWorked != 2 {
		t.Errorf("the phases worked %d and %d times, want 1 and 2", firstWorked, secondWorked)
	}
}
