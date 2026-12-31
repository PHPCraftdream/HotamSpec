package evidence

import (
	"slices"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/conformance"
	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/source"
)

func record(req, test, subject, caseJSON string) gate.RecordedArtifact {
	return gate.RecordedArtifact{RawJSON: []byte(`{"req_id":"` + req + `","test":"` + test + `","title":"","verdict":"pass","mode":"` +
		map[bool]string{true: "rule", false: "fact"}[caseJSON != ""] + `"` + caseJSON +
		`,"steps":[{"kind":"then","subject":"` + subject + `","observations":[{"name":"v","passed":true,"actual":"1","expected":"1"}]}]}`)}
}

func passes(tests ...string) (verdicts []gate.TestVerdict) {
	for _, test := range tests {
		verdicts = append(verdicts, gate.TestVerdict{Test: test, Verdict: "pass"})
	}
	return verdicts
}

// The graph says TestA shows the case; whoever else recorded it is named as itself.
func TestCaseIsNotCreditedToTheDeclaredTest(t *testing.T) {
	t.Parallel()
	const declared = "spec/model/a_test.go:TestA/x"
	g := &ontology.Graph{Requirements: []ontology.Requirement{{
		ID: "R-order-total", AtomKind: "rule", ImplementedBy: []string{"spec/model/order.go:Order.Total"},
		Cases: []ontology.CaseDefinition{{ID: "K", Test: declared, AtomIDs: []string{"R-order-total"}}},
	}}, Conformance: &ontology.ConformanceConfig{RuleCases: true}}
	for name, c := range map[string]struct {
		dir, test string
		files     map[string]map[string]string
		mismatch  bool
	}{
		"the declared test":          {"spec/model", "TestA/x", nil, false},
		"a sibling subtest":          {"spec/model", "TestA/y", nil, true},
		"another test":               {"spec/model", "TestB", map[string]map[string]string{"spec/model": {"TestB": "spec/model/b_test.go"}}, true},
		"its namesake elsewhere":     {"spec/other", "TestA/x", nil, true},
		"its namesake in a new file": {"spec/model", "TestA/x", map[string]map[string]string{"spec/model": {"TestA": "spec/model/moved_test.go"}}, true},
	} {
		executions := collectCaseExecutions(g, map[string]gate.RecordingResult{c.dir: {
			TestVerdicts: passes("TestA", "TestA/x", "TestA/y", "TestB"),
			Artifacts:    []gate.RecordedArtifact{record("R-order-total", c.test, "post-spec/model.Order.Total", `,"case":{"id":"K","atom_ids":["R-order-total"]}`)},
		}}, c.files)
		if len(executions) != 1 {
			t.Errorf("%s: %d executions", name, len(executions))
			continue
		}
		report := conformance.Audit(g, executions)
		mismatch := slices.ContainsFunc(report.Issues, func(i conformance.Issue) bool { return i.Code == conformance.IssueCaseTestMismatch })
		if verified := report.Cases[0].Status == "verified_case"; mismatch != c.mismatch || verified == c.mismatch {
			t.Errorf("%s: recorded by %s, mismatch %v, status %s", name, executions[0].Test, mismatch, report.Cases[0].Status)
		}
	}
}

// atom_ids narrows the candidates; the method that ran decides.
func TestCaseBelongsToTheMethodThatRan(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{Requirements: []ontology.Requirement{{
		ID: "R-total", AtomKind: "rule", ImplementedBy: []string{"spec/model/order.go:Order.Total"},
		Cases: []ontology.CaseDefinition{{ID: "K", AtomIDs: []string{"R-total"}}},
	}}}
	for subject, want := range map[string]string{
		"post-spec/model.Order.Total":   "R-total",
		"post-spec/model.Order.Helper":  "",
		"post-spec/foreign.Order.Total": "",
	} {
		artifact, err := decodeArtifact(record("R-order-helper", "TestA", subject, `,"case":{"id":"K","atom_ids":["R-total"]}`).RawJSON)
		if err != nil {
			t.Fatal(err)
		}
		if got := primaryCaseAtomID(g, artifact); got != want {
			t.Errorf("%s counts for %q, want %q", subject, got, want)
		}
	}
}

