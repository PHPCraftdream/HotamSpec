// Package conformance audits explicitly declared source clauses, cases, and
// implementation profiles. Results are structural obligations relative to the
// author's inventory, never claims of semantic completeness.
package conformance

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/source"
)

const (
	IssueClauseMissingDecomposition = "clause_missing_decomposition"
	IssueClauseMissingSide          = "clause_missing_side"
	IssueClauseMissingSource        = "clause_missing_source"
	IssueClauseUnknownLink          = "clause_unknown_link"
	IssueAtomMissingMethod          = "atom_missing_method"
	IssueAtomMissingCases           = "atom_missing_cases"
	IssueCaseMissingExecution       = "case_missing_execution"
	IssueCaseUnverified             = "case_unverified"
	IssueCaseDiscrepancy            = "case_discrepancy"
	IssueCaseTestMismatch           = "case_test_mismatch"
	IssueCaseTargetMismatch         = "case_target_mismatch"
	IssueCaseProfileMismatch        = "case_profile_mismatch"
	IssueCaseOperationMismatch      = "case_operation_mismatch"
	IssueProducerIdentityDiffers    = "producer_identity_differs"
	IssueCaseMetadataConflict       = "case_metadata_conflict"
	IssueCaseUnknownExecution       = "case_unknown_execution"
	IssueCaseUnknownAtom            = "case_unknown_atom"
	IssueCaseUnknownClause          = "case_unknown_clause"
	IssueCaseUnlinkedClause         = "case_unlinked_clause"
	IssueCaseInvalidClauseScope     = "case_invalid_clause_scope"
	IssueSourceUnverified           = "source_unverified"
	IssueProfileNotApplicable       = "profile_not_applicable"
	IssueProfileUnsupported         = "profile_unsupported"
	IssueProfileUnreachable         = "profile_unreachable"
	IssueProfileUnverified          = "profile_unverified"
	IssuePrecedenceCycle            = "precedence_cycle"
	IssuePrecedenceUnwitnessed      = "precedence_unwitnessed"
	IssuePrecedenceDiscrepancy      = "precedence_discrepancy"
	IssuePrecedenceUnknownTarget    = "precedence_unknown_target"
	IssueCompositionUnmeasured      = "composition_unmeasured"
	IssueCompositionFingerprint     = "composition_fingerprint_changed"
)

// Disposition values classify audit issues as blocking violations or
// non-blocking qualifications.
const (
	DispositionQualification = "qualification"
	DispositionViolation     = "violation"
)

// Comparison is one producer-recorded result comparison. Values are typed and
// optional so absence cannot be confused with a zero or empty observation.
type Comparison struct {
	Name         string                  `json:"name"`
	InputText    string                  `json:"input_text,omitempty"`
	ActualText   string                  `json:"actual_text,omitempty"`
	ExpectedText string                  `json:"expected_text,omitempty"`
	Passed       bool                    `json:"passed"`
	Input        *ontology.ObservedValue `json:"input,omitempty"`
	Actual       *ontology.ObservedValue `json:"actual,omitempty"`
	Expected     *ontology.ObservedValue `json:"expected,omitempty"`
}

// Execution is the pure execution-side input to Audit. It contains only
// producer-observed data; Audit never constructs a trace or invokes code.
type Execution struct {
	CaseID          string                       `json:"case_id"`
	AtomID          string                       `json:"atom_id"`
	Test            string                       `json:"test,omitempty"`
	Verdict         string                       `json:"verdict"`
	Profile         string                       `json:"profile,omitempty"`
	ObservedProfile string                       `json:"observed_profile,omitempty"`
	Target          string                       `json:"target,omitempty"`
	Operation       string                       `json:"operation,omitempty"`
	Producer        string                       `json:"producer,omitempty"`
	Conditions      []ontology.ConditionEvidence `json:"conditions,omitempty"`
	Selection       *ontology.SelectionEvidence  `json:"selection,omitempty"`
	CaseMetadata    *ontology.CaseDefinition     `json:"case_metadata,omitempty"`
	Comparisons     []Comparison                 `json:"comparisons,omitempty"`
	Components      []ontology.Component         `json:"components,omitempty"`
}

// Report describes declared inventory and observed execution separately.
type Report struct {
	InventoryDeclared     int                     `json:"inventory_declared"`
	InventoryLinked       int                     `json:"inventory_linked"`
	AtomsLinked           int                     `json:"atoms_linked"`
	AtomsWithMethods      int                     `json:"atoms_with_methods"`
	CasesDeclared         int                     `json:"cases_declared"`
	CasesObserved         int                     `json:"cases_observed"`
	CasesExecuted         int                     `json:"cases_executed"`       // declared cases a test ran to pass or fail
	CasesVerified         int                     `json:"cases_verified"`       // declared cases verified for every atom they name
	ComparisonsExecuted   int                     `json:"comparisons_executed"` // comparisons of declared cases
	Discrepancies         int                     `json:"discrepancies"`
	ProfileQualifications int                     `json:"profile_qualifications"`
	Clauses               []ClauseAssessment      `json:"clauses,omitempty"`
	Cases                 []CaseAssessment        `json:"cases,omitempty"`
	Profiles              []ProfileAssessment     `json:"profiles,omitempty"`
	Precedence            []PrecedenceAssessment  `json:"precedence,omitempty"`
	Compositions          []CompositionAssessment `json:"compositions,omitempty"`
	Issues                []Issue                 `json:"issues,omitempty"`
}

type Issue struct {
	Code        string `json:"code"`
	Disposition string `json:"disposition"`
	ClauseID    string `json:"clause_id,omitempty"`
	AtomID      string `json:"atom_id,omitempty"`
	CaseID      string `json:"case_id,omitempty"`
	Profile     string `json:"profile,omitempty"`
	Target      string `json:"target,omitempty"`
	Producer    string `json:"producer,omitempty"`
	Scope       string `json:"scope,omitempty"`
	Operation   string `json:"operation,omitempty"`
	Message     string `json:"message"`
	// Execution is the run the issue is about, when it is about one.
	Execution *Execution `json:"-"`
}

type ClauseAssessment struct {
	ID             string                `json:"id"`
	SourceLinks    []ontology.SourceLink `json:"source_links,omitempty"`
	Strength       string                `json:"strength,omitempty"`
	AtomIDs        []string              `json:"atom_ids,omitempty"`
	MissingSides   []string              `json:"missing_sides,omitempty"`
	WitnessCaseIDs []string              `json:"witness_case_ids,omitempty"`
	Qualification  string                `json:"qualification,omitempty"`
	Status         string                `json:"status"`
}
type CaseAssessment struct {
	ID                  string                  `json:"id"`
	AtomID              string                  `json:"atom_id"`
	Test                string                  `json:"test,omitempty"`
	Profile             string                  `json:"profile,omitempty"`
	ProfileDetails      *ontology.Profile       `json:"profile_details,omitempty"`
	Operation           string                  `json:"operation,omitempty"`
	Target              string                  `json:"target,omitempty"`
	Producer            string                  `json:"producer,omitempty"`
	ObservedProducers   []string                `json:"observed_producers,omitempty"`
	ObservedProfiles    []string                `json:"observed_profiles,omitempty"`
	ObservedOperations  []string                `json:"observed_operations,omitempty"`
	ObservedTargets     []string                `json:"observed_targets,omitempty"`
	Input               *ontology.ObservedValue `json:"input,omitempty"`
	Expected            *ontology.ObservedValue `json:"expected,omitempty"`
	Fixtures            []ontology.FixtureRef   `json:"fixtures,omitempty"`
	Sides               []string                `json:"sides,omitempty"`
	ClauseIDs           []string                `json:"clause_ids,omitempty"`
	Status              string                  `json:"status"`
	Qualification       string                  `json:"qualification,omitempty"`
	Executions          []Execution             `json:"executions,omitempty"`
	ProfileFingerprint  string                  `json:"profile_fingerprint,omitempty"`
	ProducerFingerprint string                  `json:"producer_fingerprint,omitempty"`
	CaseFingerprint     string                  `json:"case_fingerprint,omitempty"`
}

