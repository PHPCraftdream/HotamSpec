package gate

import (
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
	session.WithSteadyInputs(func() {
		worked++
		session.WithSteadyInputs(func() { // a phase inside belongs to the outer one
			for _, test := range []string{"TestA", "TestB", "TestA"} {
				if run := session.RunLinkedTest(root, markingTest, test, nil); !run.Passed {
					t.Errorf("%s: %+v", test, run.TestRunResult)
				}
			}
		})
	})
	if got := InputWalkCount() - walks; got != 2 || worked != 1 {
		t.Errorf("%d fingerprints, work ran %d times; want one at the start, one at the end and one pass", got, worked)
	}
}

// The code turns wrong while the phase runs: the pass taken before that must not
// be the answer.
func TestSteadyInputsRepeatTheWorkWhenTheCodeChanged(t *testing.T) {
	root, _ := markingFixture(t)
	session := sessionForTest(t)
	worked, passed := 0, false
	session.WithSteadyInputs(func() {
		worked++
		passed = session.RunLinkedTest(root, markingTest, "TestA", nil).Passed
		if worked == 1 {
			if !passed {
				t.Error("the first pass must see the right code")
			}
			rewrite(t, filepath.Join(root, "model", "impl.go"), refusingSrc)
		}
		passed = session.RunLinkedTest(root, markingTest, "TestA", nil).Passed
	})
	if worked != 2 || passed {
		t.Errorf("work ran %d times and ended with passed=%t, want a second pass that fails", worked, passed)
	}
}
