package rules

import (
	"slices"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// >>>>> lang=en
// Tension is what a conflict knows that none of its requirements does.
//
// >>>>> lang=ru
// Tension — то, что знает конфликт и чего не знает ни одно из его требований.
type Tension struct {
	Axis     string
	Context  string
	Resolver string
}

// >>>>> lang=en
// A conflict names the axis on which its sides collide
// not: A conflict with a blank axis is refused
//
// >>>>> lang=ru
// Конфликт называет ось, на которой сталкиваются его стороны
// not: Конфликт с пустой осью отвергается
func (t Tension) HasAxis() bool { return !isBlank(t.Axis) }

// >>>>> lang=en
// A conflict describes the context where its sides collide
// not: A conflict with a blank context is refused
//
// >>>>> lang=ru
// Конфликт описывает обстоятельства, в которых сталкиваются его стороны
// not: Конфликт с пустым контекстом отвергается
func (t Tension) HasContext() bool { return !isBlank(t.Context) }

// >>>>> lang=en
// A conflict names the resolver who holds it
// not: A conflict with a blank resolver is refused
//
// >>>>> lang=ru
// Конфликт называет того, кто его решает
// not: Конфликт, у которого решающий не указан, отвергается
func (t Tension) HasResolver() bool { return !isBlank(t.Resolver) }

// >>>>> lang=en
// Sides are the requirements a conflict stands between.
//
// >>>>> lang=ru
// Sides — требования, между которыми стоит конфликт.
type Sides struct {
	Members []string
}

// >>>>> lang=en
// A conflict stands between at least two different requirements
// not: A conflict with fewer than two different requirements has nothing to stand between
//
// >>>>> lang=ru
// Конфликт стоит по меньшей мере между двумя разными требованиями
// not: Конфликту, у которого меньше двух разных требований, не между чем стоять
func (s Sides) AreAtLeastTwo() bool { return atLeastTwo(s.Members) }

// >>>>> lang=en
// AxisChoice is the axis of a conflict and the axes its graph declares.
//
// >>>>> lang=ru
// AxisChoice — ось конфликта и оси, объявленные в его графе.
type AxisChoice struct {
	Axis     string
	Declared []string
}

// >>>>> lang=en
// The axis of a conflict is one of the axes the graph declares
// not: An axis the graph does not declare cannot be used by a conflict
//
// >>>>> lang=ru
// Ось конфликта — одна из осей, объявленных в графе
// not: Ось, которую граф не объявил, конфликту использовать нельзя
func (a AxisChoice) IsDeclared() bool { return slices.Contains(a.Declared, a.Axis) }

// >>>>> lang=en
// Identity is the id of a conflict beside the tension it stands for.
//
// >>>>> lang=ru
// Identity — id конфликта рядом с напряжением, которое он обозначает.
type Identity struct {
	ID      string
	Axis    string
	Context string
}

// >>>>> lang=en
// The id of a conflict is derived from its axis and context, so it survives a change of members
// not: An id that is not derived from the axis and context is refused
//
// >>>>> lang=ru
// Id конфликта выводится из его оси и контекста, поэтому переживает смену сторон
// not: Id, который не выведен из оси и контекста, отвергается
func (i Identity) IsDerived() bool { return i.ID == i.Expected() }

//hotam:composite the hash is internal/ontology's, the one every conflict id is made with
func (i Identity) Expected() string { return ontology.ConflictIdentity(i.Axis, i.Context) }

// >>>>> lang=en
// Judge is a person who settles a conflict and the owners of its requirements.
//
// >>>>> lang=ru
// Judge — человек, который решает конфликт, и владельцы его требований.
type Judge struct {
	Person       string
	MemberOwners []string
}

// >>>>> lang=en
// A conflict is settled by a person who owns none of its requirements
// not: The owner of a side does not settle the conflict
//
// >>>>> lang=ru
// Конфликт решает человек, который не владеет ни одним из его требований
// not: Владелец одной из сторон конфликт не решает
func (j Judge) IsOutside() bool { return !slices.Contains(j.MemberOwners, j.Person) }

// >>>>> lang=en
// ActingJudge is an operator named as resolver and the operators acting for the
// owners of the conflict's requirements.
//
// >>>>> lang=ru
// ActingJudge — оператор, названный решающим, и операторы, которые действуют за владельцев требований конфликта.
type ActingJudge struct {
	Resolver        string
	MemberOperators []string
}

// >>>>> lang=en
// An operator does not resolve a conflict in which its stakeholder owns a requirement
// not: An operator acting for the owner of a side is refused as resolver
//
// >>>>> lang=ru
// Оператор не решает конфликт, в котором требованием владеет сторона, за которую он действует
// not: Оператор, который действует за владельца одной из сторон, решающим быть не может
func (j ActingJudge) IsOutside() bool { return !slices.Contains(j.MemberOperators, j.Resolver) }

// >>>>> lang=en
// Outcome is where a conflict ended and what came of it.
//
// >>>>> lang=ru
// Outcome — чем кончился конфликт и что из него вышло.
type Outcome struct {
	Lifecycle string
	Derived   []string
}

// >>>>> lang=en
// A decided conflict records why in parentheses, or names the requirement it led to
// not: A decision with neither a reason nor a derived requirement is refused
//
// >>>>> lang=ru
// Решённый конфликт записывает причину в скобках или называет требование, к которому он привёл
// not: Решение без причины и без производного требования отвергается
func (o Outcome) IsJustified() bool {
	return !o.isDecided() || o.reason() != "" || namesAny(o.Derived)
}

func (o Outcome) isDecided() bool {
	return strings.HasPrefix(o.Lifecycle, ontology.ConflictDECIDEDPrefix)
}

func (o Outcome) reason() string { return inParentheses(o.Lifecycle, ontology.ConflictDECIDEDPrefix) }

// >>>>> lang=en
// Decider is the person named for a conflict a human decided, parked or holds open.
//
// >>>>> lang=ru
// Decider — человек, названный у конфликта, который люди решили, отложили или держат открытым.
type Decider struct {
	Lifecycle    string
	DecidedBy    string
	Stakeholders []string
}

// >>>>> lang=en
// A conflict that is decided, parked or held open names the person who did it
// not: A conflict closed or held open by nobody is refused
//
// >>>>> lang=ru
// Решённый, отложенный или удерживаемый открытым конфликт называет человека, который это сделал
// not: Решённый или удерживаемый конфликт, у которого этот человек не назван, отвергается
func (d Decider) IsNamed() bool { return !d.isNeeded() || !isBlank(d.DecidedBy) }

// >>>>> lang=en
// A person named as having decided, parked or held open a conflict is a stakeholder of the graph
// not: A decision by someone the graph does not know is refused
//
// >>>>> lang=ru
// Человек, который решил, отложил или держит открытым конфликт, — заинтересованная сторона графа
// not: Решение того, кого граф не знает, отвергается
func (d Decider) IsKnown() bool {
	return !d.isNeeded() || isBlank(d.DecidedBy) || slices.Contains(d.Stakeholders, d.DecidedBy)
}

func (d Decider) isNeeded() bool {
	return slices.ContainsFunc(humanStates, func(state string) bool { return strings.HasPrefix(d.Lifecycle, state) })
}

// humanStates are the states a conflict enters only by a person's word.
var humanStates = []string{ontology.ConflictDECIDEDPrefix, ontology.ConflictREVISITPrefix, ontology.ConflictHELDPrefix}

// >>>>> lang=en
// Choice is a conflict held open and the ways out recorded for it.
//
// >>>>> lang=ru
// Choice — удерживаемый открытым конфликт и записанные для него выходы.
type Choice struct {
	Lifecycle string
	Variants  []string
}

// >>>>> lang=en
// A conflict held open carries at least two ways out to choose from, each with an id of its own
// not: A conflict held open with fewer than two ways out, or with two under one id, leaves no clear choice
//
// >>>>> lang=ru
// У конфликта, который держат открытым, есть хотя бы два выхода на выбор, и у каждого свой id
// not: Если у открытого конфликта меньше двух выходов или у двух один id, понятного выбора нет
func (c Choice) IsOpen() bool {
	return !strings.HasPrefix(c.Lifecycle, ontology.ConflictHELDPrefix) || areSeveralWays(c.Variants)
}

// >>>>> lang=en
// Stage is the lifecycle text of a conflict.
//
// >>>>> lang=ru
// Stage — текст жизненного цикла конфликта.
type Stage struct {
	Conflict string
}

// >>>>> lang=en
// A conflict is detected, acknowledged, decided, held open or parked
// not: A conflict in any other state is refused
//
// >>>>> lang=ru
// Конфликт обнаружен, признан, решён, удерживается открытым или отложен
// not: Конфликт в любом другом состоянии отвергается
func (s Stage) IsConflictStage() bool {
	_, known := ontology.ConflictLifecycle.Matches(s.Conflict)
	return known && isClosed(s.Conflict)
}

// isClosed: a parenthesis that opens is the last thing closed.
func isClosed(text string) bool { return !strings.Contains(text, "(") || strings.HasSuffix(text, ")") }

func isBlank(text string) bool { return strings.TrimSpace(text) == "" }

func atLeastTwo(names []string) bool {
	return slices.ContainsFunc(names, func(name string) bool { return name != names[0] })
}

// areSeveralWays: two or more, none named twice.
func areSeveralWays(ids []string) bool {
	return len(ids) > 1 && len(slices.Compact(slices.Sorted(slices.Values(ids)))) == len(ids)
}

// inParentheses is the text of "PREFIX(text)", empty when there is none.
func inParentheses(text, prefix string) string {
	inside := strings.TrimSpace(strings.TrimPrefix(text, prefix))
	if !strings.HasPrefix(inside, "(") || !strings.HasSuffix(inside, ")") {
		return ""
	}
	return strings.TrimSpace(strings.TrimSuffix(strings.TrimPrefix(inside, "("), ")"))
}