type ProfileAssessment struct {
	ID         string            `json:"id"`
	AtomID     string            `json:"atom_id,omitempty"`
	CaseID     string            `json:"case_id,omitempty"`
	Definition *ontology.Profile `json:"definition,omitempty"`
	Operation  string            `json:"operation,omitempty"`
	Target     string            `json:"target,omitempty"`
	Producer   string            `json:"producer,omitempty"`
	Applicable bool              `json:"applicable"`
	Status     string            `json:"status"`
}

type PrecedenceAssessment struct {
	AtomID    string `json:"atom_id"`
	Target    string `json:"target"`
	Scope     string `json:"scope"`
	Profile   string `json:"profile,omitempty"`
	Operation string `json:"operation,omitempty"`
	Status    string `json:"status"`
}

type CompositionAssessment struct {
	ID                  string               `json:"id"`
	Components          []ontology.Component `json:"components"`
	ObservedComponents  []ontology.Component `json:"observed_components,omitempty"`
	DeclaredFingerprint string               `json:"declared_fingerprint"`
	MeasuredFingerprint string               `json:"measured_fingerprint,omitempty"`
	Status              string               `json:"status"`
}

// Audit evaluates explicit ontology declarations and real execution records,
// verifying source links once for callers that do not already have checks.
func Audit(g *ontology.Graph, executions []Execution) Report {
	return AuditFromSources(g, executions, source.Verify(g))
}

// AuditFromSources evaluates with the caller's authoritative source checks and
// does not reread source files. Evidence publishers can share one check snapshot
// across the report and audit.
func AuditFromSources(g *ontology.Graph, executions []Execution, sourceChecks []source.Check) Report {
	a := &audit{g: g, executions: executions, sourceChecks: sourceChecks}
	a.out = Report{
		Clauses:      make([]ClauseAssessment, 0),
		Cases:        make([]CaseAssessment, 0),
		Profiles:     make([]ProfileAssessment, 0),
		Precedence:   make([]PrecedenceAssessment, 0),
		Compositions: make([]CompositionAssessment, 0),
		Issues:       make([]Issue, 0),
	}
	if g == nil {
		a.out.add(Issue{Code: "invalid_graph", Message: "conformance audit requires a graph"})
		return a.out
	}
	if g.Conformance != nil {
		a.config = *g.Conformance
	}
	a.out.InventoryDeclared = len(a.config.Clauses)

	a.requireExplicitScope = a.config.DocumentSections != nil
	a.index()
	a.linkClauses()
	a.collectCases()
	a.checkCaseScopes()
	a.assessClauses()
	a.tallyExecutions()
	a.assessCases()
	a.assessInventory()
	a.out.auditPrecedence(g, a.profiles, a.declaredExecutions())
	a.out.auditCompositions(a.config.Compositions, a.caseDefinitions, executions)
	a.out.sort()
	return a.out
}

// audit is one evaluation: its inputs, what the steps of AuditFromSources learn
// from them in order, and the report they fill.
type audit struct {
	g            *ontology.Graph
	config       ontology.ConformanceConfig
	executions   []Execution
	sourceChecks []source.Check
	out          Report

	profiles     map[string]ontology.Profile
	requirements map[string]*ontology.Requirement
	clauseByID   map[string]ontology.SourceClause
	clauseAtoms  map[string]map[string]bool // clause -> atoms that link it

	caseDefinitions       map[string]ontology.CaseDefinition
	caseMetadataConflicts map[string]bool
	caseAtoms             map[string]map[string]bool // case -> atoms it proves
	atomCases             map[string]map[string]bool // the same, the other way
	invalidCaseScopes     map[string]bool
	requireExplicitScope  bool

	witnesses        map[string]map[string]bool // clause -> cases that verified it
	sound            map[int]bool               // runs (by index) of what their case selects, where the atom applies
	selectedProfiles map[string]bool
}

// index makes the lookups and the empty results of the later steps.
func (a *audit) index() {
	a.profiles = make(map[string]ontology.Profile, len(a.config.Profiles))
	for _, profile := range a.config.Profiles {
		a.profiles[profile.ID] = profile
	}
	a.requirements = make(map[string]*ontology.Requirement, len(a.g.Requirements))
	for i := range a.g.Requirements {
		a.requirements[a.g.Requirements[i].ID] = &a.g.Requirements[i]
	}
	a.clauseByID = make(map[string]ontology.SourceClause, len(a.config.Clauses))
	a.clauseAtoms = make(map[string]map[string]bool, len(a.config.Clauses))
	a.caseDefinitions = make(map[string]ontology.CaseDefinition)
	a.caseMetadataConflicts = make(map[string]bool)
	a.caseAtoms = make(map[string]map[string]bool)
	a.atomCases = make(map[string]map[string]bool)
	a.invalidCaseScopes = make(map[string]bool)
	a.witnesses = make(map[string]map[string]bool, len(a.config.Clauses))
	a.selectedProfiles = make(map[string]bool, len(a.profiles))
	a.sound = make(map[int]bool, len(a.executions))
}

// linkClauses registers the declared source clauses and checks their source links.
func (a *audit) linkClauses() {
	for _, clause := range a.config.Clauses {
		if _, exists := a.clauseByID[clause.ID]; exists {
			a.out.add(Issue{Code: IssueCaseMetadataConflict, ClauseID: clause.ID, Message: "source clause ID is duplicated"})
			continue
		}
		a.clauseByID[clause.ID] = clause
		a.clauseAtoms[clause.ID] = make(map[string]bool)
		if len(clause.SourceLinks) == 0 {
			a.out.add(Issue{Code: IssueClauseMissingSource, ClauseID: clause.ID, Message: "declared source clause has no source link"})
		}
		for _, link := range clause.SourceLinks {
			if !sourceLinkVerified(a.sourceChecks, link) {
				a.out.add(Issue{Code: IssueSourceUnverified, ClauseID: clause.ID, Message: "source clause link is missing, stale, or unresolved: " + link.SourceID + "#" + link.Anchor})
			}
		}
	}
}

// collectCases gathers the links and cases the live requirements declare.
func (a *audit) collectCases() {
	for i := range a.g.Requirements {
		requirement := &a.g.Requirements[i]
		if requirement.Status == ontology.StatusREJECTED {
			continue
		}
		for _, link := range requirement.ClauseLinks {
			clause, ok := a.clauseByID[link.ClauseID]
			if !ok {
				a.out.add(Issue{Code: IssueClauseUnknownLink, AtomID: requirement.ID, ClauseID: link.ClauseID, Message: "atom links an unknown source clause"})
				continue
			}
			a.clauseAtoms[clause.ID][requirement.ID] = true
			if link.Side != "" && !contains(clause.Sides, link.Side) {
				a.out.add(Issue{Code: IssueClauseMissingSide, AtomID: requirement.ID, ClauseID: clause.ID, Message: "atom links an undeclared clause side: " + link.Side})
			}
		}
		if (len(requirement.ClauseLinks) > 0 || requirement.AtomKind == "rule" || len(requirement.Cases) > 0) && len(requirement.ImplementedBy) == 0 {
			a.out.add(Issue{Code: IssueAtomMissingMethod, AtomID: requirement.ID, Message: "inventory-linked or rule atom has no implementation method"})
		}
		for _, definition := range requirement.Cases {
			prior, exists := a.caseDefinitions[definition.ID]
			if exists && !sameCase(prior, definition) {
				a.caseMetadataConflicts[definition.ID] = true
				a.out.add(Issue{Code: IssueCaseMetadataConflict, AtomID: requirement.ID, CaseID: definition.ID, Message: "the same case ID has conflicting declared metadata"})
			} else if !exists {
				a.caseDefinitions[definition.ID] = definition
				a.caseAtoms[definition.ID] = make(map[string]bool)
			}
			if a.atomCases[requirement.ID] == nil {
				a.atomCases[requirement.ID] = make(map[string]bool)
			}
			a.atomCases[requirement.ID][definition.ID] = true
			if !a.caseAtoms[definition.ID][requirement.ID] {
				a.caseAtoms[definition.ID][requirement.ID] = true
			}
			for _, atomID := range definition.AtomIDs {
				target, exists := a.requirements[atomID]
				if !exists {
					a.caseMetadataConflicts[definition.ID] = true
					a.out.add(Issue{Code: IssueCaseMetadataConflict, AtomID: atomID, CaseID: definition.ID, Message: "case references an unknown atom"})
					continue
				}
				if target.Status == ontology.StatusREJECTED {
					continue
				}
				a.caseAtoms[definition.ID][atomID] = true
				if a.atomCases[atomID] == nil {
					a.atomCases[atomID] = make(map[string]bool)
				}
				a.atomCases[atomID][definition.ID] = true
			}
		}
	}
	// Another atom may declare the case and name this one in it.
	for _, requirement := range a.g.Requirements {
		if requirement.Status != ontology.StatusREJECTED && requirement.AtomKind == "rule" && len(a.atomCases[requirement.ID]) == 0 {
			a.out.add(Issue{Code: IssueAtomMissingCases, AtomID: requirement.ID, Message: "rule atom has no declared cases"})
		}
	}
}

