package rules

import (
	"slices"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// Machine is a lifecycle: where it starts, its states, those it may rest in and
// the moves between them.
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

// In one state an event leads to one place: two moves with the same event have different guards, and both have one
// not: A machine where one event leads two ways at once is refused
func (m Machine) IsDeterministic() bool { return len(m.Ambiguous()) == 0 }

// Ambiguous are the moves that share the state and event of an earlier one and
// may fire together with it: the guards are equal, or one of them is missing.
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

// Every state of a machine can be reached from its start
// not: A machine with a state nothing leads to is refused
func (m Machine) IsReachable() bool { return len(m.Unreachable()) == 0 }

// Unreachable are the states nothing leads to from the start.
func (m Machine) Unreachable() []string {
	reached := m.reached()
	return slices.DeleteFunc(slices.Clone(m.States), func(state string) bool { return slices.Contains(reached, state) })
}

// A machine is declared cyclic, or can reach a state it may rest in
// not: A machine neither declared cyclic nor able to come to rest is refused
func (m Machine) CanRest() bool {
	reached := m.reached()
	return m.Cyclic || slices.ContainsFunc(m.Rests, func(state string) bool { return slices.Contains(reached, state) })
}

// reached are the states a walk from the start visits, the start included.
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

// GuardPremise is the assumption a transition's guard rests on, if it names one,
// and the assumptions of the graph.
type GuardPremise struct {
	Assumption string
	Declared   []string
}

// An assumption a transition names as what its guard rests on is a declared one
// not: A guard resting on an assumption nobody declared is refused
func (p GuardPremise) IsOnRecord() bool {
	return p.Assumption == "" || slices.Contains(p.Declared, p.Assumption)
}
