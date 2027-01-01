// Command affected runs `go test` only for the tests a change can reach.
//
// Inside a sprint the loop is: edit, run what the edit can break, repeat; the
// full `make test` runs once at the end. Selection has two steps.
//
// Packages: the reverse-dependency closure of the changed packages (a package
// whose code OR tests import a changed package is affected), plus a fixed set
// of packages that read the real domains from disk when files under domains/,
// proposals/ or the root crystals changed, plus a package whose own data
// (testdata and other files in its directory) changed. A change to go.mod,
// go.sum, the Makefile or CI selects everything.
//
// Tests: inside each selected package, only the tests that can reach a changed
// declaration or name a changed data file (reach.go says how). A package that
// reads a changed data or document file with no test naming its path runs
// whole. The packages
// that check the whole tree (treeReaders) always run whole, and so does a
// package whose TestMain is reached. -whole skips this step and runs every
// test of the selected packages.
//
// Usage: go run ./scripts/affected [-base REF] [-short] [-print] [-whole]
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path"
	"sort"
	"strings"
)

const modulePath = "github.com/PHPCraftdream/HotamSpec"

// readsRealDomains are the packages whose tests load domains/* from disk.
var readsRealDomains = []string{
	"cmd/hotam", "internal/diagnose", "internal/gate", "internal/generator",
	"internal/invariants", "internal/loader", "internal/selfspec", "internal/repohygiene",
}

// treeReaders check the whole tree (every tracked file, every Go source): any
// change can break them, and they are quick, so they always run whole.
var treeReaders = []string{"internal/repohygiene", "internal/selfcheck", "internal/localization"}

type pkg struct {
	ImportPath                         string
	Name                               string
	Dir                                string
	Imports, TestImports, XTestImports []string
	GoFiles, TestGoFiles, XTestGoFiles []string
}

func main() {
	base := flag.String("base", "origin/master", "git ref the change is measured against")
	short := flag.Bool("short", false, "pass -short to go test (skips the heavy e2e layer)")
	printOnly := flag.Bool("print", false, "print the selection and exit")
	whole := flag.Bool("whole", false, "run every test of the selected packages, not only the tests that reach the change")
	flag.Parse()

	pkgs, root, err := listPackages()
	if err != nil {
		fatal(err)
	}
	changed, err := changedFiles(*base)
	if err != nil {
		fatal(err)
	}
	selected, reason := selectPackages(pkgs, root, changed)
	// A document outside every package can still be named by a test, so the
	// narrowing runs even when no package was selected.
	plan := testPlan{whole: selected}
	if !buildDefinitionChanged(changed) {
		plan, err = narrow(pkgs, root, *base, changed, selected)
		if err != nil {
			fatal(err)
		}
	}
	if *whole {
		plan = plan.everyTest()
	}
	fmt.Printf("affected: %d changed file(s) since %s -> %d of %d package(s)%s\n", len(changed), *base, len(plan.whole)+len(plan.narrowed), len(pkgs), reason)
	if len(plan.whole) == 0 && len(plan.narrowed) == 0 {
		fmt.Println("nothing to run (no Go-relevant change); the full `make test` still runs at sprint end")
		return
	}
	plan.print(os.Stdout)
	if *printOnly {
		return
	}
	failed := false
	for _, args := range plan.commands(*short) {
		cmd := exec.Command("go", args...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			failed = true
		}
	}
	if failed {
		os.Exit(1)
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, "affected:", err)
	os.Exit(2)
}

func listPackages() ([]pkg, string, error) {
	out, err := exec.Command("go", "list", "-json", "./...").Output()
	if err != nil {
		return nil, "", fmt.Errorf("go list: %w", err)
	}
	var pkgs []pkg
	dec := json.NewDecoder(bytes.NewReader(out))
	for dec.More() {
		var p pkg
		if err := dec.Decode(&p); err != nil {
			return nil, "", err
		}
		pkgs = append(pkgs, p)
	}
	rootOut, err := exec.Command("git", "rev-parse", "--show-toplevel").Output()
	if err != nil {
		return nil, "", fmt.Errorf("git rev-parse: %w", err)
	}
	return pkgs, strings.TrimSpace(string(rootOut)), nil
}

// changedFiles are the repo-relative, slash-separated files changed against
// base: committed, staged, unstaged and untracked.
func changedFiles(base string) ([]string, error) {
	seen := map[string]bool{}
	for _, args := range [][]string{
		{"diff", "--name-only", "-z", "--no-renames", base + "...HEAD"},
		{"diff", "--name-only", "-z", "--no-renames", "HEAD"},
		{"ls-files", "-z", "--others", "--exclude-standard"},
	} {
		out, err := exec.Command("git", args...).Output()
		if err != nil {
			return nil, fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
		}
		for _, f := range fileNames(string(out)) {
			seen[f] = true
		}
	}
	files := make([]string, 0, len(seen))
	for f := range seen {
		files = append(files, f)
	}
	sort.Strings(files)
	return files, nil
}