// checkCaseScopes checks which clauses each case says it proves.
func (a *audit) checkCaseScopes() {
	// A case's proof scope is authored separately from the broad source links
	// of each method. Invalid scope cannot contribute even its valid subset.
	for _, caseID := range sortedKeys(a.caseDefinitions) {
		definition := a.caseDefinitions[caseID]
		seen := make(map[string]bool, len(definition.ClauseIDs))
		for _, clauseID := range definition.ClauseIDs {
			if strings.TrimSpace(clauseID) == "" || seen[clauseID] {
				a.invalidCaseScopes[caseID] = true
				a.out.add(Issue{Code: IssueCaseInvalidClauseScope, CaseID: caseID, ClauseID: clauseID, Message: "case clause scope contains an empty or duplicate identifier"})
				continue
			}
			seen[clauseID] = true
			if _, exists := a.clauseByID[clauseID]; !exists {
				a.invalidCaseScopes[caseID] = true
				a.out.add(Issue{Code: IssueCaseUnknownClause, CaseID: caseID, ClauseID: clauseID, Message: "case proof scope references an unknown source clause"})
				continue
			}
			linked := false
			for atomID := range a.caseAtoms[caseID] {
				if a.clauseAtoms[clauseID][atomID] {
					linked = true
					break
				}
			}
			if !linked {
				a.invalidCaseScopes[caseID] = true
				a.out.add(Issue{Code: IssueCaseUnlinkedClause, CaseID: caseID, ClauseID: clauseID, Message: "case proof scope has no clause link from a declared case atom"})
			}
		}
	}
}

// assessClauses says for each clause whether atoms and cases cover it.
func (a *audit) assessClauses() {
	for _, clause := range a.config.Clauses {
		linked := a.clauseAtoms[clause.ID]
		assessment := ClauseAssessment{
			ID: clause.ID, SourceLinks: append([]ontology.SourceLink(nil), clause.SourceLinks...),
			Strength: clause.Strength, AtomIDs: mapKeys(linked), Status: "decomposed",
		}
		if len(linked) == 0 {
			assessment.Status = "missing_decomposition"
			a.out.add(Issue{Code: IssueClauseMissingDecomposition, ClauseID: clause.ID, Message: "declared source clause has no linked atom"})
		}
		for _, side := range clause.Sides {
			covered := false
			for atomID := range linked {
				requirement := a.requirements[atomID]
				if requirement == nil || !hasClauseSide(*requirement, clause.ID, side) {
					continue
				}
				for caseID, definition := range a.caseDefinitions {
					if !a.caseAtoms[caseID][atomID] || !contains(definition.Sides, side) ||
						a.invalidCaseScopes[caseID] || !caseCoversClause(definition, clause.ID, a.requireExplicitScope) {
						continue
					}
					covered = true
					break
				}
				if covered {
					break
				}
			}
			if !covered {
				assessment.MissingSides = append(assessment.MissingSides, side)
				a.out.add(Issue{Code: IssueClauseMissingSide, ClauseID: clause.ID, Message: "declared clause side has no linked atom and case: " + side})
			}
		}
		if len(assessment.MissingSides) > 0 && assessment.Status == "decomposed" {
			assessment.Status = "incomplete_sides"
		}
		a.out.Clauses = append(a.out.Clauses, assessment)
		if len(linked) > 0 {
			a.out.InventoryLinked++
		}
	}
	linkedAtoms := make(map[string]bool)
	for _, atomIDs := range a.clauseAtoms {
		for atomID := range atomIDs {
			linkedAtoms[atomID] = true
		}
	}
	a.out.AtomsLinked = len(linkedAtoms)
	for atomID := range linkedAtoms {
		if requirement := a.requirements[atomID]; requirement != nil && len(requirement.ImplementedBy) > 0 {
			a.out.AtomsWithMethods++
		}
	}
}

// tallyExecutions counts what ran and reports runs no declared case expects.
func (a *audit) tallyExecutions() {
	a.out.CasesDeclared = len(a.caseDefinitions)
	seenExecution := make(map[string]bool)
	seenComparisonSnapshot := make(map[string]bool)
	seenObservedCases := make(map[string]bool)
	reportOnly := reportOnlyCases{a, map[string]int{}, map[string]ontology.CaseDefinition{}}
	for _, execution := range a.executions {
		if execution.CaseID != "" && !seenObservedCases[execution.CaseID] {
			a.out.CasesObserved++
			seenObservedCases[execution.CaseID] = true
		}
		if _, known := a.caseDefinitions[execution.CaseID]; !known {
			reportOnly.add(execution)
			continue
		}
		if !a.caseAtoms[execution.CaseID][execution.AtomID] {
			a.out.add(Issue{Code: IssueCaseUnknownAtom, AtomID: execution.AtomID, CaseID: execution.CaseID, Message: "execution atom is not declared for this case"})
			continue
		}
		comparisonKey := comparisonSnapshotKey(execution)
		if !seenComparisonSnapshot[comparisonKey] {
			a.out.ComparisonsExecuted += len(execution.Comparisons)
			seenComparisonSnapshot[comparisonKey] = true
		}
		if !seenExecution[execution.CaseID] && (execution.Verdict == "pass" || execution.Verdict == "fail") {
			a.out.CasesExecuted++
			seenExecution[execution.CaseID] = true
		}
	}
}

// declaredExecution is a run of a declared case. An unsound one may still show a wrong
// choice; it proves no right one.
type declaredExecution struct {
	Execution
	sound bool
}

// declaredExecutions are the runs of declared cases that reached a verdict.
func (a *audit) declaredExecutions() []declaredExecution {
	var declared []declaredExecution
	for i, execution := range a.executions {
		if a.caseAtoms[execution.CaseID][execution.AtomID] && (execution.Verdict == "pass" || execution.Verdict == "fail") {
			declared = append(declared, declaredExecution{execution, a.sound[i]})
		}
	}
	return declared
}

// reportOnlyCases are runs without a declared case: shown, never counted as proof.
type reportOnlyCases struct {
	a        *audit
	rows     map[string]int // case and atom -> row of the report
	metadata map[string]ontology.CaseDefinition
}

