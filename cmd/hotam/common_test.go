package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/paths"
	"github.com/PHPCraftdream/HotamSpec/internal/proposal"
)

// chdirAndRestore changes the process CWD to dir for the duration of the
// calling test, restoring the original CWD via t.Cleanup. Mirrors
// internal/paths' own unexported test helper of the same name (that one is
// package-private to internal/paths, so cmd/hotam needs its own copy for the
// same pattern — used by tests that need a hermetic, marker-less CWD to
// isolate CWD-based project-root resolution, e.g.
// TestCmdLand_AutoCrystal_RepoRootIsDomainDir in land_test.go). Pre-existing
// gap: this test file already called chdirAndRestore without ever defining
// it in this package — fixed here as a mechanical, behavior-neutral addition
// (unrelated to task #364's own seed/docs-gen changes) so cmd/hotam's own
// test binary compiles at all.
func chdirAndRestore(t *testing.T, dir string) {
	t.Helper()
	orig, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = os.Chdir(orig)
	})
}

// seedOwnerStakeholder adds a Stakeholder with ID "owner" to the domain at
// domainDir, via the ordinary proposal pipeline. Task #364 removed
// initDomain's auto-seeded Stakeholder ("owner") + Requirement
// ("R-domain-exists") — a fresh `hotam init` domain is now genuinely empty
// (0 nodes, R-empty-content-wellformed) — so any test fixture that lands a
// further proposal using the "owner" id by convention (mirroring the retired
// seed's Stakeholder id) must seed it itself first, or
// check_no_dangling_requirement_owner fires on that fixture's own proposal.
// This is test-fixture plumbing only, not a reintroduction of the retired
// production auto-seed.
func seedOwnerStakeholder(t *testing.T, domainDir, today string) {
	t.Helper()
	if err := proposal.Apply(graphPathForDomain(domainDir), today, proposal.ProposedStakeholder{
		ID:     "owner",
		Name:   "Domain Owner",
		Domain: "test fixture owner",
	}); err != nil {
		t.Fatalf("seedOwnerStakeholder: %v", err)
	}
}

// seedReviewCadenceDays keeps seeded requirements outside the DUE-SOON window.
const seedReviewCadenceDays = 180

// addDaysLocal returns date+days (YYYY-MM-DD), or date unchanged if unparsable.
func addDaysLocal(date string, days int) string {
	t, err := time.Parse("2006-01-02", date)
	if err != nil {
		return date
	}
	return t.AddDate(0, 0, days).Format("2006-01-02")
}

// seedPlaceholderRequirement adds a minimal SETTLED, PROSE/INHERENTLY_PROSE
// Requirement under the given id directly via the proposal pipeline (not
// through cmdLand/cmdApplyProposal, so it does not interfere with a caller's
// own gate-behavior assertions). Used where a test needs a second, harmless,
// pre-existing Requirement id to satisfy check_conflict_min_two_members
// (every Conflict needs >= 2 distinct member requirements) — mirroring the
// role initDomain's now-retired seed Requirement ("R-domain-exists") used to
// play as an always-present second member in these fixtures. Precondition:
// a Stakeholder "owner" must already exist in the domain (e.g. via
// seedOwnerStakeholder), since this requirement's Owner is "owner".
func seedPlaceholderRequirement(t *testing.T, domainDir, today, id string) {
	t.Helper()
	if err := proposal.Apply(graphPathForDomain(domainDir), today, proposal.ProposedRequirement{
		ID:             id,
		Claim:          fmt.Sprintf("%s is a placeholder test-fixture requirement.", id),
		Owner:          "owner",
		Status:         "SETTLED",
		Why:            "Test fixture placeholder — a second, harmless pre-existing Requirement for Conflict-membership tests.",
		Enforcement:    "PROSE",
		Enforceability: "INHERENTLY_PROSE",
		LastReviewedAt: today,
		ReviewAfter:    addDaysLocal(today, seedReviewCadenceDays),
		// R-review-mark-carries-evidence: last_reviewed_at/review_after on a
		// Requirement proposal require non-empty evidence, or the gate refuses
		// (a freshness stamp with no evidence is indistinguishable from an
		// administrative date backfill riding along a routine content edit).
		Evidence: []string{"test fixture backfill — seedPlaceholderRequirement"},
	}); err != nil {
		t.Fatalf("seedPlaceholderRequirement(%s): %v", id, err)
	}
}