// fileNames splits what git prints with -z: without it git quotes a name that is not
// ASCII, and the quote ends it in place of .go.
func fileNames(out string) []string {
	return strings.FieldsFunc(out, func(r rune) bool { return r == 0 })
}

// selectPackages is the pure core: which packages to test for these files.
// Returned names are module-relative ("internal/gate", "cmd/hotam").
func selectPackages(pkgs []pkg, root string, files []string) ([]string, string) {
	rel := func(p pkg) string {
		r := strings.TrimPrefix(strings.TrimPrefix(p.ImportPath, modulePath), "/")
		if r == "" {
			return "."
		}
		return r
	}
	all := make([]string, 0, len(pkgs))
	byRel := map[string]pkg{}
	for _, p := range pkgs {
		all = append(all, rel(p))
		byRel[rel(p)] = p
	}
	sort.Strings(all)

	changedPkgs := map[string]bool{}
	// readers read domain files from disk: they re-run when those files
	// change, but their importers do not (no code of theirs changed).
	readers := map[string]bool{}
	reason := ""
	for _, f := range files {
		switch {
		case isBuildDefinition(f):
			return patterns(all), " (build/CI definition changed: everything)"
		case strings.HasSuffix(f, ".go"):
			if dir := owningPackage(byRel, path.Dir(f)); dir != "" {
				changedPkgs[dir] = true
			}
		default:
			if isRealDomainFile(f) {
				reason = " (domain/doc files changed: packages that read the real domains included)"
			}
			for _, d := range dataReaders(byRel, f) {
				readers[d] = true
			}
		}
	}

	// Reverse edges: importer -> imported, over code and test imports.
	importers := map[string][]string{}
	for _, p := range pkgs {
		for _, group := range [][]string{p.Imports, p.TestImports, p.XTestImports} {
			for _, imp := range group {
				if strings.HasPrefix(imp, modulePath) {
					dep := strings.TrimPrefix(strings.TrimPrefix(imp, modulePath), "/")
					if dep == "" {
						dep = "."
					}
					importers[dep] = append(importers[dep], rel(p))
				}
			}
		}
	}
	out := map[string]bool{}
	queue := make([]string, 0, len(changedPkgs))
	for p := range changedPkgs {
		out[p] = true
		queue = append(queue, p)
	}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		for _, up := range importers[cur] {
			if !out[up] {
				out[up] = true
				queue = append(queue, up)
			}
		}
	}
	for d := range readers {
		out[d] = true
	}
	selected := make([]string, 0, len(out))
	for p := range out {
		selected = append(selected, p)
	}
	return patterns(selected), reason
}

func isRealDomainFile(f string) bool {
	for _, prefix := range []string{"domains/", "proposals/", "docs/", "framework/"} {
		if strings.HasPrefix(f, prefix) {
			return true
		}
	}
	return f == "CLAUDE.md" || f == "AGENTS.md" || f == "GEMINI.md"
}

// dataReaders are the packages whose tests read a non-Go file: the readers of
// the real domains and documents, or the package the file lies in.
func dataReaders(byRel map[string]pkg, f string) []string {
	if isRealDomainFile(f) {
		var out []string
		for _, d := range readsRealDomains {
			if _, ok := byRel[d]; ok {
				out = append(out, d)
			}
		}
		return out
	}
	if dir := owningPackage(byRel, path.Dir(f)); dir != "" && dir != "." {
		return []string{dir}
	}
	return nil
}

// A build or CI definition can change how every test builds and runs, so it
// selects every package, each run whole.
func isBuildDefinition(f string) bool {
	return f == "go.mod" || f == "go.sum" || f == "Makefile" || strings.HasPrefix(f, ".github/")
}

func buildDefinitionChanged(files []string) bool {
	for _, f := range files {
		if isBuildDefinition(f) {
			return true
		}
	}
	return false
}

// patterns turns module-relative package directories into the `./dir` patterns
// `go test` takes ("cmd/hotam" alone would be looked up in the standard library),
// sorted for stable output.
func patterns(rels []string) []string {
	out := make([]string, 0, len(rels))
	for _, p := range rels {
		if p == "." {
			out = append(out, "./")
		} else {
			out = append(out, "./"+p)
		}
	}
	sort.Strings(out)
	return out
}

// owningPackage finds the package a directory belongs to (the directory
// itself, or the nearest ancestor that is a package).
func owningPackage(byRel map[string]pkg, dir string) string {
	for dir != "" && dir != "." && dir != "/" {
		if _, ok := byRel[dir]; ok {
			return dir
		}
		dir = path.Dir(dir)
	}
	if _, ok := byRel["."]; ok {
		return "."
	}
	return ""
}
