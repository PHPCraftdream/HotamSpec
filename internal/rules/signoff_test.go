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
	twice := ChosenWay{Chosen: "V-weekly", Variants: []string{"V-weekly", "V-weekly", "V-daily"}}
	canon.Holds(t, twice.IsOnRecord, no("chosen-twice", twice)...)
}

func TestSignedDecisionIsConsistent(t *testing.T) {
	same := SignedDecision{Lifecycle: "DECIDED(ship weekly)", DecidedBy: "carol", SignedBy: "carol"}
	open := SignedDecision{Lifecycle: "DETECTED", SignedBy: "carol"}
	other := SignedDecision{Lifecycle: "HELD(both sides stand)", DecidedBy: "carol", SignedBy: "alice"}
	canon.Holds(t, same.IsConsistent, yes("signed-same-person", same)...)
	canon.Holds(t, open.IsConsistent, yes("signed-not-closed", open)...)
	canon.Holds(t, other.IsConsistent, no("signed-other-person", other)...)
}

func TestTestimonyNamesDecider(t *testing.T) {
	named := Testimony{DecidedBy: "carol"}
	nameless := Testimony{Words: "land it"}
	blank := Testimony{DecidedBy: " "}
	canon.Holds(t, named.NamesDecider, yes("testimony-named", named)...)
	canon.Holds(t, nameless.NamesDecider, no("testimony-nameless", nameless)...)
	canon.Holds(t, blank.NamesDecider, no("testimony-blank-name", blank)...)
}

func TestTestimonyKeepsWords(t *testing.T) {
	quoted := Testimony{Words: "land it"}
	wordless := Testimony{DecidedBy: "carol"}
	blank := Testimony{Words: " "}
	canon.Holds(t, quoted.KeepsWords, yes("testimony-quoted", quoted)...)
	canon.Holds(t, wordless.KeepsWords, no("testimony-wordless", wordless)...)
	canon.Holds(t, blank.KeepsWords, no("testimony-blank-words", blank)...)
}

func TestTestimonyIsByStakeholder(t *testing.T) {
	known := Testimony{DecidedBy: "carol", Stakeholders: []string{"alice", "carol"}}
	stranger := Testimony{DecidedBy: "mallory", Stakeholders: []string{"alice", "carol"}}
	unnamed := Testimony{Stakeholders: []string{"alice", "carol"}}
	canon.Holds(t, known.IsByStakeholder, yes("testimony-stakeholder", known)...)
	canon.Holds(t, unnamed.IsByStakeholder, yes("testimony-names-nobody", unnamed)...)
	canon.Holds(t, stranger.IsByStakeholder, no("testimony-stranger", stranger)...)
}

func TestStandoffIsConverged(t *testing.T) {
	settled := []string{"R-ship-fast", "R-verify-all"}
	decided := Standoff{Lifecycle: "DECIDED(ship weekly)", Members: settled, Settled: settled}
	oneSettled := Standoff{Lifecycle: "DETECTED", Members: []string{"R-ship-fast", "R-draft"}, Settled: settled}
	both := Standoff{Lifecycle: "DETECTED", Members: settled, Settled: settled}
	held := Standoff{Lifecycle: "HELD(both sides stand)", Members: settled, Settled: settled}
	canon.Holds(t, decided.IsConverged, yes("standoff-decided", decided)...)
	canon.Holds(t, held.IsConverged, yes("standoff-held-open", held)...)
	canon.Holds(t, oneSettled.IsConverged, yes("standoff-one-settled", oneSettled)...)
	canon.Holds(t, both.IsConverged, no("standoff-two-settled", both)...)
}
