package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/registry"
	"github.com/PHPCraftdream/HotamSpec/internal/selfspec"
	"github.com/PHPCraftdream/HotamSpec/internal/writelock"
)

// cmdSyncSelf implements `hotam sync-self`: the RAC-B2 (task #349) CLI that
// finally exercises internal/selfspec.SyncGraph (RAC-B1, task #348) as a real
// authority-flip command — mirroring internal/selfspec.Requirements' current
// state ONTO domains/hotam-spec-self/graph.json, the engine's own
// self-hosting domain.
//
// Unlike `hotam land`, which applies a resolver-authored ProposedRequirement
// JSON, sync-self's "proposal" is implicit: the Go registry itself (edited by
// hand across requirements_<topic>.go files) IS the change, and this command
// mechanically projects it onto the graph exactly the way `hotam apply-
// proposal`/`hotam land` project a JSON proposal. It is scoped EXCLUSIVELY to
// the self-hosting domain (see the --domain validation below) — this is not a
// general "sync a Go registry onto any graph" tool.
//
// Two modes:
//
//   - dry-run (DEFAULT, no --confirm-hash): computes the SyncReport a real
//     run would produce, renders it human-readably, runs every gate (7-10)
//     as PREVIEW diagnostics, prints "diff-hash: <hex>", and writes NOTHING.
//   - confirm (--confirm-hash <hex>): recomputes the SyncReport + hash from
//     the CURRENT on-disk state (which may have moved since the dry-run),
//     refuses on any mismatch, then runs the full gate sequence for real and
//     — only if every gate passes — writes graph.json + graph.lock, re-runs
//     gen-spec, and re-verifies with all-violations. Any failure AFTER the
//     write triggers a rollback to the pre-write snapshot (the exact same
//     transactional machinery `hotam land` uses — see land.go's
//     writeSnapshot, write_tx.go).
//
// Gate order before any write (task brief's point 10, strictly enforced):
// stale-binary(1) -> confront(7) -> pre/post-violations(8) -> append-only(9).
func cmdSyncSelf(args []string) error {
	return syncSelf(args, os.Stdout, os.Stderr)
}

// syncSelf is the sync-self command writing to the given streams: the report
// and messages to stdout, or to stderr under --json, which keeps stdout for
// the one JSON document.
func syncSelf(args []string, stdout, stderr io.Writer) (finalErr error) {
	fs := newFlagSet("sync-self")
	domain := fs.String("domain", "", "self-hosting domain directory (default: "+defaultDomainRel+"); MUST be a domain with self_hosting=true in manifest.json")
	today := fs.String("today", "", "date in YYYY-MM-DD format (required in --confirm-hash mode)")
	confirmHash := fs.String("confirm-hash", "", "the diff-hash printed by a prior --dry-run; supplying it switches sync-self from dry-run into the real, disk-writing mode")
	reason := fs.String("reason", "", "free-text reason recorded in the graph.lock note alongside the sync summary (optional)")
	ackConflict := fs.String("ack-conflict", "", "cite an existing Conflict node (C-...) whose members cover a confront-gate hit — overrides the confront-gate refusal")
	decisionRef := fs.String("decision-ref", "", "free-text reference to where a human decision was recorded — overrides the confront-gate refusal and is persisted as a HistoryEntry on each affected requirement")
	asJSON := fs.Bool("json", false, "emit machine-readable JSON")
	if err := parseCommandFlags(fs, args, 0); err != nil {
		return err
	}

	domainDir, err := resolveDomain(*domain)
	if err != nil {
		return err
	}
	if *confirmHash != "" {
		release, err := writelock.Acquire(domainDir)
		if err != nil {
			return err
		}
		defer release()
	}

	// --- Gate 0: this domain must genuinely be the self-hosting one. ---
	// internal/selfspec.Requirements mirrors ONE graph by construction (see
	// that package's own doc comment) — running sync against any other
	// domain would silently CREATE hundreds of unrelated nodes (SyncGraph's
	// ADDED path has no "wrong domain" detection of its own).
	// The manifest alone decides: a graph written before a change of languages
	// loads only as a projection.
	gp := graphPathForDomain(domainDir)
	manifest, err := loader.LoadManifestIfPresent(loader.ManifestPath(gp))
	if err != nil {
		return fmt.Errorf("sync-self: %w", err)
	}
	if manifest == nil || !manifest.SelfHosting {
		return fmt.Errorf("sync-self: %s is not the self-hosting domain (manifest.json self_hosting != true) — this command only syncs internal/selfspec.Requirements onto the engine's own domains/hotam-spec-self", domainDir)
	}

	// --- Gate 1: stale-binary guard. ---
	// Compares the build-time-embedded copy of internal/selfspec's own
	// source files (selfspec.SourceFiles) against the SAME files read fresh
	// off disk in the engine repo right now. A mismatch means this binary
	// was compiled from an older (or newer, or just different) copy of the
	// registry than what's on disk — `go run ./cmd/hotam sync-self` always
	// compiles fresh so it trivially passes; a stale prebuilt hotam(.exe)
	// does not.
	if err := checkSelfspecBinaryFresh(domainDir); err != nil {
		return err
	}

	// --- Compute the SyncReport + diff-hash from the CURRENT on-disk state. ---
	// "before" is a fresh independent load (never mutated) so the append-
	// only guard (gate 9) and the pre-mutation violation baseline (gate 8)
	// both compare against a genuinely untouched snapshot; "after" is a
	// SEPARATE fresh load that SyncGraph mutates in place — reloading twice
	// is the simple, unambiguous stand-in for a deep-clone helper (see this
	// function's own doc comment / the task brief's point 3).
	syncToday := *today
	if syncToday == "" {
		syncToday = time.Now().Format("2006-01-02")
	}
	before, err := loader.LoadGraphForCodeProjection(gp)
	if err != nil {
		return fmt.Errorf("sync-self: load pre-sync graph: %w", err)
	}
	after, err := loader.LoadGraphForCodeProjection(gp)
	if err != nil {
		return fmt.Errorf("sync-self: load working graph: %w", err)
	}
	// One session for the whole command: the same code is compiled once.
	session := gate.NewExecutionSession()
	defer func() { finalErr = errors.Join(finalErr, session.Close()) }()
	invariants.UseSession(before, session)
	invariants.UseSession(after, session)
	reg, err := mergeSelfAtoms(before, selfspec.Requirements)
	if err != nil {
		return fmt.Errorf("sync-self: discover atoms: %w", err)
	}
	report, err := selfspec.SyncGraph(after, reg, syncToday)
	if err != nil {
		return fmt.Errorf("sync-self: SyncGraph: %w", err)
	}
	if err := loader.ValidateGraph(after); err != nil {
		return fmt.Errorf("sync-self: validate projected graph: %w", err)
	}

	diffHash, err := computeSyncDiffHash(gp, report, nil)
	if err != nil {
		return fmt.Errorf("sync-self: compute diff hash: %w", err)
	}

	// --- Gates 7-10, run as PREVIEW diagnostics in dry-run, for real otherwise. ---
	ackOpts := landAckOptions{AckConflict: *ackConflict, DecisionRef: *decisionRef}
	gateReport, gateErr := runSyncGates(domainDir, before, after, report, ackOpts)
	gateReport.RatchetViolations, err = domainRatchetViolations(domainDir, syncToday)
	if err != nil {
		return fmt.Errorf("sync-self: check ratchets: %w", err)
	}

	run := &syncRun{
		cmd: "sync-self", source: "internal/selfspec.Requirements",
		session: session, domainDir: domainDir, graphPath: gp, after: after, report: report,
		diffHash: diffHash, gates: gateReport, gateErr: gateErr, ack: ackOpts, out: stdout,
	}
	if *asJSON {
		run.out, run.jsonOut = stderr, stdout
	}
	return run.finish(*confirmHash, *today, *reason)
}

