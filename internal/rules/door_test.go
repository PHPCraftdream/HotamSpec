package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestDoorStaysOpen(t *testing.T) {
	kept := Door{Pinned: true, Open: true}
	neverPinned := Door{}
	dropped := Door{Pinned: true}
	canon.Holds(t, kept.StaysOpen, yes("door-kept", kept)...)
	canon.Holds(t, neverPinned.StaysOpen, yes("door-never-pinned", neverPinned)...)
	canon.Holds(t, dropped.StaysOpen, no("door-dropped", dropped)...)
}
