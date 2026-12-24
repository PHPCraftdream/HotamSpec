package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeBrokenManifest(t *testing.T, domainDir string) string {
	t.Helper()
	if err := os.MkdirAll(domainDir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(domainDir, "manifest.json")
	if err := os.WriteFile(path, []byte(`{"profile":"atmos"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func wantManifestError(t *testing.T, err error) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), "manifest.json") {
		t.Fatalf("error = %v, want a manifest.json diagnostic", err)
	}
}

func TestGenSpec_MissingGraphBrokenManifestRefuses(t *testing.T) {
	t.Parallel()
	domainDir := filepath.Join(t.TempDir(), "domains", "broken")
	writeBrokenManifest(t, domainDir)
	_, _, err := genSpec(domainDir, "", "2026-07-12", "", false)
	wantManifestError(t, err)
}

func TestGenSpec_BrokenSiblingManifestRefuses(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	domainDir := filepath.Join(root, "domains", "healthy")
	if _, err := initDomain(domainDir, "healthy", "2026-07-12"); err != nil {
		t.Fatal(err)
	}
	writeBrokenManifest(t, filepath.Join(root, "domains", "sibling"))
	_, _, err := genSpec(domainDir, "", "2026-07-12", "", false)
	wantManifestError(t, err)
}

func TestInitDomain_KeepsBrokenManifest(t *testing.T) {
	t.Parallel()
	domainDir := filepath.Join(t.TempDir(), "domains", "broken")
	path := writeBrokenManifest(t, domainDir)
	_, err := initDomain(domainDir, "broken", "2026-07-12")
	wantManifestError(t, err)
	if got, readErr := os.ReadFile(path); readErr != nil || string(got) != `{"profile":"atmos"}` {
		t.Fatalf("manifest.json changed: %q, %v", got, readErr)
	}
}
