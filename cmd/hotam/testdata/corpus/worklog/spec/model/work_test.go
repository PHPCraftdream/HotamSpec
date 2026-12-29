package model

import (
	"testing"

	"worklog-spec/hotamspec"
)

func example(id string, object any) []hotamspec.Evidence {
	return []hotamspec.Evidence{hotamspec.WithCase(hotamspec.CaseContext{ID: id}), hotamspec.WithInput(object)}
}

func no(id string, object any) []hotamspec.Evidence {
	return append(example(id, object), hotamspec.Expect(false))
}

var (
	planned   = Task{State: Planned}
	started   = Task{State: InProgress}
	completed = Task{State: Completed}

	free     = Work{Next: planned, Rest: []Task{completed, planned}}
	alone    = Work{Next: planned}
	busy     = Work{Next: planned, Rest: []Task{completed, started}}
	again    = Work{Next: started}
	finished = Work{Next: completed}
	both     = Work{Next: completed, Rest: []Task{started}}
)

func TestTaskIsCompleted(t *testing.T) {
	hotamspec.Holds(t, completed.IsCompleted, example("completed-task", completed)...)
	hotamspec.Holds(t, planned.IsCompleted, no("planned-task-not-completed", planned)...)
	hotamspec.Holds(t, started.IsCompleted, no("started-task-not-completed", started)...)
}

func TestTaskIsInProgress(t *testing.T) {
	hotamspec.Holds(t, started.IsInProgress, example("started-task", started)...)
	hotamspec.Holds(t, planned.IsInProgress, no("planned-task-not-started", planned)...)
	hotamspec.Holds(t, completed.IsInProgress, no("completed-task-not-in-progress", completed)...)
}

func TestTaskIsOpen(t *testing.T) {
	hotamspec.Holds(t, planned.IsOpen, example("open-planned-task", planned)...)
	hotamspec.Holds(t, completed.IsOpen, no("closed-completed-task", completed)...)
}

func TestWorkHasFreeHands(t *testing.T) {
	hotamspec.Holds(t, free.HasFreeHands, example("nothing-in-progress", free)...)
	hotamspec.Holds(t, busy.HasFreeHands, no("another-task-in-progress", busy)...)
	hotamspec.Holds(t, again.HasFreeHands, no("same-task-in-progress", again)...)
}

func TestWorkRefusal(t *testing.T) {
	hotamspec.Fact(t, free.Refusal, NotRefused, example("start-allowed", free)...)
	hotamspec.Fact(t, finished.Refusal, TaskCompleted, example("refused-completed", finished)...)
	hotamspec.Fact(t, busy.Refusal, WorkInProgress, example("refused-busy", busy)...)
	hotamspec.Fact(t, both.Refusal, TaskCompleted, example("completed-named-before-busy", both)...)
}

func TestWorkStart(t *testing.T) {
	hotamspec.Fact(t, free.Start, Work{Next: started, Rest: []Task{completed, planned}}, example("start-puts-in-progress", free)...)
	hotamspec.Fact(t, busy.Start, busy, example("busy-start-keeps-work", busy)...)
	hotamspec.Fact(t, finished.Start, finished, example("completed-stays-completed", finished)...)
}

func TestWorkChangedByStart(t *testing.T) {
	hotamspec.Holds(t, alone.ChangedByStart, example("allowed-start-changes", alone)...)
	hotamspec.Holds(t, busy.ChangedByStart, no("busy-start-changes-nothing", busy)...)
	hotamspec.Holds(t, finished.ChangedByStart, no("completed-start-changes-nothing", finished)...)
}
