package rules

import (
	"testing"

	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func TestDraftBacklogIsOverhung(t *testing.T) {
	half, few, unsettled := DraftBacklog{Drafts: 5, Settled: 10}, DraftBacklog{Drafts: 4, Settled: 10}, DraftBacklog{Drafts: 3}
	oddFew := DraftBacklog{Drafts: 2, Settled: 5}
	canon.Holds(t, half.IsOverhung, yes("backlog-half", half)...)
	canon.Holds(t, few.IsOverhung, no("backlog-under-half", few)...)
	canon.Holds(t, oddFew.IsOverhung, no("backlog-under-half-of-odd", oddFew)...)
	canon.Holds(t, unsettled.IsOverhung, no("backlog-nothing-settled", unsettled)...)
}

func TestCloseableDebtTolerated(t *testing.T) { canon.Fact(t, CloseableDebt{}.Tolerated, 5) }

func TestCloseableDebtIsPiledUp(t *testing.T) {
	many, tolerated := CloseableDebt{Count: 6}, CloseableDebt{Count: 5}
	canon.Holds(t, many.IsPiledUp, yes("debt-past-tolerance", many)...)
	canon.Holds(t, tolerated.IsPiledUp, no("debt-tolerated", tolerated)...)
}

func TestAspirationDecayDays(t *testing.T) { canon.Fact(t, Aspiration{}.DecayDays, 14) }

func TestAspirationIsDecayed(t *testing.T) {
	old, recent := Aspiration{AgeDays: 15}, Aspiration{AgeDays: 14}
	canon.Holds(t, old.IsDecayed, yes("aspiration-old", old)...)
	canon.Holds(t, recent.IsDecayed, no("aspiration-recent", recent)...)
}
