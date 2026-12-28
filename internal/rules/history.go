package rules

// Revision is one entry of a requirement's history and the latest date before it.
type Revision struct {
	At       string
	Summary  string
	Previous string
}

// An entry of a requirement's history is dated, says what changed and is not older than the entries before it
// not: A history entry without a date or a summary, or dated before an earlier entry, is refused
func (r Revision) IsWellFormed() bool { return r.IsDated() && r.SaysWhatChanged() && r.IsInOrder() }

func (r Revision) IsDated() bool { return r.At != "" }

func (r Revision) SaysWhatChanged() bool { return r.Summary != "" }

// IsInOrder compares ISO-8601 stamps as strings; an undated entry has no place to miss.
func (r Revision) IsInOrder() bool { return r.At == "" || r.At >= r.Previous }
