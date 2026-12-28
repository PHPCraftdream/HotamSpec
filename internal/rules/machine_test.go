package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

// order is a small machine: a new order is paid, then shipped.
func order(change func(*Machine)) Machine {
	m := Machine{
		Start:  "new",
		States: []string{"new", "paid", "shipped"},
		Rests:  []string{"shipped"},
		Moves:  []Move{{From: "new", Event: "pay", To: "paid"}, {From: "paid", Event: "ship", To: "shipped"}},
	}
	change(&m)
	return m
}

func TestMachineIsDeterministic(t *testing.T) {
	plain := order(func(*Machine) {})
	guarded := order(func(m *Machine) {
		m.Moves[0].Guard = "the card is accepted"
		m.Moves = append(m.Moves, Move{From: "new", Event: "pay", To: "new", Guard: "the card is refused"})
	})
	halfGuarded := order(func(m *Machine) {
		m.Moves = append(m.Moves, Move{From: "new", Event: "pay", To: "new", Guard: "the card is refused"})
	})
	forked := order(func(m *Machine) { m.Moves = append(m.Moves, Move{From: "new", Event: "pay", To: "shipped"}) })
	twice := order(func(m *Machine) { m.Moves = append(m.Moves, m.Moves[0]) })
	blankGuard := order(func(m *Machine) {
		m.Moves = append(m.Moves, Move{From: "new", Event: "pay", To: "shipped", Guard: " "})
	})
	canon.Holds(t, plain.IsDeterministic, yes("machine-one-way", plain)...)
	canon.Holds(t, guarded.IsDeterministic, yes("machine-guarded-fork", guarded)...)
	canon.Holds(t, halfGuarded.IsDeterministic, no("machine-half-guarded-fork", halfGuarded)...)
	canon.Holds(t, forked.IsDeterministic, no("machine-fork", forked)...)
	canon.Holds(t, twice.IsDeterministic, no("machine-same-move-twice", twice)...)
	canon.Holds(t, blankGuard.IsDeterministic, no("machine-blank-guard", blankGuard)...)
}

func TestMachineIsReachable(t *testing.T) {
	plain := order(func(*Machine) {})
	island := order(func(m *Machine) { m.States = append(m.States, "returned") })
	canon.Holds(t, plain.IsReachable, yes("machine-connected", plain)...)
	canon.Holds(t, island.IsReachable, no("machine-island", island)...)
}

func TestMachineCanRest(t *testing.T) {
	ends := order(func(*Machine) {})
	round := order(func(m *Machine) {
		m.Rests, m.Cyclic = nil, true
		m.Moves = append(m.Moves, Move{From: "shipped", Event: "reorder", To: "new"})
	})
	stuck := order(func(m *Machine) { m.Rests = nil })
	cut := order(func(m *Machine) { m.Moves = m.Moves[:1] })
	canon.Holds(t, ends.CanRest, yes("machine-ends", ends)...)
	canon.Holds(t, round.CanRest, yes("machine-goes-round", round)...)
	canon.Holds(t, stuck.CanRest, no("machine-never-rests", stuck)...)
	canon.Holds(t, cut.CanRest, no("machine-end-out-of-reach", cut)...)
}

func TestGuardPremiseIsOnRecord(t *testing.T) {
	declared := []string{"A-stock-is-counted"}
	resting := GuardPremise{Assumption: "A-stock-is-counted", Declared: declared}
	unnamed := GuardPremise{Declared: declared}
	ghost := GuardPremise{Assumption: "A-never-declared", Declared: declared}
	canon.Holds(t, resting.IsOnRecord, yes("premise-declared", resting)...)
	canon.Holds(t, unnamed.IsOnRecord, yes("premise-unnamed", unnamed)...)
	canon.Holds(t, ghost.IsOnRecord, no("premise-undeclared", ghost)...)
}
