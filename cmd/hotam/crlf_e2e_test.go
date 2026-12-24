package main

import (
	"bytes"
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestExternal_CRLFCheckout: a project whose every text file was turned into
// CRLF (a Windows clone with core.autocrlf=true) stays clean and accepts a land.
// parcels pins a source document by sha256; counter renders two languages.
func TestExternal_CRLFCheckout(t *testing.T) {
	if testing.Short() {
		t.Skip("external e2e: builds a real binary and runs go test + several hotam subprocesses; skipped in -short")
	}
	t.Parallel()
	buildSharedHotamBinary(t)
	for _, name := range []string{"parcels", "counter"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := filepath.Join(corpusRoot, name)
			raw, err := os.ReadFile(filepath.Join(dir, "corpus.json"))
			if err != nil {
				t.Fatal(err)
			}
			var c corpusCase
			if err := json.Unmarshal(raw, &c); err != nil {
				t.Fatal(err)
			}
			h := newForeignProject(t, name, "", corpusSpecFiles(t, filepath.Join(dir, "spec")))
			mergeCorpusManifest(t, filepath.Join(h.domain, "manifest.json"), c.Manifest)
			h.applyBatch(filepath.Join(dir, "before"))
			h.land()
			if h.applyBatch(filepath.Join(dir, "after")) {
				h.genSpec()
			}
			h.genSpec("--spec")
			h.hotam(h.proj, "evidence", "--domain", h.domain, "--write")
			h.genSpec()

			assertClean := func(stage string) {
				t.Helper()
				if out := h.hotam(h.proj, "all-violations", "--domain", h.domain); !strings.Contains(out, "0 violations") {
					t.Fatalf("%s:\n%s", stage, out)
				}
			}
			assertClean("LF checkout")
			toCRLF(t, h.proj)
			assertClean("CRLF checkout")
			// Fails on a source document that no longer matches its pin.
			h.hotam(h.proj, "evidence", "--domain", h.domain)

			proposal := filepath.Join(h.workDir, "axis.json")
			if err := os.WriteFile(proposal, []byte("{\r\n\"kind\": \"Axis\", \"slug\": \"speed-vs-care\", \"description\": \"speed against care\", \"why\": \"crlf checkout\"\r\n}\r\n"), 0o644); err != nil {
				t.Fatal(err)
			}
			h.hotam(h.proj, "land", "--domain", h.domain, "--today", "2026-12-14", proposal)
			assertClean("after land on a CRLF checkout")
		})
	}
}

// toCRLF rewrites every text file under root as git's autocrlf checkout would.
func toCRLF(t *testing.T, root string) {
	t.Helper()
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		data, err := os.ReadFile(path)
		if err != nil || bytes.IndexByte(data, 0) >= 0 {
			return err
		}
		data = bytes.ReplaceAll(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")), []byte("\n"), []byte("\r\n"))
		return os.WriteFile(path, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}
