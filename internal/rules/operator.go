package rules

import (
	"slices"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// >>>>> lang=en
// OperatorStage is the lifecycle text of an operator.
//
// >>>>> lang=ru
// OperatorStage — текст жизненного цикла оператора.
type OperatorStage struct {
	Lifecycle string
}

// >>>>> lang=en
// An operator is active, saturated, delegated or retired
// not: An operator in any other state is refused
//
// >>>>> lang=ru
// Оператор действует, перегружен, передал работу или завершил её
// not: Оператор в любом другом состоянии отвергается
func (s OperatorStage) IsKnown() bool {
	_, known := ontology.OperatorLifecycle.Matches(s.Lifecycle)
	return known
}

// >>>>> lang=en
// Actor is an operator beside the people of its graph.
//
// >>>>> lang=ru
// Actor — оператор рядом с людьми его графа.
type Actor struct {
	Stakeholder  string
	Stakeholders []string
}

// >>>>> lang=en
// An operator acts for a stakeholder of the graph
// not: An operator acting for nobody the graph knows is refused
//
// >>>>> lang=ru
// Оператор действует за заинтересованную сторону графа
// not: Оператор, который действует за того, кого граф не знает, отвергается
func (a Actor) ActsForStakeholder() bool { return slices.Contains(a.Stakeholders, a.Stakeholder) }

// >>>>> lang=en
// Delegate is an operator beside the one it answers to.
//
// >>>>> lang=ru
// Delegate — оператор рядом с тем, кому он отвечает.
type Delegate struct {
	ID        string
	HasParent bool
	Parent    string
	Operators []string
}

// >>>>> lang=en
// An operator is the root, or answers to another operator of the graph
// not: An operator answering to itself or to one the graph does not know is refused
//
// >>>>> lang=ru
// Оператор — корневой или отвечает другому оператору графа
// not: Оператор, который отвечает самому себе или тому, кого граф не знает, отвергается
func (d Delegate) HasPlace() bool {
	return !d.HasParent || (d.Parent != d.ID && slices.Contains(d.Operators, d.Parent))
}

// >>>>> lang=en
// Load is what an operator holds in context beside its limit.
//
// >>>>> lang=ru
// Load — сколько оператор держит в контексте рядом с его пределом.
type Load struct {
	Limit int
	Size  int
}

// >>>>> lang=en
// What an operator holds in context stays within its limit; a limit of 0 or less means no limit
// not: An operator holding more than its limit is overloaded
//
// >>>>> lang=ru
// То, что оператор держит в контексте, не превышает его предела; предел 0 или меньше означает, что предела нет
// not: Оператор, который держит больше своего предела, перегружен
func (l Load) IsWithinLimit() bool { return l.Limit <= 0 || l.Size <= l.Limit }

// >>>>> lang=en
// GoalStage is the lifecycle text of a goal.
//
// >>>>> lang=ru
// GoalStage — текст жизненного цикла цели.
type GoalStage struct {
	Lifecycle string
}

// >>>>> lang=en
// A goal is active, met or abandoned
// not: A goal in any other state is refused
//
// >>>>> lang=ru
// Цель действует, достигнута или оставлена
// not: Цель в любом другом состоянии отвергается
func (s GoalStage) IsKnown() bool {
	_, known := ontology.GoalLifecycle.Matches(s.Lifecycle)
	return known
}
