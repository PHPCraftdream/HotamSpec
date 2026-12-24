package selfcheck

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The Makefile's RACE_PKGS is the single list of race-tested packages; CI's
// test-race job runs it through `make test-race-scoped`.
const (
	ciWorkflowPath = ".github/workflows/ci.yml"
	makefilePath   = "Makefile"
)

// TestRaceRatchet_GoroutinePackagesCoveredByCI enforces R-race-ratchet
// (task #336, R4F-race-ratchet — fourth external review's final synthesis
// §4.5): every framework package with a real goroutine spawn in non-test
// code is covered by CI's `-race` job.
//
// BACKGROUND: task #327 scoped CI's test-race job to a manually-chosen
// package list, justified by a CHANGELOG/comment claim that these are "the
// only packages with real goroutine/sync usage in non-test code". The
// fourth external review found that claim was already false the day it was
// written: cmd/hotam/common.go's writeFilesParallel used real goroutines
// (go func + sync.WaitGroup) and was NOT covered, because cmd/hotam is
// excluded from -race wholesale for an unrelated reason (its e2e tests
// spawn a compiled subprocess -race on the parent can't instrument). That
// gap was safe in that one instance (index-based writes, no shared mutable
// state — since fixed by extracting it into internal/fsio, which IS in the
// -race scope) but nothing MECHANICALLY connected "what has goroutines" to
// "what CI race-tests" -- so the gap could silently reappear and grow as
// the codebase does. This test is that mechanical connection.
//
// EXACT RULE (mechanically checked): for every NON-TEST .go file under
// internal/ and cmd/hotam/ (frameworkScanRoots), AST-detect any `go`
// statement (go/ast.GoStmt -- a real goroutine spawn, not a comment or string
// mentioning "goroutine"). Every package containing one must be in the
// Makefile's RACE_PKGS, and CI must run that list.
//
// Discrimination: see TestRaceRatchet_DetectsUncoveredPackage and
// TestRaceRatchet_MakefileParserNonVacuous.
func TestRaceRatchet_GoroutinePackagesCoveredByCI(t *testing.T) {
	t.Parallel()
	goroutinePkgs := goroutinePackages(t, frameworkScanRoots)
	if len(goroutinePkgs) == 0 {
		t.Fatal("goroutinePackages found zero packages with `go` statements — detector is broken (internal/gate and internal/invariants are known to have real goroutines)")
	}

	racePkgs := ciRacePackages(t)
	if len(racePkgs) == 0 {
		t.Fatal("ciRacePackages parsed zero packages from RACE_PKGS -- parser is broken or the variable changed shape")
	}

	for pkg := range goroutinePkgs {
		if !racePackageCovers(racePkgs, pkg) {
			t.Errorf("R-race-ratchet: package %q spawns a real goroutine (go statement) in non-test code but is NOT covered by CI's test-race job — add it to RACE_PKGS in %s, move the goroutine into a package that IS covered, or (if genuinely -race-irrelevant, e.g. e2e subprocess spawning) document an explicit, auditable exemption here",
				pkg, makefilePath)
		}
	}
}

// TestRaceRatchet_DetectsUncoveredPackage is the non-vacuity control: the
// coverage predicate must flag a synthetic package that has a goroutine but
// is absent from the CI set, and must NOT flag a package present in the CI
// set (mirroring TestCorePeriphery_RatchetDetectsViolation's shape).
func TestRaceRatchet_DetectsUncoveredPackage(t *testing.T) {
	t.Parallel()
	racePkgs := map[string]bool{
		"internal/gate":       true,
		"internal/generator":  true,
		"internal/invariants": true,
		"internal/fsio":       true,
	}

	if racePackageCovers(racePkgs, "internal/nonexistent-uncovered-package") {
		t.Error("detector failed to flag an uncovered synthetic package — the main ratchet test would be vacuous")
	}
	if !racePackageCovers(racePkgs, "internal/gate") {
		t.Error("detector incorrectly flagged a package that IS in the CI race set")
	}
	if !racePackageCovers(racePkgs, "internal/fsio") {
		t.Error("detector incorrectly flagged internal/fsio, which IS in the CI race set")
	}
}

// TestRaceRatchet_ASTDetectorNonVacuous proves goStmtInFile genuinely
// distinguishes a real `go` statement from source that merely mentions
// goroutines in a comment or string literal, by parsing small synthetic
// source snippets rather than relying only on this repo's current shape.
func TestRaceRatchet_ASTDetectorNonVacuous(t *testing.T) {
	t.Parallel()

	const hasGoStmt = `package p

import "sync"

func f() {
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
	}()
	wg.Wait()
}
`
	const noGoStmt = `package p

// This function spawns a goroutine to do work. (comment only — not code)
const note = "go func() launches a goroutine"

func f() {
	// nothing concurrent here
}
`

	if !goStmtInSource(t, hasGoStmt) {
		t.Error("detector failed to find a real go statement in source that has one")
	}
	if goStmtInSource(t, noGoStmt) {
		t.Error("detector false-positived on a comment/string merely mentioning goroutines, with no real go statement")
	}
}

