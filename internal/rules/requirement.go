package rules

import (
	"regexp"
	"slices"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// RequirementStage is the status text of a requirement.
type RequirementStage struct {
	Status string
}

// A requirement is a draft, settled, open with a question, or rejected
// not: A requirement in any other status is refused
func (s RequirementStage) IsKnown() bool {
	_, known := ontology.RequirementStatusLifecycle.Matches(s.Status)
	return known
}

// Question is what an open requirement waits for.
type Question struct {
	Status string
}

// An open requirement states the question it waits for
// not: An open requirement without a question gives nobody anything to decide
func (q Question) IsStated() bool {
	return !strings.HasPrefix(q.Status, ontology.StatusOPENPrefix) || q.text() != ""
}

func (q Question) text() string { return inParentheses(q.Status, ontology.StatusOPENPrefix) }

// Enforcement is how firmly a requirement says it is held.
type Enforcement struct {
	Level string
}

// A requirement is enforced by a check, visible in the structure, or prose
// not: A requirement with any other level of enforcement is refused
func (e Enforcement) IsKnown() bool {
	_, known := ontology.EnforcementLevels[e.Level]
	return known
}

// Enforceability is whether a check could ever hold a requirement.
type Enforceability struct {
	Kind string
}

// A requirement says whether a check could prove it or only a person can judge it
// not: A requirement with any other kind of enforceability is refused
func (e Enforceability) IsKnown() bool {
	_, known := ontology.EnforceabilityKinds[e.Kind]
	return known
}

// Proof is what an enforced requirement rests on. Checks leaves out the checks
// that can never fail.
type Proof struct {
	Enforcement string
	Checks      []string
	Code        []string
	Tests       []string
}

// An enforced requirement names a working check, or both the code that embodies it and the test that proves it
// not: An enforced requirement with neither a working check nor both code and test is refused
func (p Proof) IsReal() bool {
	return p.Enforcement != ontology.EnforcementENFORCED || len(p.Checks) > 0 || p.isAuthored()
}

func (p Proof) isAuthored() bool { return len(p.Code) > 0 && len(p.Tests) > 0 }

// DecisionTag is the number of an open decision on a requirement; TakenBy are
// the other requirements that carry the same tag.
type DecisionTag struct {
	Tag     string
	Status  string
	TakenBy []string
}

// A decision tag reads M followed by a positive number without leading zeros
// not: A tag in another form, such as M0 or M012, is refused
func (d DecisionTag) HasForm() bool { return decisionTag.MatchString(d.Tag) }

// A decision tag belongs to one requirement only
// not: A tag already carried by another requirement is refused
func (d DecisionTag) IsFree() bool { return len(d.TakenBy) == 0 }

// A decision tag stands only on an open requirement
// not: A tag on a requirement that is not open is refused
func (d DecisionTag) IsOnOpen() bool { return strings.HasPrefix(d.Status, ontology.StatusOPENPrefix) }

var decisionTag = regexp.MustCompile(`^M[1-9][0-9]*$`)

// Attestation is the evidence of one review.
type Attestation struct {
	Evidence []string
}

// A review mark carries at least one piece of evidence that is not blank
// not: A review mark without evidence is only a moved date
func (a Attestation) IsGiven() bool {
	return slices.ContainsFunc(a.Evidence, func(entry string) bool { return !isBlank(entry) })
}
