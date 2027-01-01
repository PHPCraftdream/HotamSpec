# HotamSpec

HotamSpec keeps requirements as executable code. A rule is a method of an object; the test that runs the method also
generates the rule's text, so the values in the text always come from executed code. What is not a rule of one object is
held by checks, scenarios and tests, and what only a person can judge is marked as such.

```go
// Birth year
func (h Human) BirthYear() BirthYear { return h.Born }
```

```go
func TestBirthYear(t *testing.T) {
	hotamspec.Fact(t, Init().BirthYear, BirthYear(1987))
}
```

From these two the engine derives the requirement **"Birth year — 1987."**, its id `R-human-birth-year` and its links to
the method and the test. You write the model, the phrase and the test by hand; `hotam` writes the text and the documents.

What it does not do: it does not generate your code or tests, and it does not decide whether a phrase means what the
method does. It shows the phrase, the code and the test together (`hotam mirror`) and records the verdict of the
person or model that read them.

## Status

Early release: while the version is 0.x, commands and file formats may change between minor versions; see
[CHANGELOG.md](CHANGELOG.md). The project describes itself, in English and Russian, with the tools
its users get; how many of its requirements execute themselves, how much is enforced, what is still debt and what awaits a human
decision is generated, not written here: run `hotam status` and read
`domains/hotam-spec-self/docs/gen/UNENFORCED.md` and `docs/gen/TENSIONS.md`.

## Quick start

You need Go 1.25+. Install the CLI, with `$(go env GOPATH)/bin` on your `PATH`:

```bash
go install github.com/PHPCraftdream/HotamSpec/cmd/hotam@latest
```

The whole path, with every file and the expected output, is in the [consumer quickstart](docs/QUICKSTART-CONSUMER.md);
CI executes its commands. In short:

1. `hotam init-project my-project`, then `cd my-project` — a project with an empty base domain `main` in the `atoms`
   profile and a `spec/` Go module.
