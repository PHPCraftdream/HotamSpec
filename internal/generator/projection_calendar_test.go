package generator

import (
	"reflect"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/diagnose"
	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// Committed projections give the same bytes on both sides of review_after and
// of an aspiration's decay; the live diagnosis does not.
func TestProjectionsIgnoreTheCalendar(t *testing.T) {
	t.Parallel()
	// Separately: an aged aspiration would outrank the overdue review and hide it.
	t.Run("overdue review", func(t *testing.T) { checkCalendarIndependence(t, false) })
	t.Run("aged aspiration", func(t *testing.T) { checkCalendarIndependence(t, true) })
}

func checkCalendarIndependence(t *testing.T, aspiration bool) {
	t.Helper()
	const before, after = "2026-03-02", "2026-09-02"
	g := consumerTestGraph(1, "")
	g.Requirements[0].LastReviewedAt = "2026-03-01"
	g.Requirements[0].ReviewAfter = "2026-06-01"
	if aspiration {
		g.Assumptions = []ontology.Assumption{{ID: "A-aim", Status: ontology.AssumptionIMPLEMENTS, CreatedAt: "2026-03-01"}}
	}
	root := t.TempDir()
	ov := &ViolationsOverride{For: g, Violations: []invariants.Violation{}}

	renders := map[string]func(today string) string{
		"consumer crystal": func(today string) string {
			return RenderClaudeMDFromTemplateWithViolations(g, "acme", root, 0, nil, today, true, ov, "")
		},
		"full crystal": func(today string) string {
			return RenderClaudeMDFromTemplateWithViolations(g, "acme", root, 0, nil, today, false, ov, "")
		},
		"live state": func(today string) string {
			return BuildLiveStateWithViolations(g, "acme", 0, today, nil)
		},
		"agent context": func(today string) string {
			return BuildAgentContextRootWithViolations(g, "acme", 0, today, true, nil, "")
		},
	}
	for name, render := range renders {
		// live state and agent context carry the generation-date marker.
		a := strings.ReplaceAll(render(before), before, "<today>")
		b := strings.ReplaceAll(render(after), after, "<today>")
		if a != b {
			t.Errorf("%s depends on the calendar day:\n--- %s\n%s\n--- %s\n%s", name, before, a, after, b)
		}
	}

	early := diagnose.DiagnoseSignalsWithViolations(g, before, nil)
	late := diagnose.DiagnoseSignalsWithViolations(g, after, nil)
	if reflect.DeepEqual(early, late) {
		t.Fatalf("live diagnosis must still move with the calendar: %+v", late)
	}
	var overdue, decayed bool
	for _, s := range late {
		overdue = overdue || s.Check == "freshness_overdue"
		decayed = decayed || s.Check == "reflect_implements_decay"
	}
	if !overdue || decayed != aspiration {
		t.Fatalf("live diagnosis as of %s: overdue=%v decayed=%v: %+v", after, overdue, decayed, late)
	}
}
