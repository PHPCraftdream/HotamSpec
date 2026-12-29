package freshness

import (
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// >>>>> lang=en
// Review is what the calendar says about one requirement today. Its methods are
// the rules; atoms_test.go proves them and is the source of their text.
//
// >>>>> lang=ru
// Review — что календарь говорит об одном требовании сегодня.
type Review struct {
	Enforcement    string
	BlockedOn      string
	LastReviewedAt string // YYYY-MM-DD
	ReviewAfter    string // YYYY-MM-DD
	Today          string // YYYY-MM-DD
	// SkipsGuarded is the domain's review_skips_guarded.
	SkipsGuarded bool
}

func reviewOf(r ontology.Requirement, today string) Review {
	return Review{
		Enforcement:    r.Enforcement,
		BlockedOn:      r.BlockedOn,
		LastReviewedAt: r.LastReviewedAt,
		ReviewAfter:    r.ReviewAfter,
		Today:          today,
	}
}

// >>>>> lang=en
// A review is due soon when fewer days than this are left to its date
//
// >>>>> lang=ru
// Просмотр считается скорым, когда до его даты осталось меньше стольких дней
func (r Review) DueSoonWindow() int { return DueSoonWindowDays }

// >>>>> lang=en
// A domain that skips guarded reviews asks no date of a requirement that is proven or waits for a missing feature
// not: Without the opt-in, or with nothing that would reopen it, a requirement stays on the review calendar
//
// >>>>> lang=ru
// Домен, который пропускает охраняемые просмотры, не спрашивает даты у требования, которое доказано или ждёт недостающей возможности
// not: Без этого переключателя или без того, что вновь откроет требование, оно остаётся в календаре просмотров
func (r Review) IsGuarded() bool { return r.SkipsGuarded && (r.isProven() || r.isBlocked()) }

func (r Review) isProven() bool { return r.Enforcement == ontology.EnforcementENFORCED }

func (r Review) isBlocked() bool { return strings.TrimSpace(r.BlockedOn) != "" }

// >>>>> lang=en
// A requirement with neither a past review nor a next date was never reviewed
// not: A requirement with a past review or a next date does not count as never reviewed
//
// >>>>> lang=ru
// Требование без прошлого просмотра и без следующей даты не просматривали никогда
// not: Требование с прошлым просмотром или со следующей датой непросмотренным не считается
func (r Review) IsNeverReviewed() bool {
	return r.ReviewAfter == "" && r.LastReviewedAt == ""
}

// >>>>> lang=en
// A review is overdue from the day after its date
// not: A review is not overdue up to and including its date, or without a date
//
// >>>>> lang=ru
// Просмотр просрочен со дня после его даты
// not: До своей даты включительно и без даты просмотр не просрочен
func (r Review) IsOverdue() bool {
	return r.ReviewAfter != "" && r.ReviewAfter < r.Today
}

// >>>>> lang=en
// A review is due soon on its date and while fewer days are left to it than the window has
// not: A review is not due soon once overdue, beyond the window, or without a date
//
// >>>>> lang=ru
// Просмотр считается скорым в день его даты и пока до неё остаётся меньше дней, чем в окне
// not: Просроченный просмотр, просмотр за пределами окна и просмотр без даты скорым не считается
func (r Review) IsDueSoon() bool {
	return !r.IsOverdue() && r.ReviewAfter != "" && r.ReviewAfter < addDays(r.Today, r.DueSoonWindow())
}

// Status is the first rule that holds, FRESH when none does.
func (r Review) Status() Status {
	switch {
	case r.IsGuarded():
		return Guarded
	case r.IsNeverReviewed():
		return NeverReviewed
	case r.IsOverdue():
		return Overdue
	case r.IsDueSoon():
		return DueSoon
	default:
		return Fresh
	}
}
