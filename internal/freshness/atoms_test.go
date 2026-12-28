package freshness

import (
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	canon "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

// yes and no make one example of a rule from the object it is asked about.
func yes(id string, object any) []canon.Evidence {
	return []canon.Evidence{canon.WithCase(canon.CaseContext{ID: id}), canon.WithInput(object)}
}

func no(id string, object any) []canon.Evidence { return append(yes(id, object), canon.Expect(false)) }

func reviewOn(date string) Review { return Review{ReviewAfter: date, Today: testToday} }

func TestAtomReviewGuarded(t *testing.T) {
	proven := Review{Enforcement: ontology.EnforcementENFORCED, Today: testToday, SkipsGuarded: true}
	blocked := Review{BlockedOn: "a tool nobody built", Today: testToday, SkipsGuarded: true}
	judgement := Review{Enforcement: ontology.EnforcementPROSE, Today: testToday, SkipsGuarded: true}
	notOptedIn := Review{Enforcement: ontology.EnforcementENFORCED, Today: testToday}
	canon.Holds(t, proven.IsGuarded, yes("calendar-guarded-proven", proven)...)
	canon.Holds(t, blocked.IsGuarded, yes("calendar-guarded-blocked", blocked)...)
	canon.Holds(t, judgement.IsGuarded, no("calendar-guarded-nothing-reopens", judgement)...)
	canon.Holds(t, notOptedIn.IsGuarded, no("calendar-guarded-without-opt-in", notOptedIn)...)
}

func TestAtomReviewNeverReviewed(t *testing.T) {
	empty := Review{Today: testToday}
	scheduled := reviewOn(testToday)
	reviewed := Review{LastReviewedAt: "2026-01-01", Today: testToday}
	canon.Holds(t, empty.IsNeverReviewed, yes("calendar-never-reviewed", empty)...)
	canon.Holds(t, scheduled.IsNeverReviewed, no("calendar-never-has-next-date", scheduled)...)
	canon.Holds(t, reviewed.IsNeverReviewed, no("calendar-never-has-past-review", reviewed)...)
}

func TestAtomReviewOverdue(t *testing.T) {
	dayAfter := reviewOn("2026-07-11")
	onDate := reviewOn(testToday)
	undated := Review{Today: testToday}
	canon.Holds(t, dayAfter.IsOverdue, yes("calendar-overdue-day-after", dayAfter)...)
	canon.Holds(t, onDate.IsOverdue, no("calendar-overdue-on-date", onDate)...)
	canon.Holds(t, undated.IsOverdue, no("calendar-overdue-no-date", undated)...)
}

func TestAtomReviewDueSoonWindow(t *testing.T) {
	canon.Fact(t, Review{}.DueSoonWindow, 30)
}

func TestAtomReviewDueSoon(t *testing.T) {
	onDate := reviewOn(testToday)
	lastInside := reviewOn("2026-08-10")
	firstOutside := reviewOn("2026-08-11")
	passed := reviewOn("2026-07-11")
	undated := Review{Today: testToday}
	canon.Holds(t, onDate.IsDueSoon, yes("calendar-due-soon-on-date", onDate)...)
	canon.Holds(t, lastInside.IsDueSoon, yes("calendar-due-soon-last-day", lastInside)...)
	canon.Holds(t, firstOutside.IsDueSoon, no("calendar-due-soon-first-day-outside", firstOutside)...)
	canon.Holds(t, passed.IsDueSoon, no("calendar-due-soon-already-overdue", passed)...)
	canon.Holds(t, undated.IsDueSoon, no("calendar-due-soon-no-date", undated)...)
}
