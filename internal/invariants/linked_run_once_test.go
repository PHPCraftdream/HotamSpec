package invariants

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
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
