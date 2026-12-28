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
	canon.Holds(t, later.IsInOrder, yes("revision-later", later)...)
	canon.Holds(t, sameDay.IsInOrder, yes("revision-same-day", sameDay)...)
	canon.Holds(t, undated.IsInOrder, yes("revision-without-a-place", undated)...)
	canon.Holds(t, backwards.IsInOrder, no("revision-backwards", backwards)...)
}
