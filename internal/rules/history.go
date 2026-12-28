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
	_, err := time.Parse(time.DateOnly, r.At[:min(len(time.DateOnly), len(r.At))])
	return err == nil
}

// An entry of a requirement's history says what changed
// not: A history entry without a summary is refused
func (r Revision) SaysWhatChanged() bool { return !isBlank(r.Summary) }

// A dated entry of a requirement's history is not older than the dates before it
// not: A history entry dated before an earlier entry is refused
func (r Revision) IsInOrder() bool { return !r.IsDated() || r.At >= r.Previous }