// TestRaceRatchet_MakefileParserNonVacuous proves the RACE_PKGS extraction
// parses the list rather than trivially returning something.
func TestRaceRatchet_MakefileParserNonVacuous(t *testing.T) {
	t.Parallel()
	const fixture = "RACE_PKGS = ./internal/gate/... ./internal/fsio/...\nCMD_PKGS = ./cmd/hotam/...\n"
	got := parseRacePackages(fixture)
	if len(got) != 2 || !got["internal/gate"] || !got["internal/fsio"] {
		t.Fatalf("parsed %v, want internal/gate and internal/fsio only", got)
	}
}

// goroutinePackages returns the set of packages (repo-relative dir path,
// e.g. "internal/gate", "cmd/hotam") containing at least one NON-TEST .go
// file with a real `go` statement (goroutine spawn) under roots.
func goroutinePackages(t *testing.T, roots []string) map[string]bool {
	t.Helper()
	root := repoRoot(t)
	files := collectGoFiles(t, roots, false /* non-test */, false /* no testdata */)
	pkgs := map[string]bool{}
	for _, f := range files {
		if !goStmtInFile(f.ast) {
			continue
		}
		dir := filepath.Dir(f.path)
		rel, err := filepath.Rel(root, dir)
		if err != nil {
			t.Fatalf("rel(%s, %s): %v", root, dir, err)
		}
		pkgs[filepath.ToSlash(rel)] = true
	}
	return pkgs
}

// goStmtInFile reports whether file contains at least one real `go`
// statement (go/ast.GoStmt) anywhere in its declarations — a goroutine
// spawn, as opposed to a comment or string literal merely mentioning one.
func goStmtInFile(file *ast.File) bool {
	found := false
	ast.Inspect(file, func(n ast.Node) bool {
		if found {
			return false
		}
		if _, ok := n.(*ast.GoStmt); ok {
			found = true
			return false
		}
		return true
	})
	return found
}

// goStmtInSource parses src as a standalone Go file and reports whether it
// contains a real `go` statement. Used only by the AST detector's own
// non-vacuity control (small synthetic snippets, not full repo files).
func goStmtInSource(t *testing.T, src string) bool {
	t.Helper()
	file, err := parser.ParseFile(token.NewFileSet(), "synth_race_ratchet.go", src, parser.ParseComments)
	if err != nil {
		t.Fatalf("parse synthetic source: %v", err)
	}
	return goStmtInFile(file)
}

// racePackageCovers reports whether pkg (e.g. "internal/fsio") is covered by
// the CI race package set racePkgs (e.g. {"internal/gate": true, ...}),
// parsed from the `<pkg>/...` tokens on the workflow's `go test -race` line.
func racePackageCovers(racePkgs map[string]bool, pkg string) bool {
	return racePkgs[pkg]
}

// ciRacePackages returns the packages CI race-tests: the Makefile's RACE_PKGS,
// after checking that CI's workflow still runs the target using it.
func ciRacePackages(t *testing.T) map[string]bool {
	t.Helper()
	root := repoRoot(t)
	read := func(rel string) string {
		data, err := os.ReadFile(filepath.Join(root, rel))
		if err != nil {
			t.Fatalf("read %s: %v", rel, err)
		}
		return string(data)
	}
	if !ciRunsRaceRE.MatchString(read(ciWorkflowPath)) {
		t.Fatalf("%s no longer runs `make test-race-scoped`", ciWorkflowPath)
	}
	makefile := read(makefilePath)
	if !raceTargetRE.MatchString(makefile) {
		t.Fatalf("%s: test-race-scoped no longer race-tests $(RACE_PKGS)", makefilePath)
	}
	return parseRacePackages(makefile)
}

var (
	ciRunsRaceRE = regexp.MustCompile(`(?m)^\s*run:\s*make test-race-scoped\s*$`)
	raceTargetRE = regexp.MustCompile(`(?m)^test-race-scoped:\r?\n\tgo test -race .*\$\(RACE_PKGS\)`)
	racePkgsRE   = regexp.MustCompile(`(?m)^RACE_PKGS\s*=\s*(.*)$`)
	// racePkgTokenRE matches a single `./some/pkg/...` package pattern token.
	racePkgTokenRE = regexp.MustCompile(`\./(\S+?)/\.\.\.`)
)

// parseRacePackages extracts e.g. "internal/gate" from the RACE_PKGS line.
func parseRacePackages(makefile string) map[string]bool {
	pkgs := map[string]bool{}
	m := racePkgsRE.FindStringSubmatch(makefile)
	if m == nil {
		return pkgs
	}
	for _, tok := range racePkgTokenRE.FindAllStringSubmatch(m[1], -1) {
		pkgs[tok[1]] = true
	}
	return pkgs
}
