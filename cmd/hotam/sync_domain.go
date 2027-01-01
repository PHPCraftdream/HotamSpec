package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/registry"
)

// cmdSyncDomain implements `hotam sync-domain --domain <path>` (task #366,
// RAC2 Phase B: "Go-code-only authority" for a CONSUMER domain's own
// Requirements, generalizing `hotam sync-self`/cmd/hotam/sync_self.go from
// the engine's self-hosting registry to any domain that has adopted the
// spec/requirements.go + spec/hotamontology Go-authoring path (R-domain-
// founded-in-wave-order step 6's "middle path" in the root CLAUDE.md).
//
// sync-domain's shape is deliberately modeled 1-in-1 on sync-self: same
// dry-run-by-default / --confirm-hash handshake, same gate order (7 confront
// -> 8 pre/post-violation-diff -> 9 append-only), same transactional
// snapshot/rollback machinery (writeSnapshot, write_tx.go).
// It differs in exactly ONE structural way sync-self does not need: instead
// of reading a package-global Go registry the ENGINE binary was compiled
// with (selfspec.Requirements), sync-domain must reach ACROSS a Go module
// boundary into the domain's own separate spec/ module (per NEW-2-bis, this
// engine never wires a cross-module `replace` to bridge that gap directly).
// It does this the same way internal/gate/test_exec.go already bridges the
// identical module-boundary problem to execute a domain's verified_by
// tests: subprocess-exec `go run ./registrydump` INSIDE the domain's own
// spec/ module (see runRegistryDump below), capture its stdout as JSON,
// unmarshal into []ontology.Requirement, and build an in-process
// *registry.Registry[ontology.Requirement] from that -- which is then
// handed to the SAME (now-parameterized, see internal/selfspec/merge.go
// merge.go+sync.go) selfspec.MergeIntoGraph/SyncGraph sync-self itself
// calls, so the two commands' core sync mechanics can never drift apart.
//
// Deliberately NOT ported from sync-self: the stale-binary guard
// (selfspec.SourceFiles/SourceFileFor, gate 1 of sync-self). That guard
// exists ONLY because go:embed freezes internal/selfspec's own Go source
// into the compiled `hotam` binary at BUILD time, so a stale prebuilt binary
// can silently run against an outdated in-memory registry -- see
// selfspec/embed.go's own doc comment. sync-domain has no such freeze point:
// every invocation re-executes `go run ./registrydump` fresh (a real,
// uncached subprocess build+run, exactly like `go run ./cmd/hotam sync-self`
// itself is always fresh), so the entire "stale embedded binary" failure
// class this guard exists to catch is structurally impossible for this
// command -- there is nothing frozen at hotam's own build time for it to
// compare against.
//
// Gate order before any write (mirroring sync-self's own, minus the
// self-hosting-only stale-binary gate 1): registrydump(0) -> confront(7) ->
// pre/post-violations(8) -> append-only(9).
func cmdSyncDomain(args []string) error {
	return syncDomain(args, os.Stdout, os.Stderr)
}

// syncDomain is the sync-domain command writing to the given streams.
func syncDomain(args []string, stdout, stderr io.Writer) error {
	return syncRequirements("sync-domain", "consumer domain directory (default: "+defaultDomainRel+")", args, stdout, stderr,
		func(domainDir string) (syncSource, error) {
			// A failed dump is an error here, never a silently empty registry that
			// would make the sync look like "nothing to sync".
			reg, stakeholders, err := domainDumpFromSubprocess(domainDir)
			return syncSource{name: "the domain's spec/requirements.go registry", pkg: "hotamontology", requirements: reg, stakeholders: stakeholders}, err
		})
}

// --- Gate 0: registry dump (the structural difference from sync-self) ---

// domainRegistrySubprocessTimeout bounds how long `go run ./registrydump` is
// given to compile and execute inside the domain's own spec/ module — a real
// (uncached, per NEW-2-bis's module-boundary constraint) `go run` compile,
// so this is deliberately generous, mirroring internal/gate's own
// defaultTestExecTimeout sizing rationale (test_exec.go) for the identical
// "loaded host, real go compile" concern.
const domainRegistrySubprocessTimeout = 180 * time.Second

