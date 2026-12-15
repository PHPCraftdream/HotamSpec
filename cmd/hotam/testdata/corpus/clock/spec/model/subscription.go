package model

import "time"

// Subscription is a paid period that starts on a date and lasts a number of
// days. The current moment is a field, never the system clock, so every case
// is reproducible on any day.
type Subscription struct {
	Start time.Time
	Days  int
	Now   time.Time
}

// The end of a subscription is its start plus its length in days
func (s Subscription) End() time.Time { return s.Start.AddDate(0, 0, s.Days) }

// A subscription has expired once the current moment reaches its end
// not: A subscription has not expired before its end
func (s Subscription) Expired() bool { return !s.Now.Before(s.End()) }

// Whole days left until the end, never negative
func (s Subscription) DaysLeft() int {
	left := int(s.End().Sub(s.Now).Hours() / 24)
	if left < 0 {
		return 0
	}
	return left
}
