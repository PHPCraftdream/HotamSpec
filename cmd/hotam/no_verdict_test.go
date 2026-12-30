package main

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

const allowSrc = "package model\n\nfunc Allow(n int) bool { return n > 0 }\n"

// allowTestSrc writes into its own module whenever PATTERN matches a file that
// holds WORD.
const allowTestSrc = `package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAllow(t *testing.T) {
	files, _ := filepath.Glob("PATTERN")
	for _, file := range files {
		if data, _ := os.ReadFile(file); strings.Contains(string(data), "WORD") {
			f, err := os.OpenFile("runs.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
			if err != nil {
				t.Fatal(err)
			}
			f.WriteString("run\n")
			f.Close()
			break
		}
	}
	if !Allow(1) || Allow(0) {
		t.Fatal("only a positive number is allowed")
	}
}
`

// The report upgrade ends with is about the documents it wrote, not the ones it
// found: the linked test reads them, and nothing in its module changes.
func TestUpgradeReportsWhatItWrote(t *testing.T) {
	for name, pass := range map[string]string{"starts to fail": "== 0", "starts to pass": "> 0"} {
		fx, _ := restlessDomain(t, "allow.go", "no such word")
		if _, _, err := genSpec(fx.domainDir, "", "2026-07-26", "", false); err != nil {
			t.Fatal(err)
		}
		test := strings.NewReplacer("PASS", pass).Replace(`package model

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAllow(t *testing.T) {
	named := 0
	files, _ := filepath.Glob("../../docs/gen/*.md")
	for _, file := range files {
		data, _ := os.ReadFile(file)
		named += strings.Count(string(data), "R-newcomer")
	}
	if ok := named PASS; !ok || !Allow(1) {
		t.Fatalf("the documents name it %d times", named)
	}
}
`)
		if err := os.WriteFile(filepath.Join(fx.specDir, "model", "allow_test.go"), []byte(test), 0o644); err != nil {
			t.Fatal(err)
		}
		g, err := loader.LoadGraph(fx.graphPath)
		if err != nil {
			t.Fatal(err)
		}
		g.Requirements = append(g.Requirements, ontology.Requirement{
			ID: "R-newcomer", Claim: "a requirement the documents do not show yet", Owner: "fixture-owner", Why: "upgrade writes it into them",
			Status: ontology.StatusDRAFT, Enforcement: ontology.EnforcementPROSE, Enforceability: ontology.EnforceabilityENFORCEABLE,
		})
		if err := loader.WriteGraph(fx.graphPath, g); err != nil {
			t.Fatal(err)
		}
		out := captureStdout(t, func() { err = cmdUpgrade([]string{"--domain", fx.domainDir, "--today", "2026-07-26"}) })
		if err != nil {
			t.Fatal(err)
		}
		fresh, err := allViolationsIn(nil, fx.domainDir, "2026-07-26")
		if err != nil {
			t.Fatal(err)
		}
		const check = "check_verified_by_test_passes"
		fails := slices.ContainsFunc(fresh, func(v invariants.Violation) bool { return v.Check == check })
		if fails != (name == "starts to fail") || fails != strings.Contains(out, "["+check+"]") {
			t.Errorf("%s: a fresh check fails=%t, upgrade said:\n%s", name, fails, out)
		}
	}
}

