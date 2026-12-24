package generator

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestRewriteRepoAbsPaths_WindowsStyle(t *testing.T) {
	root := `D:\work\proj`
	in := "stale: D:\\work\\proj\\CLAUDE.md differs from render"
	want := "stale: CLAUDE.md differs from render"
	if got := rewriteRepoAbsPaths(root, in); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRewriteRepoAbsPaths_POSIXStyle(t *testing.T) {
	root := "/home/u/proj"
	in := "stale: /home/u/proj/domains/x/docs/gen/SPEC.md differs"
	want := "stale: domains/x/docs/gen/SPEC.md differs"
	if got := rewriteRepoAbsPaths(root, in); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRewriteRepoAbsPaths_SeparatorMismatchHandled(t *testing.T) {
	// Root given with forward slashes, text with backslashes (and vice versa).
	if got := rewriteRepoAbsPaths(`D:/work/proj`, `see D:\work\proj\a\b.md`); got != "see a/b.md" {
		t.Fatalf("forward-slash root vs backslash text: got %q", got)
	}
	if got := rewriteRepoAbsPaths(`D:\work\proj`, "see D:/work/proj/a/b.md"); got != "see a/b.md" {
		t.Fatalf("backslash root vs forward-slash text: got %q", got)
	}
}

func TestRewriteRepoAbsPaths_BoundaryNotMangled(t *testing.T) {
	root := `D:\work\proj`
	in := `D:\work\proj2\keep.md and D:\work\proj\drop.md`
	want := `D:\work\proj2\keep.md and drop.md`
	if got := rewriteRepoAbsPaths(root, in); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestRewriteRepoAbsPaths_OutsideRootLeftAlone(t *testing.T) {
	root := `D:\work\proj`
	in := "other E:\\elsewhere\\x.md and D:\\other\\y.md stay"
	if got := rewriteRepoAbsPaths(root, in); got != in {
		t.Fatalf("got %q, want unchanged %q", got, in)
	}
}

func TestRewriteRepoAbsPaths_EmptyRootOrText(t *testing.T) {
	if got := rewriteRepoAbsPaths("", `D:\work\proj\x.md`); got != `D:\work\proj\x.md` {
		t.Fatalf("empty root: got %q", got)
	}
	if got := rewriteRepoAbsPaths(`D:\work\proj`, ""); got != "" {
		t.Fatalf("empty text: got %q", got)
	}
}

// fixtureWithoutAgingAspiration loads the fixture graph and drops its
// aging IMPLEMENTS aspiration, so no reflection depends on `today`. LIVE-STATE and DOMAIN-MAP
// render only the single TOP action, so the injected violation must sit at
// signals[0] to appear on the page at all.
func fixtureWithoutAgingAspiration(t *testing.T) *ontology.Graph {
	g := loadFixtureGraph(t)
	kept := g.Assumptions[:0]
	for _, a := range g.Assumptions {
		if a.ID != "A-implements-example" {
			kept = append(kept, a)
		}
	}
	g.Assumptions = kept
	return g
}

// Render-level proof: a violation message carrying an absolute path under
// repoRoot comes out repo-root-relative in the rendered crystal content,
// and the absolute form appears nowhere. This test failed before
// relpath.go's rewrite was wired into the render sites.
func TestRenderBusinessContentWithViolations_RelativizesAbsPaths(t *testing.T) {
	g := fixtureWithoutAgingAspiration(t)
	repoRoot := `D:\work\fakeproj`
	abs := `D:\work\fakeproj\domains\alpha\docs\gen\SPEC.md`
	violations := &ViolationsOverride{
		For: g,
		Violations: []invariants.Violation{{
			Check:   "check_spec_md_current",
			ID:      "SPEC",
			Message: abs + " differs from fresh render",
		}},
	}
	out := renderBusinessContentWithViolations(g, "hotam-spec-self", repoRoot, 1000,
		map[string]*ontology.Graph{"hotam-spec-self": g}, "2026-01-10", false, violations, "")
	if strings.Contains(out, `D:\work\fakeproj`) || strings.Contains(out, "D:/work/fakeproj") {
		t.Fatalf("rendered crystal leaks absolute repo path:\n%s", out)
	}
	if !strings.Contains(out, "domains/alpha/docs/gen/SPEC.md") {
		t.Fatalf("rendered crystal lost the (rewritten) violation path:\n%s", out)
	}
}

// Same contract for the standalone docs/gen/live-state.md projection
// (LIVE-STATE prints only the single top action, so the injected violation
// must be the top signal; the fixture's aging IMPLEMENTS aspiration is
// dropped so nothing depends on `today`.)
func TestBuildLiveStateWithViolationsRoot_RelativizesAbsPaths(t *testing.T) {
	g := fixtureWithoutAgingAspiration(t)
	repoRoot := `D:\work\fakeproj`
	abs := `D:\work\fakeproj\CLAUDE.md`
	out := BuildLiveStateWithViolationsRoot(g, "hotam-spec-self", 1000, "2026-01-10",
		[]invariants.Violation{{Check: "check_domain_claude_md_current", ID: "CLAUDE", Message: abs + " stale"}}, repoRoot)
	if strings.Contains(out, `D:\work\fakeproj`) {
		t.Fatalf("live-state leaks absolute repo path:\n%s", out)
	}
	if !strings.Contains(out, "CLAUDE.md stale") {
		t.Fatalf("live-state lost the rewritten violation message:\n%s", out)
	}
}

// Every domain's pages live under domains/<name>/docs/gen, so a bare
// "docs/gen/X.md" in the root crystal is a dead pointer.
func TestProjectionMessageQualifiesDomainPages(t *testing.T) {
	t.Parallel()
	g := &ontology.Graph{}
	for in, want := range map[string]string{
		"see (docs/gen/TENSIONS.md)":       "see (domains/d/docs/gen/TENSIONS.md)",
		"docs/gen/SPEC.md is stale":        "domains/d/docs/gen/SPEC.md is stale",
		"domains/x/docs/gen/SPEC.md stays": "domains/x/docs/gen/SPEC.md stays",
		"docs/gen/A.md docs/gen/B.md\nlog": "domains/d/docs/gen/A.md domains/d/docs/gen/B.md",
	} {
		if got := projectionMessage(g, "d", in); got != want {
			t.Errorf("projectionMessage(%q) = %q, want %q", in, got, want)
		}
	}
}

func pulseText(_ int, text string) string { return text }

// A failing test's output differs on every run; a projection embedding it
// would read as stale right after it was written.
func TestProjectionsKeepOnlyTheFirstLineOfAViolation(t *testing.T) {
	g := fixtureWithoutAgingAspiration(t)
	violations := []invariants.Violation{{Check: "check_verified_by_test_passes", ID: "A-first",
		Message: "test TestX FAILS. Output:\n--- FAIL: TestX (0.42s) /tmp/TestX123456789"}}
	for name, out := range map[string]string{
		"live-state":    BuildLiveStateWithViolationsRoot(g, "hotam-spec-self", 1000, "2026-01-10", violations, ""),
		"agent-context": strings.Join(renderAgentContextWhatNow(g, "d", violations), "\n"),
		"consumer":      renderConsumerStatus(g, violations),
		"domain-map":    pulseText(domainPulse(g, "d", &ViolationsOverride{For: g, Violations: violations})),
	} {
		if !strings.Contains(out, "test TestX FAILS.") || strings.Contains(out, "--- FAIL") {
			t.Errorf("%s must carry the first line only:\n%s", name, out)
		}
	}
}