2. In `domains/main/spec/model/`, create the two files of the quickstart's
   [first atom](docs/QUICKSTART-CONSUMER.md#3-write-the-first-atom), `human.go` and `human_test.go`: the method with its
   phrase and the test shown above, with the types and imports around them.
3. `hotam sync-domain --domain domains/main` — a dry run that prints the new requirements and a diff-hash. Repeat with
   `--today <YYYY-MM-DD> --confirm-hash <hash>` to write them and regenerate the documents.
4. `hotam gen-spec --domain domains/main --claude-md CLAUDE.md --spec` — render the documents again on demand.
5. `hotam all-violations --domain domains/main` → `0 violations — graph clean`.

Change 1987 to 1990 in `Init` (`human.go`), which the method reads, and in the test, repeat step 3, and the text follows.

## Documentation

| Read | For |
|---|---|
| [QUICKSTART-CONSUMER.md](docs/QUICKSTART-CONSUMER.md) | the first requirement, from an empty directory |
| [DESCRIBING-ANY-SPEC.md](docs/DESCRIBING-ANY-SPEC.md) | functions with parameters, state, tables of cases, prose rules, checking meaning, the analyst's acceptance |
| [Worked examples](docs/demo/README.md) | complete small domains that CI runs |
| [AUTHORED-SPEC-CONTRACT.md](docs/AUTHORED-SPEC-CONTRACT.md) | the exact rules: links, atoms, languages, conformance, evidence |
| [MANIFEST-REFERENCE.md](docs/MANIFEST-REFERENCE.md) | every key of a domain's `manifest.json`, and the environment variables |
| [PROPOSAL-REFERENCE.md](docs/PROPOSAL-REFERENCE.md) | the JSON of assumptions, conflicts, decisions and other graph changes |
| [CONTRIBUTING.md](CONTRIBUTING.md) | working on the framework itself |

Beyond the first requirement:

- Bool relations via `hotamspec.Holds(t, predicate, evidence...)`, with
  `hotamspec.Expect(false)` and `// not:` doc lines — see the quickstart's
  [Bool relations](docs/QUICKSTART-CONSUMER.md#bool-relations-holds).
- Multi-step narratives via `hotamspec.NewScenario` (`.Given`/`.When`/`.Then`) —
  see [Multi-step scenarios](docs/QUICKSTART-CONSUMER.md#multi-step-scenarios).
- Multilingual atoms via `>>>>> lang=` doc blocks (`en`/`ru`/`zh`) — see the
  quickstart's
  [Multilingual atoms](docs/QUICKSTART-CONSUMER.md#multilingual-atoms). The framework's own rules are the
  worked example: [English](domains/hotam-spec-self/docs/gen/SPEC.md), [Russian](domains/hotam-spec-self/docs/gen/SPEC.ru.md).
- Rule/case atoms via `hotamspec.WithCase` (requires `conformance.rule_cases`
  in the manifest) — see
  [Rule/case atoms (WithCase)](docs/QUICKSTART-CONSUMER.md#rulecase-atoms-withcase).
- A reader's document with your own sections and chosen examples
  (`conformance.document_sections`) — see the
  [contract §13](docs/AUTHORED-SPEC-CONTRACT.md#13-atomic-multilingual-and-conformance-specifications).
- What the examples leave out (`hotam gaps`) and whether a phrase matches its code (`hotam mirror`) — see
  [DESCRIBING-ANY-SPEC.md](docs/DESCRIBING-ANY-SPEC.md#what-the-examples-leave-out-hotam-gaps).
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
Go 1.25+ (see `go.mod`). No version is released yet, so `@latest` installs the newest commit of the
default branch; to pin what you install, use `@<commit>`, or build from a clone (see [Build](#build) below).

### Version

```bash
hotam version
# or
hotam --version
```

Prints `hotam dev (commit: unknown, built: unknown)` for a plain `go build` or `go install`;
`go version -m "$(command -v hotam)"` then names the installed module version.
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

`hotam -h` prints every command with all its flags; [framework/tools/INDEX.md](framework/tools/INDEX.md) has a page for
each. Commands that write take a per-project lock and refuse a graph that was edited by hand.

| Command | What it does |
|---|---|
| **Start** | |
| `hotam init-project` | a new project: base domain, `spec/` module, root `CLAUDE.md`/`AGENTS.md`/`GEMINI.md` |
| `hotam init` | one more empty domain, without the project files |
| `hotam use` | choose the active domain, so `--domain` can be left out |
| **Requirements from code** | |
| `hotam sync-domain` | read the atoms and `spec/requirements.go`, show the difference, write it after `--confirm-hash` |
| `hotam gen-spec` | regenerate the documents; `--spec` also runs the tests and renders `SPEC.md` |
| `hotam gaps` | what the examples of a rule do not show yet: an edge, a "no" case, an unreached line |
| `hotam mirror` | show a phrase beside its code and test; record a reading or the analyst's acceptance; report what went stale |
| `hotam evidence`, `hotam findings` | run the tests, keep inputs and results, failures included; review what differs |
| **What to do and what is wrong** | |
| `hotam status`, `hotam what-now` | the state in a few lines; the prioritized next actions |
| `hotam all-violations` | every broken rule; exit code 1 if there are any |
| `hotam due` | requirements whose review date has passed |
| **Read the graph** | |
| `hotam req`, `hotam brief` | show, list, search; one requirement, conflict or assumption with its surroundings |
| `hotam inspect`, `hotam confront` | likely conflicts in the graph; a new claim against what is accepted or already rejected |
| `hotam gate` | the tests that cover one node |
| **Change the graph** (assumptions, conflicts, decisions; requirements too, in a domain without code authority) | |
| `hotam propose` | draft a proposal from flags |
| `hotam land` | apply a proposal, regenerate the documents and check again |
| `hotam apply-proposal` | only apply it |
| **Maintain** | |
| `hotam upgrade` | after a new engine version: refresh the vendored files and the documents |
| `hotam vendor-recorder`, `hotam vendor-ontology`, `hotam scaffold-registrydump` | the single steps `init-project` and `upgrade` do for you |
| `hotam sync-self` | `sync-domain` for this repository's own domain |
| `hotam version` | the version of the binary |

`--domain` resolution (see `cmd/hotam/common.go`'s `resolveDomain`): an
explicit `--domain <path>` always wins; otherwise a `HOTAM_DOMAIN` env var
names a domain by name; otherwise a per-project preference recorded in
`.hotam-spec-project` (set via `hotam use <name>`, or set automatically by
`init-project` at scaffold time) is used; only when none of these is set
does `--domain` fall back to `domains/hotam-spec-self` (this repository's
own default). Tiers 2 and 3 emit one stderr notice so a bare command never
silently targets an unexpected domain.

## Tests

```bash
go test -short ./...           # fast layer: slow tests skip themselves
go test -timeout 30m ./...     # everything
```

CI runs the full suite on every pull request. The rules for new tests are in [CONTRIBUTING.md](CONTRIBUTING.md).

## Repository structure

```
cmd/hotam/            CLI entry point and subcommands
internal/
  ontology/           graph node types (Requirement, Conflict, Assumption, ...)
  loader/             graph.json and manifest.json
  proposal/           validation and application of Proposed* structures
  invariants/         check_* graph invariants
  rules/              the rules those checks apply, as atoms with examples
  gate/               reading and running a domain's code and tests; Tier-1 test selection
  recorder/           the hotamspec recorder vendored into domains
  selfspec/           the framework's own requirements; discovery of atoms
  generator/          generated documents and the root crystals
  localization/       fixed texts in en, ru, zh
  evidence/           evidence and findings
  conformance/        source clauses, profiles, compositions
  mirror/, gaps/      readings of phrase against code; missing examples
  diagnose/           signals (what-now, inspect, confront)
  freshness/          review calendar (due)
  query/              read interface (req)
  methodology/        methodology reference data and the tool registry's entries
domains/
  hotam-spec-self/    the methodology modeling itself
docs/                 the documents listed above, plans and reviews
```

## Agent workflow loop

1. `hotam what-now` — the prioritized next action.
2. Change what it asks for: a requirement in code (the method, its phrase, its test), anything else as a proposal
   (`hotam propose` or a JSON file, see [PROPOSAL-REFERENCE.md](docs/PROPOSAL-REFERENCE.md)).
3. Show the difference to the person who decides: `hotam sync-domain` prints it as a dry run.
4. After approval write it: `hotam sync-domain ... --confirm-hash <hash>`, or `hotam land <file.json>`. Both regenerate
   the documents and check the graph again.
5. `hotam all-violations` — 0 before the change is merged.

`graph.json` is never edited by hand: a write is refused when it does not match `graph.lock`.

## License

Dual-licensed under MIT OR Apache-2.0 — see `LICENSE-MIT` and `LICENSE-APACHE`.