// Two packages have a Parcel.Price, and one atom has the id the recorder gives the
// other: each record goes to its own requirement.
func TestAtomRecordGoesToItsOwnMethod(t *testing.T) {
	t.Parallel()
	domestic := ontology.Requirement{ID: "R-domestic", AtomDiscovered: true, ImplementedBy: []string{"spec/model/domestic/parcel.go:Parcel.Price"}}
	foreign := ontology.Requirement{ID: "R-foreign", AtomDiscovered: true, ImplementedBy: []string{"spec/model/foreign/parcel.go:Parcel.Price"}}
	taken := ontology.Requirement{ID: "R-parcel-price", AtomDiscovered: true, ImplementedBy: []string{"spec/model/tax/tax.go:Tax.Rate"}}
	artifact, err := decodeArtifact(record("R-parcel-price", "TestPrice", "post-spec/model/domestic.Parcel.Price", "").RawJSON)
	if err != nil {
		t.Fatal(err)
	}
	g := &ontology.Graph{Requirements: []ontology.Requirement{domestic, foreign, taken}}
	for _, c := range []struct {
		requirement ontology.Requirement
		want        bool
	}{{domestic, true}, {foreign, false}, {taken, false}} {
		if got := artifactMatchesRequirement(g, artifact, &c.requirement); got != c.want {
			t.Errorf("the record belongs to %s: %v, want %v", c.requirement.ID, got, c.want)
		}
	}
}

func TestSkippedSubtestDoesNotVerify(t *testing.T) {
	t.Parallel()
	for verdict, want := range map[string]string{VerdictPass: ontology.CoverageVerified, VerdictSkip: ontology.CoverageUnverified} {
		result := RequirementResult{Tests: []TestEvidence{{Reference: "a_test.go:TestA", Verdict: VerdictPass, Artifacts: []ArtifactEvidence{
			{Test: "a_test.go:TestA/x", Verdict: verdict, Observations: []Observation{{Name: "v", Passed: true}}},
		}}}}
		requirement := ontology.Requirement{ID: "R-a", SourceLinks: []ontology.SourceLink{{SourceID: "s", Anchor: "1"}}}
		checks := []source.Check{{SourceID: "s", Anchor: "1", Status: source.StatusVerified}}
		if got := deriveCoverage(result, requirement, false, false, checks); got != want {
			t.Errorf("a subtest that ended with %s: coverage %s, want %s", verdict, got, want)
		}
	}
}

// Every issue is one finding with its cause; one that had an id before keeps it.
func TestConformanceFindingsStayApart(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{Requirements: []ontology.Requirement{{ID: "R-a", Claim: "A claim."}}}
	issue := func(code, message string) conformance.Issue {
		return conformance.Issue{Code: code, Disposition: conformance.DispositionViolation, AtomID: "R-a", Message: message}
	}
	find := func(issues ...conformance.Issue) []Finding {
		return uniqueFindings(conformanceFindings(g, Report{Conformance: conformance.Report{Issues: issues}}, nil, nil))
	}
	operation, target := issue(conformance.IssueCaseOperationMismatch, "operation differs"), issue(conformance.IssueCaseTargetMismatch, "target differs")
	left, right := issue(conformance.IssueClauseMissingSide, "side left"), issue(conformance.IssueClauseMissingSide, "side right")
	all := find(operation, target, left, right)
	if len(all) != 4 {
		t.Fatalf("four issues became %d findings", len(all))
	}
	for _, finding := range all {
		if finding.IssueCode == "" || finding.Cause == "" {
			t.Errorf("a finding without its cause: %+v", finding)
		}
	}
	plain := Finding{RequirementID: "R-a", Subject: "conformance audit", Kind: FindingConformance, ReviewStatus: ReviewUnreviewed,
		Disposition: conformance.DispositionViolation, Claim: "A claim."}
	if got := find(operation); len(got) != 1 || got[0].ID != findingID(plain, nil) {
		t.Error("a review already written refers to the old id")
	}
}
