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

func precedenceOf(report Report, atom, scope, profile, operation string) string {
	for _, p := range report.Precedence {
		if p.AtomID == atom && p.Scope == scope && p.Profile == profile && p.Operation == operation {
			return p.Status
		}
	}
	return ""
}

// What a profile can do is not what a run did: without its operation a run does not
// speak for an order that holds for one operation only.
func TestPrecedenceOfAnOperationNeedsTheOperation(t *testing.T) {
	t.Parallel()
	pair := []string{"R-a", "R-b"}
	for _, c := range []struct {
		operation, selected, want string
		can                       []string
		blocks                    bool
	}{
		{"", "R-b", "", []string{"read", "write"}, false}, {"", "R-a", "", []string{"read", "write"}, false},
		{"", "R-b", "discrepancy", []string{"read"}, true}, // it can only have been a read
		{"read", "R-b", "discrepancy", []string{"read", "write"}, true}, {"read", "R-a", "witnessed", []string{"read", "write"}, false},
		{"write", "R-b", "", []string{"read", "write"}, false},
	} {
		a := rule("R-a", ontology.CaseDefinition{ID: "K", AtomIDs: pair, Profile: "p", Operation: c.operation})
		a.Precedence = []ontology.PrecedenceLink{{Target: "R-b", Scope: "s", Applicability: &ontology.Applicability{Operations: []string{"read"}}}}
		execution := passed("K", "R-a")
		execution.Profile, execution.Operation, execution.Selection = "p", c.operation, &ontology.SelectionEvidence{Matched: pair, Selected: c.selected}
		report := Audit(&ontology.Graph{Requirements: []ontology.Requirement{a, rule("R-b")}, Conformance: &ontology.ConformanceConfig{
			RuleCases: true, Profiles: []ontology.Profile{{ID: "p", Operations: c.can}}}}, []Execution{execution})
		if got := precedenceOf(report, "R-a", "s", "p", c.operation); got != c.want || hasIssue(report, IssuePrecedenceDiscrepancy, "") != c.blocks {
			t.Errorf("%q of %v chose %s: %q, issues %+v", c.operation, c.can, c.selected, got, report.Issues)
		}
	}
}

// Two scopes may order the same rules the other way round. A run that does not say
// which one it is of proves neither and breaks neither.
func TestPrecedenceOfOppositeScopes(t *testing.T) {
	t.Parallel()
	pair := []string{"R-a", "R-b"}
	for apart, want := range map[bool][2]string{false: {"unwitnessed", "unwitnessed"}, true: {"witnessed", ""}} {
		a, b := rule("R-a", ontology.CaseDefinition{ID: "K", AtomIDs: pair, Operation: "read"}), rule("R-b")
		a.Precedence, b.Precedence = []ontology.PrecedenceLink{{Target: "R-b", Scope: "x"}}, []ontology.PrecedenceLink{{Target: "R-a", Scope: "y"}}
		if apart {
			b.Precedence[0].Applicability = &ontology.Applicability{Operations: []string{"write"}}
		}
		execution := passed("K", "R-a")
		execution.Operation, execution.Selection = "read", &ontology.SelectionEvidence{Matched: pair, Selected: "R-a"}
		report := Audit(&ontology.Graph{Requirements: []ontology.Requirement{a, b}, Conformance: &ontology.ConformanceConfig{RuleCases: true}}, []Execution{execution})
		got := [2]string{precedenceOf(report, "R-a", "x", "", "read"), precedenceOf(report, "R-b", "y", "", "read")}
		if got != want || hasIssue(report, IssuePrecedenceDiscrepancy, "") {
			t.Errorf("told apart %v: %v, issues %+v", apart, got, report.Issues)
		}
	}
}