func (r reportOnlyCases) add(execution Execution) {
	r.a.out.add(Issue{Code: IssueCaseUnknownExecution, AtomID: execution.AtomID, CaseID: execution.CaseID, Profile: execution.Profile, Target: execution.Target, Producer: execution.Producer, Execution: observed(execution), Message: "execution has no graph-declared case; observations remain report-only"})
	if execution.CaseMetadata != nil {
		if prior, exists := r.metadata[execution.CaseID]; exists {
			if !sameCase(prior, *execution.CaseMetadata) {
				r.a.out.add(Issue{Code: IssueCaseMetadataConflict, AtomID: execution.AtomID, CaseID: execution.CaseID, Profile: execution.Profile, Target: execution.Target, Producer: execution.Producer, Execution: observed(execution), Message: "report-only executions reuse a case ID with conflicting metadata"})
			}
		} else {
			r.metadata[execution.CaseID] = *cloneCaseDefinition(*execution.CaseMetadata)
		}
	}
	rowKey := executionKey(execution.CaseID, execution.AtomID)
	if index, exists := r.rows[rowKey]; exists {
		row := &r.a.out.Cases[index]
		row.Executions = append(row.Executions, cloneExecution(execution))
		if execution.Verdict == "fail" || hasFailedComparison(execution.Comparisons) {
			row.Status = "report_only_discrepancy"
		}
		row.CaseFingerprint = reportOnlyCaseFingerprint(row.Executions)
		row.ObservedProducers = appendUniqueSorted(row.ObservedProducers, execution.Producer)
		row.ObservedProfiles = appendUniqueSorted(row.ObservedProfiles, execution.ObservedProfile)
		row.ObservedOperations = appendUniqueSorted(row.ObservedOperations, execution.Operation)
		row.ObservedTargets = appendUniqueSorted(row.ObservedTargets, execution.Target)
		declaredProducer, declaredTarget := "", ""
		if row.Executions[0].CaseMetadata != nil {
			declaredProducer = row.Executions[0].CaseMetadata.Producer
			declaredTarget = row.Executions[0].CaseMetadata.Target
		}
		row.ProducerFingerprint = producerFingerprint(declaredProducer, declaredTarget, row.Executions)
	} else {
		r.a.out.Cases = append(r.a.out.Cases, reportOnlyCaseAssessment(execution, r.a.profiles, r.a.config.Compositions))
		r.rows[rowKey] = len(r.a.out.Cases) - 1
	}
	if execution.Verdict == "fail" || hasFailedComparison(execution.Comparisons) {
		r.a.out.add(Issue{Code: IssueCaseDiscrepancy, AtomID: execution.AtomID, CaseID: execution.CaseID, Profile: execution.Profile, Target: execution.Target, Producer: execution.Producer, Execution: observed(execution), Message: "report-only execution or comparison failed"})
	}
}

// assessCases judges every declared case for every atom it proves.
func (a *audit) assessCases() {
	for _, caseID := range sortedKeys(a.caseDefinitions) {
		verified := true
		for _, atomID := range mapKeys(a.caseAtoms[caseID]) {
			c := caseAudit{a: a, caseID: caseID, atomID: atomID, definition: a.caseDefinitions[caseID]}
			assessment := c.assess()
			verified = verified && assessment.Status == "verified_case" && assessment.Qualification == ""
			a.out.Cases = append(a.out.Cases, assessment)
		}
		if verified && len(a.caseAtoms[caseID]) > 0 {
			a.out.CasesVerified++
		}
	}
}

// caseAudit judges one case for one atom.
type caseAudit struct {
	a              *audit
	caseID, atomID string
	definition     ontology.CaseDefinition

	profile           ontology.Profile
	hasProfile        bool
	applicable        bool
	selectionConflict bool // what ran is not what the case selects

	failed, passed, unproven bool // what the runs said, whatever their order
	assessment               CaseAssessment
}

func (c *caseAudit) assess() CaseAssessment {
	c.assessment = CaseAssessment{
		ID: c.definition.ID, AtomID: c.atomID, Test: c.definition.Test,
		Profile: c.definition.Profile, Operation: c.definition.Operation,
		Target: c.definition.Target, Producer: c.definition.Producer,
		Input: cloneObserved(c.definition.Input), Expected: cloneObserved(c.definition.Expected),
		Fixtures: append([]ontology.FixtureRef(nil), c.definition.Fixtures...),
		Sides:    sortedStrings(c.definition.Sides), Status: "unverified",
		ClauseIDs: slices.Clone(c.definition.ClauseIDs),
	}
	c.selectProfile()
	// Why the case itself proves nothing, whatever ran.
	unusable := c.selectionConflict || !c.applicable || c.definition.Profile != "" && !c.hasProfile
	for i, execution := range c.a.executions {
		if execution.CaseID == c.caseID && execution.AtomID == c.atomID {
			c.a.sound[i] = c.observe(execution) && !unusable
		}
	}
	switch {
	case c.failed:
		c.assessment.Status = "discrepancy"
	case c.unproven || c.selectionConflict:
		c.assessment.Status = "unverified"
	case c.passed && c.applicable:
		c.assessment.Status = "verified_case"
	}
	c.qualify()
	c.finish()
	return c.assessment
}

// selectProfile resolves the profile and whether the rule applies under it.
func (c *caseAudit) selectProfile() {
	c.selectionConflict = c.a.caseMetadataConflicts[c.caseID] || c.a.invalidCaseScopes[c.caseID]
	c.profile, c.hasProfile = c.a.profiles[c.definition.Profile]
	if c.definition.Profile != "" && !c.hasProfile {
		c.assessment.Qualification = "profile_unverified"
		c.a.out.add(Issue{Code: IssueProfileUnverified, AtomID: c.atomID, CaseID: c.caseID, Profile: c.definition.Profile, Message: "case selects a profile with no declared capability record"})
	}
	if c.hasProfile {
		c.assessment.ProfileDetails = cloneProfile(c.profile)
	}
	profileSelection := struct {
		ProfileID   string               `json:"profile_id"`
		Profile     ontology.Profile     `json:"profile"`
		Operation   string               `json:"operation"`
		Target      string               `json:"target"`
		Composition []ontology.Component `json:"composition,omitempty"`
	}{
		ProfileID: c.definition.Profile, Profile: c.profile, Operation: c.definition.Operation,
		Target: c.definition.Target, Composition: compositionComponents(c.definition.Target, c.a.config.Compositions),
	}
	c.assessment.ProfileFingerprint = fingerprint(profileSelection)
	c.applicable = true
	if c.definition.Operation != "" && c.hasProfile && len(c.profile.Operations) > 0 && !contains(c.profile.Operations, c.definition.Operation) {
		c.applicable = false
	}
	if requirement := c.a.requirements[c.atomID]; requirement != nil {
		if !ApplicabilityMatches(requirement.Applicability, c.definition.Profile, c.definition.Operation, c.profile, c.hasProfile) {
			c.applicable = false
		}
	}
	if !clauseApplicabilityMatches(c.a.g, c.atomID, c.definition, c.profile, c.hasProfile) {
		c.applicable = false
	}
	if !c.applicable {
		c.assessment.Status = "not_applicable"
		c.a.out.add(Issue{Code: IssueProfileNotApplicable, AtomID: c.atomID, CaseID: c.caseID, Profile: c.definition.Profile, Message: "declared profile and operation do not satisfy the atom or clause applicability"})
	}
}

