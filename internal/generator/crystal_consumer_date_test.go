package generator

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
)

// A consumer project has no live-state.md to stamp a generation date into, so
// its freshness checks compare the committed crystal with a render made on the
// day the check runs. The crystal must therefore give the same bytes on any day
// for an unchanged graph — including when its top action is the review-freshness
// advisory, whose hint once carried the generation date and turned every
// consumer's CI red the day after `gen-spec`.
func TestConsumerCrystalDoesNotCarryGenerationDate(t *testing.T) {
	g := consumerTestGraph(1, "")
	ov := &ViolationsOverride{For: g, Violations: []invariants.Violation{}}
	day1 := RenderClaudeMDFromTemplateWithViolations(g, "acme", t.TempDir(), 0, nil, "2026-12-14", true, ov, "")
	day2 := RenderClaudeMDFromTemplateWithViolations(g, "acme", t.TempDir(), 0, nil, "2026-12-15", true, ov, "")
	if !strings.Contains(day1, "review-freshness") {
		t.Fatalf("fixture must put the review-freshness advisory on top, or this guards nothing:\n%s", day1)
	}
	if day1 != day2 {
		t.Fatalf("consumer crystal depends on the calendar day for an unchanged graph:\n--- day 1\n%s\n--- day 2\n%s", day1, day2)
	}
}
