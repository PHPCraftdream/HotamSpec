package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The domain named here does not exist, so no case can write anywhere real.
func TestCommandsRefuseExtraArgs(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	d := filepath.Join(tmp, "nope")
	on := func(args ...string) []string { return append([]string{"--domain", d}, args...) }

	cases := []struct {
		name string
		run  func([]string) error
		args []string
	}{
		{"version", cmdVersion, []string{"x"}},
		{"init", cmdInit, []string{filepath.Join(tmp, "a"), "x"}},
		{"init-project", cmdInitProject, []string{filepath.Join(tmp, "b"), "x"}},
		{"use", cmdUse, []string{"no-such-domain", "x"}},
		{"gen-spec", cmdGenSpec, on("x")},
		{"evidence", cmdEvidence, on("x")},
		{"findings list", cmdFindings, on("list", "x")},
		{"findings show", cmdFindings, on("show", "F-x", "x")},
		{"findings review", cmdFindings, on("review", "F-x", "x")},
		{"mirror show", cmdMirror, on("show", "R-x", "x")},
		{"mirror record", cmdMirror, on("record", "R-x", "x")},
		{"mirror stale", cmdMirror, on("stale", "x")},
		{"mirror todo", cmdMirror, on("todo", "x")},
		{"gaps path", cmdGaps, on("domains/foo")},
		{"vendor-recorder", cmdVendorRecorder, on("x")},
		{"vendor-ontology", cmdVendorOntology, on("x")},
		{"scaffold-registrydump", cmdScaffoldRegistrydump, on("x")},
		{"upgrade", cmdUpgrade, on("x")},
		{"what-now", cmdWhatNow, on("x")},
		{"apply-proposal", cmdApplyProposal, on("--today", "2026-07-12", "a.json", "b.json")},
		{"apply-proposal batch", cmdApplyProposal, on("--today", "2026-07-12", "--batch", tmp, "a.json")},
		{"land", cmdLand, on("--today", "2026-07-12", "a.json", "b.json")},
		{"land batch", cmdLand, on("--today", "2026-07-12", "--batch", tmp, "a.json")},
		{"gate", cmdGate, on("R-x", "x")},
		{"all-violations", cmdAllViolations, []string{"domains/foo"}},
		{"req show", cmdReq, on("show", "R-x", "x")},
		{"req list", cmdReq, on("list", "x")},
		{"req search", cmdReq, on("search", "a", "b")},
		{"req context", cmdReq, on("context", "R-x", "x")},
		{"req related", cmdReq, on("related", "R-x", "x")},
		{"brief", cmdBrief, on("R-x", "x")},
		{"due", cmdDue, on("x")},
		{"status", cmdStatus, on("x")},
		{"inspect", cmdInspect, on("x")},
		{"confront", cmdConfront, on("some text", "domains/foo")},
		{"propose requirement", cmdPropose, on("requirement", "x")},
		{"propose rejection", cmdPropose, on("rejection", "x")},
		{"propose stakeholder", cmdPropose, on("stakeholder", "x")},
		{"propose axis", cmdPropose, on("axis", "x")},
		{"propose assumption", cmdPropose, on("assumption", "x")},
		{"propose conflict", cmdPropose, on("conflict", "x")},
		{"sync-self", cmdSyncSelf, on("x")},
		{"sync-domain", cmdSyncDomain, on("x")},
	}
	for _, c := range cases {
		err := c.run(c.args)
		if err == nil || !strings.Contains(err.Error(), "unexpected argument") {
			t.Errorf("%s %q: err = %v, want an unexpected-argument refusal", c.name, c.args, err)
			continue
		}
		takesPath := c.name != "version" && c.name != "init" && c.name != "init-project" && c.name != "use"
		if takesPath && !strings.Contains(err.Error(), "--domain <path>") {
			t.Errorf("%s: no --domain hint in %v", c.name, err)
		}
	}
}

