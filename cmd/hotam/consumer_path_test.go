package main

import (
	"encoding/json"
	"errors"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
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

// A directory called shop[1] is that directory, not a pattern that finds shop1.
func TestProjectPathIsNoPattern(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	for name, owner := range map[string]string{"shop1": "plain", "shop[1]": "bracketed"} {
		dir := filepath.Join(root, name)
		if _, err := initProject(dir, "main", "2026-07-14", false, true, owner); err != nil {
			t.Fatal(err)
		}
		domainDir := filepath.Join(dir, "domains", "main")
		bridge := filepath.Join(domainDir, "spec", "registrydump", "main.go")
		if !strings.Contains(mustReadFile(t, bridge), "spec.Stakeholders.All()") {
			t.Errorf("%s: the bridge leaves the owners out", name)
		}
		if _, err := runUpgradeSteps(nil, domainDir, resolveClaudeMDPath(domainDir, ""), "2026-07-14"); err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(mustReadFile(t, bridge), "spec.Stakeholders.All()") {
			t.Errorf("%s: the upgrade took the owners out of the bridge", name)
		}
		model := filepath.Join(domainDir, "spec", "model")
		if err := writeFileMkdir(filepath.Join(model, "a.go"), []byte("package model\n\ntype A struct{}\n\n// It is so\nfunc (a A) IsSo() bool { return true }\n")); err != nil {
			t.Fatal(err)
		}
		if functions, err := gate.LoadPackageFuncs(filepath.Dir(domainDir), model); err != nil || len(functions.Funcs()) != 1 {
			t.Errorf("%s: the methods of the model are not found: %v", name, err)
		}
		if err := writeFileMkdir(filepath.Join(domainDir, "docs", "gen", "live-state.md"), []byte("<!-- hotam-publication-date: 2026-07-14 -->\n")); err != nil {
			t.Fatal(err)
		}
		if date, ok := domainGenerationDate(domainDir); !ok || date != "2026-07-14" {
			t.Errorf("%s: the date of the documents is not found", name)
		}
	}
}

// The tags of the user decide which files are built, here as in go run.
func TestDeclaresStakeholdersKnowsTheTagsOfTheUser(t *testing.T) {
	dir := t.TempDir()
	for file, text := range map[string]string{"a.go": "//go:build team\n\npackage spec\n\nvar Stakeholders = 1\n", "b.go": "//go:build !team && !solo\n\npackage spec\n\nvar Stakeholders = 1\n"} {
		if err := os.WriteFile(filepath.Join(dir, file), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for flags, want := range map[string]bool{"-tags=team": true, "-mod=mod": true, "-tags=solo": false} {
		t.Setenv("GOFLAGS", flags)
		if got, err := declaresStakeholders(dir); err != nil || got != want {
			t.Errorf("GOFLAGS=%s: %v, %v", flags, got, err)
		}
	}
}

func TestInit_RefusesAParentThatCannotBe(t *testing.T) {
	t.Parallel()
	for parent, ok := range map[string]bool{"umbrella": true, `the "A" team\x`: true, "команда": true, "shop": false, "a\ab": false, " umbrella": false} {
		dir := filepath.Join(t.TempDir(), "domains", "shop")
		err := cmdInit([]string{"--name", "another", "--parent", parent, dir})
		if (err == nil) != ok {
			t.Errorf("%q: %v", parent, err)
		}
		if !ok {
			for _, name := range []string{"graph.json", "graph.lock", "manifest.json", "README.md"} {
				if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
					t.Errorf("%q was refused, yet %s is there", parent, name)
				}
			}
			continue
		}
		m, err := loader.LoadManifest(filepath.Join(dir, "manifest.json"))
		if err != nil || m.Parent == nil || *m.Parent != parent {
			t.Errorf("%q in the manifest: %+v, %v", parent, m, err)
		}
	}
}

// A directory in the place of a needed file is said so before anything is written.
func TestVendoringNeedsFilesNotDirectories(t *testing.T) {
	t.Parallel()
	commands := map[string]func(domainDir string) error{
		"vendor-recorder":       func(d string) error { _, err := vendorRecorder(d); return err },
		"vendor-ontology":       func(d string) error { _, err := vendorOntology(d); return err },
		"scaffold-registrydump": func(d string) error { _, err := scaffoldRegistrydump(d); return err },
		"upgrade":               func(d string) error { _, err := runUpgradeSteps(nil, d, "", "2026-07-14"); return err },
	}
	for name, run := range commands {
		_, domainDir := initDomainUnderRoot(t, "shop", "2026-01-01")
		if err := os.MkdirAll(filepath.Join(domainDir, "spec", "go.mod"), 0o755); err != nil {
			t.Fatal(err)
		}
		before := treeBytes(t, domainDir)
		if err := run(domainDir); err == nil || !strings.Contains(err.Error(), "go.mod") {
			t.Errorf("%s over a directory go.mod: %v", name, err)
		}
		assertSameTree(t, before, treeBytes(t, domainDir))
	}
	_, domainDir := initDomainUnderRoot(t, "shop", "2026-01-01")
	if err := writeFileMkdir(filepath.Join(domainDir, "spec", "go.mod"), []byte("module shop-spec\n")); err != nil {
		t.Fatal(err)
	}
	if _, err := vendorOntology(domainDir); err != nil {
		t.Fatal(err)
	}
	registry := filepath.Join(domainDir, "spec", "hotamontology", "registry.go")
	if err := os.Remove(registry); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(registry, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := scaffoldRegistrydump(domainDir); err == nil || !strings.Contains(err.Error(), "registry.go is not a file") {
		t.Errorf("scaffold-registrydump over a directory registry.go: %v", err)
	}
}

// Files a finished command could not remove are a warning. Not parallel: it replaces
// closeAllSessions.
func TestCLI_LeftoverFilesKeepTheExitCode(t *testing.T) {
	defer func() { closeAllSessions = gate.CloseExecutionSessions }()
	closeAllSessions = func() error { return errors.New("the file is busy") }
	for command, want := range map[string]int{"version": 0, "no-such-command": 2} {
		if got := runCLI([]string{command}); got != want {
			t.Errorf("%s: exit code %d, want %d", command, got, want)
		}
	}
}

// A bridge without the banner is someone's own: neither command writes over it.
func TestScaffoldKeepsABridgeWrittenByHand(t *testing.T) {
	t.Parallel()
	domain := t.TempDir()
	for name, text := range map[string]string{
		"spec/go.mod": "module shop-spec\n", "spec/hotamontology/requirement.go": "package hotamontology\n", "spec/hotamontology/registry.go": "package hotamontology\n",
		"spec/registrydump/main.go": "package main // mine\n",
	} {
		if err := writeFileMkdir(filepath.Join(domain, filepath.FromSlash(name)), []byte(text)); err != nil {
			t.Fatal(err)
		}
	}
	bridge := filepath.Join(domain, "spec", "registrydump", "main.go")
	if _, err := scaffoldRegistrydump(domain); err == nil || !strings.Contains(err.Error(), "written by hand") {
		t.Errorf("%v", err)
	}
	if text, err := os.ReadFile(bridge); err != nil || string(text) != "package main // mine\n" {
		t.Errorf("the bridge became %q (%v)", text, err)
	}
	if err := os.Remove(bridge); err != nil {
		t.Fatal(err)
	}
	for range 2 { // made, then made anew
		if _, err := scaffoldRegistrydump(domain); err != nil {
			t.Error(err)
		}
	}
}
