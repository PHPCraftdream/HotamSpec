package model

import "testing"

// The states the tests are about. Each call builds its object anew: a slice in a
// shared variable would be shared by all of them.

func planned() Task   { return Task{State: Planned} }
func started() Task   { return Task{State: InProgress} }
func completed() Task { return Task{State: Completed} }

// A person with a task to start and none in progress.
func free() Work { return Work{Next: planned(), Rest: []Task{completed(), planned()}} }

// A person whose only task is planned.
func alone() Work { return Work{Next: planned()} }

// A person who has started their only task.
func begun() Work { return alone().Start() }

// A person whose only task is completed.
func finished() Work { return Work{Next: completed()} }

// A person whose other task is in progress.
func busy() Work { return Work{Next: planned(), Rest: []Task{completed(), started()}} }

// A person who turns to a completed task while another is in progress.
func busyAtCompleted() Work { return Work{Next: completed(), Rest: []Task{started()}} }

// A change of one object must not reach the next one.
func TestStatesAreBuiltAnew(t *testing.T) {
	for name, state := range map[string]func() Work{"free": free, "busy": busy, "busyAtCompleted": busyAtCompleted} {
		changed, next := state(), state()
		changed.Rest[0].State = "changed"
		if next.Rest[0] == changed.Rest[0] {
			t.Errorf("two calls of %s share their tasks", name)
		}
	}
}