func TestCommandsRefuseBadToday(t *testing.T) {
	t.Parallel()
	tmp := t.TempDir()
	d := filepath.Join(tmp, "nope")

	cases := []struct {
		name string
		run  func([]string) error
		rest []string
	}{
		{"init", cmdInit, []string{filepath.Join(tmp, "a")}},
		{"init-project", cmdInitProject, []string{filepath.Join(tmp, "b")}},
		{"gen-spec", cmdGenSpec, nil},
		{"upgrade", cmdUpgrade, nil},
		{"what-now", cmdWhatNow, nil},
		{"apply-proposal", cmdApplyProposal, []string{"a.json"}},
		{"land", cmdLand, []string{"a.json"}},
		{"brief", cmdBrief, []string{"R-x"}},
		{"due", cmdDue, nil},
		{"status", cmdStatus, nil},
		{"mirror record", func(a []string) error { return cmdMirror(append([]string{"record", "R-x"}, a...)) }, nil},
		{"mirror accept", cmdMirrorAccept, []string{"R-x"}},
		{"propose axis", func(a []string) error { return cmdPropose(append([]string{"axis"}, a...)) }, nil},
		{"sync-self", cmdSyncSelf, nil},
		{"sync-domain", cmdSyncDomain, nil},
	}
	for _, c := range cases {
		for _, bad := range []string{"2026-02-30", "2026-13-01", "2026-7-1", "today"} {
			args := []string{"--today", bad}
			if c.name != "init" && c.name != "init-project" {
				args = append(args, "--domain", d)
			}
			err := c.run(append(args, c.rest...))
			if err == nil || !strings.Contains(err.Error(), "YYYY-MM-DD form") {
				t.Errorf("%s --today %s: err = %v, want a date refusal", c.name, bad, err)
			}
		}
	}
	if entries, err := os.ReadDir(tmp); err != nil || len(entries) != 0 {
		t.Errorf("refused commands left files behind: %v %v", entries, err)
	}
}

func TestLandRefusalsLeaveGraphUntouched(t *testing.T) {
	if testing.Short() {
		t.Skip("lands against a full domain; skipped in -short")
	}
	t.Parallel()
	domainDir := copyNonSelfHostingDomain(t)
	proposalPath := filepath.Join(t.TempDir(), "proposal.json")
	if err := os.WriteFile(proposalPath, []byte(`{"kind":"Requirement","id":"R-cli-args","claim":"a refused land writes nothing","owner":"framework-author","status":"DRAFT","why":"cli args"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(graphPathForDomain(domainDir))
	if err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"--domain", domainDir, "--today", "2026-07-12", proposalPath, "second.json"},
		{"--domain", domainDir, "--today", "2026-02-30", proposalPath},
	} {
		if err := cmdLand(args); err == nil {
			t.Errorf("land %q succeeded, want a refusal", args)
		}
		after, err := os.ReadFile(graphPathForDomain(domainDir))
		if err != nil {
			t.Fatal(err)
		}
		if string(after) != string(before) {
			t.Fatalf("land %q changed graph.json", args)
		}
	}
}

// Not parallel: t.Chdir keeps a stray file out of the package directory.
func TestRunCLIFlagValues(t *testing.T) {
	domainDir := copyNonSelfHostingDomain(t)
	cwd := t.TempDir()
	t.Chdir(cwd)

	for _, args := range [][]string{
		{"gen-spec", "--domain", domainDir, "--claude-md", "--spec"},
		{"gen-spec", "--domain", domainDir, "--claude-md"},
		{"what-now", "--domain", domainDir, "--today", "--json"},
	} {
		if code := runCLI(args); code != 2 {
			t.Errorf("runCLI(%q) = %d, want 2", args, code)
		}
	}
	if entries, err := os.ReadDir(cwd); err != nil || len(entries) != 0 {
		t.Errorf("refused commands left files behind: %v %v", entries, err)
	}
	for _, args := range [][]string{
		{"what-now", "--domain", domainDir, "--limit", "-1"},
		{"inspect", "--min-score", "-5", "--domain", domainDir},
		{"confront", "--domain", domainDir, "--json", "--", "-leading dash"},
		{"confront", "--domain", domainDir, "--file=-missing"},
	} {
		want := 0
		if args[len(args)-1] == "--file=-missing" {
			want = 1 // the value reaches the command, which finds no such file
		}
		if code := runCLI(args); code != want {
			t.Errorf("runCLI(%q) = %d, want %d", args, code, want)
		}
	}
}

func TestIsFlagToken(t *testing.T) {
	t.Parallel()
	for token, want := range map[string]bool{
		"--spec": true, "-h": true, "--flag=-value": true,
		"-": false, "-5": false, "-.5": false, "- list item": false, "value": false,
	} {
		if got := isFlagToken(token); got != want {
			t.Errorf("isFlagToken(%q) = %v, want %v", token, got, want)
		}
	}
	if err := checkFlagValues([]string{"--why", "- list item", "--json"}); err != nil {
		t.Errorf("a text value starting with a dash is refused: %v", err)
	}
}