// domainRegistryFromSubprocess is gate 0: it locates <domainDir>/spec/
// (the domain's own separate Go module carrying registrydump/main.go,
// scaffolded by `hotam scaffold-registrydump`), runs `go run ./registrydump`
// inside it, decodes its stdout as a JSON []ontology.Requirement array, and
// builds a fresh in-process *registry.Registry[ontology.Requirement] from
// it — the exact registry shape internal/selfspec.MergeIntoGraph/SyncGraph
// already accept as of their task #366 parameterization.
//
// Every failure mode (missing spec/ dir, missing registrydump, a subprocess
// that exits non-zero, or output that is not valid JSON) is surfaced as a
// SPECIFIC, actionable error naming what went wrong and where — never
// silently swallowed into an empty registry, which would make SyncGraph
// report "0 entries to sync" indistinguishable from "the registry genuinely
// already matches the graph" (the task brief's explicit anti-goal).
func domainRegistryFromSubprocess(domainDir string) (*registry.Registry[ontology.Requirement], error) {
	reg, _, err := domainDumpFromSubprocess(domainDir)
	return reg, err
}

// domainDumpFromSubprocess is domainRegistryFromSubprocess plus the
// Stakeholders registry. registrydump stdout is either the legacy bare
// Requirement array (a domain without Stakeholders, or an old scaffold) or
// the envelope {"requirements":[...],"stakeholders":[...]} (see
// registrydumpEnvelopeTemplate); the first non-space byte tells them apart.
func domainDumpFromSubprocess(domainDir string) (*registry.Registry[ontology.Requirement], []ontology.Stakeholder, error) {
	specDir := filepath.Join(domainDir, "spec")
	if _, err := os.Stat(specDir); err != nil {
		if os.IsNotExist(err) {
			return nil, nil, fmt.Errorf("registry dump: %s does not exist — this domain has not adopted the spec/requirements.go Go-authoring path yet (see R-domain-founded-in-wave-order step 6)", specDir)
		}
		return nil, nil, fmt.Errorf("registry dump: stat %s: %w", specDir, err)
	}
	registrydumpDir := filepath.Join(specDir, "registrydump")
	if _, err := os.Stat(registrydumpDir); err != nil {
		if os.IsNotExist(err) {
			return nil, nil, fmt.Errorf("registry dump: %s does not exist — run `hotam scaffold-registrydump --domain %s` first", registrydumpDir, domainDir)
		}
		return nil, nil, fmt.Errorf("registry dump: stat %s: %w", registrydumpDir, err)
	}

	stdout, err := runRegistryDump(specDir)
	if err != nil {
		return nil, nil, err
	}

	entries, stakeholders, err := readRegistryDump(stdout)
	if err != nil {
		return nil, nil, fmt.Errorf("registry dump: %s: %w\noutput was:\n%s", registrydumpDir, err, boundedForError(stdout))
	}
	seenStk := map[string]bool{}
	for _, s := range stakeholders {
		if s.ID == "" {
			return nil, nil, fmt.Errorf("registry dump: %s produced a stakeholder with an empty ID — refusing to sync it", registrydumpDir)
		}
		if seenStk[s.ID] {
			return nil, nil, fmt.Errorf("registry dump: %s produced a duplicate stakeholder ID %q — refusing to sync it", registrydumpDir, s.ID)
		}
		seenStk[s.ID] = true
	}

	reg := registry.New[ontology.Requirement]()
	for _, e := range entries {
		if e.ID == "" {
			return nil, nil, fmt.Errorf("registry dump: %s produced an entry with an empty ID — refusing to build a registry from it", registrydumpDir)
		}
		if _, dup := reg.Get(e.ID); dup {
			// registry.Registry.MustRegister PANICS on a duplicate name (see
			// internal/registry/registry.go) -- that is the right contract for
			// a package registering its OWN literals at init() time (a
			// programmer error caught immediately at startup), but this
			// registry is built from EXTERNAL, subprocess-produced JSON at
			// runtime, so a malformed dump must surface as an ordinary error
			// here, never as an unrecovered panic that crashes `hotam`
			// mid-command. A real registrydump built from a real
			// hotamontology.Registry can never itself emit a duplicate (that
			// registry's own MustRegister already panics inside the
			// subprocess at registration time) -- this guards against a
			// hand-broken or future non-Registry-backed registrydump program.
			return nil, nil, fmt.Errorf("registry dump: %s produced a duplicate requirement ID %q — refusing to build a registry from it", registrydumpDir, e.ID)
		}
		reg.MustRegister(e.ID, e)
	}
	return reg, stakeholders, nil
}

