package model

import (
	"reflect"
	"slices"
)

// State is where a task is in its life.
type State string

const (
	Planned    State = "planned"
	InProgress State = "in progress"
	Completed  State = "completed"
)

// Refusal is the named reason a task is not started.
type Refusal string

const (
	NotRefused     Refusal = "not refused"
	TaskCompleted  Refusal = "the task is completed"
	WorkInProgress Refusal = "a task is in progress"
)

// Task is one piece of work.
type Task struct{ State State }

// Work is the tasks of one person: the one to start next and the rest.
type Work struct {
	Next Task
	Rest []Task
}

// Facts: what is true now.

// A task whose work is finished is completed
// not: A planned task or a task in progress is not completed
func (t Task) IsCompleted() bool { return t.State == Completed }

// A started task is in progress until it is completed
// not: A planned or completed task is not in progress
func (t Task) IsInProgress() bool { return t.State == InProgress }

// Rules: what is allowed.

// A task can be started only while it is not completed
// not: A completed task cannot be started
func (t Task) IsOpen() bool { return !t.IsCompleted() }

// A person can start a task only while none of their tasks is in progress
// not: A person with a task in progress cannot start another
func (w Work) HasFreeHands() bool {
	return !w.Next.IsInProgress() && !slices.ContainsFunc(w.Rest, Task.IsInProgress)
}

// Decision: which rule refuses, by name.

// A refused start names the first reason that applies: the task is completed, then a task is in progress
func (w Work) Refusal() Refusal {
	if !w.Next.IsOpen() {
		return TaskCompleted
	}
	if !w.HasFreeHands() {
		return WorkInProgress
	}
	return NotRefused
}

// Action: does what the decision allows, and nothing else.

// Starting the next task puts it in progress unless the start is refused
func (w Work) Start() Work {
	if w.Refusal() == NotRefused {
		w.Next.State = InProgress
	}
	return w
}

// Result: what the action left behind.

// A start changes the work only when it is not refused
// not: A refused start changes nothing
func (w Work) ChangedByStart() bool { return !reflect.DeepEqual(w.Start(), w) }
