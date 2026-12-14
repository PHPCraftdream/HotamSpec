package generator

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// The crystal (CLAUDE.md/AGENTS.md/GEMINI.md) must not carry the generation
// date: with an unchanged graph, regenerating on another calendar day has to
// give the same bytes, or every day's gen-spec rewrites three tracked files
// for nothing. The date lives only in the artifacts domainGenerationDate reads
// (docs/gen/live-state*.md, AGENT-CONTEXT*.md).
func TestCrystalDoesNotCarryGenerationDate(t *testing.T) {
	g := fixtureWithoutAgingAspiration(t)
	root := t.TempDir()
	domains := map[string]*ontology.Graph{"hotam-spec-self": g}

	day1 := RenderClaudeMDFromTemplate(g, "hotam-spec-self", root, 1000, domains, "2026-01-10", false)
	day2 := RenderClaudeMDFromTemplate(g, "hotam-spec-self", root, 1000, domains, "2026-01-11", false)

	if strings.Contains(day1, "hotam-publication-date") {
		t.Fatalf("crystal carries the publication-date marker:\n%s", day1)
	}
	if day1 != day2 {
		t.Fatal("crystal bytes depend on the calendar day for an unchanged graph")
	}
}

// The marker must stay where the freshness checks read it.
func TestStandaloneLiveStateStillCarriesPublicationDate(t *testing.T) {
	g := fixtureWithoutAgingAspiration(t)
	out := BuildStandaloneLiveStateRoot(g, "hotam-spec-self", 1000, "2026-01-10", nil, "")
	if !strings.Contains(out, "<!-- hotam-publication-date: 2026-01-10 -->") {
		t.Fatalf("standalone live-state lost its publication-date marker:\n%s", out)
	}
}
