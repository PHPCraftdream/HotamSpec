package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWarnUnknownManifestKeys_OncePerDomain(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(`{"disciplin": "full"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	warnUnknownManifestKeys(&out, dir)
	warnUnknownManifestKeys(&out, dir)
	if got := out.String(); strings.Count(got, "disciplin") != 1 {
		t.Fatalf("want the unknown key named once, got %q", got)
	}
}