// readRegistryDump reads what a bridge prints: the array of requirements or the object
// of both lists. A list that is missing, null or misspelt is a broken bridge, not an
// empty registry.
func readRegistryDump(stdout []byte) (requirements []ontology.Requirement, stakeholders []ontology.Stakeholder, err error) {
	dump := bytes.TrimSpace(stdout)
	list := func(name string, raw json.RawMessage, into any) error {
		if !bytes.HasPrefix(bytes.TrimSpace(raw), []byte("[")) {
			return fmt.Errorf("%s: not a valid JSON array", name)
		}
		if err := json.Unmarshal(raw, into); err != nil {
			return fmt.Errorf("%s: not a valid JSON array of them: %w", name, err)
		}
		if err := loader.CheckRepeatedKeys(raw, into); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
		return nil
	}
	if string(dump) == "null" {
		return nil, nil, nil // the nil slice of a bridge that prints its requirements alone
	}
	if !bytes.HasPrefix(dump, []byte("{")) {
		return requirements, nil, list("the requirements", dump, &requirements)
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(dump, &fields); err != nil {
		return nil, nil, fmt.Errorf("not a valid JSON {requirements, stakeholders} envelope: %w", err)
	}
	if err := loader.CheckRepeatedKeys(dump, fields); err != nil {
		return nil, nil, err
	}
	for name := range fields {
		if name != "requirements" && name != "stakeholders" {
			return nil, nil, fmt.Errorf("unknown field %q: the envelope holds the lists requirements and stakeholders", name)
		}
	}
	err = errors.Join(list("requirements", fields["requirements"], &requirements), list("stakeholders", fields["stakeholders"], &stakeholders))
	return requirements, stakeholders, err
}

// appendDomainStakeholders appends to g every dumped stakeholder whose ID is
// absent from g.Stakeholders and returns them as added. Append-only: an
// existing graph stakeholder is never rewritten or removed, even if the code
// declaration differs.
func appendDomainStakeholders(g *ontology.Graph, dumped []ontology.Stakeholder) []ontology.Stakeholder {
	have := map[string]bool{}
	next := 0
	for _, s := range g.Stakeholders {
		have[s.ID] = true
		if s.DeclOrder >= next {
			next = s.DeclOrder + 1
		}
	}
	var added []ontology.Stakeholder
	for _, s := range dumped {
		if have[s.ID] {
			continue
		}
		s.DeclOrder = next
		next++
		g.Stakeholders = append(g.Stakeholders, s)
		added = append(added, s)
	}
	return added
}

// runRegistryDump spawns `go run ./registrydump` with cmd.Dir=specDir — the
// module-boundary bridge (the execution session's runner applies the
// identical "subprocess-exec inside the OTHER module's own directory"
// principle to execute a domain's verified_by tests; this is the same
// mechanism applied to a one-shot dump program instead of a test binary).
// Returns the subprocess's raw stdout on success (exit 0); any non-zero
// exit, timeout, or failure to even start `go` is a specific, named error
// carrying stderr/stdout so a broken registrydump program (a compile error
// in the domain's own spec/requirements.go, for instance) is immediately
// diagnosable rather than surfacing as an opaque "sync-domain failed".
func runRegistryDump(specDir string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), domainRegistrySubprocessTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "run", "./registrydump")
	cmd.Dir = specDir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := gate.RunBounded(cmd)
	if ctx.Err() == context.DeadlineExceeded {
		return nil, fmt.Errorf("registry dump: `go run ./registrydump` in %s timed out after %s", specDir, domainRegistrySubprocessTimeout)
	}
	if err != nil {
		return nil, fmt.Errorf("registry dump: `go run ./registrydump` in %s failed: %w\nstderr:\n%s\nstdout:\n%s",
			specDir, err, boundedForError(stderr.Bytes()), boundedForError(stdout.Bytes()))
	}
	return stdout.Bytes(), nil
}

const maxErrorOutputBytes = 4000

// boundedForError trims subprocess output embedded in an error message to a
// bounded size, mirroring internal/gate/test_exec.go's boundOutput (same
// rationale: an error string must never balloon to an unbounded blob, and
// the trailing lines are usually the most informative — a compiler error or
// a panic's final frame lives at the end).
func boundedForError(b []byte) string {
	s := strings.TrimSpace(string(b))
	if len(s) <= maxErrorOutputBytes {
		return s
	}
	return "...(truncated)...\n" + s[len(s)-maxErrorOutputBytes:]
}
