package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

// corpusRoot holds the universality corpus: one directory per foreign domain or
// hard form of requirement (see its README.md for what each one covers).
const corpusRoot = "testdata/corpus"

// Every corpus domain teaches by example, so its cases show what went in.
func TestCorpusDomainsShowExampleInput(t *testing.T) {
	t.Parallel()
	entries, err := os.ReadDir(corpusRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		shows := false
		for name, content := range corpusSpecFiles(t, filepath.Join(corpusRoot, entry.Name(), "spec")) {
			shows = shows || strings.HasSuffix(name, "_test.go") && strings.Contains(content, "hotamspec.WithInput(")
		}
		if !shows {
			t.Errorf("corpus domain %s shows no example input (hotamspec.WithInput)", entry.Name())
		}
	}
}

// corpusCase is testdata/corpus/<domain>/corpus.json.
type corpusCase struct {
	// Covers says, in one line, which form of requirement the domain keeps
	// recordable.
	Covers string `json:"covers"`
	// Manifest is merged key by key into the scaffolded manifest.json.
	Manifest map[string]json.RawMessage `json:"manifest"`
	// Proven lists requirement IDs whose executed cases must prove them.
	Proven []string `json:"proven"`
	// Present lists globs, relative to the domain directory, that must match at
	// least one file once the domain is generated.
	Present []string `json:"present"`
}

// TestExternal_UniversalityCorpus is the guard behind "once a requirement could
// be written down, it stays writable": every domain of the corpus walks the
// whole consumer pipeline from a clean directory, in parallel —
// init-project -> its own go test -> proposals it needs before the first sync ->
// sync-domain (dry run, then --confirm-hash) -> proposals that need the synced
// requirements (conflicts, decisions) -> gen-spec --spec -> all-violations 0 ->
// its proven requirements are PROVEN -> hotam gaps finds nothing the examples
// leave out -> a plain gen-spec changes nothing -> the same project at another
// path is still clean.
//
// A new obligation or a tighter check is accepted only if this corpus stays
// green; a domain that must change to pass is a regression in universality,
// not a fixture to edit.
func TestExternal_UniversalityCorpus(t *testing.T) {
	if testing.Short() {
		t.Skip("external e2e: builds a real binary and runs go test + several hotam subprocesses per corpus domain; skipped in -short")
	}
	t.Parallel()
	entries, err := os.ReadDir(corpusRoot)
	if err != nil {
		t.Fatalf("read corpus: %v", err)
	}
	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	if len(names) == 0 {
		t.Fatal("the corpus is empty")
	}
	sort.Strings(names)
	buildSharedHotamBinary(t)
	for _, name := range names {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			runCorpusDomain(t, name)
		})
	}
}

func runCorpusDomain(t *testing.T, name string) {
	dir := filepath.Join(corpusRoot, name)
	raw, err := os.ReadFile(filepath.Join(dir, "corpus.json"))
	if err != nil {
		t.Fatalf("%s has no corpus.json: %v", name, err)
	}
	var c corpusCase
	if err := json.Unmarshal(raw, &c); err != nil {
		t.Fatalf("%s/corpus.json: %v", name, err)
	}
	if strings.TrimSpace(c.Covers) == "" {
		t.Fatalf("%s/corpus.json must say what it covers", name)
	}

	h := newForeignProject(t, name, "", corpusSpecFiles(t, filepath.Join(dir, "spec")))
	mergeCorpusManifest(t, filepath.Join(h.domain, "manifest.json"), c.Manifest)
	h.applyBatch(filepath.Join(dir, "before"))
	h.land()
	if h.applyBatch(filepath.Join(dir, "after")) {
		h.genSpec()
	}
	h.genSpec("--spec")
	if out := h.hotam(h.proj, "all-violations", "--domain", h.domain); !strings.Contains(out, "0 violations") {
		t.Fatalf("a freshly generated corpus domain must be clean:\n%s", out)
	}
	for _, id := range c.Proven {
		if out := h.hotam(h.proj, "req", "show", id, "--domain", h.domain); !strings.Contains(out, "PROVEN") {
			t.Errorf("%s must be proven by its executed cases:\n%s", id, out)
		}
	}
	for _, pattern := range c.Present {
		if matches, _ := filepath.Glob(filepath.Join(h.domain, filepath.FromSlash(pattern))); len(matches) == 0 {
			t.Errorf("nothing generated matches %s", pattern)
		}
	}

	assertNoLogicGaps(t, h)

	before := treeDigest(t, h.proj)
	h.genSpec()
	after := treeDigest(t, h.proj)
	for path, digest := range before {
		if after[path] != digest {
			t.Errorf("a plain gen-spec after --spec changed %s", path)
		}
	}
	for path := range after {
		if _, ok := before[path]; !ok {
			t.Errorf("a plain gen-spec after --spec created %s", path)
		}
	}

	relocated := filepath.Join(h.workDir, "ci", "checkout-q", name+"-project")
	copyTree(t, h.proj, relocated)
	if out, err := h.runIn(relocated, h.bin, "all-violations", "--domain", filepath.Join(relocated, "domains", name)); err != nil || !strings.Contains(out, "0 violations") {
		t.Fatalf("the same project checked out at another path must stay clean: %v\n%s", err, out)
	}
}

