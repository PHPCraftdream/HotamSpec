package main

import (
	"encoding/json"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	ontologyvendor "github.com/PHPCraftdream/HotamSpec/internal/ontology/vendor"
)

// git carries no empty directory: a project cloned before its first model is as
// clean as the one it was cloned from.
func TestInitProject_SurvivesACloneBeforeItsFirstModel(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	if _, err := initProject(dir, "main", "2026-07-14", false, true, "owner"); err != nil {
		t.Fatal(err)
	}
	domainDir := filepath.Join(dir, "domains", "main")
	if err := os.Remove(filepath.Join(domainDir, "spec", "model")); err != nil {
		t.Fatalf("the model directory is not empty: %v", err)
	}
	violations, err := allViolationsIn(nil, domainDir, "2026-07-14")
	if err != nil || len(violations) != 0 {
		t.Errorf("after the clone: %v, %v", violations, err)
	}
}

// The owner's id goes into JSON and Go as it was typed, or is refused before any write.
func TestInitProject_NamesAreWrittenAsTyped(t *testing.T) {
	t.Parallel()
	for _, owner := range []string{`team\north`, `the "A" team`, "команда", "a b"} {
		dir := t.TempDir()
		if _, err := initProject(dir, "main", "2026-07-14", false, true, owner); err != nil {
			t.Errorf("%q: %v", owner, err)
			continue
		}
		spec := filepath.Join(dir, "domains", "main", "spec", "stakeholders.go")
		if _, err := parser.ParseFile(token.NewFileSet(), spec, nil, 0); err != nil {
			t.Errorf("%q: %v", owner, err)
		}
		quoted, _ := json.Marshal(owner)
		if source := mustReadFile(t, spec); !strings.Contains(source, "MustRegister("+string(quoted)) {
			t.Errorf("%q in the registry:\n%s", owner, source)
		}
		m, err := loader.LoadManifest(filepath.Join(dir, "domains", "main", "manifest.json"))
		if err != nil || m.AtomDefaults.Owner != owner {
			t.Errorf("%q in the manifest: %+v, %v", owner, m, err)
		}
	}
	for _, names := range [][2]string{{"main", ""}, {"main", " a"}, {"main", "a\nb"}, {"../x", "a"}, {"a/b", "a"}, {"a b", "a"}, {".", "a"}, {"-", "a"}} {
		dir := t.TempDir()
		if _, err := initProject(dir, names[0], "2026-07-14", false, true, names[1]); err == nil {
			t.Errorf("domain %q, owner %q must be refused", names[0], names[1])
		}
		if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
			t.Errorf("domain %q, owner %q: something was written: %v", names[0], names[1], entries)
		}
	}
}

// No flag changes which documents a consumer gets.
func TestInitProject_EveryFlagKeepsTheConsumerProfile(t *testing.T) {
	t.Parallel()
	for _, provenance := range []bool{false, true} {
		for _, full := range []bool{false, true} {
			dir := t.TempDir()
			if _, err := initProject(dir, "main", "2026-07-14", provenance, full, "owner"); err != nil {
				t.Fatal(err)
			}
			graph := graphPathForDomain(filepath.Join(dir, "domains", "main"))
			if got := loader.ResolveGenProfile(graph); got != loader.GenProfileConsumer {
				t.Errorf("provenance %v, discipline %v: profile %q", provenance, full, got)
			}
			if got := loader.ResolveRequireProvenance(graph); got != provenance {
				t.Errorf("provenance %v, discipline %v: provenance %v", provenance, full, got)
			}
			if _, err := os.Stat(filepath.Join(dir, "framework")); !os.IsNotExist(err) {
				t.Errorf("provenance %v, discipline %v: pages of the engine in a consumer's project", provenance, full)
			}
		}
	}
}

