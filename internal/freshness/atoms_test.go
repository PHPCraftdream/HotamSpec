package freshness

import (
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

func reviewOn(date string) Review {
	return Review{Requirement: ontology.Requirement{ReviewAfter: date}, Today: testToday}
}

func TestAtomReviewGuarded(t *testing.T) {
	proven := Review{Requirement: ontology.Requirement{Enforcement: ontology.EnforcementENFORCED}, SkipsGuarded: true}
	blocked := Review{Requirement: ontology.Requirement{BlockedOn: "a tool nobody built"}, SkipsGuarded: true}
	canon.Holds(t, proven.IsGuarded)
	canon.Holds(t, blocked.IsGuarded)
	proven.SkipsGuarded = false
	if proven.IsGuarded() || (Review{SkipsGuarded: true}).IsGuarded() {
		t.Error("guarded without the opt-in, or without anything that would reopen it")
	}
}

func TestAtomReviewNeverReviewed(t *testing.T) {
	canon.Holds(t, Review{Today: testToday}.IsNeverReviewed)
	if reviewOn(testToday).IsNeverReviewed() {
		t.Error("a requirement with a next date counts as never reviewed")
	}
}

func TestAtomReviewOverdue(t *testing.T) {
	canon.Holds(t, reviewOn("2026-07-11").IsOverdue)
	if reviewOn(testToday).IsOverdue() {
		t.Error("overdue on its own date")
	}
}

func TestAtomReviewDueSoonWindow(t *testing.T) {
	canon.Fact(t, Review{}.DueSoonWindow, 30)
}

func TestAtomReviewDueSoon(t *testing.T) {
	canon.Holds(t, reviewOn("2026-08-10").IsDueSoon)
	canon.Holds(t, reviewOn(testToday).IsDueSoon)
	if reviewOn("2026-08-11").IsDueSoon() || reviewOn("2026-07-11").IsDueSoon() {
		t.Error("due soon outside the window")
	}
}
