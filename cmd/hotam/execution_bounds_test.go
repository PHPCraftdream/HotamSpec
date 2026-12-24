package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Text mode used to run every verified_by test a second time for an advisory
// list that a top-level command can never fill.
func TestAllViolationsTextRunsTestsAsOftenAsJSON(t *testing.T) {
	if testing.Short() {
		t.Skip("builds/spawns real binaries; skipped in -short")
	}
	t.Parallel()

	binPath := buildSharedHotamBinary(t)
	workDir := t.TempDir()
	env := filteredEnv(t, "HOTAM_SPEC_PROJECT_ROOT", "HOTAM_SPEC_DOMAINS_ROOT", "HOTAM_VERIFIED_BY_EXEC_GUARD")
	domainDir, _ := killswitchFixtureDomain(t, binPath, workDir, env)

	const counting = `package model

import (
	"os"
	"testing"
)

func TestNewRisk_RejectsMissingOwner(t *testing.T) {
	f, err := os.OpenFile(os.Getenv("HOTAM_TEST_RUNLOG"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
	if err == nil {
		f.WriteString("run\n")
		f.Close()
	}
	if _, err := NewRisk(""); err == nil {
		t.Fatal("expected error for missing owner")
	}
}
`
	if err := os.WriteFile(filepath.Join(domainDir, "spec", "model", "risk_test.go"), []byte(counting), 0o644); err != nil {
		t.Fatal(err)
	}
	runs := func(log string, flags ...string) int {
		path := filepath.Join(workDir, log)
		cmd := exec.Command(binPath, append([]string{"all-violations", "--domain", domainDir}, flags...)...)
		cmd.Dir = workDir
		cmd.Env = append(append([]string{}, env...), "HOTAM_TEST_RUNLOG="+path)
		out, _ := cmd.CombinedOutput()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("test never ran: %v\n%s", err, out)
		}
		return strings.Count(string(data), "run\n")
	}
	if asJSON, text := runs("json.log", "--json"), runs("text.log"); text != asJSON {
		t.Fatalf("text mode ran the test %d times, --json %d", text, asJSON)
	}
}

func TestFindingsSayWhetherTheReportIsCurrent(t *testing.T) {
	domainDir := filepath.Join(t.TempDir(), "d")
	if err := cmdInit([]string{"--name", "d", domainDir}); err != nil {
		t.Fatal(err)
	}
	captureFindingsStdout(t, func() error {
		return cmdEvidence([]string{"--domain", domainDir, "--json", "--write"})
	})
	status := func(want string) {
		t.Helper()
		out := captureFindingsStdout(t, func() error { return cmdFindingsList([]string{"--domain", domainDir}) })
		if !strings.Contains(out, "Evidence report status: "+want) {
			t.Fatalf("want status %q, got:\n%s", want, out)
		}
	}
	status("current")

	reviews := filepath.Join(domainDir, "docs", "reviews", "finding-reviews.json")
	if err := writeFileMkdir(reviews, []byte(`{"schema_version":1,"reviews":[]}`)); err != nil {
		t.Fatal(err)
	}
	status("current") // a human note is not an input

	if err := writeFileMkdir(filepath.Join(domainDir, "spec", "model", "a.go"), []byte("package model\n")); err != nil {
		t.Fatal(err)
	}
	status("stale")

	report := filepath.Join(domainDir, "docs", "gen", "evidence.json")
	if err := os.WriteFile(report, []byte(`{"schema_version":2,"requirements":[],"findings":[],"sources":[]}`), 0o644); err != nil {
		t.Fatal(err)
	}
	status("unknown")
}
