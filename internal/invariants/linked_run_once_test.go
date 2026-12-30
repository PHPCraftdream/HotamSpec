package invariants

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	hotamspec "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

const countedTestSrc = `package model

import (
	"os"
	"testing"

	"oncemod/spec/rate"
)

func TestNewRisk_RejectsMissingOwner(t *testing.T) {
	f, err := os.OpenFile("runs.exe", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	f.WriteString("run\n")
	f.Close()
	if _, err := NewRisk(""); err == nil || rate.Of(1) != 2 {
		t.Fatal("want an error and a doubled rate")
	}
}
`

// One command runs a linked test once on its own, however many checks,
// requirements and packages cite it, and again as soon as the code changes.
// Not parallel: the compile counter belongs to the process.
func TestLinkedTestRunsOncePerCodeState(t *testing.T) {
	domainDir, rate, g := countedFixture(t, countedTestSrc)
	session := gate.NewExecutionSession()
	t.Cleanup(func() {
		if err := session.Close(); err != nil {
			t.Error(err)
		}
	})
	UseSession(g, session)

	for i, state := range []string{"as written", "after an edit"} {
		if i > 0 {
			if err := os.WriteFile(rate, []byte("package rate\n\nfunc Of(n int) int {\n\treturn n + n\n}\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		compiled := gate.CompileInvocationCount()
		for _, check := range []string{"check_verified_by_test_passes", "check_scenario_executes_impl"} {
			if vs := runCheck(t, check, g); len(vs) != 0 {
				t.Errorf("%s, %s: %v", state, check, vs)
			}
		}
		if got := gate.CompileInvocationCount() - compiled; got != 1 {
			t.Errorf("%s: compiled %d times, want 1", state, got)
		}
		data, err := os.ReadFile(filepath.Join(domainDir, "spec", "model", "runs.exe"))
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Count(string(data), "run\n"); got != i+1 {
			t.Errorf("%s: the test ran %d times in all, want %d", state, got, i+1)
		}
	}
}

// Every check of one command reads one state of the code: its files are looked
// over at the start and at the end, not before each test. Not parallel: the
// counter belongs to the process.
func TestAllChecksShareOneLookAtTheCode(t *testing.T) {
	_, _, g := countedFixture(t, countedTestSrc)
	walks := gate.InputWalkCount()
	AllViolations(g)
	if got := gate.InputWalkCount() - walks; got != 2 {
		t.Errorf("the module was looked over %d times, want 2", got)
	}
}

// A test that writes into its own module changes the code under the checks every
// time: no state of the code has these results, so none are reported.
func TestChecksOfCodeThatKeepsChangingSaySo(t *testing.T) {
	_, _, g := countedFixture(t, strings.Replace(countedTestSrc, "runs.exe", "runs.txt", 1))
	if vs := AllViolations(g); len(vs) != 1 || vs[0].Check != "execution_inputs_changed" {
		t.Errorf("violations = %v, want only execution_inputs_changed", vs)
	}
}

// One check, no test run: the answer of the checks while the code changes under
// them and once it stands still.
func TestChecksAnswerForOneStateOfTheCode(t *testing.T) {
	s := hotamspec.NewScenario(t, "R-checks-answer-for-one-state-of-the-code", "Code that keeps changing gets no result")
	s.In("ru", "Если код не перестаёт меняться, результата нет")
	domainDir := t.TempDir()
	write := func(name, text string) {
		t.Helper()
		path := filepath.Join(domainDir, "spec", name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module changing\n")
	changing, changes := true, 0
	finding := Violation{Check: "check_fixture", ID: "R-x", Message: "a finding about the code"}
	check := Invariant{Name: finding.Check, Check: func(view *ontology.Graph) []Violation {
		_, _, _ = InvocationSourceIndex(view) // reads the code; what it holds does not matter
		if changing {
			changes++
			write("code.go", strings.Repeat("// changed\n", changes)+"package changing\n")
		}
		return []Violation{finding}
	}}
	run := func() []Violation {
		return withGraphInvocation(&ontology.Graph{DomainDir: domainDir}, func(view *ontology.Graph) []Violation {
			return runViolations(view, []Invariant{check}, "")
		})
	}

	s.Given("code that changes every time the checks run over it")
	s.In("ru", "код, который меняется при каждом проходе проверок")
	vs := run()
	s.When("the checks run")
	s.In("ru", "проверки проходят")
	s.Then("their findings are dropped, and the one line says that the code kept changing", len(vs) == 1 && vs[0].Check == inputsChangedCheck)
	s.In("ru", "их находки отброшены, а единственная строка говорит, что код продолжал меняться")
	changing = false
	vs = run()
	s.When("the code no longer changes and the checks run again")
	s.In("ru", "код больше не меняется, и проверки проходят снова")
	s.Then("their findings are the result", len(vs) == 1 && vs[0] == finding)
	s.In("ru", "их находки и есть результат")
}

// countedFixture is a domain of two requirements that cite one test; rate is the
// second file it covers.
func countedFixture(t *testing.T, testSrc string) (domainDir, rate string, g *ontology.Graph) {
	t.Helper()
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	gate.ExecuteAfreshDuring(t)
	domainDir = writeCoverageFixture(t, "oncemod", coverageFixtureImplSrc, testSrc)
	rate = filepath.Join(domainDir, "spec", "rate", "rate.go")
	if err := os.MkdirAll(filepath.Dir(rate), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(rate, []byte("package rate\n\nfunc Of(n int) int {\n\treturn n * 2\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	linked := []string{"spec/model/risk_test.go:TestNewRisk_RejectsMissingOwner"}
	return domainDir, rate, &ontology.Graph{DomainDir: domainDir, Stakeholders: []ontology.Stakeholder{sA}, Requirements: []ontology.Requirement{
		reqWithLinks("R-both", "sa", []string{"spec/model/risk.go:NewRisk", "spec/rate/rate.go:Of"}, linked),
		// Another check reports the missing file; this one must not lose the run to it.
		reqWithLinks("R-rate", "sa", []string{"spec/rate/rate.go:Of", "spec/gone/gone.go:Gone"}, linked),
	}}
}
