package main

import (
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
)

// A sync checks the same code for several graphs; every package of the domain
// is compiled once per command, both in the dry run and in the write.
// Not parallel: the counter belongs to the process.
func TestSyncDomainCompilesEachPackageOnce(t *testing.T) {
	if testing.Short() {
		t.Skip("syncs a real atom domain; skipped in -short")
	}
	gate.ExecuteAfreshDuring(t)
	project := filepath.Join(t.TempDir(), "project")
	if err := cmdInitProject([]string{project, "--today", "2026-12-25"}); err != nil {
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
}
