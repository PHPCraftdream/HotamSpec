package rules

import (
	"slices"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// >>>>> lang=en
// ChosenWay is the variant a signoff chose and the variants of its conflict.
//
// >>>>> lang=ru
// ChosenWay — вариант, выбранный в подтверждении, и варианты его конфликта.
type ChosenWay struct {
	Chosen   string
	Variants []string
}

// >>>>> lang=en
// The variant a signoff chose is exactly one of the variants of its conflict
// not: A signoff that chose a variant its conflict does not have, or has twice, is refused
//
// >>>>> lang=ru
// Вариант, выбранный в подтверждении, — ровно один из вариантов его конфликта
// not: Подтверждение с вариантом, которого у конфликта нет или который записан дважды, отвергается
func (c ChosenWay) IsOnRecord() bool { return c.Chosen == "" || c.timesOffered() == 1 }

func (c ChosenWay) timesOffered() int {
	return len(c.Variants) - len(slices.DeleteFunc(slices.Clone(c.Variants), func(id string) bool { return id == c.Chosen }))
}

// >>>>> lang=en
// SignedDecision is the person a conflict names beside the person its signoff names.
//
// >>>>> lang=ru
// SignedDecision — человек, которого называет конфликт, рядом с человеком, которого называет его подтверждение.
type SignedDecision struct {
	Lifecycle string
	DecidedBy string
	SignedBy  string
}

// >>>>> lang=en
// The signoff of a decided, parked or held conflict names the same person as the conflict
// not: A signoff and a conflict that name different people are refused
//
// >>>>> lang=ru
// Подтверждение решённого, отложенного или удерживаемого конфликта называет того же человека, что и сам конфликт
// not: Подтверждение и конфликт, которые называют разных людей, отвергаются
func (d SignedDecision) IsConsistent() bool { return !d.isByHuman() || d.SignedBy == d.DecidedBy }

func (d SignedDecision) isByHuman() bool { return Decider{Lifecycle: d.Lifecycle}.isNeeded() }

// >>>>> lang=en
// Testimony is what a signoff kept in a node's history says, beside the
// stakeholders of the graph.
//
// >>>>> lang=ru
// Testimony — что говорит подтверждение в истории узла, рядом с заинтересованными сторонами графа.
type Testimony struct {
	DecidedBy    string
	Words        string
	Stakeholders []string
}

// >>>>> lang=en
// A signoff in a node's history names who decided
// not: A signoff in history without a name is refused
//
// >>>>> lang=ru
// Подтверждение в истории узла называет, кто решил
// not: Подтверждение в истории без имени отвергается
func (t Testimony) NamesDecider() bool { return !isBlank(t.DecidedBy) }

// >>>>> lang=en
// A signoff in a node's history keeps what the person said
// not: A signoff in history without the words is refused
//
// >>>>> lang=ru
// Подтверждение в истории узла хранит то, что сказал человек
// not: Подтверждение в истории без слов отвергается
func (t Testimony) KeepsWords() bool { return !isBlank(t.Words) }

// Missing names the parts the signoff lacks.
func (t Testimony) Missing() []string {
	var missing []string
	if !t.NamesDecider() {
		missing = append(missing, "signoff.decided_by")
	}
	if !t.KeepsWords() {
		missing = append(missing, "signoff.verbatim")
	}
	return missing
}

// >>>>> lang=en
// The person a signoff in a node's history names is a stakeholder of the graph
// not: A signoff in history by someone the graph does not know is refused
//
// >>>>> lang=ru
// Человек, которого называет подтверждение в истории узла, — заинтересованная сторона графа
// not: Подтверждение в истории от того, кого граф не знает, отвергается
func (t Testimony) IsByStakeholder() bool {
	return isBlank(t.DecidedBy) || slices.Contains(t.Stakeholders, t.DecidedBy)
}

// >>>>> lang=en
// Standoff is a conflict's state, its requirements and the settled requirements
// of the graph.
//
// >>>>> lang=ru
// Standoff — состояние конфликта, его требования и утверждённые требования графа.
type Standoff struct {
	Lifecycle string
	Members   []string
	Settled   []string
}

// >>>>> lang=en
// No conflict that is only detected or acknowledged stands between two settled requirements of the framework
// not: Two settled requirements in a conflict neither decided, parked nor held open are refused
//
// >>>>> lang=ru
// Ни один конфликт, который только обнаружен или признан, не стоит между двумя утверждёнными требованиями фреймворка
// not: Два утверждённых требования в конфликте, который не решён, не отложен и не удерживается открытым, отвергаются
func (s Standoff) IsConverged() bool { return !s.isUnresolved() || len(s.SettledMembers()) < 2 }

// SettledMembers are the settled requirements of the conflict, sorted, each once.
func (s Standoff) SettledMembers() []string {
	settled := slices.DeleteFunc(slices.Clone(s.Members), func(id string) bool { return !slices.Contains(s.Settled, id) })
	slices.Sort(settled)
	return slices.Compact(settled)
}

func (s Standoff) isUnresolved() bool {
	_, unresolved := ontology.ConflictUnresolvedLifecycle[s.Lifecycle]
	return unresolved
}
