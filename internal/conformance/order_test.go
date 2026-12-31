package conformance

import (
	"slices"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func hasIssue(report Report, code, atomID string) bool {
	return slices.ContainsFunc(report.Issues, func(i Issue) bool { return i.Code == code && (atomID == "" || i.AtomID == atomID) })
}

func passed(caseID, atomID string) Execution {
	return Execution{CaseID: caseID, AtomID: atomID, Verdict: "pass", Comparisons: []Comparison{{Name: "v", Passed: true}}}
}

func rule(id string, cases ...ontology.CaseDefinition) ontology.Requirement {
	return ontology.Requirement{ID: id, AtomKind: "rule", ImplementedBy: []string{"spec/model/a.go:A.B"}, Cases: cases}
}

func TestPrecedenceOfThreeRules(t *testing.T) {
	t.Parallel()
	above := func(target string) []ontology.PrecedenceLink {
		return []ontology.PrecedenceLink{{Target: target, Scope: "s"}}
	}
	for name, c := range map[string]struct {
		selected      string
		change        func(*Execution)
		first, second string // A over B, B over C
		blocks        bool
	}{
		"the first wins":      {"R-a", nil, "witnessed", "unwitnessed", false},
		"the second wins":     {"R-b", nil, "discrepancy", "witnessed", true},
		"the third wins":      {"R-c", nil, "unwitnessed", "discrepancy", true},
		"nothing was checked": {"R-a", func(e *Execution) { e.Comparisons = nil }, "unwitnessed", "unwitnessed", false},
		"the test skipped":    {"R-b", func(e *Execution) { e.Verdict = "skip" }, "unwitnessed", "unwitnessed", false},
		"no declared case":    {"R-b", func(e *Execution) { e.CaseID = "other" }, "unwitnessed", "unwitnessed", false},
	} {
		selection := &ontology.SelectionEvidence{Matched: []string{"R-a", "R-b", "R-c"}, Selected: c.selected}
		a, b := rule("R-a", ontology.CaseDefinition{ID: "K", AtomIDs: []string{"R-a", "R-b", "R-c"}, Operation: "op", Profile: "p"}), rule("R-b")
		a.Precedence, b.Precedence = above("R-b"), above("R-c")
		g := &ontology.Graph{Requirements: []ontology.Requirement{a, b, rule("R-c")}, Conformance: &ontology.ConformanceConfig{
			RuleCases: true, Profiles: []ontology.Profile{{ID: "p", Operations: []string{"op"}}}}}
		execution := passed("K", "R-a")
		execution.Selection, execution.Profile, execution.Operation = selection, "p", "op"
		if c.change != nil {
			c.change(&execution)
		}
		report := Audit(g, []Execution{execution})
		status := map[string]string{}
		for _, p := range report.Precedence {
			if p.Profile == "p" {
				status[p.AtomID] = p.Status
			}
		}
		if status["R-a"] != c.first || status["R-b"] != c.second ||
			hasIssue(report, IssuePrecedenceDiscrepancy, "") != c.blocks {
			t.Errorf("%s: %v, issues %+v", name, status, report.Issues)
		}
	}
}

func TestCompositionKeepsItsWorstMeasurement(t *testing.T) {
	t.Parallel()
	part := func(version string, measured bool) []ontology.Component {
		return []ontology.Component{{ID: "db", Role: "store", Version: version, Measured: measured}}
	}
	g := &ontology.Graph{Requirements: []ontology.Requirement{rule("R-a",
		ontology.CaseDefinition{ID: "K1", AtomIDs: []string{"R-a"}, Target: "app"},
		ontology.CaseDefinition{ID: "K2", AtomIDs: []string{"R-a"}, Target: "app"})},
		Conformance: &ontology.ConformanceConfig{RuleCases: true, Compositions: []ontology.Composition{{ID: "app", Components: part("v1", false)}}}}
	for name, c := range map[string]struct {
		one, other []ontology.Component
		status     string
		components int
	}{
		"changed and equal":        {part("v2", true), part("v1", true), "changed", 1},
		"not measured and equal":   {nil, part("v1", true), "unmeasured", 0},
		"changed and not measured": {part("v2", true), nil, "changed", 1},
		"equal twice":              {part("v1", true), part("v1", true), "measured_match", 1},
	} {
		for _, pair := range [][2][]ontology.Component{{c.one, c.other}, {c.other, c.one}} {
			first, second := passed("K1", "R-a"), passed("K2", "R-a")
			first.Target, second.Target = "app", "app"
			first.Components, second.Components = pair[0], pair[1]
			got := Audit(g, []Execution{first, second}).Compositions[0]
			if got.Status != c.status || len(got.ObservedComponents) != c.components || (got.MeasuredFingerprint == "") != (c.components == 0) {
				t.Errorf("%s: %+v", name, got)
			}
		}
	}
}

// A case declared at one atom proves the others it names, listed in any order.
func TestSharedCaseCountsForEveryAtomItNames(t *testing.T) {
	t.Parallel()
	declared := ontology.CaseDefinition{ID: "K", AtomIDs: []string{"R-b", "R-a"}}
	recorded := ontology.CaseDefinition{ID: "K", AtomIDs: []string{"R-a", "R-b"}}
	g := &ontology.Graph{Requirements: []ontology.Requirement{rule("R-a", declared), rule("R-b"), rule("R-c")}, Conformance: &ontology.ConformanceConfig{RuleCases: true}}
	first, second := passed("K", "R-a"), passed("K", "R-b")
	first.CaseMetadata, second.CaseMetadata = &recorded, &recorded
	report := Audit(g, []Execution{first, second})
	if hasIssue(report, IssueAtomMissingCases, "R-b") || !hasIssue(report, IssueAtomMissingCases, "R-c") || hasIssue(report, IssueCaseMetadataConflict, "") {
		t.Errorf("issues %+v", report.Issues)
	}
	if report.CasesVerified != 1 {
		t.Errorf("verified %d of %d", report.CasesVerified, report.CasesDeclared)
	}
}

func TestCaseVerdictDoesNotDependOnTheOrderOfRuns(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{Requirements: []ontology.Requirement{rule("R-a", ontology.CaseDefinition{ID: "K", AtomIDs: []string{"R-a"}})}, Conformance: &ontology.ConformanceConfig{RuleCases: true}}
	silent, skipped, failed := passed("K", "R-a"), passed("K", "R-a"), passed("K", "R-a")
	silent.Comparisons, skipped.Verdict, failed.Verdict = nil, "skip", "fail"
	for name, c := range map[string]struct {
		other              Execution
		status             string
		executed, verified int
	}{
		"without a comparison": {silent, "unverified", 1, 0},
		"skipped":              {skipped, "unverified", 1, 0},
		"failed":               {failed, "discrepancy", 1, 0},
	} {
		for _, executions := range [][]Execution{{passed("K", "R-a"), c.other}, {c.other, passed("K", "R-a")}} {
			report := Audit(g, executions)
			if report.Cases[0].Status != c.status || report.CasesExecuted != c.executed || report.CasesVerified != c.verified {
				t.Errorf("%s: %s, executed %d, verified %d", name, report.Cases[0].Status, report.CasesExecuted, report.CasesVerified)
			}
		}
	}
	if report := Audit(g, []Execution{skipped}); report.CasesObserved != 1 || report.CasesExecuted != 0 {
		t.Errorf("a skipped run is seen, not executed: %+v", report)
	}
	stray := passed("other", "R-a")
	if report := Audit(g, []Execution{stray}); report.ComparisonsExecuted != 0 || report.CasesVerified != 0 {
		t.Errorf("a case nobody declared proves nothing: %+v", report)
	}
}

// A run that names no operation is judged as such, whatever operations others name.
func TestPrecedenceWithoutAnOperation(t *testing.T) {
	t.Parallel()
	pair := []string{"R-a", "R-b"}
	for selected, want := range map[string]string{"R-a": "witnessed", "R-b": "discrepancy"} {
		for _, others := range []bool{false, true} {
			a, b := rule("R-a", ontology.CaseDefinition{ID: "K", AtomIDs: pair}), rule("R-b")
			a.Precedence = []ontology.PrecedenceLink{{Target: "R-b", Scope: "s"}}
			executions := []Execution{passed("K", "R-a")}
			executions[0].Selection = &ontology.SelectionEvidence{Matched: pair, Selected: selected}
			if others {
				a.Cases = append(a.Cases, ontology.CaseDefinition{ID: "L", AtomIDs: []string{"R-a"}, Operation: "read"})
				other := passed("L", "R-a")
				other.Operation = "read"
				executions = append(executions, other)
			}
			report := Audit(&ontology.Graph{Requirements: []ontology.Requirement{a, b}, Conformance: &ontology.ConformanceConfig{RuleCases: true}}, executions)
			got := ""
			for _, p := range report.Precedence {
				if p.Operation == "" {
					got = p.Status
				}
			}
			if got != want || report.HasBlockingIssues() != (want == "discrepancy") {
				t.Errorf("%s was chosen, other operations %v: %q, issues %+v", selected, others, got, report.Issues)
			}
		}
	}
}

// A run that is not the one the case selects shows a wrong choice, never a right one.
func TestPrecedenceIsWitnessedByTheSelectedRunOnly(t *testing.T) {
	t.Parallel()
	pair := []string{"R-a", "R-b"}
	for name, c := range map[string]struct {
		change       func(*Execution)
		applies      *ontology.Applicability
		right, wrong string
	}{
		"the selected test": {func(*Execution) {}, nil, "witnessed", "discrepancy"},
		"a sibling subtest": {func(e *Execution) { e.Test = "a_test.go:TestA/y" }, nil, "unwitnessed", "discrepancy"},
		"another profile":   {func(e *Execution) { e.ObservedProfile = "q" }, nil, "unwitnessed", "discrepancy"},
		"not applicable":    {func(*Execution) {}, &ontology.Applicability{Profiles: []string{"q"}}, "unwitnessed", "discrepancy"},
	} {
		for selected, want := range map[string]string{"R-a": c.right, "R-b": c.wrong} {
			a := rule("R-a", ontology.CaseDefinition{ID: "K", AtomIDs: pair, Test: "a_test.go:TestA/x", Profile: "p"})
			a.Precedence, a.Applicability = []ontology.PrecedenceLink{{Target: "R-b", Scope: "s"}}, c.applies
			execution := passed("K", "R-a")
			execution.Test, execution.Profile = "a_test.go:TestA/x", "p"
			execution.Selection = &ontology.SelectionEvidence{Matched: pair, Selected: selected}
			c.change(&execution)
			report := Audit(&ontology.Graph{Requirements: []ontology.Requirement{a, rule("R-b")},
				Conformance: &ontology.ConformanceConfig{RuleCases: true, Profiles: []ontology.Profile{{ID: "p"}, {ID: "q"}}}}, []Execution{execution})
			for _, p := range report.Precedence {
				if p.Profile == "p" && p.Status != want {
					t.Errorf("%s, %s chosen: %s, want %s", name, selected, p.Status, want)
				}
			}
		}
	}
}