// observe adds one run and its verdict; it reports whether the run is of what the
// case selects.
func (c *caseAudit) observe(execution Execution) bool {
	matches := c.compareSelection(execution)
	c.assessment.Executions = append(c.assessment.Executions, cloneExecution(execution))
	if execution.Producer != "" && !contains(c.assessment.ObservedProducers, execution.Producer) {
		c.assessment.ObservedProducers = append(c.assessment.ObservedProducers, execution.Producer)
	}
	if execution.ObservedProfile != "" && !contains(c.assessment.ObservedProfiles, execution.ObservedProfile) {
		c.assessment.ObservedProfiles = append(c.assessment.ObservedProfiles, execution.ObservedProfile)
	}
	if execution.Operation != "" && !contains(c.assessment.ObservedOperations, execution.Operation) {
		c.assessment.ObservedOperations = append(c.assessment.ObservedOperations, execution.Operation)
	}
	if execution.Target != "" && !contains(c.assessment.ObservedTargets, execution.Target) {
		c.assessment.ObservedTargets = append(c.assessment.ObservedTargets, execution.Target)
	}
	switch {
	case execution.Verdict == "fail" || hasFailedComparison(execution.Comparisons):
		c.failed = true
		c.a.out.add(Issue{Code: IssueCaseDiscrepancy, AtomID: c.atomID, CaseID: c.caseID, Profile: c.definition.Profile, Target: execution.Target, Producer: execution.Producer, Execution: observed(execution), Message: "observed execution or comparison failed"})
	case execution.Verdict == "pass" && len(execution.Comparisons) > 0:
		c.passed = true
	default:
		c.unproven = true
		c.a.out.add(Issue{Code: IssueCaseUnverified, AtomID: c.atomID, CaseID: c.caseID, Profile: c.definition.Profile, Target: execution.Target, Producer: execution.Producer, Execution: observed(execution), Message: "execution has no passing recorded comparison or a non-passing terminal verdict"})
	}
	c.a.selectedProfiles[c.definition.Profile] = true
	c.a.out.assessProfile(c.atomID, c.definition, execution, c.profile, c.applicable, c.hasProfile)
	return matches
}

// compareSelection reports how a run differs from what the case selects.
func (c *caseAudit) compareSelection(execution Execution) (matches bool) {
	before := c.selectionConflict
	c.selectionConflict = false
	defer func() { matches, c.selectionConflict = !c.selectionConflict, before || c.selectionConflict }()
	if c.definition.Test != "" && execution.Test != c.definition.Test {
		c.selectionConflict = true
		c.a.out.add(Issue{Code: IssueCaseTestMismatch, AtomID: c.atomID, CaseID: c.caseID, Profile: execution.Profile, Target: execution.Target, Producer: execution.Producer, Execution: observed(execution), Message: "observed test/subtest differs from the declared case execution reference"})
	}
	if execution.CaseMetadata != nil && !sameCase(c.definition, *execution.CaseMetadata) {
		c.selectionConflict = true
		c.a.out.add(Issue{Code: IssueCaseMetadataConflict, AtomID: c.atomID, CaseID: c.caseID, Profile: execution.Profile, Target: execution.Target, Producer: execution.Producer, Execution: observed(execution), Message: "recorded input, expectation, or case selection differs from the graph case descriptor"})
	}
	if (c.definition.Profile != execution.Profile && (c.definition.Profile != "" || execution.Profile != "")) || (execution.ObservedProfile != "" && execution.ObservedProfile != c.definition.Profile) {
		c.selectionConflict = true
		c.a.out.add(Issue{Code: IssueCaseProfileMismatch, AtomID: c.atomID, CaseID: c.caseID, Profile: execution.ObservedProfile, Target: execution.Target, Producer: execution.Producer, Execution: observed(execution), Message: "observed profile differs from the case profile selection"})
	}
	if c.definition.Operation != "" && execution.Operation != "" && execution.Operation != c.definition.Operation {
		c.selectionConflict = true
		c.a.out.add(Issue{Code: IssueCaseOperationMismatch, AtomID: c.atomID, CaseID: c.caseID, Profile: c.definition.Profile, Target: execution.Target, Producer: execution.Producer, Execution: observed(execution), Message: "observed operation differs from the case operation selection"})
	}
	if c.definition.Target != "" && execution.Target != "" && execution.Target != c.definition.Target {
		c.selectionConflict = true
		c.a.out.add(Issue{Code: IssueCaseTargetMismatch, AtomID: c.atomID, CaseID: c.caseID, Profile: c.definition.Profile, Target: execution.Target, Producer: execution.Producer, Execution: observed(execution), Message: "observed target differs from the case target selection"})
	}
	if execution.Producer != "" && c.definition.Producer != execution.Producer {
		c.a.out.add(Issue{Code: IssueProducerIdentityDiffers, AtomID: c.atomID, CaseID: c.caseID, Profile: c.definition.Profile, Target: execution.Target, Producer: execution.Producer, Execution: observed(execution), Message: "observed producer identity differs from the declared producer; no component is assigned blame"})
	}
	return
}

// qualify applies the coverage the author declared for the atom.
func (c *caseAudit) qualify() {
	qualification := profileQualification(c.a.requirements[c.atomID], c.definition.Profile)
	if !c.applicable {
		c.assessment.Qualification = "not_applicable"
	} else if len(c.assessment.Executions) == 0 {
		c.qualifyUnobserved(qualification)
	} else {
		c.qualifyObserved(qualification)
	}
}

func (c *caseAudit) qualifyUnobserved(qualification string) {
	switch {
	case qualification == ontology.CoverageUnreachable:
		c.assessment.Status = "unreachable"
		c.assessment.Qualification = "unreachable"
		c.a.out.add(Issue{Code: IssueProfileUnreachable, AtomID: c.atomID, CaseID: c.caseID, Profile: c.definition.Profile, Message: "case is qualified unreachable for this profile; no execution is claimed"})
	case qualification == ontology.CoverageUnsupported:
		c.assessment.Qualification = "unsupported"
		strength := requirementStrength(c.a.requirements[c.atomID], c.a.clauseByID)
		if strength == "MUST" {
			c.assessment.Status = "discrepancy"
			c.a.out.add(Issue{Code: IssueProfileUnsupported, Disposition: DispositionViolation, AtomID: c.atomID, CaseID: c.caseID, Profile: c.definition.Profile, Message: "a MUST obligation is explicitly unsupported"})
		} else {
			c.assessment.Status = "unsupported"
			c.a.out.add(Issue{Code: IssueProfileUnsupported, AtomID: c.atomID, CaseID: c.caseID, Profile: c.definition.Profile, Message: "case has an authored unsupported qualification; no execution is claimed"})
		}
	case requirementStrength(c.a.requirements[c.atomID], c.a.clauseByID) == "MAY":
		c.assessment.Status = "optional"
		c.assessment.Qualification = "optional"
	default:
		c.assessment.Status = "unverified"
		c.a.out.add(Issue{Code: IssueCaseMissingExecution, AtomID: c.atomID, CaseID: c.caseID, Profile: c.definition.Profile, Message: "declared applicable case has no observed execution"})
	}
}

func (c *caseAudit) qualifyObserved(qualification string) {
	switch qualification {
	case ontology.CoverageUnsupported:
		if !c.failed && !slices.ContainsFunc(c.assessment.Executions, func(e Execution) bool { return e.Verdict == "pass" || e.Verdict == "fail" }) {
			c.qualifyUnobserved(qualification) // a record of a test that came to no verdict shows nothing
			return
		}
		c.assessment.Qualification = "unsupported"
		c.a.out.add(Issue{Code: IssueProfileUnsupported, AtomID: c.atomID, CaseID: c.caseID, Profile: c.definition.Profile, Message: "unsupported qualification is retained beside the observed result"})
	case ontology.CoverageUnreachable:
		c.assessment.Qualification = "unreachable"
		c.a.out.add(Issue{Code: IssueProfileUnreachable, AtomID: c.atomID, CaseID: c.caseID, Profile: c.definition.Profile, Message: "unreachable qualification is retained beside the observed result"})
	case ontology.CoverageUnverified:
		c.assessment.Qualification = "unverified"
		c.a.out.add(Issue{Code: IssueProfileUnverified, AtomID: c.atomID, CaseID: c.caseID, Profile: c.definition.Profile, Message: "authored unverified qualification is retained"})
	}
}

