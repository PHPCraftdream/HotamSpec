package rules

import (
	"slices"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// OperatorStage is the lifecycle text of an operator.
type OperatorStage struct {
	Lifecycle string
}

// An operator is active, saturated, delegated or retired
// not: An operator in any other state is refused
func (s OperatorStage) IsKnown() bool {
	_, known := ontology.OperatorLifecycle.Matches(s.Lifecycle)
	return known
}

// Actor is an operator beside the people of its graph.
type Actor struct {
	Stakeholder  string
	Stakeholders []string
}

// An operator acts for a stakeholder of the graph
// not: An operator acting for nobody the graph knows is refused
func (a Actor) ActsForStakeholder() bool { return slices.Contains(a.Stakeholders, a.Stakeholder) }

// Delegate is an operator beside the one it answers to.
type Delegate struct {
	ID        string
	HasParent bool
	Parent    string
	Operators []string
}

// An operator is the root, or answers to another operator of the graph
// not: An operator answering to itself or to one the graph does not know is refused
func (d Delegate) HasPlace() bool {
	return !d.HasParent || (d.Parent != d.ID && slices.Contains(d.Operators, d.Parent))
}

// Load is what an operator holds in context beside its limit.
type Load struct {
	Limit int
	Size  int
}

// What an operator holds in context stays within its limit; a limit of 0 or less means no limit
// not: An operator holding more than its limit is overloaded
func (l Load) IsWithinLimit() bool { return l.Limit <= 0 || l.Size <= l.Limit }

// GoalStage is the lifecycle text of a goal.
type GoalStage struct {
	Lifecycle string
}

// A goal is active, met or abandoned
// not: A goal in any other state is refused
func (s GoalStage) IsKnown() bool {
	_, known := ontology.GoalLifecycle.Matches(s.Lifecycle)
	return known
}
