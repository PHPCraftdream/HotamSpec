package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/paths"
)

// Both tests pin review finding P3-13: the COMPARATIVE renders inside the
// freshness checks (check_domain_claude_md_current, check_agent_context_md_current,
// check_language_outputs_current) must consume the publication-flavored
// violation snapshot (invariants.PublicationViolationsFromPhaseOne) — the same
// flavor genSpec writes its projections from — not the unfiltered phase-1
// priorViolations. With the fix, tampering an unrelated on-disk projection
// (REPO-MAP.md) reports ONLY
// check_gen_docs_current: no projection check claims a file is
// stale when a re-run would rewrite it byte-identically.

// tamperRepoMap leaves one projection stale and every other byte intact.
func tamperRepoMap(t *testing.T, domainDir string) {
	t.Helper()
	path := filepath.Join(domainDir, "docs", "gen", "REPO-MAP.md")
	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(content, "edited\n"...), 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestClaudeMDCurrent_UsesPublicationFlavor_ComparativeRender pins P3-13 for
// the crystal check: after a clean genSpec, tampering ONLY REPO-MAP.md
// must produce exactly ONE check_gen_docs_current
// violation and ZERO check_domain_claude_md_current /
// check_agent_context_md_current violations, because both projection checks
// render their fresh comparison from the publication flavor that omits the
// stale REPO-MAP.md signal — and a re-run therefore rewrites the tree
// byte-identically.
func TestClaudeMDCurrent_UsesPublicationFlavor_ComparativeRender(t *testing.T) {
	projectRoot, domainDir := initDomainUnderRoot(t, "p3-13-flavor", "2026-10-05")
	manifestPath := filepath.Join(domainDir, "manifest.json")
	manifest := `{"self_hosting":false,"gen_profile":"full","parent":null,"orientation_faq":[{"question":"project identity","keywords":["p3-13-flavor"]}]}` + "\n"
	if err := os.WriteFile(manifestPath, []byte(manifest), 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	graphPath := filepath.Join(domainDir, "graph.json")
	graph, err := loader.LoadGraph(graphPath)
	if err != nil {
		t.Fatalf("load graph.json: %v", err)
	}
	graph.Stakeholders = append(graph.Stakeholders, ontology.Stakeholder{ID: "st-ops", Name: "Ops", Domain: "p3-13-flavor", DeclOrder: 1})
	if err := loader.WriteGraph(graphPath, graph); err != nil {
		t.Fatalf("write graph.json: %v", err)
	}
	crystalPath := filepath.Join(projectRoot, "CLAUDE.md")
	if err := os.WriteFile(filepath.Join(projectRoot, paths.MarkerFilename), nil, 0o644); err != nil {
		t.Fatalf("write project marker: %v", err)
	}
	if _, _, err := genSpec(domainDir, crystalPath, "2026-10-05", "full", false); err != nil {
		t.Fatalf("warm-up genSpec: %v", err)
	}

	tamperRepoMap(t, domainDir)

	violations, err := allViolationsIn(nil, domainDir, "2026-10-05")
	if err != nil {
		t.Fatalf("allViolationsIn: %v", err)
	}
	stale := 0
	for _, v := range violations {
		switch v.Check {
		case "check_gen_docs_current":
			stale++
		case "check_domain_claude_md_current", "check_agent_context_md_current":
			t.Errorf("hand-edited REPO-MAP.md must not flag %s (P3-13: comparative render must use the publication flavor): %s", v.Check, v.Message)
		default:
			t.Errorf("unexpected violation from the edited REPO-MAP.md: [%s] %s: %s", v.Check, v.ID, v.Message)
		}
	}
	if stale != 1 {
		t.Fatalf("want exactly 1 check_gen_docs_current violation, got %d", stale)
	}

	// One genSpec pass repairs it; the tree is then stable.
	if _, _, err := genSpec(domainDir, crystalPath, "2026-10-05", "full", false); err != nil {
		t.Fatalf("repair genSpec: %v", err)
	}
	violations, err = allViolationsIn(nil, domainDir, "2026-10-05")
	if err != nil {
		t.Fatalf("allViolationsIn after repair: %v", err)
	}
	for _, v := range violations {
		t.Errorf("violation survived repair genSpec: [%s] %s: %s", v.Check, v.ID, v.Message)
	}
	before, err := snapshotGeneratedTree(t, projectRoot, domainDir, crystalPath)
	if err != nil {
		t.Fatalf("snapshot before: %v", err)
	}
	if _, _, err := genSpec(domainDir, crystalPath, "2026-10-05", "full", false); err != nil {
		t.Fatalf("second genSpec: %v", err)
	}
	after, err := snapshotGeneratedTree(t, projectRoot, domainDir, crystalPath)
	if err != nil {
		t.Fatalf("snapshot after: %v", err)
	}
	if len(before) != len(after) {
		t.Fatalf("generated tree size changed between identical runs: %d != %d", len(before), len(after))
	}
	for path, hash := range before {
		if afterHash, ok := after[path]; !ok || hash != afterHash {
			t.Errorf("file changed between identical genSpec runs: %s", path)
		}
	}
}