// finish orders the observations, stamps the fingerprints and records the case
// as a witness of the clauses it verified.
func (c *caseAudit) finish() {
	c.assessment.ObservedProducers = sortedStrings(c.assessment.ObservedProducers)
	c.assessment.ObservedProfiles = sortedStrings(c.assessment.ObservedProfiles)
	c.assessment.ObservedOperations = sortedStrings(c.assessment.ObservedOperations)
	c.assessment.ObservedTargets = sortedStrings(c.assessment.ObservedTargets)
	c.assessment.CaseFingerprint = caseReviewFingerprint(c.definition, c.assessment.Executions)
	c.assessment.ProducerFingerprint = producerFingerprint(c.definition.Producer, c.definition.Target, c.assessment.Executions)
	if c.assessment.Status == "verified_case" && c.assessment.Qualification == "" {
		for _, link := range c.a.requirements[c.atomID].ClauseLinks {
			if !caseCoversClause(c.definition, link.ClauseID, c.a.requireExplicitScope) {
				continue
			}
			if c.a.witnesses[link.ClauseID] == nil {
				c.a.witnesses[link.ClauseID] = make(map[string]bool)
			}
			c.a.witnesses[link.ClauseID][c.caseID] = true
		}
	}
}

// assessInventory completes the report with what no case selected or proved.
func (a *audit) assessInventory() {
	for i := range a.out.Clauses {
		assessment := &a.out.Clauses[i]
		assessment.WitnessCaseIDs = mapKeys(a.witnesses[assessment.ID])
		if len(assessment.WitnessCaseIDs) == 0 {
			assessment.Qualification = "unproved"
		}
	}
	for _, profile := range a.config.Profiles {
		if !a.selectedProfiles[profile.ID] {
			a.out.Profiles = append(a.out.Profiles, ProfileAssessment{ID: profile.ID, Definition: cloneProfile(profile), Applicable: true, Status: "declared_unselected"})
		}
	}
	for _, clause := range a.config.Clauses {
		for _, requirementID := range mapKeys(a.clauseAtoms[clause.ID]) {
			if len(a.atomCases[requirementID]) == 0 {
				a.out.add(Issue{Code: IssueAtomMissingCases, AtomID: requirementID, ClauseID: clause.ID, Message: "inventory-linked atom has no declared case"})
			}
		}
	}
	for _, requirement := range a.g.Requirements {
		if requirement.Status == ontology.StatusREJECTED {
			continue
		}
		for _, link := range requirement.Precedence {
			target, exists := a.requirements[link.Target]
			if !exists || target.Status == ontology.StatusREJECTED {
				a.out.add(Issue{Code: IssuePrecedenceUnknownTarget, AtomID: requirement.ID, Target: link.Target, Scope: link.Scope, Message: "precedence target does not resolve to an active requirement"})
			}
		}
	}
}

// measured is the identity of the components an issue about a composition is about.
func (i Issue) measured() string {
	if i.Execution == nil || i.Code != IssueCompositionFingerprint && i.Code != IssueCompositionUnmeasured {
		return ""
	}
	components := orderedComponents(i.Execution.Components)
	measured := make([]bool, len(components))
	for n, component := range components {
		measured[n] = component.Measured
	}
	return fingerprint(componentIdentity(components)) + fingerprint(measured)
}

// test is the test that gave the run the issue is about.
func (i Issue) test() string {
	if i.Execution == nil {
		return ""
	}
	return i.Execution.Test
}

func (i Issue) run() string {
	if i.Execution == nil {
		return ""
	}
	return comparisonSnapshotKey(*i.Execution)
}

func observed(execution Execution) *Execution {
	copy := cloneExecution(execution)
	return &copy
}

func (r *Report) add(issue Issue) {
	if issue.Disposition == "" {
		issue.Disposition = issueDisposition(issue.Code)
	}
	r.Issues = append(r.Issues, issue)
}
func (r Report) HasBlockingIssues() bool {
	for _, issue := range r.Issues {
		if issue.Disposition == DispositionViolation {
			return true
		}
	}
	return false
}

func (r *Report) assessProfile(atomID string, definition ontology.CaseDefinition, execution Execution, profile ontology.Profile, applicable, hasProfile bool) {
	status := "applicable"
	if !applicable {
		status = "not_applicable"
	}
	if !hasProfile && definition.Profile != "" {
		status = "unverified"
	}
	assessment := ProfileAssessment{
		ID: definition.Profile, AtomID: atomID, CaseID: definition.ID,
		Operation: definition.Operation, Target: definition.Target,
		Producer: execution.Producer, Applicable: applicable, Status: status,
	}
	if hasProfile {
		assessment.Definition = cloneProfile(profile)
	}
	r.Profiles = append(r.Profiles, assessment)
}

func (r *Report) auditPrecedence(g *ontology.Graph, profiles map[string]ontology.Profile, executions []declaredExecution) {
	type edge struct {
		from string
		link ontology.PrecedenceLink
	}
	byScope := make(map[string][]edge)
	profileIDs := map[string]bool{"": true}
	operationIDs := map[string]bool{}
	requirementByID := make(map[string]ontology.Requirement, len(g.Requirements))
	for _, requirement := range g.Requirements {
		requirementByID[requirement.ID] = requirement
	}
	for _, requirement := range g.Requirements {
		if requirement.Status == ontology.StatusREJECTED {
			continue
		}
		for _, link := range requirement.Precedence {
			target, exists := requirementByID[link.Target]
			if !exists || target.Status == ontology.StatusREJECTED {
				continue
			}
			byScope[link.Scope] = append(byScope[link.Scope], edge{from: requirement.ID, link: link})
			if link.Applicability != nil {
				for _, operation := range link.Applicability.Operations {
					operationIDs[operation] = true
				}
				for _, profileID := range link.Applicability.Profiles {
					profileIDs[profileID] = true
				}
			}
		}
		for _, definition := range requirement.Cases {
			if definition.Profile != "" {
				profileIDs[definition.Profile] = true
			}
			if definition.Operation != "" {
				operationIDs[definition.Operation] = true
			}
		}
	}
	for profileID := range profiles {
		profileIDs[profileID] = true
		for _, operation := range profiles[profileID].Operations {
			operationIDs[operation] = true
		}
	}
	for _, execution := range executions {
		if execution.Profile != "" {
			profileIDs[execution.Profile] = true
		}
		if operation := executionOperation(execution.Execution); operation != "" {
			operationIDs[operation] = true
		}
	}
	applies := func(id, profileID, operation string) bool {
		profile, hasProfile := profiles[profileID]
		return ApplicabilityMatches(requirementByID[id].Applicability, profileID, operation, profile, hasProfile)
	}
	// holds: the edge is there for a run of this profile and operation. Of a run that
	// names no operation a profile tells only what it might have been.
	holds := func(item edge, profileID, operation string) bool {
		profile, hasProfile := profiles[profileID]
		app := item.link.Applicability
		if operation == "" && app != nil && len(app.Operations) > 0 &&
			!(hasProfile && len(profile.Operations) > 0 && containsAll(app.Operations, profile.Operations)) {
			return false
		}
		return ApplicabilityMatches(app, profileID, operation, profile, hasProfile)
	}
	// reversed names a scope where the same two stand the other way round. A run does
	// not say which scope it is of, so it speaks for neither.
	reversed := func(item edge, profileID, operation string) string {
		for _, scope := range sortedKeys(byScope) {
			for _, other := range byScope[scope] {
				if scope != item.link.Scope && other.from == item.link.Target && other.link.Target == item.from && holds(other, profileID, operation) {
					return scope
				}
			}
		}
		return ""
	}
	operations := mapKeys(operationIDs)
	if len(operations) == 0 {
		operations = []string{""}
	}
	for _, scope := range sortedKeys(byScope) {
		for _, profileID := range mapKeys(profileIDs) {
			for _, operation := range withUnnamed(operations, profileID, executions) {
				adjacent := make(map[string][]string)
				var active []edge
				for _, item := range byScope[scope] {
					if !holds(item, profileID, operation) {
						continue
					}
					adjacent[item.from] = append(adjacent[item.from], item.link.Target)
					active = append(active, item)
				}
				if cycle := precedenceCycle(adjacent); len(cycle) > 0 {
					r.add(Issue{Code: IssuePrecedenceCycle, Scope: scope, Profile: profileID, Operation: operation, Target: strings.Join(cycle, " -> "), Message: "strict precedence declarations contain a cycle in this scope and selected profile/operation"})
				}
				for _, item := range active {
					status := "unwitnessed"
					witnessFound := false
					opposite := reversed(item, profileID, operation)
					both := applies(item.from, profileID, operation) && applies(item.link.Target, profileID, operation)
					for _, execution := range executions {
						if opposite != "" || execution.Profile != profileID || executionOperation(execution.Execution) != operation || execution.Selection == nil {
							continue
						}
						if !contains(execution.Selection.Matched, item.from) || !contains(execution.Selection.Matched, item.link.Target) {
							continue
						}
						proven := both && execution.sound && execution.Verdict == "pass" && len(execution.Comparisons) > 0 && !hasFailedComparison(execution.Comparisons)
						// A third rule may have won over both: that says nothing of these two.
						if execution.Selection.Selected != item.link.Target && (execution.Selection.Selected != item.from || !proven) {
							continue
						}
						witnessFound = true
						if execution.Selection.Selected == item.link.Target {
							status = "discrepancy"
							r.add(Issue{Code: IssuePrecedenceDiscrepancy, AtomID: item.from, CaseID: execution.CaseID, Profile: profileID, Operation: operation, Target: execution.Selection.Selected, Producer: execution.Producer, Scope: scope, Execution: observed(execution.Execution), Message: "observed competing selection did not select the declared higher-precedence atom"})
						} else if status != "discrepancy" {
							status = "witnessed"
						}
					}
					if !witnessFound && operation == "" && len(operationIDs) > 0 {
						continue // the named operations say what is missing
					}
					if !witnessFound {
						message := "no observed case selected with both precedence conditions matched"
						if opposite != "" {
							message = fmt.Sprintf("scope %q orders the same two the other way round for this profile and operation, and a run does not say which scope it is of: tell the scopes apart by applicability", opposite)
						}
						r.add(Issue{Code: IssuePrecedenceUnwitnessed, AtomID: item.from, Target: item.link.Target, Scope: scope, Profile: profileID, Operation: operation, Message: message})
					}
					r.Precedence = append(r.Precedence, PrecedenceAssessment{AtomID: item.from, Target: item.link.Target, Scope: scope, Status: status, Profile: profileID, Operation: operation})
				}
			}
		}
	}
}

