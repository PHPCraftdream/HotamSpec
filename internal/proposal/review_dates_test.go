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
