package rules

import "time"

// >>>>> lang=en
// Revision is one entry of a requirement's history and the latest date before it.
//
// >>>>> lang=ru
// Revision — одна запись истории требования и последняя дата перед ней.
type Revision struct {
	At       string
	Summary  string
	Previous string
}

// >>>>> lang=en
// An entry of a requirement's history carries its date
// not: A history entry without a date, or with text that is no date, is refused
//
// >>>>> lang=ru
// Запись истории требования несёт свою дату
// not: Запись без даты или с текстом, который датой не является, отвергается
func (r Revision) IsDated() bool {
	_, notDay := time.Parse(time.DateOnly, r.At)
	_, notMoment := time.Parse(time.RFC3339, r.At)
	return notDay == nil || notMoment == nil
}

// >>>>> lang=en
// An entry of a requirement's history says what changed
// not: A history entry without a summary is refused
//
// >>>>> lang=ru
// Запись истории требования говорит, что изменилось
// not: Запись без описания отвергается
func (r Revision) SaysWhatChanged() bool { return !isBlank(r.Summary) }

// >>>>> lang=en
// A dated entry of a requirement's history is not older than the dates before it
// not: A history entry dated before an earlier entry is refused
//
// >>>>> lang=ru
// Датированная запись истории требования не старше предыдущих дат
// not: Запись с датой раньше предыдущей записи отвергается
func (r Revision) IsInOrder() bool { return !r.IsDated() || day(r.At) >= day(r.Previous) }

// day drops the time of day.
func day(stamp string) string { return stamp[:min(len(time.DateOnly), len(stamp))] }
