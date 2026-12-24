package model

import (
	"testing"
	"time"

	"clock-spec/hotamspec"
)

func c(id string) hotamspec.Evidence {
	return hotamspec.WithCase(hotamspec.CaseContext{ID: id, Operation: "query", Target: "subscription"})
}

func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

var january = Subscription{Start: day(2026, time.January, 1), Days: 31}

func at(now time.Time) Subscription {
	s := january
	s.Now = now
	return s
}

func TestSubscriptionEnd(t *testing.T) {
	hotamspec.Fact(t, january.End, day(2026, time.February, 1), c("end-after-31-days"), hotamspec.WithInput(january))
	hotamspec.Fact(t, Subscription{Start: day(2028, time.February, 1), Days: 29}.End, day(2028, time.March, 1), c("end-leap-february"), hotamspec.WithInput(Subscription{Start: day(2028, time.February, 1), Days: 29}))
}

func TestSubscriptionExpired(t *testing.T) {
	hotamspec.Holds(t, at(day(2026, time.February, 1)).Expired, c("expired-on-the-end-day"), hotamspec.WithInput(at(day(2026, time.February, 1))))
	hotamspec.Holds(t, at(day(2026, time.January, 31)).Expired, hotamspec.Expect(false), c("active-the-day-before"), hotamspec.WithInput(at(day(2026, time.January, 31))))
}

func TestSubscriptionDaysLeft(t *testing.T) {
	hotamspec.Fact(t, at(day(2026, time.January, 21)).DaysLeft, 11, c("days-left-eleven"), hotamspec.WithInput(at(day(2026, time.January, 21))))
	hotamspec.Fact(t, at(day(2026, time.March, 1)).DaysLeft, 0, c("days-left-never-negative"), hotamspec.WithInput(at(day(2026, time.March, 1))))
}