func TestDeclaresStakeholdersReadsDeclarations(t *testing.T) {
	t.Parallel()
	const head = "package spec\n\n"
	for name, c := range map[string]struct {
		files map[string]string
		want  bool
		fails bool
	}{
		"the usual form":       {map[string]string{"s.go": head + "var Stakeholders = o.New[o.Stakeholder]()\n"}, true, false},
		"typed, with an alias": {map[string]string{"s.go": head + "import o \"x/hotamontology\"\n\nvar Stakeholders *o.Registry[o.Stakeholder] = o.New[o.Stakeholder]()\n"}, true, false},
		"in a block":           {map[string]string{"s.go": head + "var (\n\tA = 1\n\tB, Stakeholders = 2, 3\n)\n"}, true, false},
		"a local assignment":   {map[string]string{"s.go": head + "func f() {\n\tvar Stakeholders int\n\tStakeholders = 1\n\t_ = Stakeholders\n}\n"}, false, false},
		"in a comment":         {map[string]string{"s.go": head + "/*\nvar Stakeholders = 1\n*/\n"}, false, false},
		"in a test":            {map[string]string{"s_test.go": head + "var Stakeholders = 1\n"}, false, false},
		"in a file left out":   {map[string]string{"s.go": "//go:build never\n\n" + head + "var Stakeholders = 1\n"}, false, false},
		"none":                 {map[string]string{"s.go": head}, false, false},
		"a broken file":        {map[string]string{"s.go": head + "var Stakeholders = (\n"}, false, true},
	} {
		dir := t.TempDir()
		for file, text := range c.files {
			if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		if got, err := declaresStakeholders(dir); got != c.want || (err != nil) != c.fails {
			t.Errorf("%s: %v, %v", name, got, err)
		}
	}
}

// A merge lost one file of the mirror: the upgrade mends it, whichever it is.
func TestUpgrade_MendsAnIncompleteOntology(t *testing.T) {
	t.Parallel()
	domainDir, _, _ := upgradeFixture(t, "up-partial")
	mirror := filepath.Join(domainDir, "spec", "hotamontology")
	for _, lost := range []string{"requirement.go", "registry.go"} {
		if err := os.Remove(filepath.Join(mirror, lost)); err != nil {
			t.Fatal(err)
		}
		lines, err := runUpgradeSteps(nil, domainDir, resolveClaudeMDPath(domainDir, ""), "2026-10-05")
		if err != nil || !strings.Contains(strings.Join(lines, "\n"), "refreshed: spec/hotamontology/") {
			t.Errorf("without %s: %v\n%s", lost, err, strings.Join(lines, "\n"))
		}
	}
	for name, source := range map[string]string{"requirement.go": ontologyvendor.RequirementSource(), "registry.go": ontologyvendor.RegistrySource(), "stakeholder.go": ontologyvendor.StakeholderSource()} {
		if mustReadFile(t, filepath.Join(mirror, name)) != source {
			t.Errorf("%s is not what the engine vendors", name)
		}
	}
	if err := os.Remove(filepath.Join(mirror, "registry.go")); err != nil {
		t.Fatal(err)
	}
	if _, err := scaffoldRegistrydump(domainDir); err == nil || !strings.Contains(err.Error(), "registry.go") {
		t.Errorf("a bridge to a mirror without registry.go: %v", err)
	}
}

var contractFile = regexp.MustCompile("(?s)<!-- contract:file (\\S+) -->\n```[a-z]*\n(.*?)\n```")

// The files of docs/AUTHORED-SPEC-CONTRACT.md §11 are a working domain.
func TestSyncReadsTheRegistryOfTheContract(t *testing.T) {
	if testing.Short() {
		t.Skip("compiles the documented registry; skipped in -short")
	}
	t.Parallel()
	_, domainDir := initDomainUnderRoot(t, "shop", "2026-01-01")
	files := contractFile.FindAllStringSubmatch(strings.ReplaceAll(mustReadFile(t, filepath.Join("..", "..", "docs", "AUTHORED-SPEC-CONTRACT.md")), "\r\n", "\n"), -1)
	if len(files) != 3 {
		t.Fatalf("the contract shows %d files", len(files))
	}
	for _, file := range files {
		if err := writeFileMkdir(filepath.Join(domainDir, filepath.FromSlash(file[1])), []byte(file[2]+"\n")); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := vendorOntology(domainDir); err != nil {
		t.Fatal(err)
	}
	if _, err := scaffoldRegistrydump(domainDir); err != nil {
		t.Fatal(err)
	}
	mergeCorpusManifest(t, filepath.Join(domainDir, "manifest.json"), map[string]json.RawMessage{"requirements_authority": json.RawMessage(`"code"`)})
	w := syncWay{command: "sync-domain", domainDir: domainDir, run: runSyncDomain}
	shown := w.show(t)
	if !strings.Contains(shown, "[ADDED] R-refund-in-days") || !strings.Contains(shown, "[ADDED stakeholder] shop-owner") {
		t.Fatalf("both registries must be read:\n%s", shown)
	}
	if err := w.confirm(t, extractDiffHash(t, shown)); err != nil {
		t.Fatal(err)
	}
}
