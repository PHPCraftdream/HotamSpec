package generator

import (
	"fmt"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// TestStatusLines_CountEachStatusSeparately pins what every live-state number
// means; each category has its own size, so a swapped or widened filter shows.
func TestStatusLines_CountEachStatusSeparately(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{
		Assumptions: []ontology.Assumption{{ID: "A-x", Status: ontology.AssumptionHOLDS}},
		Conflicts:   []ontology.Conflict{{ID: "C-x", Members: []string{"R-enforced-0", "R-debt-0"}}},
	}
	add := func(n int, kind, status, enforcement, enforceability string) {
		for i := range n {
			g.Requirements = append(g.Requirements, ontology.Requirement{
				ID: fmt.Sprintf("R-%s-%d", kind, i), Status: status,
				Enforcement: enforcement, Enforceability: enforceability,
			})
		}
	}
	add(1, "enforced", ontology.StatusSETTLED, ontology.EnforcementENFORCED, ontology.EnforceabilityENFORCEABLE)
	add(2, "debt", ontology.StatusSETTLED, ontology.EnforcementPROSE, ontology.EnforceabilityENFORCEABLE)
	add(6, "waiting", ontology.StatusSETTLED, ontology.EnforcementPROSE, ontology.EnforceabilityENFORCEABLE)
	for i := range g.Requirements {
		if strings.HasPrefix(g.Requirements[i].ID, "R-waiting-") {
			g.Requirements[i].BlockedOn = "a feature"
		}
	}
	add(3, "prose", ontology.StatusSETTLED, ontology.EnforcementPROSE, ontology.EnforceabilityINHERENTLY_PROSE)
	add(4, "draft", ontology.StatusDRAFT, ontology.EnforcementPROSE, ontology.EnforceabilityENFORCEABLE)
	add(5, "open", ontology.StatusOPENPrefix+"(which?)", ontology.EnforcementPROSE, ontology.EnforceabilityENFORCEABLE)
	add(1, "rejected", ontology.StatusREJECTED, ontology.EnforcementPROSE, ontology.EnforceabilityENFORCEABLE)

	live := BuildLiveState(g, "d", 100, "2026-07-12")
	for _, want := range []string{
		"- **debt:** 1/12 SETTLED ENFORCED · 4 DRAFT · 5 OPEN · 2 closeable debt (ENFORCEABLE, still PROSE/STRUCTURAL) · 6 waiting for a missing feature",
		"- **graph:** 24 nodes",
	} {
		if !strings.Contains(live, want) {
			t.Errorf("live state misses %q:\n%s", want, live)
		}
	}
	consumer := renderConsumerStatus(g, nil)
	if want := "- **debt:** 1/12 SETTLED ENFORCED · 4 DRAFT · 2 closeable · 6 waiting for a missing feature"; !strings.Contains(consumer, want) {
		t.Errorf("consumer status misses %q:\n%s", want, consumer)
	}
}

func TestTopActionSpeaksTheLanguageOfTheDocument(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{
		Conflicts: []ontology.Conflict{{ID: "C-x", Axis: "speed", Resolver: "owner", Lifecycle: ontology.ConflictDETECTED}},
	}
	for language, want := range map[string]string{
		"":   "conflict 'C-x' on axis 'speed' is DETECTED",
		"ru": "конфликт 'C-x' на оси 'speed' в статусе DETECTED",
		"zh": "冲突 'C-x'（轴 'speed'）处于 DETECTED",
	} {
		view := *g
		view.RenderLanguage = language
		if got := BuildLiveStateWithViolations(&view, "d", 100, "2026-07-12", nil); !strings.Contains(got, want) {
			t.Errorf("%q: live state misses %q:\n%s", language, want, got)
		}
	}
}
