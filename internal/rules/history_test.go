package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestRevisionIsDated(t *testing.T) {
	dated := Revision{At: "2026-07-01"}
	undated := Revision{Summary: "claim reworded"}
	blank := Revision{At: " "}
	canon.Holds(t, dated.IsDated, yes("revision-dated", dated)...)
	canon.Holds(t, undated.IsDated, no("revision-undated", undated)...)
	word, moment := Revision{At: "TBD"}, Revision{At: "2026-07-01T10:00:00Z"}
	canon.Holds(t, word.IsDated, no("revision-date-is-a-word", word)...)
	tail := Revision{At: "2026-07-01banana"}
	canon.Holds(t, tail.IsDated, no("revision-date-with-a-tail", tail)...)
	canon.Holds(t, moment.IsDated, yes("revision-with-time-of-day", moment)...)
	canon.Holds(t, blank.IsDated, no("revision-blank-date", blank)...)
}

func TestRevisionSaysWhatChanged(t *testing.T) {
	told := Revision{Summary: "claim reworded"}
	silent := Revision{At: "2026-07-01"}
	blank := Revision{Summary: " "}
	canon.Holds(t, told.SaysWhatChanged, yes("revision-told", told)...)
	canon.Holds(t, silent.SaysWhatChanged, no("revision-silent", silent)...)
	canon.Holds(t, blank.SaysWhatChanged, no("revision-blank-summary", blank)...)
}

func TestRevisionIsInOrder(t *testing.T) {
	later := Revision{At: "2026-07-02", Previous: "2026-07-01"}
	sameDay := Revision{At: "2026-07-01", Previous: "2026-07-01"}
	undated := Revision{Previous: "2026-07-01"}
	backwards := Revision{At: "2026-06-30", Previous: "2026-07-01"}
	dayOnly := Revision{At: "2026-07-01", Previous: "2026-07-01T10:00:00Z"}
	canon.Holds(t, dayOnly.IsInOrder, yes("revision-same-day-without-time", dayOnly)...)
	canon.Holds(t, later.IsInOrder, yes("revision-later", later)...)
	canon.Holds(t, sameDay.IsInOrder, yes("revision-same-day", sameDay)...)
	canon.Holds(t, undated.IsInOrder, yes("revision-without-a-place", undated)...)
	canon.Holds(t, backwards.IsInOrder, no("revision-backwards", backwards)...)
}
