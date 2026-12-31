package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
)

// A command that writes checks the same code for several graphs; every package
// of the domain is compiled once per command, whatever the command.
// Not parallel: the counter belongs to the process.
func TestSyncAndLandCompileEachPackageOnce(t *testing.T) {
	if testing.Short() {
		t.Skip("syncs and lands in a real atom domain; skipped in -short")
	}
	gate.ExecuteAfreshDuring(t)
	project := filepath.Join(t.TempDir(), "project")
	if err := cmdInitProject([]string{"--today", "2026-12-25", project}); err != nil {
		t.Fatal(err)
	}
	domain := filepath.Join(project, "domains", "main")
	model, test := largeSpecPackage(0, 0)
	dir := filepath.Join(domain, "spec", "model", "p00")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"model.go": model, "model_test.go": test} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	sync := func(args ...string) string {
		t.Helper()
		var out strings.Builder
		before := gate.CompileInvocationCount()
		if err := syncDomain(append([]string{"--domain", domain, "--today", "2026-12-25"}, args...), &out, io.Discard); err != nil {
			t.Fatalf("sync-domain %v: %v\n%s", args, err, out.String())
		}
		if got := gate.CompileInvocationCount() - before; got != 1 {
			t.Errorf("sync-domain %v compiled the one package %d times", args, got)
		}
		return out.String()
	}
	_, hash, _ := strings.Cut(sync(), "diff-hash: ")
	sync("--confirm-hash", strings.TrimSpace(hash))
	if out := sync(); !strings.Contains(out, "no differences") {
		t.Errorf("a second run found differences:\n%s", out)
	}

	dir = t.TempDir()
	newcomer := func(parent, id string) string {
		t.Helper()
		if err := os.MkdirAll(filepath.Join(dir, parent), 0o755); err != nil {
			t.Fatal(err)
		}
		file := filepath.Join(dir, parent, id+".json")
		if err := os.WriteFile(file, []byte(`{"kind":"Stakeholder","id":"`+id+`","name":"Newcomer","domain":"x","why":"w"}`), 0o644); err != nil {
			t.Fatal(err)
		}
		return file
	}
	newcomer("land", "b1")
	newcomer("land", "b2")
	newcomer("apply", "d1")
	newcomer("apply", "d2")
	args := func(rest ...string) []string {
		return append([]string{"--domain", domain, "--today", "2026-12-25"}, rest...)
	}
	for _, c := range []struct {
		name string
		run  func([]string) error
		args []string
	}{
		{"land", cmdLand, args(newcomer("", "a"))},
		{"land --batch", cmdLand, args("--batch", filepath.Join(dir, "land"))},
		{"apply-proposal", cmdApplyProposal, args(newcomer("", "c"))},
		{"apply-proposal --batch", cmdApplyProposal, args("--batch", filepath.Join(dir, "apply"))},
		{"upgrade", cmdUpgrade, args()},
	} {
		before := gate.CompileInvocationCount()
		var err error
		out := captureStdout(t, func() { err = c.run(c.args) })
		if err != nil {
			t.Fatalf("%s: %v\n%s", c.name, err, out)
		}
		if got := gate.CompileInvocationCount() - before; got != 1 {
			t.Errorf("%s compiled the one package %d times", c.name, got)
		}
	}
}

// Without atoms a claim is taken from the scenario titles, which needs the runs
// before the checks do: they share them.
func TestSyncOfScenarioClaimsCompilesOnce(t *testing.T) {
	if testing.Short() {
		t.Skip("syncs a real scenario domain; skipped in -short")
	}
	gate.ExecuteAfreshDuring(t)
	fx := newClaimDeriveSyncDomainFixture(t)
	rewrite := func(name string, pairs ...string) {
		t.Helper()
		path := filepath.Join(fx.specDir, filepath.FromSlash(name))
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		text := strings.NewReplacer(pairs...).Replace(string(data))
		if text == string(data) {
			t.Fatalf("%s has nothing to replace", name)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	const first = `"spec/model/impl_test.go:TestRequireComplete_Scenario"`
	rewrite("requirements.go", first, first+`, "spec/model/impl_test.go:TestAgain", `+first)
	rewrite("model/impl_test.go", `"testing"`, "\"os\"\n\t\"testing\"", "func TestRequireComplete_Scenario(", `func ran(t *testing.T) {
	f, err := os.OpenFile(os.Getenv("HOTAM_TEST_RUNS"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(t.Name() + "\n"); err != nil {
		t.Fatal(err)
	}
}

func TestAgain(t *testing.T) {
	ran(t)
	s := hotamspec.NewScenario(t, "R-claim-derive-e2e", "One field is enough")
	s.Then("no error is returned", RequireComplete(1) == nil)
}

func TestRequireComplete_Scenario(`)
	rewrite("model/impl_test.go", `s := hotamspec.NewScenario(t, "R-claim-derive-e2e", "RequireComplete`, `ran(t)
	s := hotamspec.NewScenario(t, "R-claim-derive-e2e", "RequireComplete`)
	runs := filepath.Join(t.TempDir(), "runs")
	t.Setenv("HOTAM_TEST_RUNS", runs)
	before := gate.CompileInvocationCount()
	out, _, err := runSyncDomain(t, []string{"--domain", fx.domainDir})
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	const title = "RequireComplete rejects a zero fields count end to end"
	if !strings.Contains(out, title+" One field is enough "+title) {
		t.Errorf("the claim must join the titles in the order of verified_by:\n%s", out)
	}
	names, err := os.ReadFile(runs)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Fields(string(names)); len(got) != 2 {
		t.Errorf("each of the two tests runs once per command: %v", got)
	}
	if got := gate.CompileInvocationCount() - before; got != 1 {
		t.Errorf("compiled the one package %d times", got)
	}
}
