package freshness

import (
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// Review is what the calendar says about one requirement today. Its methods are
// the rules; atoms_test.go proves them and is the source of their text.
type Review struct {
	Requirement ontology.Requirement
	Today       string // YYYY-MM-DD
	// SkipsGuarded is the domain's review_skips_guarded.
	SkipsGuarded bool
}

// days ahead within which a review counts as due soon
func (r Review) DueSoonWindow() int { return DueSoonWindowDays }

// a domain that skips guarded reviews asks no date of a requirement that is proven or waits for a missing feature
func (r Review) IsGuarded() bool { return r.SkipsGuarded && (r.isProven() || r.isBlocked()) }

func (r Review) isProven() bool { return r.Requirement.Enforcement == ontology.EnforcementENFORCED }

func (r Review) isBlocked() bool { return strings.TrimSpace(r.Requirement.BlockedOn) != "" }

// a requirement with neither a past review nor a next date was never reviewed
func (r Review) IsNeverReviewed() bool {
	return r.Requirement.ReviewAfter == "" && r.Requirement.LastReviewedAt == ""
}

// a review is overdue from the day after its date
func (r Review) IsOverdue() bool {
	return r.Requirement.ReviewAfter != "" && r.Requirement.ReviewAfter < r.Today
}

// a review is due soon on its date and in the window before it
func (r Review) IsDueSoon() bool {
	return !r.IsOverdue() && r.Requirement.ReviewAfter != "" && r.Requirement.ReviewAfter < addDays(r.Today, r.DueSoonWindow())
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
