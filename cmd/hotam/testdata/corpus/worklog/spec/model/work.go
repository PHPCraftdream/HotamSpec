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

// Work is the tasks of one person: the next one, which they act on, and the rest.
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

// Actions: each does what is allowed, and nothing else.

// Starting the next task puts it in progress unless the start is refused
func (w Work) Start() Work {
	if w.Refusal() == NotRefused {
		w.Next.State = InProgress
	}
	return w
}

// Finishing the next task completes it only if it is in progress
func (w Work) Finish() Work {
	if w.Next.IsInProgress() {
		w.Next.State = Completed
	}
	return w
}

// Postponing the next task puts it behind the others; the only task stays next
func (w Work) Postpone() Work {
	if len(w.Rest) == 0 {
		return w
	}
	return Work{Next: w.Rest[0], Rest: append(slices.Clone(w.Rest[1:]), w.Next)}
}

// Results: what the action changed and what it left alone.

// A start changes the work only when it is not refused
// not: A refused start changes nothing
func (w Work) ChangedByStart() bool { return !reflect.DeepEqual(w.Start(), w) }

// A start never changes the other tasks
// not: A start changed another task
//
//hotam:invariant
func (w Work) RestKeptByStart() bool {
	before := slices.Clone(w.Rest)
	return slices.Equal(w.Start().Rest, before)
}

// Journey: several actions in a row on one object.

// TwoTasks is a day with two tasks, of which the second waits for the first.
type TwoTasks struct{ First, Second Task }

// A second task refused while the first is in progress is started once the first is completed
func (d TwoTasks) InTurn() Work {
	early := Work{Next: d.First, Rest: []Task{d.Second}}.Start().Postpone()
	refused := early.Start()
	return refused.Postpone().Finish().Postpone().Start()
}