// checkSelfspecBinaryFresh is gate 1 (the stale-binary guard): it compares
// every file embedded in selfspec.SourceFiles against the SAME file read
// fresh off disk from the ENGINE repository's own internal/selfspec/
// directory, byte for byte. domainDir is expected to be the self-hosting
// domain (<repoRoot>/domains/hotam-spec-self by construction — see
// repoRootForDomain's tier-1 rule), so repoRootForDomain(domainDir) resolves
// the engine repo root regardless of whether this process's CWD happens to be
// the repo root (it is not, in general — a `hotam` binary can be invoked from
// anywhere).
func checkSelfspecBinaryFresh(domainDir string) error {
	repoRoot := repoRootForDomain(domainDir)
	selfspecDir := filepath.Join(repoRoot, "internal", "selfspec")

	entries, err := selfspec.SourceFiles.ReadDir(".")
	if err != nil {
		return fmt.Errorf("sync-self: read embedded selfspec source list: %w", err)
	}
	var stale []string
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		embedded, err := selfspec.SourceFiles.ReadFile(name)
		if err != nil {
			return fmt.Errorf("sync-self: read embedded %s: %w", name, err)
		}
		diskPath := filepath.Join(selfspecDir, name)
		disk, err := os.ReadFile(diskPath)
		if err != nil {
			// A file the binary was built with that is no longer on disk (or
			// unreadable) is itself staleness — surfaced the same way as a
			// content mismatch, not swallowed.
			stale = append(stale, name+" (disk read failed: "+err.Error()+")")
			continue
		}
		if !fsio.TextEqual(embedded, disk) {
			stale = append(stale, name)
		}
	}
	if len(stale) > 0 {
		sort.Strings(stale)
		return fmt.Errorf(
			"sync-self: stale binary; run via `go run ./cmd/hotam sync-self` or rebuild — this binary's embedded internal/selfspec source differs from %s for: %s",
			selfspecDir, strings.Join(stale, ", "))
	}
	return nil
}

// mergeSelfAtoms mirrors sync-domain's pre-SyncGraph atom merge
// (cmd/hotam/sync_domain.go): when the domain opts into self-executing
// atoms, discovered atoms are ADDED to the hand registry (overrides keyed by
// implemented_by[0], REJECTED entries carried through verbatim), and any
// previous non-REJECTED requirement that lost its atom must have explicit
// REJECTED/replaces metadata first — graph append-only, no new machinery.
// A domain without the atom opt-in is returned unchanged (honest no-op).
func mergeSelfAtoms(before *ontology.Graph, hand *registry.Registry[ontology.Requirement]) (*registry.Registry[ontology.Requirement], error) {
	if !before.SelfExecutingAtoms {
		return hand, nil
	}
	reg, err := selfspec.DiscoverAtomsFor(before, hand)
	if err != nil {
		return nil, err
	}
	if err := refuseLostAtoms(before.Requirements, reg, "ontology"); err != nil {
		return nil, err
	}
	return reg, nil
}

// specMDPath returns the absolute path to a domain's docs/gen/SPEC.md — the
// same relative location spec_md_current.go's specMDRelPath names.
func specMDPath(domainDir string) string {
	return filepath.Join(domainDir, "docs", "gen", "SPEC.md")
}