// seedMinimalRequirement seeds domainDir with the SAME shape of content
// initDomain used to auto-seed before task #364 removed it: one Stakeholder
// "owner" (via seedOwnerStakeholder) plus one SETTLED, PROSE/
// INHERENTLY_PROSE Requirement ("R-domain-exists") whose id matches no
// framework-internal atoms prefix. It exists for tests whose actual subject
// is profile-based (or otherwise content-shaped) doc-generation behavior —
// e.g. consumer-vs-full skipping, or a REQUIREMENTS.md content assertion —
// which needs a genuinely non-empty, non-framework-internal domain to
// exercise meaningfully. A truly empty domain (bare initDomain, this same
// task) now skips EVERY docs/gen/ projection outright, which would mask
// exactly the behavior those tests exist to prove.
func seedMinimalRequirement(t *testing.T, domainDir, domainName, today string) {
	t.Helper()
	seedOwnerStakeholder(t, domainDir, today)
	if err := proposal.Apply(graphPathForDomain(domainDir), today, proposal.ProposedRequirement{
		ID:             "R-domain-exists",
		Claim:          fmt.Sprintf("The %q domain shall exist as a valid, invariant-clean Hotam-Spec graph.", domainName),
		Owner:          "owner",
		Status:         "SETTLED",
		Why:            "Test fixture requirement (mirrors initDomain's retired auto-seed) — minimal non-empty, non-framework-internal content for profile/content-behavior tests.",
		Enforcement:    "PROSE",
		Enforceability: "INHERENTLY_PROSE",
		LastReviewedAt: today,
		ReviewAfter:    addDaysLocal(today, seedReviewCadenceDays),
		// R-review-mark-carries-evidence: last_reviewed_at/review_after on a
		// Requirement proposal require non-empty evidence, or the gate refuses
		// (a freshness stamp with no evidence is indistinguishable from an
		// administrative date backfill riding along a routine content edit).
		Evidence: []string{"test fixture backfill — seedMinimalRequirement"},
	}); err != nil {
		t.Fatalf("seedMinimalRequirement: %v", err)
	}
}

// captureStdout redirects os.Stdout to a pipe for the duration of fn, returning
// whatever fn wrote to stdout. Same process-global constraint as captureStderr:
// tests using it MUST NOT call t.Parallel().
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	orig := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stdout = w
	outC := make(chan string)
	go func() {
		var buf strings.Builder
		_, _ = io.Copy(&buf, r)
		outC <- buf.String()
	}()
	fn()
	w.Close()
	os.Stdout = orig
	return <-outC
}

// captureStderr redirects os.Stderr to a pipe for the duration of fn, returning
// whatever fn wrote to stderr. It is process-global (os.Stderr is a single
// *os.File), so tests using it MUST NOT call t.Parallel() — but a non-parallel
// test never runs concurrently with any other test in the binary, so this is
// safe. The reader goroutine drains the pipe so the writer never blocks.
func captureStderr(t *testing.T, fn func()) string {
	t.Helper()
	orig := os.Stderr
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe: %v", err)
	}
	os.Stderr = w
	outC := make(chan string)
	go func() {
		var buf strings.Builder
		_, _ = io.Copy(&buf, r)
		outC <- buf.String()
	}()
	fn()
	w.Close()
	os.Stderr = orig
	return <-outC
}

// markerWithActiveDomain writes a marker file carrying active_domain=<name> into
// dir and returns its path, for tier-3 setup in the resolveDomain tests.
func markerWithActiveDomain(t *testing.T, dir, name string) string {
	t.Helper()
	p := filepath.Join(dir, paths.MarkerFilename)
	if err := paths.WriteActiveDomain(p, name); err != nil {
		t.Fatalf("seed marker: %v", err)
	}
	return p
}

// TestResolveDomain_ExplicitDomainWins is tier 1: a non-empty --domain is
// resolved verbatim via filepath.Abs with NO project-root resolution attempt
// and NO stderr notice — byte-identical to pre-active-domain behavior.
func TestResolveDomain_ExplicitDomainWins(t *testing.T) {
	// Not parallel: captureStderr mutates process-global os.Stderr.
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	rel := filepath.Join("some", "relative", "domain")
	want, err := filepath.Abs(rel)
	if err != nil {
		t.Fatal(err)
	}
	var (
		got    string
		gotErr error
	)
	stderr := captureStderr(t, func() {
		got, gotErr = resolveDomain(rel)
	})
	if gotErr != nil {
		t.Fatalf("resolveDomain(--domain) errored: %v", gotErr)
	}
	if got != want {
		t.Errorf("resolveDomain(--domain) = %q, want abs %q", got, want)
	}
	if stderr != "" {
		t.Errorf("tier 1 must be silent (no stderr), got:\n%s", stderr)
	}
	// Belt-and-suspenders: cwd is unchanged (no side effect).
	if now, _ := os.Getwd(); now != cwd {
		t.Errorf("resolveDomain(--domain) changed CWD: %q -> %q", cwd, now)
	}
}

