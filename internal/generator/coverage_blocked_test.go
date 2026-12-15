package generator

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// The exemption for "accepted, not yet executable" is visible: COVERAGE.md
// names each such requirement with its blocker, and only them.
func TestBuildCoverage_ListsAcceptedButBlockedRequirements(t *testing.T) {
	t.Parallel()
	g := disciplineExemptFixtureGraph(loader.DisciplineFull)
	g.Requirements = append(g.Requirements, ontology.Requirement{
		ID: "R-perf-p95", Claim: "Booking answers in under 200 ms at p95.", Owner: "clinic-admin",
		Status: ontology.StatusSETTLED, Enforcement: ontology.EnforcementPROSE,
		Enforceability: ontology.EnforceabilityENFORCEABLE, BlockedOn: "load-test harness",
	})
	section := sectionRange(BuildCoverage(g), "Discipline-exempt (accepted, not yet executable)")
	if !strings.Contains(section, "R-perf-p95") || !strings.Contains(section, "load-test harness") {
		t.Fatalf("the blocked requirement and its blocker must be listed:\n%s", section)
	}
	if strings.Contains(section, "R-ordinary-no-carrier") {
		t.Fatalf("a requirement without blocked_on is plain debt, not exempt:\n%s", section)
	}
	if strings.Contains(BuildCoverage(disciplineExemptFixtureGraph(loader.DisciplineFull)), "accepted, not yet executable") {
		t.Fatal("no blocked requirement, no section")
	}
}
