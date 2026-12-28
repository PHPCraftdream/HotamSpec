# HotamSpec

HotamSpec is a framework for authoring executable requirements and projecting
their evidence. Each requirement is an atomic statement tied to code and, where
declared, to real test executions. The framework checks structural contracts;
it does not infer semantic completeness from matching words or a passing
fixture corpus.

## Status

Early release: while the version is 0.x, commands and file formats may change between minor versions; see
[CHANGELOG.md](CHANGELOG.md). The project describes itself with its own tool; how much
of its own spec is enforced, what is still debt and what awaits a human
decision is generated, not written here: run `hotam status` and read
`domains/hotam-spec-self/docs/gen/UNENFORCED.md` and `docs/gen/TENSIONS.md`.

## Quick start

Install the CLI from a clone of this repo (see [Install](#install)), with
`$(go env GOPATH)/bin` on your `PATH`:

```bash
go install ./cmd/hotam
```

One end-to-end consumer path (verified in full in the
[consumer quickstart](docs/QUICKSTART-CONSUMER.md)):

1. `hotam init-project my-project` — scaffolds base domain `main` under
   `domains/main` with the named `"profile": "atoms"` manifest (discipline
   full + requirements-as-code + self-executing atoms), an empty graph, and a
   `spec/` Go module. Then `cd my-project`.
2. In `domains/main/spec/model/`, write a method with a doc phrase, and a one-line test:
   `hotamspec.Fact(t, Init().BirthYear, BirthYear(1987))`.
3. `hotam sync-domain --domain domains/main` — dry-run by default (prints a
   diff-hash), then re-run with
   `--today <YYYY-MM-DD> --confirm-hash <hash>` to land it.
4. `hotam gen-spec --domain domains/main --spec` — regenerate the docs.
5. `hotam all-violations --domain domains/main` → `0 violations — graph clean`.

The generated claim (e.g. **"Birth year — 1987."**) is derived from the
method's doc phrase plus the executed value — never hand-written. Change the
value in the method and the test, re-run, and the text follows. See
[QUICKSTART-CONSUMER.md](docs/QUICKSTART-CONSUMER.md) for the full verified
walkthrough.

Beyond that happy path, the same quickstart covers each of these (or see
[AUTHORED-SPEC-CONTRACT.md §13](docs/AUTHORED-SPEC-CONTRACT.md#13-atomic-multilingual-and-conformance-specifications)):

- Bool relations via `hotamspec.Holds(t, predicate, evidence...)`, with
  `hotamspec.Expect(false)` and `// not:` doc lines — see the quickstart's
  [Bool relations](docs/QUICKSTART-CONSUMER.md#bool-relations-holds).
- Multi-step narratives via `hotamspec.NewScenario` (`.Given`/`.When`/`.Then`) —
  see [Multi-step scenarios](docs/QUICKSTART-CONSUMER.md#multi-step-scenarios).
- Multilingual atoms via `>>>>> lang=` doc blocks (`en`/`ru`/`zh`) — see the
  quickstart's
  [Multilingual atoms](docs/QUICKSTART-CONSUMER.md#multilingual-atoms).
- Rule/case atoms via `hotamspec.WithCase` (requires `conformance.rule_cases`
  in the manifest) — see
  [Rule/case atoms (WithCase)](docs/QUICKSTART-CONSUMER.md#rulecase-atoms-withcase).
- Authored reader documents via `conformance.document_sections`: stable section/
  block identities, shared Go text references and explicitly selected examples.
  Concrete `ClauseIDs` scope witnesses without treating method traceability as
  complete proof; technical diagnostics stay in linked evidence.
- Inspecting failures with `hotam evidence` / `hotam findings` without
  publishing a false passing SPEC — see
  [Evidence and findings](docs/QUICKSTART-CONSUMER.md#evidence-and-findings).

The `hotam` CLI keeps the bookkeeping around this core: the requirement
registry (`graph.json`), links from each requirement to the code that
implements it and the test that proves it, structural checks, and generated
docs. Conflicting requirements are kept open as explicit `Conflict` nodes,
never silently dropped.

> Background: an earlier Python prototype of this methodology lives in the git
> history (it was superseded by this Go implementation, which is now the
> canonical one). It is referenced only for historical context, not as a
> supported artifact.

## Install

```bash
go install github.com/PHPCraftdream/HotamSpec/cmd/hotam@latest
```

This puts the `hotam` binary in `$GOBIN` (or `$(go env GOPATH)/bin`). It requires
Go 1.25+ (see `go.mod`). `@latest` resolves to the newest release tag; to pin what you install, use
`@v0.1.0` or `@<commit>`, or build from a clone (see [Build](#build) below). Prebuilt binaries for
Linux, macOS and Windows are attached to each
[release](https://github.com/PHPCraftdream/HotamSpec/releases).

### Version

```bash
hotam version
# or
hotam --version
```

Prints `hotam dev (commit: unknown, built: unknown)` for a plain `go build` or `go install`.
Release builds inject the version (and commit/build date) via `-ldflags`:

```bash
go build -ldflags "-X main.version=v0.1.0 -X main.commit=abc1234 -X main.buildDate=2026-07-12" \
  -o bin/hotam ./cmd/hotam
```

### Tagging a release

A release is made only by the project owner's decision: date the version's section in `CHANGELOG.md`, merge it, wait for
green CI on the default branch, then push a tag `v0.x.y` on that commit. The `Release` workflow runs every CI job on the
tag and, only if all pass, builds and publishes the binaries with the version, commit and date injected.

## Build

```bash
go build -o bin/hotam ./cmd/hotam
```

or, without producing a binary:

```bash
go run ./cmd/hotam <command> [flags] [args]
```

## CLI commands

The `hotam` binary (see `cmd/hotam/main.go`) implements these commands:

```
hotam init <dir> [--name <domain-name>] [--profile consumer|full]
        Scaffold a new domain: a genuinely EMPTY graph.json (0 nodes;
        all-violations=0 by construction -- task #364 retired the earlier
        auto-seeded Stakeholder + SETTLED Requirement), manifest.json
        (defaults to the consumer gen-spec profile, matching init-project),
        docs/gen/, and a README.md pointing at the next commands to run.
        --profile full overrides to the heavier framework-self-hosting doc
        set. <dir> may be anywhere on disk — it does not need to live under
        this repository or contain a domains/ ancestor.

hotam init-project <dir> [--domain <name>] [--today YYYY-MM-DD]
        Bootstrap an external business project's full Hotam-Spec layout in
        one call: scaffold a base domain under <dir>/domains/<name> (default
        <name>=main, empty graph -- 0 nodes, task #364), write the project-root
        marker (.hotam-spec-project), and render the root crystal
        (CLAUDE.md/AGENTS.md/GEMINI.md) + all docs/gen/* via gen-spec. Defaults
        to --discipline full (BORN FULLY OBLIGATED: scaffolds spec/go.mod + the
        vendored hotamspec recorder, so every SETTLED requirement carries a
        scenario-narrated verified_by test from the start; pass --discipline ""
        for a bare soft-discipline domain matching `hotam init`). Refuses to
        overwrite an existing project marker or CLAUDE.md. <dir> may be anywhere
        on disk.

hotam use <domain-name>
        Set the active-domain preference for the current project: records
        {"active_domain": "<name>"} in the project-root marker so a bare
        `hotam <command>` (no --domain) targets the chosen domain. Refuses
        if <root>/domains/<name>/graph.json does not exist.

hotam gen-spec [--domain <path>] [--today YYYY-MM-DD] [--claude-md <path>]
                [--profile consumer|full]
        Generate all docs/gen/*.md for a domain graph.
        --profile overrides the domain's manifest.json gen_profile for this
        run (without rewriting it): consumer skips thinking/*.md, Planned
        tool pages, and empty atoms docs for a leaner consumer-facing
        output; full is the default, backward-compatible output. Omitted
        (empty) resolves from the domain's manifest, defaulting to full.

hotam what-now [--domain <path>] [--limit N] [--today YYYY-MM-DD]
        Print the top-N diagnosed signals (default 20).

hotam apply-proposal <proposal.json> --domain <path> --today YYYY-MM-DD [--batch <dir>]
        Apply a proposal to a domain graph. Low-level: does not regenerate
        docs — run gen-spec after, or use land instead. With --batch <dir>,
        every *.json in <dir> is applied atomically in filename order
        (all-or-nothing): if any proposal fails the graph is untouched.

hotam land <proposal.json> --domain <path> --today YYYY-MM-DD [--claude-md <path>] [--batch <dir>]
        Apply a proposal, regenerate docs/gen for the domain, then re-check
        all invariants in one step. With --batch <dir>, every *.json in <dir>
        is applied atomically in filename order and docs are regenerated
        exactly once (not once per proposal).

hotam gate <target-anchor> [--domain <path>]
        Select a Tier-1 test subset for a target node.

hotam all-violations [--domain <path>]
        Print all invariant violations; exit 1 if any are found.

hotam evidence [--domain <path>] [--json] [--write]
        Execute fresh authored evidence, retaining input/actual/expected,
        source pins, implementation context, and per-test pass/fail/skip.
        --write saves compact EVIDENCE.md and FINDINGS.md views plus linked
        evidence/<lang>/requirements/ and evidence/<lang>/cases/ detail pages.
        --json emits the full machine report; --json --write also saves the
        optional docs/gen/evidence.json packet. Failures remain visible and
        return nonzero. This never mutates the graph or publishes a false pass.

hotam findings <list|show|review> [finding-id] [--domain <path>] [--json]
        Inspect the current generated findings. Review records explicit human
        kind/status/rationale/decision-reference separately under
        docs/reviews/finding-reviews.json; the original observations/verdict
        stay immutable and a changed finding ID does not inherit old notes.
        The findings CLI reads the optional packet produced by --json --write
        and says whether it is current, stale or unknown.

hotam req <show|list|search|context|related> [args] [--domain <path>] [--json]
        Compact agentic read interface over the domain graph
        (hotam req -h for details).

hotam brief <anchor-id> [--domain <path>] [--today YYYY-MM-DD] [--json]
        Single-call orientation brief for any anchor (Requirement, Conflict,
        or Assumption): full card + one-hop neighborhood + freshness (for
        Requirements), replacing req show + req context + req related + due.

hotam due [--domain <path>] [--today YYYY-MM-DD] [--json]
        Advisory report of OVERDUE and NEVER-REVIEWED SETTLED requirements.
        Never gates; exit code always 0.

hotam status [--domain <path>] [--today YYYY-MM-DD] [--json]
        Single-shot compact summary combining what-now's top action + debt,
        due's freshness counts, and all-violations' violation count, so an
        agent doesn't need to run all three separately. Never gates; exit
        code always 0.

hotam inspect [--domain <path>] [--json] [--limit N] [--min-score N]
        Advisory listing of semantic conflict candidates with evidence
        (shared-assumption clusters, entity-state suspects, lexical claim
        overlap, axis co-reference). --min-score (default 5) suppresses
        low-signal candidates; 0 shows all. Never gates; exit code always 0.

hotam confront <text> [--domain <path>] [--file <path>] [--proposal <path>] [--json]
        CONFRONT step of the mediation loop: checks a candidate claim for
        lexical overlap with SETTLED requirements (duplicate guard) and
        REJECTED history (anti-relitigation) before anything is written.
        <text> is a quoted positional; --file <path> reads a long draft.
        --proposal <path> confronts a full draft proposal JSON file instead:
        runs both the lexical check AND a structural check (shared-assumption
        / axis overlap) against the proposal's kind; mutually exclusive with
        <text>/--file. Opposite-marker words alone are lexical_suspicion;
        authored shared links strengthen relatedness to linked_suspicion.
        Explicit unresolved Conflict carriers naming both requirements are
        formal_conflict and are the only hard blockers in write paths.
        `confront` itself remains advisory; exit code always 0.

hotam propose <requirement|rejection|stakeholder|axis|assumption|conflict> [flags]
        Draft a proposal JSON from flags (schema knowledge lives in the
        tool, not agent memory), run an automatic CONFRONT check before
        writing, and optionally --land (apply+regen+reverify) in the same
        call. Kinds: requirement (--id, --claim, --owner, --status, …),
        rejection (--requirement-id, --reason, --replaced-by), stakeholder
        (--id, --name, --domain, --why), axis (--slug, --description),
        assumption (--id, --statement, --status, --owner), conflict (--axis,
        --context, --members, --resolver). Other complex kinds
        (ConflictTransition, EntityType, …) keep the hand-authored-JSON path
        (hotam land <file.json>).

hotam sync-self [--domain <path>] [--today YYYY-MM-DD] [--confirm-hash <hex>]
                [--reason "..."] [--ack-conflict <C-id>] [--decision-ref "..."] [--json]
        Mirror internal/selfspec.Requirements (the Go registry) onto
        domains/hotam-spec-self/graph.json — the engine's own self-hosting
        domain, and only that domain. Default mode is dry-run: computes the
        pending ADDED/CHANGED SyncReport, previews the confront/pre-post-
        violation/append-only gates, and prints a diff-hash; writes nothing.
        Pass the printed hash back via --confirm-hash (with --today) to write
        for real, after re-verifying the hash against the current on-disk
        state and a stale-binary check (run via `go run ./cmd/hotam sync-self`
        to always be fresh).

hotam vendor-ontology --domain <path>
        Copy the engine's canonical minimal Requirement + Registry[T] mirror
        (internal/ontology/canon) into <domain>/spec/hotamontology/
        {requirement,registry}.go, banner-stamped do-not-edit. Requires
        <domain>/spec/go.mod to already exist (the domain's own Go module
        for its authored spec/ tree); idempotent, always overwrites with the
        current canon. Infrastructure prerequisite for a consumer domain to
        author its own Go requirements registry (see the "middle path" in
        CLAUDE.md's founding-canvas step 6).

hotam scaffold-registrydump --domain <path>
        Write <domain>/spec/registrydump/main.go, a minimal Go program that
        imports the domain's own spec/ module root package's Requirements
        registry plus the vendored spec/hotamontology package, and prints
        json.Marshal(Requirements.All()) to stdout. Requires spec/go.mod and
        an already-vendored spec/hotamontology (run vendor-ontology first);
        idempotent. Bridges the module boundary hotam sync-domain needs to
        read a consumer domain's own Go requirements registry.

hotam sync-domain --domain <path> [--today YYYY-MM-DD] [--confirm-hash <hex>]
                   [--reason "..."] [--ack-conflict <C-id>] [--decision-ref "..."] [--json]
        Mirror a CONSUMER domain's own Go requirements registry
        (<domain>/spec/requirements.go, read via a `go run ./registrydump`
        subprocess inside the domain's own spec/ module) onto that domain's
        graph.json — the domain-scoped generalization of sync-self. Same
        dry-run-by-default / --confirm-hash handshake and confront/
        pre-post-violation/append-only gate order as sync-self. Declaring
        `"requirements_authority": "code"` in the domain's manifest.json
        then locks apply-proposal/land out of hand-authoring
        Requirement/Rejection proposals for that domain (the consumer-domain
        analogue of sync-self's own self-hosting lock).

hotam version | hotam --version
        Print the hotam binary version (see Version above).
```

`--domain` resolution (see `cmd/hotam/common.go`'s `resolveDomain`): an
explicit `--domain <path>` always wins; otherwise a `HOTAM_DOMAIN` env var
names a domain by name; otherwise a per-project preference recorded in
`.hotam-spec-project` (set via `hotam use <name>`, or set automatically by
`init-project` at scaffold time) is used; only when none of these is set
does `--domain` fall back to `domains/hotam-spec-self` (this repository's
own default). Tiers 2 and 3 emit one stderr notice so a bare command never
silently targets an unexpected domain.

## Tests

Full suite (everything, including e2e, real-domain renders, and subprocess tests):

```bash
go test -timeout 30m ./...
go vet ./...
go test -race ./...
```

Fast layer (same tests; the slow ones skip themselves under `-short`):

```bash
go test -short ./...
```

Tests that scaffold full domains, render the whole crystal/docs pipeline,
build real test binaries, or spawn real `go build`/`go test` subprocesses
carry a `testing.Short()` gate at the top with an explicit reason, e.g.:

```go
if testing.Short() {
    t.Skip("renders the full hotam-spec-self crystal/docs pipeline; skipped in -short")
}
```

so they always run in the full suite and only skip under `-short`. Note:
cmd/hotam's sync-self round-trip tests (`TestCmdSyncSelf_*`) do not skip
under `-short` yet and currently dominate the fast layer's wall time.

## Repository structure

```
cmd/hotam/            CLI entry point and subcommands
internal/
  ontology/           graph node types (Requirement, Conflict, Assumption, ...)
  loader/             graph.json reader
  proposal/           validation and application of Proposed* structures
  invariants/         check_* graph invariants
  diagnose/           signal computation (what-now, inspect, confront)
  gate/               Tier-1 test selection by anchor
  generator/          docs/gen/*.md generation from the graph
  freshness/          OVERDUE / NEVER-REVIEWED reporting (due)
  query/              compact read interface (req)
  methodology/        methodology reference data
  registry/           tool registry
  paths/              project-root resolution
domains/
  hotam-spec-self/    the methodology modeling itself
docs/                 reference docs (incl. PROPOSAL-REFERENCE.md, QUICKSTART-CONSUMER.md)
```

## Agent workflow loop

1. `hotam what-now` — learn the prioritized next action.
2. Draft a JSON proposal — format in `docs/PROPOSAL-REFERENCE.md`.
3. `hotam apply-proposal <file.json> --domain <path> --today YYYY-MM-DD` — apply
   (or use `hotam land` to also regenerate docs and re-check invariants).
4. `hotam gen-spec --domain <path>` — regenerate documentation from the graph
   (already done by `land`; run separately if you used `apply-proposal`).
5. `hotam all-violations --domain <path>` — confirm the graph stays structurally
   sound.

Hand-editing `graph.json` is not allowed — every change goes through
`apply-proposal` / `land` (see `CONTRIBUTING.md`).

## License

Dual-licensed under MIT OR Apache-2.0 — see `LICENSE-MIT` and `LICENSE-APACHE`.
