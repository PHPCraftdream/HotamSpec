package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func syncedViolations(t *testing.T, domainDir string) []string {
	t.Helper()
	all, err := allViolations(domainDir)
	if err != nil {
		t.Fatalf("allViolations: %v", err)
	}
	var out []string
	for _, v := range all {
		if v.Check == "check_domain_requirements_match_registry" {
			out = append(out, v.ID+": "+v.Message)
		}
	}
	return out
}

func newCodeAuthorityFixture(t *testing.T) *syncDomainFixture {
	t.Helper()
	fx := newSyncDomainFixture(t)
	manifest := `{"self_hosting":false,"parent":null,"requirements_authority":"code"}` + "\n"
	if err := os.WriteFile(filepath.Join(fx.domainDir, "manifest.json"), []byte(manifest), 0o644); err != nil {
		t.Fatalf("write manifest: %v", err)
	}
	return fx
}

func syncFixture(t *testing.T, fx *syncDomainFixture) {
	t.Helper()
	dry, _, err := runSyncDomain(t, []string{"--domain", fx.domainDir})
	if err != nil {
		t.Fatalf("dry-run: %v\n%s", err, dry)
	}
	out, _, err := runSyncDomain(t, []string{"--domain", fx.domainDir, "--today", "2026-07-26", "--confirm-hash", extractDiffHash(t, dry)})
	if err != nil {
		t.Fatalf("confirm: %v\n%s", err, out)
	}
}

// A requirement that exists only in code must not leave the graph "clean".
func TestAllViolations_CodeRequirementNotSynced(t *testing.T) {
	if testing.Short() {
		t.Skip("spawns a real `go run` subprocess; skipped in -short")
	}
	t.Parallel()
	fx := newCodeAuthorityFixture(t)

	got := syncedViolations(t, fx.domainDir)
	if len(got) != 1 || !strings.HasPrefix(got[0], "R-fixture-one: ") || !strings.Contains(got[0], "hotam sync-domain") {
		t.Fatalf("unsynced requirement: want one violation naming `hotam sync-domain`, got %q", got)
	}

	syncFixture(t, fx)
	if got := syncedViolations(t, fx.domainDir); len(got) != 0 {
		t.Fatalf("after sync-domain: want none, got %q", got)
	}

	fx.rewriteRequirementWhy(t, "a different reason")
	got = syncedViolations(t, fx.domainDir)
	if len(got) != 1 || !strings.Contains(got[0], "Why") {
		t.Fatalf("edited requirement: want one violation naming the field, got %q", got)
	}
}

func TestAllViolations_CodeDomainThatDoesNotCompileIsNotClean(t *testing.T) {
	if testing.Short() {
		t.Skip("spawns a real `go run` subprocess; skipped in -short")
	}
	t.Parallel()
	fx := newCodeAuthorityFixture(t)
	if err := os.WriteFile(filepath.Join(fx.specDir, "requirements.go"), []byte("package spec\n\nnot go {{{\n"), 0o644); err != nil {
		t.Fatalf("corrupt requirements.go: %v", err)
	}
	got := syncedViolations(t, fx.domainDir)
	if len(got) != 1 || !strings.Contains(got[0], "cannot read the requirements") {
		t.Fatalf("want one explicit read failure, got %q", got)
	}
}

// Without requirements_authority "code" the domain's code is not run.
func TestAllViolations_NonCodeDomainIgnoresSpec(t *testing.T) {
	t.Parallel()
	fx := newSyncDomainFixture(t)
	if err := os.WriteFile(filepath.Join(fx.specDir, "requirements.go"), []byte("not go {{{\n"), 0o644); err != nil {
		t.Fatalf("corrupt requirements.go: %v", err)
	}
	if got := syncedViolations(t, fx.domainDir); len(got) != 0 {
		t.Fatalf("non-code domain: want none, got %q", got)
	}
}
