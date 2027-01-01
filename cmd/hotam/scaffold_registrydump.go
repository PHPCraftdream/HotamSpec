package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	registrydumpvendor "github.com/PHPCraftdream/HotamSpec/internal/registrydump/vendor"
	"github.com/PHPCraftdream/HotamSpec/internal/writelock"
)

// cmdScaffoldRegistrydump implements `hotam scaffold-registrydump --domain
// <dir>`: it writes <domainDir>/spec/registrydump/main.go, a minimal Go
// program that imports the domain's own spec/ module root package (expected
// to declare `var Requirements = hotamontology.New[hotamontology.Requirement]()`,
// mirroring internal/selfspec.Requirements' shape one-for-one — see
// R-domain-founded-in-wave-order step 6 in the root CLAUDE.md) plus the
// vendored spec/hotamontology package, and prints
// `json.Marshal(Requirements.All())` to stdout.
//
// This is the domain-side half of the module-boundary bridge `hotam
// sync-domain` (task #366) needs: sync-domain itself lives in the ENGINE's
// own Go module and can never import a consumer domain's spec/ module
// directly (NEW-2-bis — no cross-module `replace`), so it instead spawns
// `go run ./registrydump` INSIDE the domain's own spec/ module (the same
// module-boundary-crossing principle internal/gate/test_exec.go already uses
// to execute a domain's verified_by tests) and reads the JSON it prints back
// on stdout.
//
// Modeled directly on `hotam vendor-ontology` (cmd/hotam/vendor_ontology.go)
// for its two hard requirements: (1) spec/go.mod must already exist — this
// command never mints a new Go module on the caller's behalf; (2)
// spec/hotamontology/ must already be vendored (`hotam vendor-ontology` run
// first) — registrydump's own generated source imports it directly, so
// scaffolding it before the ontology mirror exists would produce a Go file
// that cannot compile. Idempotent: re-running always overwrites
// spec/registrydump/main.go unconditionally with the current template.
func cmdScaffoldRegistrydump(args []string) error {
	fs := newFlagSet("scaffold-registrydump")
	domain := fs.String("domain", "", "domain directory (default: "+defaultDomainRel+")")
	if err := parseCommandFlags(fs, args, 0); err != nil {
		return err
	}

	domainDir, err := resolveDomain(*domain)
	if err != nil {
		return err
	}
	release, err := writelock.Acquire(domainDir)
	if err != nil {
		return err
	}
	defer release()

	written, err := scaffoldRegistrydump(domainDir)
	if err != nil {
		return err
	}
	fmt.Println(relPathForDisplay(written))
	return nil
}

// scaffoldRegistrydump does the actual write and returns the path written,
// so tests can call it directly without going through flag parsing / stdout.
//
// Requires <domainDir>/spec/go.mod (the domain's own spec/ Go module must
// already exist — same hard requirement as vendorOntology/vendorRecorder)
// AND requirement.go and registry.go in <domainDir>/spec/hotamontology (the ontology
// mirror `hotam vendor-ontology` writes — registrydump's generated source
// imports this package by its module-relative path, so scaffolding it first
// would leave a non-compiling stub).
func scaffoldRegistrydump(domainDir string) (string, error) {
	specDir := filepath.Join(domainDir, "spec")
	specGoMod := filepath.Join(specDir, "go.mod")
	modulePath, err := readGoModModulePath(specGoMod)
	if err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("scaffold-registrydump: %s does not exist -- the domain's spec/ tree must already be its own Go module (its own go.mod) before registrydump can be scaffolded into it", specGoMod)
		}
		return "", fmt.Errorf("scaffold-registrydump: %w", err)
	}

	for _, name := range []string{"requirement.go", "registry.go"} {
		vendoredOntology := filepath.Join(specDir, "hotamontology", name)
		err := fsio.NeedFile(vendoredOntology)
		if err == nil {
			continue
		}
		if os.IsNotExist(err) {
			return "", fmt.Errorf("scaffold-registrydump: %s does not exist -- run `hotam vendor-ontology --domain %s` first so registrydump's generated source has a spec/hotamontology package to import", vendoredOntology, domainDir)
		}
		return "", fmt.Errorf("scaffold-registrydump: %w", err)
	}

	target := filepath.Join(specDir, "registrydump", "main.go")
	withStakeholders, err := declaresStakeholders(specDir)
	if err != nil {
		return "", fmt.Errorf("scaffold-registrydump: %w", err)
	}
	if withStakeholders {
		vendoredStk := filepath.Join(specDir, "hotamontology", "stakeholder.go")
		if err := fsio.NeedFile(vendoredStk); err != nil {
			return "", fmt.Errorf("scaffold-registrydump: spec/ declares Stakeholders but %s cannot be used (%w) -- re-run `hotam vendor-ontology --domain %s` to vendor the Stakeholder mirror", vendoredStk, err, domainDir)
		}
	}
	// As for upgrade: without the banner the file is someone's own.
	if own, err := fsio.ReadText(target); err == nil && !strings.HasPrefix(string(own), registrydumpBanner) {
		return "", fmt.Errorf("scaffold-registrydump: %s is written by hand (it has no generator's banner) and was left as it is; change it yourself, or move it away and run the command again", target)
	} else if err != nil && !os.IsNotExist(err) {
		return "", fmt.Errorf("scaffold-registrydump: %w", err)
	}
	content := []byte(registrydumpSource(modulePath, withStakeholders))
	if err := writeFileMkdir(target, content); err != nil {
		return "", fmt.Errorf("scaffold-registrydump: %w", err)
	}
	return target, nil
}

