package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestRevisionIsWellFormed(t *testing.T) {
	first := Revision{At: "2026-07-01", Summary: "claim reworded"}
	sameDay := Revision{At: "2026-07-01", Summary: "owner changed", Previous: "2026-07-01"}
	undated := Revision{Summary: "claim reworded"}
	silent := Revision{At: "2026-07-01"}
	backwards := Revision{At: "2026-06-01", Summary: "claim reworded", Previous: "2026-07-01"}
	canon.Holds(t, first.IsWellFormed, yes("revision-first", first)...)
	canon.Holds(t, sameDay.IsWellFormed, yes("revision-same-day", sameDay)...)
	canon.Holds(t, undated.IsWellFormed, no("revision-undated", undated)...)
	canon.Holds(t, silent.IsWellFormed, no("revision-silent", silent)...)
	canon.Holds(t, backwards.IsWellFormed, no("revision-backwards", backwards)...)
}