// restlessDomain has one requirement proven by TestAllow and its documents
// written. Its digest leaves out the file the test writes and the write lock.
func restlessDomain(t *testing.T, pattern, word string) (fx *syncDomainFixture, digest func() map[string]string) {
	t.Helper()
	if testing.Short() {
		t.Skip("compiles and runs a fixture module; skipped in -short")
	}
	gate.ExecuteAfreshDuring(t) // what the test reads is not an input of its module
	fx = newSyncDomainFixture(t)
	model := filepath.Join(fx.specDir, "model")
	if err := os.MkdirAll(model, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{
		"allow.go":      allowSrc,
		"allow_test.go": strings.NewReplacer("PATTERN", pattern, "WORD", word).Replace(allowTestSrc),
	} {
		if err := os.WriteFile(filepath.Join(model, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	g, err := loader.LoadGraph(fx.graphPath)
	if err != nil {
		t.Fatal(err)
	}
	g.Requirements = append(g.Requirements, ontology.Requirement{
		ID: "R-allow", Claim: "only a positive number is allowed", Owner: "fixture-owner", Why: "a rule with a test",
		Status: ontology.StatusSETTLED, Enforcement: ontology.EnforcementPROSE, Enforceability: ontology.EnforceabilityENFORCEABLE,
		ImplementedBy: []string{"spec/model/allow.go:Allow"}, VerifiedBy: []string{"spec/model/allow_test.go:TestAllow"},
	})
	if err := loader.WriteGraph(fx.graphPath, g); err != nil {
		t.Fatal(err)
	}
	return fx, func() map[string]string {
		files := treeDigest(t, fx.root)
		maps.DeleteFunc(files, func(name, _ string) bool {
			return filepath.Base(name) == "runs.txt" || strings.HasPrefix(name, ".hotam-lock/")
		})
		return files
	}
}

// The checks reach no verdict before the sync nor after it. That is no old debt:
// the preview says so and the write is refused.
func TestSyncWithoutAVerdictIsRefused(t *testing.T) {
	fx, digest := restlessDomain(t, "allow.go", "Allow")
	before := digest()
	preview, _, err := runSyncDomain(t, []string{"--domain", fx.domainDir})
	if err != nil || !strings.Contains(preview, "[8 pre/post-violations] BLOCKED: the graph before the sync: the checks reached no verdict") {
		t.Fatalf("the preview must show that nothing was judged: %v\n%s", err, preview)
	}
	out, _, err := runSyncDomain(t, []string{"--domain", fx.domainDir, "--today", "2026-07-26", "--confirm-hash", extractDiffHash(t, preview)})
	if err == nil || !strings.Contains(err.Error(), "reached no verdict") {
		t.Errorf("error = %v, want a refusal\n%s", err, out)
	}
	if after := digest(); !maps.Equal(after, before) {
		t.Errorf("a refused sync changed the project:\nbefore %v\nafter  %v", before, after)
	}
}

// The same for a sync: its last check runs the tests again, though their module
// did not change since the first one.
func TestSyncWithoutAVerdictAfterwardsIsRolledBack(t *testing.T) {
	fx, digest := restlessDomain(t, "../../docs/gen/*.md", "R-fixture-one")
	if _, _, err := genSpec(fx.domainDir, "", "2026-07-26", "", true); err != nil {
		t.Fatal(err)
	}
	before := digest()
	preview, _, err := runSyncDomain(t, []string{"--domain", fx.domainDir})
	if err != nil {
		t.Fatal(err)
	}
	out, _, err := runSyncDomain(t, []string{"--domain", fx.domainDir, "--today", "2026-07-26", "--confirm-hash", extractDiffHash(t, preview)})
	if err == nil || !strings.Contains(err.Error(), "reached no verdict") || !strings.Contains(out, "1 added") {
		t.Errorf("error = %v, want a rollback after the graph was written\n%s", err, out)
	}
	if after := digest(); !maps.Equal(after, before) {
		t.Errorf("the rollback left a difference:\nbefore %v\nafter  %v", before, after)
	}
}

// The code starts to change only once the documents name the new requirement:
// the graph is written by then, so everything goes back.
func TestLandWithoutAVerdictAfterwardsIsRolledBack(t *testing.T) {
	fx, digest := restlessDomain(t, "../../docs/gen/*.md", "R-landed")
	if _, _, err := genSpec(fx.domainDir, "", "2026-07-26", "", false); err != nil {
		t.Fatal(err)
	}
	before := digest()
	file := filepath.Join(t.TempDir(), "proposal.json")
	if err := os.WriteFile(file, []byte(`{"kind": "Requirement", "id": "R-landed", "claim": "a new claim lands", "owner": "fixture-owner", "status": "DRAFT", "why": "it has nothing to do with the test"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var err error
	out := captureStdout(t, func() {
		err = cmdLand([]string{"--domain", fx.domainDir, "--today", "2026-07-26", file})
	})
	if err == nil || !strings.Contains(err.Error(), "reached no verdict") || !strings.Contains(out, "applied Requirement R-landed") {
		t.Errorf("error = %v, want a rollback after the graph was written\n%s", err, out)
	}
	if after := digest(); !maps.Equal(after, before) {
		t.Errorf("the rollback left a difference:\nbefore %v\nafter  %v", before, after)
	}
}
