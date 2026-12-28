package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestAnchorNamesItsKind(t *testing.T) {
	for _, a := range []struct {
		id     string
		anchor Anchor
	}{
		{"anchor-requirement", Anchor{"Requirement", "R-ship-fast"}},
		{"anchor-assumption", Anchor{"Assumption", "A-weekly-is-fine"}},
		{"anchor-conflict", Anchor{"Conflict", "C-0e8eb1bb"}},
		{"anchor-variant", Anchor{"Variant", "V-weekly"}},
		{"anchor-operator", Anchor{"Operator", "OP-director"}},
		{"anchor-process", Anchor{"Process", "PR-release"}},
		{"anchor-goal", Anchor{"Goal", "GOAL-no-debt"}},
		{"anchor-entity", Anchor{"Entity", "ENT-release-1"}},
	} {
		canon.Holds(t, a.anchor.NamesItsKind, yes(a.id, a.anchor)...)
	}
	bare, foreign := Anchor{"Requirement", "ship-fast"}, Anchor{"Requirement", "A-ship-fast"}
	canon.Holds(t, bare.NamesItsKind, no("anchor-bare", bare)...)
	canon.Holds(t, foreign.NamesItsKind, no("anchor-of-another-kind", foreign)...)
}

func TestBeliefIsKnown(t *testing.T) {
	holds, uncertain, dead, aim := Belief{"HOLDS"}, Belief{"UNCERTAIN"}, Belief{"DEAD"}, Belief{"IMPLEMENTS"}
	unknown := Belief{"PROBABLY"}
	canon.Holds(t, holds.IsKnown, yes("belief-holds", holds)...)
	canon.Holds(t, uncertain.IsKnown, yes("belief-uncertain", uncertain)...)
	canon.Holds(t, dead.IsKnown, yes("belief-dead", dead)...)
	canon.Holds(t, aim.IsKnown, yes("belief-aim", aim)...)
	canon.Holds(t, unknown.IsKnown, no("belief-unknown", unknown)...)
}

func TestFormulaIsAbsentOrReal(t *testing.T) {
	absent, written, blank := Formula{}, Formula{Written: true, Text: "latency_ms < 200"}, Formula{Written: true, Text: " "}
	canon.Holds(t, absent.IsAbsentOrReal, yes("formula-absent", absent)...)
	canon.Holds(t, written.IsAbsentOrReal, yes("formula-written", written)...)
	canon.Holds(t, blank.IsAbsentOrReal, no("formula-blank", blank)...)
}
