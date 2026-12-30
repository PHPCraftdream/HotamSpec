package rules

import (
	"slices"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// >>>>> lang=en
// Machine is a lifecycle: where it starts, its states, those it may rest in and
// the moves between them.
//
// >>>>> lang=ru
// Machine — жизненный цикл: откуда он начинается, его состояния, те, в которых он может остановиться, и переходы между ними.
type Machine struct {
	Start  string
	States []string
	Rests  []string
	Moves  []Move
	Cyclic bool
}

// Move is one transition; Guard is the condition it waits for, if any.
type Move struct {
	From  string
	Event string
	To    string
	Guard string
}

// String keeps a move on one line of an example.
func (v Move) String() string {
	text := v.From + " -" + v.Event + "-> " + v.To
	if v.Guard != "" {
		text += " if " + v.Guard
	}
	return text
}

// MachineOf reads a lifecycle of the graph as a machine.
func MachineOf(lc ontology.Lifecycle) Machine {
	m := Machine{Cyclic: lc.Cyclic}
	for _, s := range lc.States {
		m.States = append(m.States, s.Name)
		if s.IsInitial() && m.Start == "" {
			m.Start = s.Name
		}
		if s.IsTerminal() {
			m.Rests = append(m.Rests, s.Name)
		}
	}
	for _, t := range lc.Transitions {
		m.Moves = append(m.Moves, Move{From: t.Src, Event: t.Event, To: t.Dst, Guard: t.Guard})
	}
	return m
}

// >>>>> lang=en
// In one state an event leads to one place: two moves with the same event have different guards, and both have one
// not: A machine where one event leads two ways at once is refused
//
// >>>>> lang=ru
// В одном состоянии событие ведёт в одно место: у двух переходов с одним событием условия разные и есть у обоих
// not: Автомат, в котором одно событие ведёт сразу двумя путями, отвергается
func (m Machine) IsDeterministic() bool { return len(m.Ambiguous()) == 0 }

// Ambiguous are the moves that share the state and event of an earlier one and
// may fire together with it: the guards are equal, or one of them is missing.
//
//hotam:composite each move is compared with every move before it
func (m Machine) Ambiguous() []Move {
	var out []Move
	for i, move := range m.Moves {
		if slices.ContainsFunc(m.Moves[:i], move.competesWith) {
			out = append(out, move)
		}
	}
	return out
}

func (v Move) competesWith(other Move) bool {
	return v.From == other.From && v.Event == other.Event &&
		(v.Guard == other.Guard || isBlank(v.Guard) || isBlank(other.Guard))
}

// >>>>> lang=en
// Every state of a machine can be reached from its start
// not: A machine with a state nothing leads to is refused
//
// >>>>> lang=ru
// До каждого состояния автомата можно дойти от его начала
// not: Автомат с состоянием, в которое ничто не ведёт, отвергается
func (m Machine) IsReachable() bool { return len(m.Unreachable()) == 0 }

// Unreachable are the states nothing leads to from the start.
func (m Machine) Unreachable() []string {
	reached := m.reached()
	return slices.DeleteFunc(slices.Clone(m.States), func(state string) bool { return slices.Contains(reached, state) })
}

// >>>>> lang=en
// A machine is declared cyclic, or can reach a state it may rest in
// not: A machine neither declared cyclic nor able to come to rest is refused
//
// >>>>> lang=ru
// Автомат объявлен циклическим или может дойти до состояния, в котором разрешено остановиться
// not: Автомат, который не объявлен циклическим и не может остановиться, отвергается
func (m Machine) CanRest() bool {
	reached := m.reached()
	return m.Cyclic || slices.ContainsFunc(m.Rests, func(state string) bool { return slices.Contains(reached, state) })
}

// reached are the states a walk from the start visits, the start included.
//
//hotam:composite the walk over the moves is the rule itself
func (m Machine) reached() []string {
	reached := []string{m.Start}
	for i := 0; i < len(reached); i++ {
		for _, move := range m.Moves {
			if move.From == reached[i] && !slices.Contains(reached, move.To) {
				reached = append(reached, move.To)
			}
		}
	}
	return reached
}

// >>>>> lang=en
// GuardPremise is the assumption a transition's guard rests on, if it names one,
// and the assumptions of the graph.
//
// >>>>> lang=ru
// GuardPremise — допущение, на котором держится условие перехода, если оно названо, и допущения графа.
type GuardPremise struct {
	Assumption string
	Declared   []string
}

// >>>>> lang=en
// An assumption a transition names as what its guard rests on is a declared one
// not: A guard resting on an assumption nobody declared is refused
//
// >>>>> lang=ru
// Допущение, на котором, по словам перехода, держится его условие, объявлено в графе
// not: Условие, которое держится на необъявленном допущении, отвергается
func (p GuardPremise) IsOnRecord() bool {
	return p.Assumption == "" || slices.Contains(p.Declared, p.Assumption)
}
