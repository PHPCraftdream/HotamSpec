package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	hotamspec "github.com/PHPCraftdream/HotamSpec/internal/recorder/canon"
)

// declareUndecomposedClause gives a fixture domain an analyst's task as a
// specification source with one clause and no atom linked to it: the honest
// state while the task is being implemented, which check_conformance_audit
// reports as clause_missing_decomposition.
func declareUndecomposedClause(t *testing.T, domainDir string) {
	t.Helper()
	task := []byte("Задача аналитика: доставка бесплатная для заказов от 50 долларов.\n")
	if err := os.MkdirAll(filepath.Join(domainDir, "sources"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(domainDir, "sources", "task.md"), task, 0o644); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(task)
	mp := filepath.Join(domainDir, "manifest.json")
	data, err := os.ReadFile(mp)
	if err != nil {
		t.Fatal(err)
	}
	var manifest map[string]any
	if err := json.Unmarshal(data, &manifest); err != nil {
		t.Fatal(err)
	}
	manifest["specification_sources"] = []any{map[string]any{
		"id": "task", "path": "sources/task.md", "version": "2026-12-15", "sha256": hex.EncodeToString(sum[:]),
	}}
	conformance, _ := manifest["conformance"].(map[string]any)
	if conformance == nil {
		conformance = map[string]any{}
	}
	conformance["clauses"] = []any{map[string]any{
		"id": "free-shipping", "strength": "MUST",
		"source_links": []any{map[string]any{"source_id": "task", "anchor": "L1"}},
	}}
	manifest["conformance"] = conformance
	out, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mp, out, 0o644); err != nil {
		t.Fatal(err)
	}
}

// TestCmdLand_CarriesDebtItDidNotIntroduce proves that a write lands over a
// violation the domain already had before it — here an analyst's clause not yet
// decomposed into an atom — and reports it as carried over, instead of rolling
// back progress that the clause did not depend on.
func TestCmdLand_CarriesDebtItDidNotIntroduce(t *testing.T) {
	if testing.Short() {
		t.Skip("land runs the domain's full all-violations and genSpec; skipped in -short")
	}
	s := hotamspec.NewScenario(t, "R-write-carries-debt-it-did-not-introduce", "A write is not refused for a debt the domain already had")
	s.In("ru", "Запись не отвергают из-за долга, который уже был в домене")
	domainDir := copyNonSelfHostingDomain(t)
	declareUndecomposedClause(t, domainDir)
	s.Given("a domain with one open violation: a clause of the source that no rule covers yet")
	s.In("ru", "домен с одним открытым нарушением: пункт источника, который пока не раскрывает ни одно правило")

	proposalPath := filepath.Join(t.TempDir(), "proposal.json")
	if err := os.WriteFile(proposalPath, []byte(`{
		"kind": "Requirement",
		"id": "R-land-over-debt",
		"claim": "a land over existing debt lands and names the debt",
		"owner": "framework-author",
		"status": "DRAFT",
		"why": "the analyst's open clause is not this proposal's business"
	}`), 0o644); err != nil {
		t.Fatal(err)
	}
	out := captureStdout(t, func() {
		if err := cmdLand([]string{"--domain", domainDir, "--today", "2026-12-15", proposalPath}); err != nil {
			t.Fatalf("land over pre-existing debt must land, got: %v", err)
		}
	})
	s.When("an unrelated proposal is landed")
	s.In("ru", "через land проводят предложение, которое с ним не связано")
	s.Then("the old violation is listed as carried over", strings.Contains(out, "[carried] [check_conformance_audit] clause_missing_decomposition:free-shipping"))
	s.In("ru", "прежнее нарушение перечислено как перенесённое")
	if !strings.Contains(out, "[carried] [check_conformance_audit] clause_missing_decomposition:free-shipping") ||
		!strings.Contains(out, "1 violation(s) carried over from before this write") {
		t.Fatalf("land must name the debt it carried over, got:\n%s", out)
	}
	graph, err := os.ReadFile(graphPathForDomain(domainDir))
	if err != nil || !strings.Contains(string(graph), "R-land-over-debt") {
		t.Fatalf("the proposal must stay landed (err=%v)", err)
	}
	s.Then("the proposal stays in the graph", strings.Contains(string(graph), "R-land-over-debt"))
	s.In("ru", "предложение остаётся в графе")
}

// TestSplitCarried proves the split itself: a violation keyed in the baseline
// is carried, any other one is introduced, and a nil baseline carries nothing.
func TestSplitCarried(t *testing.T) {
	old := invariants.Violation{Check: "check_a", ID: "x", Message: "old"}
	fresh := invariants.Violation{Check: "check_a", ID: "y", Message: "new"}
	base, err := invariants.NewBaseline([]invariants.Violation{old})
	if err != nil {
		t.Fatal(err)
	}
	introduced, carried := splitCarried([]invariants.Violation{old, fresh}, base)
	if len(introduced) != 1 || introduced[0].ID != "y" || len(carried) != 1 || carried[0].ID != "x" {
		t.Fatalf("introduced=%v carried=%v", introduced, carried)
	}
	if introduced, carried = splitCarried([]invariants.Violation{old}, nil); len(introduced) != 1 || len(carried) != 0 {
		t.Fatalf("a nil baseline must carry nothing: introduced=%v carried=%v", introduced, carried)
	}
	second := invariants.Violation{Check: "check_a", ID: "x", Message: "broke elsewhere"}
	if introduced, _ = splitCarried([]invariants.Violation{second}, base); len(introduced) != 1 {
		t.Fatalf("a new violation under an old key must not be carried: %v", introduced)
	}
	if got := landedTail(nil); got != "0 violations" {
		t.Fatalf("clean tail = %q", got)
	}
}
