package rules

import "time"

// Revision is one entry of a requirement's history and the latest date before it.
type Revision struct {
	At       string
	Summary  string
	Previous string
}

// An entry of a requirement's history carries its date
// not: A history entry without a date, or with text that is no date, is refused
func (r Revision) IsDated() bool {
	_, notDay := time.Parse(time.DateOnly, r.At)
	_, notMoment := time.Parse(time.RFC3339, r.At)
	return notDay == nil || notMoment == nil
}

// An entry of a requirement's history says what changed
// not: A history entry without a summary is refused
func (r Revision) SaysWhatChanged() bool { return !isBlank(r.Summary) }

// A dated entry of a requirement's history is not older than the dates before it
// not: A history entry dated before an earlier entry is refused
func (r Revision) IsInOrder() bool { return !r.IsDated() || day(r.At) >= day(r.Previous) }

// day drops the time of day.
func day(stamp string) string { return stamp[:min(len(time.DateOnly), len(stamp))] }
