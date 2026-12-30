package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/selfspec"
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

// syncSelf is the sync-self command writing to the given streams.
func syncSelf(args []string, stdout, stderr io.Writer) error {
	return syncRequirements("sync-self", "self-hosting domain directory (default: "+defaultDomainRel+"); MUST be a domain with self_hosting=true in manifest.json", args, stdout, stderr,
		func(domainDir string) (syncSource, error) {
			// internal/selfspec.Requirements mirrors ONE graph by construction: a sync
			// onto any other domain would silently create hundreds of unrelated nodes.
			// The manifest alone decides: a graph written before a change of languages
			// loads only as a projection.
			manifest, err := loader.LoadManifestIfPresent(loader.ManifestPath(graphPathForDomain(domainDir)))
			if err != nil {
				return syncSource{}, err
			}
			if manifest == nil || !manifest.SelfHosting {
				return syncSource{}, fmt.Errorf("%s is not the self-hosting domain (manifest.json self_hosting != true) — this command only syncs internal/selfspec.Requirements onto the engine's own domains/hotam-spec-self", domainDir)
			}
			return syncSource{name: "internal/selfspec.Requirements", pkg: "ontology", requirements: selfspec.Requirements}, checkSelfspecBinaryFresh(domainDir)
		})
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

// specMDPath returns the absolute path to a domain's docs/gen/SPEC.md — the
// same relative location spec_md_current.go's specMDRelPath names.
func specMDPath(domainDir string) string {
	return filepath.Join(domainDir, "docs", "gen", "SPEC.md")
}