// applyBatch applies every proposal in dir (filename order, atomically) and
// reports whether there was anything to apply.
func (h *foreignProject) applyBatch(dir string) bool {
	h.t.Helper()
	matches, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	if len(matches) == 0 {
		return false
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		h.t.Fatal(err)
	}
	h.hotam(h.proj, "apply-proposal", "--batch", abs, "--domain", h.domain, "--today", "2026-12-14")
	return true
}

// mergeCorpusManifest sets each corpus manifest key on the scaffolded
// manifest.json, replacing a key the scaffold already wrote (atom_defaults, for
// a domain with its own stakeholders).
func mergeCorpusManifest(t *testing.T, path string, keys map[string]json.RawMessage) {
	t.Helper()
	if len(keys) == 0 {
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	manifest := map[string]json.RawMessage{}
	if err := json.Unmarshal(raw, &manifest); err != nil {
		t.Fatalf("scaffolded manifest: %v", err)
	}
	for k, v := range keys {
		manifest[k] = v
	}
	out, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(out, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

// corpusSpecFiles reads every file under specDir, keyed by its slash path
// relative to specDir (the layout newForeignProject writes into spec/).
func corpusSpecFiles(t *testing.T, specDir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(specDir, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil || entry.IsDir() {
			return walkErr
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(specDir, path)
		if err != nil {
			return err
		}
		files[filepath.ToSlash(rel)] = string(data)
		return nil
	})
	if err != nil {
		t.Fatalf("read %s: %v", specDir, err)
	}
	if len(files) == 0 {
		t.Fatalf("%s holds no spec files", specDir)
	}
	return files
}

// assertNoLogicGaps runs hotam gaps (cards and model map) over the whole domain:
// a corpus domain shows every case of its rules, so a hint on it is either
// noise in gaps or a real gap in the corpus, and both are defects. no-input is about how examples read,
// not about what they cover, and is not checked here.
func assertNoLogicGaps(t *testing.T, h *foreignProject) {
	t.Helper()
	out := h.hotam(h.proj, "gaps", "--json", "--domain", h.domain)
	var rep struct {
		Cards []struct {
			ID      string
			Problem string
			Hints   []struct{ Code, Ref, Text string }
		}
	}
	if err := json.Unmarshal([]byte(out), &rep); err != nil {
		t.Fatalf("hotam gaps --json: %v\n%s", err, out)
	}
	if len(rep.Cards) == 0 {
		t.Fatalf("hotam gaps read no atom:\n%s", out)
	}
	var model struct {
		Types []struct{ Name string }
		Hints []struct{ Code, Ref, Text string }
	}
	modelOut := h.hotam(h.proj, "gaps", "--model", "--json", "--domain", h.domain)
	if err := json.Unmarshal([]byte(modelOut), &model); err != nil {
		t.Fatalf("hotam gaps --model --json: %v\n%s", err, modelOut)
	}
	if len(model.Types) == 0 {
		t.Errorf("hotam gaps --model mapped no type:\n%s", modelOut)
	}
	for _, hint := range model.Hints {
		t.Errorf("hotam gaps --model: %s %s %s", hint.Code, hint.Ref, hint.Text)
	}
	for _, c := range rep.Cards {
		if c.Problem != "" {
			t.Errorf("hotam gaps: %s: %s", c.ID, c.Problem)
		}
		for _, hint := range c.Hints {
			if hint.Code != "no-input" {
				t.Errorf("hotam gaps: %s: %s %s %s", c.ID, hint.Code, hint.Ref, hint.Text)
			}
		}
	}
}
