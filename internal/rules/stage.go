package rules

import (
	"regexp"
	"slices"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// Postponement is a stage a requirement did not pass yet and the conflicts of its graph.
type Postponement struct {
	State     string
	Reason    string
	Conflicts []string
}

// A postponed stage gives its reason
// not: A postponed stage with a blank reason is refused
func (p Postponement) HasReason() bool { return !p.isPostponed() || !isBlank(p.Reason) }

// Every conflict named in the reason for a postponed stage exists
// not: A postponed stage blamed on a conflict that does not exist is refused
func (p Postponement) NamesRealConflict() bool {
	return !p.isPostponed() || len(p.MissingConflicts()) == 0
}

// MissingConflicts are the conflict ids named in the reason that do not exist.
func (p Postponement) MissingConflicts() []string {
	return slices.DeleteFunc(p.namedConflicts(), func(id string) bool { return slices.Contains(p.Conflicts, id) })
}

func (p Postponement) namedConflicts() []string {
	var ids []string
	for _, match := range conflictID.FindAllStringSubmatch(p.Reason, -1) {
		ids = append(ids, match[1])
	}
	return ids
}

func (p Postponement) isPostponed() bool { return p.State == ontology.GateSignoffStateDeferred }

// conflictID takes any word that starts with C- and has a digit for an id, so a typo does not pass.
var conflictID = regexp.MustCompile(`(?:^|[^\w-])(C-(?:[0-9a-f]{8}|[0-9A-Za-z]*[0-9][0-9A-Za-z]*))\b`)

// Passage is a stage a person let a requirement through.
type Passage struct {
	State        string
	DecidedBy    string
	Words        string
	Evidence     []string
	Stakeholders []string
}

// A passed stage names who gave the decision
// not: A passed stage signed by nobody is refused
func (p Passage) NamesSigner() bool { return !p.isPassed() || !isBlank(p.DecidedBy) }

// A passed stage keeps the words of the decision
// not: A passed stage with blank words is refused
func (p Passage) KeepsWords() bool { return !p.isPassed() || !isBlank(p.Words) }

// A passed stage carries at least one piece of evidence that is not blank
// not: A passed stage without evidence is refused
func (p Passage) CarriesEvidence() bool { return !p.isPassed() || (Attestation{p.Evidence}).IsGiven() }

// Missing names the parts a passed stage lacks.
func (p Passage) Missing() []string {
	var missing []string
	if !p.NamesSigner() {
		missing = append(missing, "signoff.decided_by")
	}
	if !p.KeepsWords() {
		missing = append(missing, "signoff.verbatim")
	}
	if !p.CarriesEvidence() {
		missing = append(missing, "evidence")
	}
	return missing
}

// The person who passed a stage is a stakeholder of the graph
// not: A stage passed by someone the graph does not know is refused
func (p Passage) IsByStakeholder() bool {
	return !p.isPassed() || isBlank(p.DecidedBy) || slices.Contains(p.Stakeholders, p.DecidedBy)
}

func (p Passage) isPassed() bool { return p.State == ontology.GateSignoffStateSigned }

// Step is one stage passed in a run, the order of the stages and those already passed.
type Step struct {
	Stage  string
	Order  []string
	Passed []string
}

// A stage signed in a run has every earlier stage signed in the same run
// not: A signed stage with an earlier one left unsigned is refused
func (s Step) IsInOrder() bool { return len(s.Skipped()) == 0 }

// Skipped are the earlier stages not passed yet.
func (s Step) Skipped() []string {
	earlier := s.Order[:max(0, slices.Index(s.Order, s.Stage))]
	return slices.DeleteFunc(slices.Clone(earlier), func(stage string) bool { return slices.Contains(s.Passed, stage) })
}

// GatePlace is a signed stage and the stage order its domain declares.
type GatePlace struct {
	Stage string
	Order []string
}

// A signed stage of the declared order is checked in its turn; acceptance may stay outside the order, any other stage left out is undeclared
func (p GatePlace) Treatment() string {
	if slices.Contains(p.Order, p.Stage) {
		return StageOrdered
	}
	if p.Stage == ontology.GateStageAcceptance {
		return StageOutside
	}
	return StageUndeclared
}

// What GatePlace.Treatment answers.
const (
	StageOrdered    = "ordered"
	StageOutside    = "outside"
	StageUndeclared = "undeclared"
)
