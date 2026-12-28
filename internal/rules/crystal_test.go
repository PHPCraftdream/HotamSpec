package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestPlacementIsIndexed(t *testing.T) {
	business := Placement{Status: "SETTLED"}
	plumbing := Placement{Status: "SETTLED", Plumbing: true}
	draft := Placement{Status: "DRAFT"}
	canon.Holds(t, business.IsIndexed, yes("index-business", business)...)
	canon.Holds(t, plumbing.IsIndexed, no("index-plumbing", plumbing)...)
	canon.Holds(t, draft.IsIndexed, no("index-draft", draft)...)
}

func TestPlacementIsFrameworkInvariant(t *testing.T) {
	plumbing := Placement{Status: "SETTLED", Plumbing: true}
	business := Placement{Status: "SETTLED"}
	draft := Placement{Status: "DRAFT", Plumbing: true}
	canon.Holds(t, plumbing.IsFrameworkInvariant, yes("invariants-plumbing", plumbing)...)
	canon.Holds(t, business.IsFrameworkInvariant, no("invariants-business", business)...)
	canon.Holds(t, draft.IsFrameworkInvariant, no("invariants-draft", draft)...)
}

func TestRejectionIsSurfaced(t *testing.T) {
	replaced := Rejection{Status: "REJECTED", Successors: []string{"R-ship-weekly"}}
	marked := Rejection{Status: "REJECTED", Why: "REJECTED — REPLACES R-ship-daily"}
	silent := Rejection{Status: "REJECTED", Why: "nobody wants it"}
	live := Rejection{Status: "SETTLED", Successors: []string{"R-ship-weekly"}}
	canon.Holds(t, replaced.IsSurfaced, yes("rejection-replaced", replaced)...)
	canon.Holds(t, marked.IsSurfaced, yes("rejection-marked", marked)...)
	canon.Holds(t, silent.IsSurfaced, no("rejection-without-successor", silent)...)
	canon.Holds(t, live.IsSurfaced, no("rejection-not-rejected", live)...)
}

func TestDiscardIsHistory(t *testing.T) {
	rejected, settled := Discard{Status: "REJECTED"}, Discard{Status: "SETTLED"}
	canon.Holds(t, rejected.IsHistory, yes("history-rejected", rejected)...)
	canon.Holds(t, settled.IsHistory, no("history-settled", settled)...)
}

func TestRulingIsHistory(t *testing.T) {
	decided := Ruling{Lifecycle: "DECIDED(ship weekly)"}
	parked := Ruling{Lifecycle: "REVISIT_WHEN(the team doubles)"}
	detected, held := Ruling{Lifecycle: "DETECTED"}, Ruling{Lifecycle: "HELD(both sides stand)"}
	canon.Holds(t, decided.IsHistory, yes("history-decided", decided)...)
	canon.Holds(t, parked.IsHistory, yes("history-parked", parked)...)
	canon.Holds(t, detected.IsHistory, no("history-detected", detected)...)
	canon.Holds(t, held.IsHistory, no("history-held-open", held)...)
}