// TestResolveDomain_FourTierPriority exercises the full tier 2/3/4 chain in
// isolation (no binary spawn): HOTAM_DOMAIN env > marker > legacy default, with
// the legacy default silent and tiers 2-3 emitting a stderr notice. The project
// root is pinned via HOTAM_SPEC_PROJECT_ROOT (R1) so resolution is deterministic.
func TestResolveDomain_FourTierPriority(t *testing.T) {
	// Not parallel: captureStderr mutates process-global os.Stderr; t.Setenv
	// for HOTAM_SPEC_PROJECT_ROOT/HOTAM_DOMAIN steers ProjectRoot resolution.

	// Tier 4: legacy default, silent. No env, no marker in the root.
	t.Run("tier4_legacy_default_silent", func(t *testing.T) {
		root := t.TempDir()
		t.Setenv(paths.EnvProjectRoot, root)
		t.Setenv(paths.EnvActiveDomain, "")
		var got string
		stderr := captureStderr(t, func() {
			g, err := resolveDomain("")
			if err != nil {
				t.Fatalf("resolveDomain: %v", err)
			}
			got = g
		})
		want := filepath.Join(root, "domains", defaultDomainName)
		if got != want {
			t.Errorf("tier4 = %q, want %q", got, want)
		}
		if stderr != "" {
			t.Errorf("tier 4 (legacy default) must be silent, got stderr:\n%s", stderr)
		}
	})

	// Tier 3: marker wins over legacy default, with a stderr notice.
	t.Run("tier3_marker_wins_and_reports", func(t *testing.T) {
		root := t.TempDir()
		t.Setenv(paths.EnvProjectRoot, root)
		t.Setenv(paths.EnvActiveDomain, "")
		markerWithActiveDomain(t, root, "marked")
		var got string
		stderr := captureStderr(t, func() {
			g, err := resolveDomain("")
			if err != nil {
				t.Fatalf("resolveDomain: %v", err)
			}
			got = g
		})
		want := filepath.Join(root, "domains", "marked")
		if got != want {
			t.Errorf("tier3 = %q, want %q", got, want)
		}
		if !strings.Contains(stderr, "resolved domain: marked") || !strings.Contains(stderr, ".hotam-spec-project marker") {
			t.Errorf("tier3 should report marker resolution on stderr, got:\n%s", stderr)
		}
	})

	// Tier 2: HOTAM_DOMAIN env wins, with a stderr notice, even if a marker
	// is ALSO present (env precedence over marker).
	t.Run("tier2_env_wins_over_marker_and_reports", func(t *testing.T) {
		root := t.TempDir()
		t.Setenv(paths.EnvProjectRoot, root)
		t.Setenv(paths.EnvActiveDomain, "envdomain")
		// Marker present but must be overridden by the env var.
		markerWithActiveDomain(t, root, "marked")
		var got string
		stderr := captureStderr(t, func() {
			g, err := resolveDomain("")
			if err != nil {
				t.Fatalf("resolveDomain: %v", err)
			}
			got = g
		})
		want := filepath.Join(root, "domains", "envdomain")
		if got != want {
			t.Errorf("tier2 = %q, want %q (env over marker)", got, want)
		}
		if !strings.Contains(stderr, "resolved domain: envdomain") || !strings.Contains(stderr, "HOTAM_DOMAIN env") {
			t.Errorf("tier2 should report env resolution on stderr, got:\n%s", stderr)
		}
		if strings.Contains(stderr, ".hotam-spec-project marker") {
			t.Errorf("tier2 should NOT report the marker (env won), got:\n%s", stderr)
		}
	})

	// Tier 1: explicit --domain wins over ALL of env + marker + legacy, with no
	// stderr and no project-root resolution (the root env above is irrelevant).
	t.Run("tier1_explicit_wins_over_all", func(t *testing.T) {
		root := t.TempDir()
		t.Setenv(paths.EnvProjectRoot, root)
		t.Setenv(paths.EnvActiveDomain, "envdomain")
		markerWithActiveDomain(t, root, "marked")
		rel := filepath.Join("explicit", "domain")
		want, err := filepath.Abs(rel)
		if err != nil {
			t.Fatal(err)
		}
		var got string
		stderr := captureStderr(t, func() {
			g, err := resolveDomain(rel)
			if err != nil {
				t.Fatalf("resolveDomain: %v", err)
			}
			got = g
		})
		if got != want {
			t.Errorf("tier1 = %q, want abs %q", got, want)
		}
		if stderr != "" {
			t.Errorf("tier 1 must be silent even with env+marker present, got:\n%s", stderr)
		}
	})

	// N5: a bare --domain NAME (no path separator) that does not exist on
	// disk gets an advisory stderr hint suggesting the domains/<name> path —
	// review-6 R6-f issue 3. This tier-1 branch never fails the command; the
	// hint is purely informational.
	t.Run("tier1_bare_missing_name_gets_hint", func(t *testing.T) {
		// cwd-relative: run from a fresh temp dir so "hotam-spec-self" (or
		// whatever bare name we pass) is guaranteed absent there.
		cwd, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		tmp := t.TempDir()
		if err := os.Chdir(tmp); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chdir(cwd) })

		var got string
		stderr := captureStderr(t, func() {
			g, err := resolveDomain("hotam-spec-self")
			if err != nil {
				t.Fatalf("resolveDomain: %v", err)
			}
			got = g
		})
		want, err := filepath.Abs("hotam-spec-self")
		if err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("resolveDomain(bare name) = %q, want abs %q (hint must not change the returned path)", got, want)
		}
		if !strings.Contains(stderr, `--domain "hotam-spec-self"`) || !strings.Contains(stderr, `did you mean "domains/hotam-spec-self"`) {
			t.Errorf("expected N5 hint mentioning the bare name and the domains/<name> suggestion, got stderr:\n%s", stderr)
		}
	})

	// N5 negative case 1: a --domain VALUE containing a path separator must
	// NOT get the hint even if it doesn't exist, because a path (as opposed
	// to a bare name) is not the "looks like hotam use's NAME arg" mistake
	// the hint targets.
	t.Run("tier1_path_with_separator_no_hint_even_if_missing", func(t *testing.T) {
		rel := filepath.Join("domains", "does-not-exist-either")
		var stderr string
		stderr = captureStderr(t, func() {
			if _, err := resolveDomain(rel); err != nil {
				t.Fatalf("resolveDomain: %v", err)
			}
		})
		if stderr != "" {
			t.Errorf("a --domain value containing a path separator must not get the N5 hint, got stderr:\n%s", stderr)
		}
	})

	// N5 negative case 2: a bare single-segment name that DOES exist on disk
	// (a legitimately named directory checked out at CWD) must NOT get a
	// spurious hint.
	t.Run("tier1_bare_name_that_exists_no_hint", func(t *testing.T) {
		cwd, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		tmp := t.TempDir()
		if err := os.Chdir(tmp); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chdir(cwd) })

		if err := os.Mkdir(filepath.Join(tmp, "acme"), 0o755); err != nil {
			t.Fatal(err)
		}

		stderr := captureStderr(t, func() {
			if _, err := resolveDomain("acme"); err != nil {
				t.Fatalf("resolveDomain: %v", err)
			}
		})
		if stderr != "" {
			t.Errorf("a bare name that resolves to a REAL existing directory must not get the N5 hint (false positive), got stderr:\n%s", stderr)
		}
	})

	// Empty marker (legacy/empty file) degrades to the silent legacy default.
	t.Run("empty_marker_falls_through_silently", func(t *testing.T) {
		root := t.TempDir()
		t.Setenv(paths.EnvProjectRoot, root)
		t.Setenv(paths.EnvActiveDomain, "")
		emptyMarker := filepath.Join(root, paths.MarkerFilename)
		if err := os.WriteFile(emptyMarker, []byte{}, 0o644); err != nil {
			t.Fatal(err)
		}
		var got string
		stderr := captureStderr(t, func() {
			g, err := resolveDomain("")
			if err != nil {
				t.Fatalf("resolveDomain: %v", err)
			}
			got = g
		})
		want := filepath.Join(root, "domains", defaultDomainName)
		if got != want {
			t.Errorf("empty marker should fall through to legacy default, got %q want %q", got, want)
		}
		if stderr != "" {
			t.Errorf("empty marker fall-through must be silent, got:\n%s", stderr)
		}
	})
}

func TestParseCommandFlags_ChecksEveryDateFlag(t *testing.T) {
	t.Parallel()
	for _, name := range dateFlags {
		fs := newFlagSet("x")
		fs.String(name, "", "")
		err := parseCommandFlags(fs, []string{"--" + name, "2026-02-30"}, 0)
		if err == nil || !strings.Contains(err.Error(), "--"+name) {
			t.Errorf("--%s 2026-02-30: want a refusal, got %v", name, err)
		}
	}
}