// A shared case runs for the other rule too: that is no proof of an order in which one
// of the two does not apply.
func TestPrecedenceNeedsBothRulesToApply(t *testing.T) {
	t.Parallel()
	pair := []string{"R-a", "R-b"}
	for applies, want := range map[string]string{"p": "witnessed", "q": "unwitnessed"} {
		a := rule("R-a", ontology.CaseDefinition{ID: "K", AtomIDs: pair, Profile: "p"})
		a.Precedence, a.Applicability = []ontology.PrecedenceLink{{Target: "R-b", Scope: "s"}}, &ontology.Applicability{Profiles: []string{applies}}
		first, second := passed("K", "R-a"), passed("K", "R-b")
		for _, e := range []*Execution{&first, &second} {
			e.Profile, e.Selection = "p", &ontology.SelectionEvidence{Matched: pair, Selected: "R-a"}
		}
		for _, executions := range [][]Execution{{first, second}, {second, first}} {
			report := Audit(&ontology.Graph{Requirements: []ontology.Requirement{a, rule("R-b")}, Conformance: &ontology.ConformanceConfig{
				RuleCases: true, Profiles: []ontology.Profile{{ID: "p"}, {ID: "q"}}}}, executions)
			if got := precedenceOf(report, "R-a", "s", "p", ""); got != want {
				t.Errorf("R-a applies in %s: %s, want %s", applies, got, want)
			}
		}
	}
}

// A record left by a skipped test does not soften a MUST that is not supported.
func TestUnsupportedMustBlocksWithoutAVerdict(t *testing.T) {
	t.Parallel()
	skipped, lost, failed := passed("K", "R-a"), passed("K", "R-a"), passed("K", "R-a")
	skipped.Verdict, lost.Verdict, failed.Verdict = "skip", "unverified", "fail"
	for name, c := range map[string]struct {
		executions []Execution
		strength   string
		blocks     bool
	}{
		"nothing ran": {nil, "MUST", true}, "skipped": {[]Execution{skipped}, "MUST", true}, "no verdict": {[]Execution{lost}, "MUST", true},
		"SHOULD": {[]Execution{skipped}, "SHOULD", false}, "it ran": {[]Execution{passed("K", "R-a")}, "MUST", false}, "it failed": {[]Execution{failed}, "MUST", true},
	} {
		a := rule("R-a", ontology.CaseDefinition{ID: "K", AtomIDs: []string{"R-a"}})
		a.Strength, a.Coverage = c.strength, &ontology.CoverageDeclaration{Status: ontology.CoverageUnsupported, Rationale: "no such hardware"}
		report := Audit(&ontology.Graph{Requirements: []ontology.Requirement{a}, Conformance: &ontology.ConformanceConfig{RuleCases: true}}, c.executions)
		blocked := slices.ContainsFunc(report.Issues, func(i Issue) bool {
			return i.Disposition == DispositionViolation && (i.Code == IssueProfileUnsupported || i.Code == IssueCaseDiscrepancy)
		})
		if blocked != c.blocks {
			t.Errorf("%s: %+v", name, report.Issues)
		}
	}
}

// Two tests record one case by mistake: both are named, in any order of the runs.
func TestIssuesOfTwoTestsStayTwo(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{Requirements: []ontology.Requirement{rule("R-a", ontology.CaseDefinition{ID: "K", AtomIDs: []string{"R-a"}, Test: "a_test.go:TestA/x"})}, Conformance: &ontology.ConformanceConfig{RuleCases: true}}
	y, z := passed("K", "R-a"), passed("K", "R-a")
	y.Test, z.Test = "a_test.go:TestA/y", "a_test.go:TestA/z"
	for _, executions := range [][]Execution{{y, z}, {z, y}} {
		var tests []string
		for _, issue := range Audit(g, executions).Issues {
			if issue.Code == IssueCaseTestMismatch {
				tests = append(tests, issue.Execution.Test)
			}
		}
		if !slices.Equal(tests, []string{y.Test, z.Test}) {
			t.Errorf("named %v", tests)
		}
	}
}
