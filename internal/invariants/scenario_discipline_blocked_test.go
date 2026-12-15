package invariants

import (
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// "Accepted, not yet executable" is an honest state of an analyst's
// requirement: SETTLED, ENFORCEABLE, not ENFORCED, with blocked_on naming what
// is missing. A discipline:full domain must be able to hold it (decision T-10,
// docs/reviews/2026-12-15-analyst-plan-decisions.md); the reason is mandatory.
func TestCheckSettledRequiresScenario_AcceptedButBlockedIsExempt(t *testing.T) {
	t.Parallel()
	domainDir := writeScenarioDisciplineFixture(t, authoredRiskTestGoodSrc, "full")
	r := settledReq("R-accepted-blocked", "sa")
	r.Enforceability = ontology.EnforceabilityENFORCEABLE
	r.Enforcement = ontology.EnforcementPROSE
	r.BlockedOn = "load-test harness for the booking API (not built yet)"
	g := graphForDiscipline(t, domainDir, []ontology.Requirement{r})
	if vs := runCheck(t, "check_settled_requires_scenario", g); len(vs) != 0 {
		t.Fatalf("an accepted requirement blocked on a named missing piece must be allowed, got %v", vs)
	}
}

func TestCheckSettledRequiresScenario_BlankBlockedOnIsNoExcuse(t *testing.T) {
	t.Parallel()
	domainDir := writeScenarioDisciplineFixture(t, authoredRiskTestGoodSrc, "full")
	r := settledReq("R-blank-reason", "sa")
	r.Enforceability = ontology.EnforceabilityENFORCEABLE
	r.Enforcement = ontology.EnforcementPROSE
	r.BlockedOn = "   "
	g := graphForDiscipline(t, domainDir, []ontology.Requirement{r})
	if vs := runCheck(t, "check_settled_requires_scenario", g); !hasViolationFor(vs, "R-blank-reason") {
		t.Fatalf("a blank blocked_on names nothing and must not exempt, got %v", vs)
	}
}
