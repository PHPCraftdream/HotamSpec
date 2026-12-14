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
	runIn := func(dir, name string, args ...string) (string, error) {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = dir
		cmd.Env = env
		out, err := cmd.CombinedOutput()
		return string(out), err
	}
	hotam := func(dir string, args ...string) string {
		t.Helper()
		out, err := runIn(dir, binPath, args...)
		if err != nil {
			t.Fatalf("hotam %s: %v\n%s", strings.Join(args, " "), err, out)
		}
		return out
	}

	proj := filepath.Join(workDir, "library-project")
	hotam(workDir, "init-project", proj, "--domain", "library", "--today", "2026-12-14")
	domain := filepath.Join(proj, "domains", "library")
	specDir := filepath.Join(domain, "spec")

	// Rule cases are opt-in per domain (conformance.rule_cases).
	manifestPath := filepath.Join(domain, "manifest.json")
	manifest, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	patched := strings.Replace(string(manifest), `"profile": "atoms"`, `"profile": "atoms", "conformance": {"rule_cases": true}`, 1)
	if patched == string(manifest) {
		t.Fatalf("manifest has no atoms profile to extend: %s", manifest)
	}
	if err := os.WriteFile(manifestPath, []byte(patched), 0o644); err != nil {
		t.Fatal(err)
	}

	modelDir := filepath.Join(specDir, "model")
	if err := os.MkdirAll(modelDir, 0o755); err != nil {
		t.Fatal(err)
	}
	modelPath := filepath.Join(modelDir, "library.go")
	if err := os.WriteFile(modelPath, []byte(foreignLibraryModel), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(modelDir, "library_test.go"), []byte(foreignLibraryTests), 0o644); err != nil {
		t.Fatal(err)
	}
	if out, err := runIn(specDir, "go", "test", "-count=1", "./..."); err != nil {
		t.Fatalf("the authored spec's own tests must pass first: %v\n%s", err, out)
	}

	// sync-domain is a dry run until it is given the hash it printed.
	sync := func() {
		t.Helper()
		dry := hotam(proj, "sync-domain", "--domain", domain)
		hash := regexp.MustCompile(`diff-hash: ([0-9a-f]{64})`).FindStringSubmatch(dry)
		if hash == nil {
			t.Fatalf("sync-domain dry run printed no diff-hash:\n%s", dry)
		}
		out := hotam(proj, "sync-domain", "--domain", domain, "--today", "2026-12-14", "--confirm-hash", hash[1])
		if !strings.Contains(out, "0 violations") {
			t.Fatalf("sync-domain must land with 0 violations:\n%s", out)
		}
	}
	sync()
	genSpec := func(extra ...string) {
		t.Helper()
		args := append([]string{"gen-spec", "--domain", domain, "--claude-md", "CLAUDE.md", "--today", "2026-12-14"}, extra...)
		hotam(proj, args...)
	}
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
