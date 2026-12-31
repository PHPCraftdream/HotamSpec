package proposal

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// today is the day of the write; both ways of recording a review obey it.
func TestReviewHappenedBeforeItIsRecorded(t *testing.T) {
	t.Parallel()
	const day = "2026-12-31"
	for name, c := range map[string]struct{ reviewed, next, want string }{
		"today":              {day, "", ""},
		"earlier":            {"2026-12-01", "2027-06-01", ""},
		"tomorrow":           {"2027-01-01", "", "has not happened"},
		"before the last":    {"2026-05-01", "", "reviewed on 2026-06-01 already"},
		"next before itself": {day, "2026-12-30", "before this one"},
	} {
		for way, p := range map[string]Proposal{
			"mark":   ProposedReviewMark{RequirementID: "R-1", ReviewedAt: c.reviewed, ReviewAfter: c.next, Evidence: []string{"docs/audit.md"}},
			"update": ProposedRequirement{ID: "R-1", Claim: "claim R-1", Owner: "sa", Status: ontology.StatusSETTLED, LastReviewedAt: c.reviewed, ReviewAfter: c.next, Evidence: []string{"docs/audit.md"}},
		} {
			g := baseGraph()
			g.Requirements[0].LastReviewedAt = "2026-06-01"
			path := writeTempGraph(t, g)
			err := Apply(path, day, p)
			if (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s, %s: %v, want %q", way, name, err, c.want)
			}
			r, _ := findReq(reload(t, path), "R-1")
			if want := map[bool]string{true: c.reviewed, false: "2026-06-01"}[c.want == ""]; r.LastReviewedAt != want {
				t.Errorf("%s, %s: reviewed at %s, want %s", way, name, r.LastReviewedAt, want)
			}
		}
	}
}

// A new requirement obeys the calendar too, and so does a next date given alone.
func TestReviewDatesOfANewRequirementAndOfTheNextDateAlone(t *testing.T) {
	t.Parallel()
	const day = "2026-12-31"
	for name, c := range map[string]struct{ id, reviewed, next, want string }{
		"new, reviewed today":      {"R-new", day, day, ""},
		"new, reviewed later":      {"R-new", "2027-06-01", "2027-12-01", "has not happened"},
		"new, next before":         {"R-new", day, "2026-12-30", "before this one"},
		"new, no dates":            {"R-new", "", "", ""},
		"next alone":               {"R-1", "", "2027-01-15", ""},
		"next alone, same day":     {"R-1", "", "2026-12-20", ""},
		"next alone, too early":    {"R-1", "", "2026-12-01", "before the last one on 2026-12-20"},
		"an old next date resent":  {"R-1", "", "2026-11-01", ""},
		"nothing about any review": {"R-1", "", "", ""},
	} {
		g := baseGraph()
		g.Requirements[0].LastReviewedAt, g.Requirements[0].ReviewAfter = "2026-12-20", "2026-11-01"
		p := ProposedRequirement{ID: c.id, Claim: "another claim", Owner: "sa", Status: ontology.StatusSETTLED, Why: "w",
			LastReviewedAt: c.reviewed, ReviewAfter: c.next, Evidence: []string{"docs/audit.md"}}
		err := Apply(writeTempGraph(t, g), day, p)
		if (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", name, err, c.want)
		}
	}
}
