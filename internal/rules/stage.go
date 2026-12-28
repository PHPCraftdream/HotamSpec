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

// A postponed stage gives its reason, and a conflict named in the reason exists
// not: A postponed stage without a reason, or blamed on a conflict that does not exist, is refused
func (p Postponement) IsExplained() bool { return p.HasReason() && p.NamesRealConflict() }

func (p Postponement) HasReason() bool { return !p.isPostponed() || !isBlank(p.Reason) }

func (p Postponement) NamesRealConflict() bool {
	return !p.isPostponed() || p.Conflict() == "" || slices.Contains(p.Conflicts, p.Conflict())
}

// Conflict is the first conflict id named in the reason, if any.
func (p Postponement) Conflict() string { return conflictID.FindString(p.Reason) }

func (p Postponement) isPostponed() bool { return p.State == ontology.GateSignoffStateDeferred }

var conflictID = regexp.MustCompile(`C-[0-9a-f]{8}`)

// Passage is a stage a person let a requirement through.
type Passage struct {
	State        string
	DecidedBy    string
	Words        string
	Evidence     []string
	Stakeholders []string
}

// A passed stage carries evidence, the words of the decision and the stakeholder who gave it
// not: A passed stage without evidence, words or a known stakeholder is refused
func (p Passage) IsSigned() bool { return len(p.Missing()) == 0 && p.IsByStakeholder() }

// Missing names the parts a passed stage lacks.
func (p Passage) Missing() []string {
	var missing []string
	if p.isPassed() && p.DecidedBy == "" {
		missing = append(missing, "signoff.decided_by")
	}
	if p.isPassed() && isBlank(p.Words) {
		missing = append(missing, "signoff.verbatim")
	}
	if p.isPassed() && !(Attestation{p.Evidence}).IsGiven() {
		missing = append(missing, "evidence")
	}
	return missing
}

func (p Passage) IsByStakeholder() bool {
	return !p.isPassed() || p.DecidedBy == "" || slices.Contains(p.Stakeholders, p.DecidedBy)
}

func (p Passage) isPassed() bool { return p.State == ontology.GateSignoffStateSigned }

// Step is one stage passed in a run, the order of the stages and those already passed.
type Step struct {
	Stage  string
	Order  []string
	Passed []string
}

// Within one run a stage is passed only after every earlier stage
// not: A stage passed before an earlier one is refused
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

// A signed stage of the declared order is ordered with the others; acceptance left out of the order is a signal, any other stage left out is undeclared
func (p GatePlace) Treatment() string {
	if slices.Contains(p.Order, p.Stage) {
		return StageOrdered
	}
	if p.Stage == ontology.GateStageAcceptance {
		return StageSignal
	}
	return StageUndeclared
}

// What GatePlace.Treatment answers.
const (
	StageOrdered    = "ordered"
	StageSignal     = "signal"
	StageUndeclared = "undeclared"
)
