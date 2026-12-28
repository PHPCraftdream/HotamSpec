package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestChosenWayIsOnRecord(t *testing.T) {
	listed := ChosenWay{Chosen: "V-weekly", Variants: []string{"V-weekly", "V-daily"}}
	none := ChosenWay{Variants: []string{"V-weekly", "V-daily"}}
	absent := ChosenWay{Chosen: "V-monthly", Variants: []string{"V-weekly", "V-daily"}}
	canon.Holds(t, listed.IsOnRecord, yes("chosen-listed", listed)...)
	canon.Holds(t, none.IsOnRecord, yes("chosen-none", none)...)
	canon.Holds(t, absent.IsOnRecord, no("chosen-absent", absent)...)
}

func TestSignedDecisionIsConsistent(t *testing.T) {
	same := SignedDecision{Lifecycle: "DECIDED(ship weekly)", DecidedBy: "carol", SignedBy: "carol"}
	open := SignedDecision{Lifecycle: "DETECTED", SignedBy: "carol"}
	other := SignedDecision{Lifecycle: "HELD(both sides stand)", DecidedBy: "carol", SignedBy: "alice"}
	canon.Holds(t, same.IsConsistent, yes("signed-same-person", same)...)
	canon.Holds(t, open.IsConsistent, yes("signed-not-closed", open)...)
	canon.Holds(t, other.IsConsistent, no("signed-other-person", other)...)
}

func TestTestimonyIsAttributed(t *testing.T) {
	full := Testimony{DecidedBy: "carol", Words: "land it"}
	nameless := Testimony{Words: "land it"}
	wordless := Testimony{DecidedBy: "carol"}
	canon.Holds(t, full.IsAttributed, yes("testimony-full", full)...)
	canon.Holds(t, nameless.IsAttributed, no("testimony-nameless", nameless)...)
	canon.Holds(t, wordless.IsAttributed, no("testimony-wordless", wordless)...)
}

func TestTestimonyIsByStakeholder(t *testing.T) {
	known := Testimony{DecidedBy: "carol", Stakeholders: []string{"alice", "carol"}}
	stranger := Testimony{DecidedBy: "mallory", Stakeholders: []string{"alice", "carol"}}
	canon.Holds(t, known.IsByStakeholder, yes("testimony-stakeholder", known)...)
	canon.Holds(t, stranger.IsByStakeholder, no("testimony-stranger", stranger)...)
}

func TestStandoffIsConverged(t *testing.T) {
	settled := []string{"R-ship-fast", "R-verify-all"}
	decided := Standoff{Lifecycle: "DECIDED(ship weekly)", Members: settled, Settled: settled}
	oneSettled := Standoff{Lifecycle: "DETECTED", Members: []string{"R-ship-fast", "R-draft"}, Settled: settled}
	both := Standoff{Lifecycle: "DETECTED", Members: settled, Settled: settled}
	canon.Holds(t, decided.IsConverged, yes("standoff-decided", decided)...)
	canon.Holds(t, oneSettled.IsConverged, yes("standoff-one-settled", oneSettled)...)
	canon.Holds(t, both.IsConverged, no("standoff-two-settled", both)...)
}
