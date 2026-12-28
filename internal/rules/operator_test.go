package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestOperatorStageIsKnown(t *testing.T) {
	active, saturated := OperatorStage{"ACTIVE"}, OperatorStage{"SATURATED"}
	delegated, retired, unknown := OperatorStage{"DELEGATED"}, OperatorStage{"RETIRED"}, OperatorStage{"ASLEEP"}
	canon.Holds(t, active.IsKnown, yes("operator-active", active)...)
	canon.Holds(t, saturated.IsKnown, yes("operator-saturated", saturated)...)
	canon.Holds(t, delegated.IsKnown, yes("operator-delegated", delegated)...)
	canon.Holds(t, retired.IsKnown, yes("operator-retired", retired)...)
	canon.Holds(t, unknown.IsKnown, no("operator-unknown-state", unknown)...)
}

func TestActorActsForStakeholder(t *testing.T) {
	known := Actor{Stakeholder: "carol", Stakeholders: []string{"alice", "carol"}}
	stranger := Actor{Stakeholder: "mallory", Stakeholders: []string{"alice", "carol"}}
	canon.Holds(t, known.ActsForStakeholder, yes("actor-for-stakeholder", known)...)
	canon.Holds(t, stranger.ActsForStakeholder, no("actor-for-stranger", stranger)...)
}

func TestDelegateHasPlace(t *testing.T) {
	root := Delegate{Operators: []string{"OP-director"}}
	child := Delegate{HasParent: true, Parent: "OP-director", Operators: []string{"OP-director", "OP-billing"}}
	orphan := Delegate{HasParent: true, Parent: "OP-gone", Operators: []string{"OP-director"}}
	canon.Holds(t, root.HasPlace, yes("delegate-root", root)...)
	canon.Holds(t, child.HasPlace, yes("delegate-child", child)...)
	canon.Holds(t, orphan.HasPlace, no("delegate-orphan", orphan)...)
}

func TestLoadIsWithinLimit(t *testing.T) {
	below, full, over := Load{Limit: 100, Size: 99}, Load{Limit: 100, Size: 100}, Load{Limit: 100, Size: 101}
	unlimited := Load{Limit: 0, Size: 5000}
	canon.Holds(t, below.IsWithinLimit, yes("load-below", below)...)
	canon.Holds(t, full.IsWithinLimit, yes("load-at-limit", full)...)
	canon.Holds(t, unlimited.IsWithinLimit, yes("load-unlimited", unlimited)...)
	canon.Holds(t, over.IsWithinLimit, no("load-over", over)...)
}

func TestGoalStageIsKnown(t *testing.T) {
	active, met, abandoned, unknown := GoalStage{"ACTIVE"}, GoalStage{"MET"}, GoalStage{"ABANDONED"}, GoalStage{"PAUSED"}
	canon.Holds(t, active.IsKnown, yes("goal-active", active)...)
	canon.Holds(t, met.IsKnown, yes("goal-met", met)...)
	canon.Holds(t, abandoned.IsKnown, yes("goal-abandoned", abandoned)...)
	canon.Holds(t, unknown.IsKnown, no("goal-unknown-state", unknown)...)
}