func containsAll(set, of []string) bool {
	return !slices.ContainsFunc(of, func(item string) bool { return !slices.Contains(set, item) })
}

// withUnnamed adds the runs that name no operation to the operations others name: they
// are a context of their own.
func withUnnamed(operations []string, profileID string, executions []declaredExecution) []string {
	unnamed := func(e declaredExecution) bool {
		return e.Profile == profileID && e.Selection != nil && executionOperation(e.Execution) == ""
	}
	if slices.Contains(operations, "") || !slices.ContainsFunc(executions, unnamed) {
		return operations
	}
	return append([]string{""}, operations...)
}

func (r *Report) auditCompositions(declarations []ontology.Composition, cases map[string]ontology.CaseDefinition, executions []Execution) {
	for _, declaration := range declarations {
		declaredComponents := orderedComponents(declaration.Components)
		declaredHash := fingerprint(componentIdentity(declaredComponents))
		assessment := CompositionAssessment{
			ID: declaration.ID, Components: declaredComponents,
			DeclaredFingerprint: declaredHash, Status: "declared",
		}
		selected := false
		for _, caseID := range sortedKeys(cases) {
			definition := cases[caseID]
			if definition.Target != declaration.ID {
				continue
			}
			for _, execution := range executions {
				if execution.CaseID != caseID {
					continue
				}
				selected = true
				if execution.Target != declaration.ID {
					assessment.worse("unmeasured", nil)
					r.add(Issue{Code: IssueCompositionUnmeasured, AtomID: execution.AtomID, CaseID: caseID, Profile: execution.Profile, Target: execution.Target, Producer: execution.Producer, Execution: observed(execution), Message: "declared composed target was selected but no matching measured target identity was recorded"})
					continue
				}
				if len(execution.Components) == 0 {
					assessment.worse("unmeasured", nil)
					r.add(Issue{Code: IssueCompositionUnmeasured, AtomID: execution.AtomID, CaseID: caseID, Profile: execution.Profile, Target: execution.Target, Producer: execution.Producer, Execution: observed(execution), Message: "selected composition has no caller-recorded component evidence"})
					continue
				}
				measuredComponents := orderedComponents(execution.Components)
				allMeasured := true
				for _, component := range measuredComponents {
					if !component.Measured {
						allMeasured = false
					}
				}
				switch {
				case !allMeasured:
					assessment.worse("unmeasured", measuredComponents)
					r.add(Issue{Code: IssueCompositionUnmeasured, AtomID: execution.AtomID, CaseID: caseID, Profile: execution.Profile, Target: execution.Target, Producer: execution.Producer, Execution: observed(execution), Message: "one or more caller-recorded composition components are marked as declared, not measured"})
				case !componentsMatch(declaredComponents, measuredComponents):
					assessment.worse("changed", measuredComponents)
					r.add(Issue{Code: IssueCompositionFingerprint, AtomID: execution.AtomID, CaseID: caseID, Profile: execution.Profile, Target: execution.Target, Producer: execution.Producer, Execution: observed(execution), Message: "measured component identity differs from its composition declaration; no component is assigned blame"})
				default:
					assessment.worse("measured_match", measuredComponents)
				}
			}
		}
		if !selected {
			assessment.Status = "unselected"
		}
		r.Compositions = append(r.Compositions, assessment)
	}
}

// worse keeps the worst of several measurements with the components it was made on:
// a changed composition, then one not measured, then a match.
func (c *CompositionAssessment) worse(status string, components []ontology.Component) {
	rank := map[string]int{"measured_match": 1, "unmeasured": 2, "changed": 3}
	if rank[status] <= rank[c.Status] {
		return
	}
	c.Status, c.ObservedComponents, c.MeasuredFingerprint = status, components, ""
	if components != nil {
		c.MeasuredFingerprint = fingerprint(componentIdentity(components))
	}
}

func clauseApplicabilityMatches(g *ontology.Graph, atomID string, definition ontology.CaseDefinition, profile ontology.Profile, hasProfile bool) bool {
	if g.Conformance == nil {
		return true
	}
	for _, requirement := range g.Requirements {
		if requirement.ID != atomID || requirement.Status == ontology.StatusREJECTED {
			continue
		}
		for _, link := range requirement.ClauseLinks {
			if !caseCoversClause(definition, link.ClauseID, g.Conformance.DocumentSections != nil) {
				continue
			}
			for _, clause := range g.Conformance.Clauses {
				if clause.ID == link.ClauseID && !ApplicabilityMatches(clause.Applicability, definition.Profile, definition.Operation, profile, hasProfile) {
					return false
				}
			}
		}
	}
	return true
}

func caseCoversClause(definition ontology.CaseDefinition, clauseID string, requireExplicitScope bool) bool {
	if definition.ClauseIDs == nil {
		return !requireExplicitScope
	}
	return contains(definition.ClauseIDs, clauseID)
}

// ApplicabilityMatches applies declared profile, operation and feature conditions.
func ApplicabilityMatches(app *ontology.Applicability, profileID, operation string, profile ontology.Profile, hasProfile bool) bool {
	if app == nil {
		return true
	}
	if len(app.Profiles) > 0 && !contains(app.Profiles, profileID) {
		return false
	}
	if len(app.Operations) > 0 {
		if operation != "" {
			if !contains(app.Operations, operation) {
				return false
			}
		} else if !hasProfile || !intersects(app.Operations, profile.Operations) {
			return false
		}
	}
	if operation != "" && hasProfile && len(profile.Operations) > 0 && !contains(profile.Operations, operation) {
		return false
	}
	if len(app.Features) > 0 {
		if !hasProfile {
			return false
		}
		features := make(map[string]bool, len(profile.Features))
		for _, feature := range profile.Features {
			features[feature] = true
		}
		for _, feature := range app.Features {
			if !features[feature] {
				return false
			}
		}
	}
	return true
}

