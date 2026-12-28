package rules

import (
	"slices"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// Tension is what a conflict knows that none of its requirements does.
type Tension struct {
	Axis     string
	Context  string
	Resolver string
}

// A conflict names the axis on which its sides collide
// not: A conflict with a blank axis is refused
func (t Tension) HasAxis() bool { return !isBlank(t.Axis) }

// A conflict describes the context where its sides collide
// not: A conflict with a blank context is refused
func (t Tension) HasContext() bool { return !isBlank(t.Context) }

// A conflict names the resolver who holds it
// not: A conflict with a blank resolver is refused
func (t Tension) HasResolver() bool { return !isBlank(t.Resolver) }

// Sides are the requirements a conflict stands between.
type Sides struct {
	Members []string
}

// A conflict stands between at least two different requirements
// not: A conflict with fewer than two different requirements has nothing to stand between
func (s Sides) AreAtLeastTwo() bool { return atLeastTwo(s.Members) }

// AxisChoice is the axis of a conflict and the axes its graph declares.
type AxisChoice struct {
	Axis     string
	Declared []string
}

// The axis of a conflict is one of the axes the graph declares
// not: An axis the graph does not declare cannot be used by a conflict
func (a AxisChoice) IsDeclared() bool { return slices.Contains(a.Declared, a.Axis) }

// Identity is the id of a conflict beside the tension it stands for.
type Identity struct {
	ID      string
	Axis    string
	Context string
}

// The id of a conflict is derived from its axis and context, so it survives a change of members
// not: An id that is not derived from the axis and context is refused
func (i Identity) IsDerived() bool { return i.ID == i.Expected() }

func (i Identity) Expected() string { return ontology.ConflictIdentity(i.Axis, i.Context) }

// Judge is a person who settles a conflict and the owners of its requirements.
type Judge struct {
	Person       string
	MemberOwners []string
}

// A conflict is settled by a person who owns none of its requirements
// not: The owner of a side does not settle the conflict
func (j Judge) IsOutside() bool { return !slices.Contains(j.MemberOwners, j.Person) }

// ActingJudge is an operator named as resolver and the operators acting for the
// owners of the conflict's requirements.
type ActingJudge struct {
	Resolver        string
	MemberOperators []string
}

// An operator does not resolve a conflict in which its stakeholder owns a requirement
// not: An operator acting for the owner of a side is refused as resolver
func (j ActingJudge) IsOutside() bool { return !slices.Contains(j.MemberOperators, j.Resolver) }

// Outcome is where a conflict ended and what came of it.
type Outcome struct {
	Lifecycle string
	Derived   []string
}

// A decided conflict records why in parentheses, or names the requirement it led to
// not: A decision with neither a reason nor a derived requirement is refused
func (o Outcome) IsJustified() bool {
	return !o.isDecided() || o.reason() != "" || namesAny(o.Derived)
}

func (o Outcome) isDecided() bool {
	return strings.HasPrefix(o.Lifecycle, ontology.ConflictDECIDEDPrefix)
}

func (o Outcome) reason() string { return inParentheses(o.Lifecycle, ontology.ConflictDECIDEDPrefix) }

// Decider is the person named for a conflict a human decided, parked or holds open.
type Decider struct {
	Lifecycle    string
	DecidedBy    string
	Stakeholders []string
}

// A conflict that is decided, parked or held open names the person who did it
// not: A conflict closed or held open by nobody is refused
func (d Decider) IsNamed() bool { return !d.isNeeded() || !isBlank(d.DecidedBy) }

// A person named as having decided, parked or held open a conflict is a stakeholder of the graph
// not: A decision by someone the graph does not know is refused
func (d Decider) IsKnown() bool {
	return !d.isNeeded() || isBlank(d.DecidedBy) || slices.Contains(d.Stakeholders, d.DecidedBy)
}

func (d Decider) isNeeded() bool {
	return slices.ContainsFunc(humanStates, func(state string) bool { return strings.HasPrefix(d.Lifecycle, state) })
}

// humanStates are the states a conflict enters only by a person's word.
var humanStates = []string{ontology.ConflictDECIDEDPrefix, ontology.ConflictREVISITPrefix, ontology.ConflictHELDPrefix}

// Choice is a conflict held open and the ways out recorded for it.
type Choice struct {
	Lifecycle string
	Variants  []string
}

// A conflict held open carries at least two ways out with different ids to choose from
// not: A conflict held open with fewer than two ways out leaves nothing to choose
func (c Choice) IsOpen() bool {
	return !strings.HasPrefix(c.Lifecycle, ontology.ConflictHELDPrefix) || atLeastTwo(c.Variants)
}

// Stage is the lifecycle text of a conflict.
type Stage struct {
	Conflict string
}

// A conflict is detected, acknowledged, decided, held open or parked
// not: A conflict in any other state is refused
func (s Stage) IsConflictStage() bool {
	_, known := ontology.ConflictLifecycle.Matches(s.Conflict)
	return known
}

func isBlank(text string) bool { return strings.TrimSpace(text) == "" }

func atLeastTwo(names []string) bool {
	return slices.ContainsFunc(names, func(name string) bool { return name != names[0] })
}

// inParentheses is the text of "PREFIX(text)", empty when there is none.
func inParentheses(text, prefix string) string {
	inside := strings.TrimSpace(strings.TrimPrefix(text, prefix))
	if !strings.HasPrefix(inside, "(") || !strings.HasSuffix(inside, ")") {
		return ""
	}
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(inside, "("), ")"))
}