// registrydumpBanner re-exports registrydumpvendor.Banner under this file's
// existing local name -- the do-not-edit banner prepended to the generated
// spec/registrydump/main.go, the same rhetorical shape as
// internal/ontology/vendor.Banner / internal/recorder/vendor.Banner applied
// to a GENERATED (not vendored-from-canon) file: hand-editing it will be
// silently discarded the next time `hotam scaffold-registrydump` runs. The
// literal moved into internal/registrydump/vendor (a shared leaf package)
// so internal/gate/model_scan.go's unified generated-file exclusion can
// recognize it too, without internal/gate importing cmd/hotam (a cycle --
// see that new package's own doc comment for the full reasoning).
const registrydumpBanner = registrydumpvendor.Banner

// registrydumpTemplate is the generated main.go body, minus the banner.
// {{MODULE}} is substituted with the domain's spec/ module's own declared
// module path (read from spec/go.mod) so the import statement resolves
// regardless of what name the domain author chose for their module.
const registrydumpTemplate = `package main

import (
	"encoding/json"
	"fmt"
	"os"

	spec "{{MODULE}}"
)

// main prints json.Marshal(spec.Requirements.All()) to stdout -- the exact
// []hotamontology.Requirement slice ` + "`hotam sync-domain`" + ` reads back and
// projects onto this domain's graph.json.
func main() {
	data, err := json.Marshal(spec.Requirements.All())
	if err != nil {
		fmt.Fprintf(os.Stderr, "registrydump: marshal Requirements.All(): %v\n", err)
		os.Exit(1)
	}
	os.Stdout.Write(data)
}
`

// registrydumpEnvelopeTemplate is the variant for a domain that ALSO declares
// `var Stakeholders = hotamontology.New[hotamontology.Stakeholder]()`: stdout
// is the JSON envelope {"requirements":[...],"stakeholders":[...]} instead of
// a bare Requirement array. sync-domain accepts both (a leading '[' is the
// legacy array, '{' the envelope), so a domain without Stakeholders keeps the
// legacy template and an already-scaffolded old main.go keeps working.
const registrydumpEnvelopeTemplate = `package main

import (
	"encoding/json"
	"fmt"
	"os"

	spec "{{MODULE}}"
)

// main prints {"requirements": spec.Requirements.All(), "stakeholders":
// spec.Stakeholders.All()} -- the envelope ` + "`hotam sync-domain`" + ` reads back and
// projects onto this domain's graph.json.
func main() {
	data, err := json.Marshal(struct {
		Requirements any ` + "`json:\"requirements\"`" + `
		Stakeholders any ` + "`json:\"stakeholders\"`" + `
	}{spec.Requirements.All(), spec.Stakeholders.All()})
	if err != nil {
		fmt.Fprintf(os.Stderr, "registrydump: marshal registries: %v\n", err)
		os.Exit(1)
	}
	os.Stdout.Write(data)
}
`

// declaresStakeholders reports whether the package at the root of spec/ declares a
// variable Stakeholders. It reads the declarations of the files go builds; a file it
// cannot read is an error, not a package without the variable.
func declaresStakeholders(specDir string) (bool, error) {
	files, err := fsio.Files(specDir, "", ".go")
	if err != nil {
		return false, err
	}
	for _, path := range files {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		if active, err := gate.BuildsHere(path); err != nil {
			return false, fmt.Errorf("read %s: %w", path, err)
		} else if !active {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if err != nil {
			return false, fmt.Errorf("parse %s: %w", path, err)
		}
		for _, decl := range file.Decls {
			vars, ok := decl.(*ast.GenDecl)
			if !ok || vars.Tok != token.VAR {
				continue
			}
			for _, spec := range vars.Specs {
				if slices.ContainsFunc(spec.(*ast.ValueSpec).Names, func(name *ast.Ident) bool { return name.Name == "Stakeholders" }) {
					return true, nil
				}
			}
		}
	}
	return false, nil
}

// registrydumpSource returns the full byte-for-byte content
// spec/registrydump/main.go should hold for a domain whose spec/ module's
// own go.mod declares modulePath; withStakeholders selects the envelope
// variant.
func registrydumpSource(modulePath string, withStakeholders bool) string {
	tpl := registrydumpTemplate
	if withStakeholders {
		tpl = registrydumpEnvelopeTemplate
	}
	return registrydumpBanner + "\n" + strings.ReplaceAll(tpl, "{{MODULE}}", modulePath)
}

// readGoModModulePath reads the `module <path>` directive out of the go.mod
// at path, returning just <path>. Returns an os.IsNotExist-satisfying error
// when path itself does not exist (propagated to the caller unchanged so it
// can distinguish "no go.mod yet" from "go.mod exists but has no module
// directive" / other read errors).
func readGoModModulePath(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	module, ok := gate.ModulePath(data)
	if !ok {
		return "", fmt.Errorf("%s has no `module <path>` directive", path)
	}
	return module, nil
}