func hasClauseSide(requirement ontology.Requirement, clauseID, side string) bool {
	for _, link := range requirement.ClauseLinks {
		if link.ClauseID == clauseID && link.Side == side {
			return true
		}
	}
	return false
}

func sourceLinkVerified(checks []source.Check, link ontology.SourceLink) bool {
	sourcePinVerified, anchorVerified := false, false
	for _, check := range checks {
		if check.SourceID != link.SourceID {
			continue
		}
		if check.Anchor == "" {
			sourcePinVerified = true
			if check.Status != source.StatusVerified {
				return false
			}
		}
		if check.Anchor == link.Anchor {
			anchorVerified = true
			if check.Status != source.StatusVerified {
				return false
			}
		}
	}
	return sourcePinVerified && anchorVerified
}

func sameCase(a, b ontology.CaseDefinition) bool {
	if !ontology.EqualObservedValues(a.Input, b.Input) || !ontology.EqualObservedValues(a.Expected, b.Expected) {
		return false
	}
	a.Input, b.Input = nil, nil
	a.Expected, b.Expected = nil, nil
	// The atoms of a case are a set.
	a.AtomIDs, b.AtomIDs = sortedStrings(a.AtomIDs), sortedStrings(b.AtomIDs)
	return ontology.EqualCaseDefinitions([]ontology.CaseDefinition{a}, []ontology.CaseDefinition{b})
}

func cloneObserved(value *ontology.ObservedValue) *ontology.ObservedValue {
	return ontology.CloneObservedValue(value)
}

func hasFailedComparison(comparisons []Comparison) bool {
	for _, comparison := range comparisons {
		if !comparison.Passed {
			return true
		}
		if comparison.Actual != nil || comparison.Expected != nil {
			if comparison.Actual == nil || comparison.Expected == nil ||
				comparison.Actual.Validate() != nil || comparison.Expected.Validate() != nil ||
				!ontology.EqualObservedValues(comparison.Actual, comparison.Expected) {
				return true
			}
		}
	}
	return false
}

func precedenceCycle(adjacent map[string][]string) []string {
	state := make(map[string]uint8)
	var stack []string
	var cycle []string
	var visit func(string) bool
	visit = func(node string) bool {
		state[node] = 1
		stack = append(stack, node)
		for _, next := range adjacent[node] {
			if state[next] == 0 {
				if visit(next) {
					return true
				}
			} else if state[next] == 1 {
				start := 0
				for i := range stack {
					if stack[i] == next {
						start = i
						break
					}
				}
				cycle = append(append([]string(nil), stack[start:]...), next)
				return true
			}
		}
		stack = stack[:len(stack)-1]
		state[node] = 2
		return false
	}
	for _, node := range sortedKeys(adjacent) {
		if state[node] == 0 && visit(node) {
			return cycle
		}
	}
	return nil
}

func fingerprint(value any) string {
	data, _ := json.Marshal(value)
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func executionKey(caseID, atomID string) string { return caseID + "\x00" + atomID }

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}

func intersects(left, right []string) bool {
	for _, value := range left {
		if contains(right, value) {
			return true
		}
	}
	return false
}

func sortedStrings(values []string) []string {
	out := append([]string(nil), values...)
	sort.Strings(out)
	return out
}

func sortedKeys[V any](values map[string]V) []string {
	out := make([]string, 0, len(values))
	for key := range values {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}

func mapKeys(values map[string]bool) []string {
	out := make([]string, 0, len(values))
	for value := range values {
		out = append(out, value)
	}
	sort.Strings(out)
	return out
}

func (r *Report) sort() {
	sort.Slice(r.Clauses, func(i, j int) bool { return r.Clauses[i].ID < r.Clauses[j].ID })
	for i := range r.Cases {
		sort.Slice(r.Cases[i].Executions, func(a, b int) bool {
			return comparisonSnapshotKey(r.Cases[i].Executions[a]) < comparisonSnapshotKey(r.Cases[i].Executions[b])
		})
	}
	sort.Slice(r.Cases, func(i, j int) bool {
		if r.Cases[i].ID != r.Cases[j].ID {
			return r.Cases[i].ID < r.Cases[j].ID
		}
		return r.Cases[i].AtomID < r.Cases[j].AtomID
	})
	sort.Slice(r.Profiles, func(i, j int) bool {
		if r.Profiles[i].ID != r.Profiles[j].ID {
			return r.Profiles[i].ID < r.Profiles[j].ID
		}
		if r.Profiles[i].CaseID != r.Profiles[j].CaseID {
			return r.Profiles[i].CaseID < r.Profiles[j].CaseID
		}
		if r.Profiles[i].AtomID != r.Profiles[j].AtomID {
			return r.Profiles[i].AtomID < r.Profiles[j].AtomID
		}
		return r.Profiles[i].Operation < r.Profiles[j].Operation
	})
	sort.Slice(r.Precedence, func(i, j int) bool {
		a, b := r.Precedence[i], r.Precedence[j]
		if a.Scope != b.Scope {
			return a.Scope < b.Scope
		}
		if a.Profile != b.Profile {
			return a.Profile < b.Profile
		}
		if a.Operation != b.Operation {
			return a.Operation < b.Operation
		}
		if a.AtomID != b.AtomID {
			return a.AtomID < b.AtomID
		}
		return a.Target < b.Target
	})
	sort.Slice(r.Compositions, func(i, j int) bool { return r.Compositions[i].ID < r.Compositions[j].ID })
	sort.Slice(r.Issues, func(i, j int) bool {
		a, b := r.Issues[i], r.Issues[j]
		if a.Code != b.Code {
			return a.Code < b.Code
		}
		if a.ClauseID != b.ClauseID {
			return a.ClauseID < b.ClauseID
		}
		if a.AtomID != b.AtomID {
			return a.AtomID < b.AtomID
		}
		if a.CaseID != b.CaseID {
			return a.CaseID < b.CaseID
		}
		if a.Profile != b.Profile {
			return a.Profile < b.Profile
		}
		if a.Operation != b.Operation {
			return a.Operation < b.Operation
		}
		if a.Target != b.Target {
			return a.Target < b.Target
		}
		if a.Scope != b.Scope {
			return a.Scope < b.Scope
		}
		if a.Producer != b.Producer {
			return a.Producer < b.Producer
		}
		if a.Disposition != b.Disposition {
			return a.Disposition < b.Disposition
		}
		if a.Message != b.Message {
			return a.Message < b.Message
		}
		if a.measured() != b.measured() {
			return a.measured() < b.measured()
		}
		if a.test() != b.test() {
			return a.test() < b.test()
		}
		return a.run() < b.run()
	})
	// Runs for several atoms of one case raise one issue; two measurements are two, and
	// so are two tests.
	r.Issues = slices.CompactFunc(r.Issues, func(a, b Issue) bool {
		same := a.measured() == b.measured() && a.test() == b.test()
		a.Execution, b.Execution = nil, nil
		return same && a == b
	})
	r.Discrepancies, r.ProfileQualifications = 0, 0
	for _, issue := range r.Issues {
		if issue.Code == IssueCaseDiscrepancy || issue.Code == IssuePrecedenceDiscrepancy ||
			(issue.Code == IssueProfileUnsupported && issue.Disposition == DispositionViolation) {
			r.Discrepancies++
		}
		if strings.HasPrefix(issue.Code, "profile_") || issue.Code == IssueCaseMissingExecution || issue.Code == IssueCaseUnverified || issue.Code == IssuePrecedenceUnwitnessed || issue.Code == IssueCompositionUnmeasured || issue.Code == IssueProducerIdentityDiffers {
			r.ProfileQualifications++
		}
	}
}
