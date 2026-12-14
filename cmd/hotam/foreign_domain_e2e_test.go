package main

import (
	"crypto/sha256"
	"encoding/hex"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// foreignLibraryModel and foreignLibraryTests are a deliberately foreign spec
// (a lending library: objects, fields, guards, a capped fee, a desk that
// combines two objects) written ONLY with the documented consumer path:
// zero-argument bound methods, hotamspec.Fact/Holds and WithCase rule cases.
const foreignLibraryModel = `package model

// MaxLoans is the per-member limit on simultaneous loans.
const MaxLoans = 3

// FeePerDayCents and FeeCapCents define the late fee.
const (
	FeePerDayCents = 25
	FeeCapCents    = 1000
)

// Book is a title held by the library in a number of physical copies.
type Book struct {
	Copies int
	OnLoan int
}

// Copies currently on the shelf
func (b Book) Available() int { return b.Copies - b.OnLoan }

// A book can be borrowed only while at least one copy is on the shelf
// not: A book with no copy on the shelf cannot be borrowed
func (b Book) CanBeBorrowed() bool { return b.Available() > 0 }

// Member is a person who may borrow books.
type Member struct {
	Loans      int
	FinesCents int
}

// A member may borrow only while holding fewer than the loan limit and owing no fines
// not: A member at the loan limit or owing a fine may not borrow
func (m Member) MayBorrow() bool { return m.Loans < MaxLoans && m.FinesCents == 0 }

// Loan is one borrowed copy, late by some number of days (zero if on time).
type Loan struct {
	DaysLate int
}

// Late fee in cents
func (l Loan) FeeCents() int {
	fee := l.DaysLate * FeePerDayCents
	if fee > FeeCapCents {
		return FeeCapCents
	}
	return fee
}

// Desk is the counter where one member asks to borrow one book.
type Desk struct {
	Member Member
	Book   Book
}

// A loan is granted only when the member may borrow and the book can be borrowed
// not: A loan is refused when the member may not borrow or the book cannot be borrowed
func (d Desk) Grants() bool { return d.Member.MayBorrow() && d.Book.CanBeBorrowed() }
`

const foreignLibraryTests = `package model

import (
	"testing"

	"library-spec/hotamspec"
)

func c(id string) hotamspec.Evidence {
	return hotamspec.WithCase(hotamspec.CaseContext{ID: id, Operation: "query", Target: "library", Producer: "model"})
}

func TestBookAvailable(t *testing.T) {
	hotamspec.Fact(t, Book{Copies: 3, OnLoan: 1}.Available, 2, c("available-one-out"))
	hotamspec.Fact(t, Book{Copies: 3, OnLoan: 3}.Available, 0, c("available-none-left"))
}

func TestBookCanBeBorrowed(t *testing.T) {
	hotamspec.Holds(t, Book{Copies: 2, OnLoan: 1}.CanBeBorrowed, c("borrowable-copy-left"))
	hotamspec.Holds(t, Book{Copies: 2, OnLoan: 2}.CanBeBorrowed, hotamspec.Expect(false), c("borrowable-shelf-empty"))
}

func TestMemberMayBorrow(t *testing.T) {
	hotamspec.Holds(t, Member{Loans: 2}.MayBorrow, c("member-under-limit"))
	hotamspec.Holds(t, Member{Loans: 3}.MayBorrow, hotamspec.Expect(false), c("member-at-limit"))
	hotamspec.Holds(t, Member{Loans: 0, FinesCents: 5}.MayBorrow, hotamspec.Expect(false), c("member-owes-fine"))
}

func TestLoanFeeCents(t *testing.T) {
	hotamspec.Fact(t, Loan{DaysLate: 0}.FeeCents, 0, c("fee-on-time"))
	hotamspec.Fact(t, Loan{DaysLate: 4}.FeeCents, 100, c("fee-four-days"))
	hotamspec.Fact(t, Loan{DaysLate: 400}.FeeCents, 1000, c("fee-capped"))
}

func TestDeskGrants(t *testing.T) {
	hotamspec.Holds(t, Desk{Member{Loans: 1}, Book{Copies: 1}}.Grants, c("grant-both-ok"))
	hotamspec.Holds(t, Desk{Member{Loans: 3}, Book{Copies: 1}}.Grants, hotamspec.Expect(false), c("grant-member-at-limit"))
	hotamspec.Holds(t, Desk{Member{Loans: 1}, Book{Copies: 1, OnLoan: 1}}.Grants, hotamspec.Expect(false), c("grant-no-copy"))
}
`

// TestExternal_ForeignDomainFullCycle proves a spec the framework was never
// written about travels the WHOLE consumer pipeline from a clean directory:
// init-project -> spec in Go -> go test -> sync-domain (dry-run, then
// --confirm-hash) -> gen-spec --spec -> a plain gen-spec that must change
// nothing (what CI's idempotency job runs) -> all-violations -> a mirror
// reading that goes STALE when the phrase changes.
//
// Two real defects shipped past every other test because none of them walked
// this path: a plain gen-spec forgot the spec shards a --spec run had left in
// REPO-MAP.md, and a domain without declared languages could not run
// gen-spec --spec after sync-domain (its own evidence case pages were refused
// as unrecognized). This is the guard for both, and for the next one.
func TestExternal_ForeignDomainFullCycle(t *testing.T) {
	if testing.Short() {
		t.Skip("external e2e: builds a real binary and runs go test + several hotam subprocesses; skipped in -short")
	}
	h := newForeignProject(t, "library", `"conformance": {"rule_cases": true}`, map[string]string{
		"model/library.go":      foreignLibraryModel,
		"model/library_test.go": foreignLibraryTests,
	})
	hotam, runIn, binPath, workDir, proj, domain, modelPath := h.hotam, h.runIn, h.bin, h.workDir, h.proj, h.domain, h.file("model/library.go")

	sync := h.land
	genSpec := h.genSpec
	sync()
	genSpec("--spec")
	if out := hotam(proj, "all-violations", "--domain", domain); !strings.Contains(out, "0 violations") {
		t.Fatalf("a freshly generated foreign domain must be clean:\n%s", out)
	}
	for _, id := range []string{"R-book-available", "R-book-can-be-borrowed", "R-member-may-borrow", "R-loan-fee-cents", "R-desk-grants"} {
		if out := hotam(proj, "req", "show", id, "--domain", domain); !strings.Contains(out, "PROVEN") {
			t.Errorf("%s must be proven by its executed cases:\n%s", id, out)
		}
	}

	// CI's idempotency job regenerates with a PLAIN gen-spec and diffs the tree
	// a --spec run produced: that must change nothing.
	before := treeDigest(t, proj)
	genSpec()
	after := treeDigest(t, proj)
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

	// A CI checkout is the same project at another absolute path. Everything
	// committed (evidence case journals included) must still read as current
	// there: a fingerprint of the absolute path made every clone report stale.
	relocated := filepath.Join(workDir, "ci", "checkout-q", "library-project")
	copyTree(t, proj, relocated)
	relocatedDomain := filepath.Join(relocated, "domains", "library")
	if out, err := runIn(relocated, binPath, "all-violations", "--domain", relocatedDomain); err != nil || !strings.Contains(out, "0 violations") {
		t.Fatalf("the same project checked out at another path must stay clean: %v\n%s", err, out)
	}

	// A reading of the pair goes STALE once the phrase it read changes.
	show := hotam(proj, "mirror", "show", "R-loan-fee-cents", "--domain", domain)
	pair := regexp.MustCompile(`pair hash: ([0-9a-f]{64})`).FindStringSubmatch(show)
	if pair == nil {
		t.Fatalf("mirror show printed no pair hash:\n%s", show)
	}
	hotam(proj, "mirror", "record", "R-loan-fee-cents", "--domain", domain, "--pair-hash", pair[1],
		"--verdict", "partial", "--reviewer-kind", "llm", "--reviewer", "e2e",
		"--rationale", "the phrase names neither the rate nor the cap", "--today", "2026-12-14")
	if out := hotam(proj, "mirror", "stale", "--domain", domain); strings.Contains(out, "STALE") {
		t.Fatalf("a fresh reading must not be stale:\n%s", out)
	}
	edited := strings.Replace(foreignLibraryModel, "// Late fee in cents\n", "// Late fee in cents: 25 per late day, never more than 1000\n", 1)
	if edited == foreignLibraryModel {
		t.Fatal("fixture has no fee phrase to edit")
	}
	if err := os.WriteFile(modelPath, []byte(edited), 0o644); err != nil {
		t.Fatal(err)
	}
	sync()
	if out := hotam(proj, "mirror", "stale", "--domain", domain); !strings.Contains(out, "R-loan-fee-cents") || !strings.Contains(out, "STALE") {
		t.Fatalf("changing the phrase must make the recorded reading STALE:\n%s", out)
	}

	// A new atom authored in code but not yet projected: gen-spec must say what
	// to run, not only that a requirement is "not found in graph".
	grown := edited + "\n// Copies the library holds in total\nfunc (b Book) Total() int { return b.Copies }\n"
	if err := os.WriteFile(modelPath, []byte(grown), 0o644); err != nil {
		t.Fatal(err)
	}
	testPath := h.file("model/library_test.go")
	if err := os.WriteFile(testPath, []byte(foreignLibraryTests+"\nfunc TestBookTotal(t *testing.T) {\n\thotamspec.Fact(t, Book{Copies: 4}.Total, 4, c(\"total-four\"))\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := runIn(proj, binPath, "gen-spec", "--domain", domain, "--claude-md", "CLAUDE.md", "--today", "2026-12-14")
	if err == nil || !strings.Contains(out, "sync-domain") {
		t.Fatalf("gen-spec on a spec that is ahead of graph.json must fail and name sync-domain: %v\n%s", err, out)
	}
}

// foreignProject is a freshly scaffolded consumer project plus the helpers every
// foreign-domain e2e test needs.
type foreignProject struct {
	t       *testing.T
	bin     string
	workDir string
	proj    string
	domain  string
	runIn   func(dir, name string, args ...string) (string, error)
	hotam   func(dir string, args ...string) string
}

func (h *foreignProject) file(rel string) string {
	return filepath.Join(h.domain, "spec", filepath.FromSlash(rel))
}

// newForeignProject runs init-project for domainName, merges manifestExtra (a
// JSON object body such as `"languages": ["en","ru"]`) into the manifest, writes
// the given spec files (paths relative to the domain's spec/ module) and checks
// that the authored spec's own go tests pass.
func newForeignProject(t *testing.T, domainName, manifestExtra string, specFiles map[string]string) *foreignProject {
	t.Helper()
	cleanTmp := cleanTmpRoot(t)
	t.Setenv("TMP", cleanTmp)
	t.Setenv("TEMP", cleanTmp)

	binPath := buildSharedHotamBinary(t)
	workDir, err := os.MkdirTemp("", "hotam-foreign-")
	if err != nil {
		t.Fatalf("MkdirTemp: %v", err)
	}
	t.Cleanup(func() { os.RemoveAll(workDir) })

	env := filteredEnv(t, "HOTAM_SPEC_PROJECT_ROOT", "HOTAM_SPEC_DOMAINS_ROOT")
	h := &foreignProject{t: t, bin: binPath, workDir: workDir}
	h.runIn = func(dir, name string, args ...string) (string, error) {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = dir
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	h.hotam = func(dir string, args ...string) string {
		t.Helper()
		out, err := h.runIn(dir, binPath, args...)
		if err != nil {
			t.Fatalf("hotam %s: %v\n%s", strings.Join(args, " "), err, out)
		}
		return out
	}

	h.proj = filepath.Join(workDir, domainName+"-project")
	h.hotam(workDir, "init-project", h.proj, "--domain", domainName, "--today", "2026-12-14")
	h.domain = filepath.Join(h.proj, "domains", domainName)

	manifestPath := filepath.Join(h.domain, "manifest.json")
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	patched := strings.Replace(string(manifest), `"profile": "atoms"`, `"profile": "atoms", `+manifestExtra, 1)
	if patched == string(manifest) {
		t.Fatalf("manifest has no atoms profile to extend: %s", manifest)
	}
	if err := os.WriteFile(manifestPath, []byte(patched), 0o644); err != nil {
		t.Fatal(err)
	}
	for rel, text := range specFiles {
		path := h.file(rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if out, err := h.runIn(filepath.Join(h.domain, "spec"), "go", "test", "-count=1", "./..."); err != nil {
		t.Fatalf("the authored spec's own tests must pass first: %v\n%s", err, out)
	}
	return h
}

// land runs sync-domain as a dry run, then again with the hash it printed.
func (h *foreignProject) land() {
	h.t.Helper()
	dry := h.hotam(h.proj, "sync-domain", "--domain", h.domain)
	hash := regexp.MustCompile(`diff-hash: ([0-9a-f]{64})`).FindStringSubmatch(dry)
	if hash == nil {
		h.t.Fatalf("sync-domain dry run printed no diff-hash:\n%s", dry)
	}
	out := h.hotam(h.proj, "sync-domain", "--domain", h.domain, "--today", "2026-12-14", "--confirm-hash", hash[1])
	if !strings.Contains(out, "0 violations") {
		h.t.Fatalf("sync-domain must land with 0 violations:\n%s", out)
	}
}

func (h *foreignProject) genSpec(extra ...string) {
	h.t.Helper()
	args := append([]string{"gen-spec", "--domain", h.domain, "--claude-md", "CLAUDE.md", "--today", "2026-12-14"}, extra...)
	h.hotam(h.proj, args...)
}

// treeDigest maps every file under root (relative, slash-separated) to the
// SHA-256 of its bytes, ignoring VCS metadata.
func treeDigest(t *testing.T, root string) map[string]string {
	t.Helper()
	out := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			if entry.Name() == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		sum := sha256.Sum256(data)
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		out[filepath.ToSlash(rel)] = hex.EncodeToString(sum[:])
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// copyTree copies the directory tree at from to to (regular files only).
func copyTree(t *testing.T, from, to string) {
	t.Helper()
	err := filepath.WalkDir(from, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		rel, err := filepath.Rel(from, path)
		if err != nil {
			return err
		}
		target := filepath.Join(to, rel)
		if entry.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

const foreignCounterModel = `package model

// Counter counts upward from a start value.
type Counter struct{ Value int }

// >>>>> lang=en
// The next value of a counter is one more than its current value
//
// >>>>> lang=ru
// Следующее значение счётчика на единицу больше текущего
func (c Counter) Next() int { return c.Value + 1 }
`

const foreignCounterTests = `package model

import (
	"testing"

	"counter-spec/hotamspec"
)

func TestCounterNext(t *testing.T) {
	hotamspec.Fact(t, Counter{Value: 1}.Next, 2, hotamspec.WithCase(hotamspec.CaseContext{ID: "next-one"}))
	hotamspec.Fact(t, Counter{Value: 9}.Next, 10, hotamspec.WithCase(hotamspec.CaseContext{ID: "next-nine"}))
}
`

// TestExternal_ForeignMultilingualDomainSurvivesRelocation guards the failure a
// CI checkout hits: a multilingual domain publishes one evidence case journal
// per language, each stamped with a fingerprint of the authored inputs. That
// fingerprint once included the absolute path of the spec module, so the very
// same committed project, cloned to another directory, reported every journal as
// stale and `all-violations` failed.
func TestExternal_ForeignMultilingualDomainSurvivesRelocation(t *testing.T) {
	if testing.Short() {
		t.Skip("external e2e: builds a real binary and runs go test + several hotam subprocesses; skipped in -short")
	}
	h := newForeignProject(t, "counter", `"languages": ["en", "ru"], "default_language": "en", "conformance": {"rule_cases": true}`, map[string]string{
		"model/counter.go":      foreignCounterModel,
		"model/counter_test.go": foreignCounterTests,
	})
	h.land()
	h.genSpec("--spec")
	if out := h.hotam(h.proj, "all-violations", "--domain", h.domain); !strings.Contains(out, "0 violations") {
		t.Fatalf("a freshly generated multilingual domain must be clean:\n%s", out)
	}

	relocated := filepath.Join(h.workDir, "ci", "checkout-q", "counter-project")
	copyTree(t, h.proj, relocated)
	relocatedDomain := filepath.Join(relocated, "domains", "counter")
	if out, err := h.runIn(relocated, h.bin, "all-violations", "--domain", relocatedDomain); err != nil || !strings.Contains(out, "0 violations") {
		t.Fatalf("the same multilingual project at another path must stay clean: %v\n%s", err, out)
	}
	// Both language views of the case journal exist, so the check had something to read.
	for _, language := range []string{"en", "ru"} {
		matches, _ := filepath.Glob(filepath.Join(h.domain, "docs", "gen", "evidence", language, "cases", "*.md"))
		if len(matches) == 0 {
			t.Errorf("no %s evidence case journal was published", language)
		}
	}
}
