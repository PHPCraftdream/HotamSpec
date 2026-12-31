# Quickstart for consumers

This is the path for a team that wants to **use** Hotam-Spec to hold a shared, disciplined understanding of its own system — requirements, owners, open tensions — via the `hotam` Go CLI, in your own repo. If you *are* self-hosting inside a clone of the HotamSpec repo (`domains/hotam-spec-self`), see the [root README](../README.md) instead. Everything below is CLI-only; no AI agent is required.

## Part 1 — the short path

A run from zero to a live requirement whose generated prose is derived from executed code. The blocks
marked `quickstart:` in this file are executed by CI, in order (`cmd/hotam/quickstart_e2e_test.go`),
so they cannot drift from the engine. Copy them as they are; replace only `<YYYY-MM-DD>` with today's
date and `<hex>` with the diff-hash the previous command printed. Run everything from the directory
each step leaves you in.

### 1. Install the CLI

You need Go 1.25+:

<!-- quickstart:skip installs from the network; the test builds the CLI from the checkout itself -->
```bash
go install github.com/PHPCraftdream/HotamSpec/cmd/hotam@latest
```

`go install` puts `hotam` in `$(go env GOPATH)/bin` (or `$GOBIN`); that directory must be on your
`PATH`. Running a domain's tests needs Go too.

### 2. Scaffold the project

In the directory where the project should live:

<!-- quickstart:run -->
```bash
hotam init-project my-project
cd my-project
```

This scaffolds a base domain `main` under `domains/main`: a manifest with `"profile": "atoms"`
(expanding at load to `discipline: "full"`, `requirements_authority: "code"`,
`self_executing_atoms: true` and the consumer gen-spec profile), an EMPTY 0-node `graph.json`, a
`spec/` Go module (vendored `hotamspec` recorder, `hotamontology` mirror, `registrydump` bridge,
empty `requirements.go`), `docs/gen/SPEC.md`, and the root crystal
`CLAUDE.md`/`AGENTS.md`/`GEMINI.md`.

It also seeds what the first `sync-domain` needs: `spec/stakeholders.go` registers a requirement
owner (default id `owner`) and the manifest's `"atom_defaults"` names it. No manual registration step
is required. To use another owner, pass `--owner alice` at init time, or later edit both
`spec/stakeholders.go` and `atom_defaults.owner` in `domains/main/manifest.json`.

### 3. Write the first atom

Two files in the project: the method in `domains/main/spec/model/`, and its test in a `_test.go`
file next to it (`go test` only runs `_test.go`). The doc comment is the phrase of the requirement.

**`domains/main/spec/model/human.go`**

<!-- quickstart:file domains/main/spec/model/human.go -->
```go
package model

type BirthYear int

type Human struct {
	Born BirthYear
}

func Init() Human { return Human{Born: 1987} }

// Birth year
func (h Human) BirthYear() BirthYear { return h.Born }
```

**`domains/main/spec/model/human_test.go`**

<!-- quickstart:file domains/main/spec/model/human_test.go -->
```go
package model

import (
	"testing"

	"main-spec/hotamspec"
)

func TestBirthYear(t *testing.T) {
	hotamspec.Fact(t, Init().BirthYear, BirthYear(1987))
}
```

### 4. Test, then look at what would be written

`sync-domain` is a dry run by default. `-C` runs the tests inside the domain's own Go module without
leaving the project root:

<!-- quickstart:run -->
```bash
go test -C domains/main/spec ./...
hotam sync-domain --domain domains/main --today <YYYY-MM-DD>
```

The report names the new nodes and ends with a diff-hash:

<!-- quickstart:output -->
```
DRY RUN
[ADDED] R-human-birth-year
diff-hash:
```

### 5. Write it

Show the report to the owner. After approval, repeat the command with the hash:

<!-- quickstart:run -->
```bash
hotam sync-domain --domain domains/main --today <YYYY-MM-DD> --confirm-hash <hex>
```

<!-- quickstart:output -->
```
1 added requirement(s), 1 stakeholder(s) added
sync-domain landed: graph synced, docs regenerated, 0 violations
```

### 6. Read the generated text

`sync-domain` has already regenerated the docs. To re-render them on demand (`--spec` requires a real
passing test run):

<!-- quickstart:run -->
```bash
hotam gen-spec --domain domains/main --claude-md CLAUDE.md --spec
```

The claim is **derived, never hand-written**. The root `CLAUDE.md` now contains:

<!-- quickstart:contains CLAUDE.md -->
```
- R-human-birth-year — Birth year — 1987. [E] ← TestBirthYear
```

and the page of the model package shows the rule with its recorded result:

<!-- quickstart:contains domains/main/docs/gen/spec/model.md -->
```
### Birth year — 1987.
```

### 7. Change the value and watch the text follow

Change the value in both files:

**`domains/main/spec/model/human.go`**

<!-- quickstart:file domains/main/spec/model/human.go -->
```go
package model

type BirthYear int

type Human struct {
	Born BirthYear
}

func Init() Human { return Human{Born: 1990} }

// Birth year
func (h Human) BirthYear() BirthYear { return h.Born }
```

**`domains/main/spec/model/human_test.go`**

<!-- quickstart:file domains/main/spec/model/human_test.go -->
```go
package model

import (
	"testing"

	"main-spec/hotamspec"
)

func TestBirthYear(t *testing.T) {
	hotamspec.Fact(t, Init().BirthYear, BirthYear(1990))
}
```

Then the same two commands as before (a new diff-hash is printed):

<!-- quickstart:run -->
```bash
go test -C domains/main/spec ./...
hotam sync-domain --domain domains/main --today <YYYY-MM-DD>
```

<!-- quickstart:run -->
```bash
hotam sync-domain --domain domains/main --today <YYYY-MM-DD> --confirm-hash <hex>
```

<!-- quickstart:contains CLAUDE.md -->
```
- R-human-birth-year — Birth year — 1990. [E] ← TestBirthYear
```

You never edited generated prose — the doc-phrase method plus the executed value ARE the requirement.
A standalone health check:

<!-- quickstart:run -->
```bash
hotam all-violations --domain domains/main
```

<!-- quickstart:output -->
```
0 violations — graph clean
```

### What will stop you

- A command takes exactly the positional arguments it documents; an extra one is refused. Name the
  domain with `--domain <path>`, not as a bare argument.
- `--today` must be a real `YYYY-MM-DD` date.
- `graph.json` is never edited by hand: a write is refused when it does not match `graph.lock`. Keep
  both under version control.
- A hand-written `CLAUDE.md`, `AGENTS.md`, `GEMINI.md` or `framework/` page is never overwritten:
  `gen-spec` and `init-project` refuse.
- Writing commands take a per-project lock; a second writer waits 5 seconds and then fails.

## Beyond the happy path

### What `init-project` made you

The graph starts genuinely empty (0 nodes), so `all-violations` is clean by
construction and `hotam what-now --domain domains/main` is the live status
tool that tells you the next correct action — run it after every change.

`--domain` resolution (full precedence chain in the root
[README](../README.md)'s `--domain` section): an explicit `--domain <path>`
always wins; otherwise a `HOTAM_DOMAIN` env var or the project-root marker's
active-domain preference (set automatically by `init-project`, or via
`hotam use <name>`); only with none of these set does it fall back to
`domains/hotam-spec-self`. A project set up via `init-project` therefore
needs `--domain` only as an OVERRIDE — this guide keeps it explicit anyway,
as the most copy-pasteable form.

To add a SECOND domain, or a base domain outside the default layout, use a
bare `hotam init domains/my-second-shop --name my-second-shop` instead — it
scaffolds only the domain (no project marker, no root crystal, and unlike
`init-project` no `spec/` scaffolding). For executable requirements there, copy
from `domains/main` the manifest's `profile` and `atom_defaults`, and
`spec/go.mod`, `spec/requirements.go` and `spec/stakeholders.go`, renaming
`main-spec` in them to `<name>-spec` and, in `spec/stakeholders.go`, `Domain: "main"`
to the new name; then run `hotam vendor-recorder`,
`hotam vendor-ontology` and `hotam scaffold-registrydump` with its `--domain`. Passing `--discipline ""` to
`init-project` gives a domain without `spec/` whose requirements go through
the JSON-proposal path (`hotam apply-proposal` / `hotam land`) — see
[PROPOSAL-REFERENCE.md](PROPOSAL-REFERENCE.md) for every proposal shape with
required/optional fields and worked examples. The graph is never hand-edited
past the bootstrap: every write goes through proposals or `sync-domain`,
which fail closed on new invariant violations.

### Everyday commands

Once your domain has requirements, `hotam req` gives you fast, graph-backed
access without grepping generated docs:

<!-- quickstart:run -->
```bash
hotam what-now --domain domains/main
hotam req list --domain domains/main --status SETTLED     # compact table: id / status / enforcement / owner
hotam req show R-human-birth-year --domain domains/main           # full node details (add --json for machine output)
hotam req search "birth" --domain domains/main            # case-insensitive search across id / claim / why
hotam req context R-human-birth-year --domain domains/main --json # agent-ready context package (owner + assumptions + conflicts)
hotam req related R-human-birth-year --domain domains/main        # neighbor id + relation-kind list for any anchor
```

`hotam req list` also accepts `--owner` and `--enforcement` filters. There is
no `patch`/write subcommand under `req` today — every write still goes
through `sync-domain` or proposals; `req` is read-only.

### Bool relations (Holds)

A yes/no rule is a method returning `bool`, checked with `hotamspec.Holds`:

<!-- quickstart:skip an example from cmd/hotam/testdata/corpus/library, which CI runs -->
```go
// A book can be borrowed only while at least one copy is on the shelf
// not: A book with no copy on the shelf cannot be borrowed
func (b Book) CanBeBorrowed() bool { return b.Available() > 0 }
```

`hotamspec.Expect(false)` checks the "no" case without another method, and the
`// not:` line is its phrase. After the method `Holds` also takes the results of
`Fact` calls the rule rests on, and the options below (`WithCase`, `WithInput`).
See the [contract §9](AUTHORED-SPEC-CONTRACT.md#9-self-executing-atoms).

### Multi-step scenarios

`hotamspec.NewScenario` gives multi-step narratives with
`.Given` / `.When` / `.Then` / `.Value`; the recorded steps become the body
of the generated `SPEC.md`. See the
[contract §8](AUTHORED-SPEC-CONTRACT.md#8-the-scenario-layer-hotamspec--generated-specmd-and-its-gates).

### Multilingual atoms

The default-language path above stays unchanged. Supported service locales
are `en`, `ru` and `zh`; a single explicit locale uses a one-code `languages`
list and still accepts plain method comments. For a multilingual domain,
merge into the manifest:

<!-- quickstart:skip a manifest fragment to merge by hand -->
```json
{"languages": ["en", "ru"], "default_language": "en"}
```

and write one translation block per declared language beside the method —
one marker syntax, no aliases:

<!-- quickstart:skip a doc-comment fragment -->
```go
// >>>>> lang=en
// Birth year is at least one.
//
// >>>>> lang=ru
// Год рождения не меньше одного.
func (h Human) HasValidBirthYear() bool { return h.Born >= 1 }
```

The default language keeps the file names (`SPEC.md`); the others get a suffix (`SPEC.ru.md`), so a second
language breaks no link. A hand-written requirement gives `ClaimTexts: {"en": …, "ru": …}` instead of
`Claim`, and a scenario step is worded in another language by `s.In("ru", "…")` after it.

The same atom ID, method, graph and test executions supply every locale
view. Unknown, duplicate, empty or missing blocks are errors, not a reason
to guess a language. Changing `default_language` changes the primary
claim/view, not atom identity or verdict. See the
[contract §13](AUTHORED-SPEC-CONTRACT.md#13-atomic-multilingual-and-conformance-specifications).

### Rule/case atoms (WithCase)

`WithCase` turns an existing `Fact` or `Holds` call into rule mode: the
method doc text is the stable norm, and each case supplies an independent,
independently authored expected value plus its own recorded observation
(`hotamspec.WithCase(hotamspec.CaseContext{ID: ..., Operation: ..., Target: ..., Producer: ...})`,
optionally `WithInput` for authored input data). `CaseContext.ID` is the
stable case identity; case inputs never create new requirements, and several
cases can exercise one stable rule atom. Manifest note: `conformance:
{"rule_cases": true}` is required ONLY for `WithCase` semantics — it is NOT
needed for method discovery or plain fact recording. See the
[contract §13](AUTHORED-SPEC-CONTRACT.md#132-rule-atoms-cases-and-execution)
for the full example and case-descriptor details.

### Evidence and findings

<!-- quickstart:run -->
```bash
hotam evidence --domain domains/main --json --write
hotam findings list --domain domains/main --json
```

A finding, when there is one, is read and classified by its id:

<!-- quickstart:skip needs the id of a real finding -->
```bash
hotam findings show <F-id> --domain domains/main --json
hotam findings review <F-id> --domain domains/main \
  --kind needs_review --status open \
  --rationale "Explain the classification" --decision-ref "Recorded decision"
```

`evidence` saves positive and negative observations under `docs/gen/` even
when a test fails, then returns nonzero — this is how you inspect a failure
without publishing a false passing SPEC: `gen-spec --spec` and graph
mutation keep their strict passing-proof gates. `Fact` automatically records
actual and expected; use `WithInput`/`WithContext` for explicit context.
Declare `specification_sources` in the manifest to pin exact source bytes
(id, path, version, SHA-256) with typed `SourceLinks` anchors; coverage
qualifications (discrepancies, unreachable branches, unverified obligations)
always require rationale and source links and never erase an observed
failure. Finding review notes live separately from current observations and
are not a test-verdict cache. See the
[contract §12](AUTHORED-SPEC-CONTRACT.md#12-observations-findings-and-sources).

### After an engine upgrade: `hotam upgrade`

When you pull a newer engine, a domain that vendors engine-generated Go files
will start reporting staleness violations
(`check_recorder_current`, `check_ontology_vendor_current`, stale
`spec/registrydump/main.go`, stale generated docs/`CLAUDE.md`). One command
refreshes all of them:

<!-- quickstart:run -->
```bash
hotam upgrade --domain domains/main
```

It re-vendors the recorder and the ontology mirror, refreshes the
engine-generated registrydump, regenerates `docs/gen/*` and the crystal, then
prints the final `all-violations` result. Steps your domain doesn't use are
skipped (not errors), and a hand-modified `spec/registrydump/main.go` (no
engine banner) is reported and left untouched. The recorder and the ontology
mirror are the engine's files: an edit made there by hand is replaced. Pass `--today YYYY-MM-DD` to
pin the date embedded in the regenerated docs.

### Requirements as code reference

The `"profile": "atoms"` manifest field is the named form of the
self-executing-atoms configuration; the scattered-flag equivalent is
`{"discipline": "full", "requirements_authority": "code",
"self_executing_atoms": true, "gen_profile": "consumer"}` (an explicitly set
flag always wins over the profile's default; an unknown profile name is a
load error). Under `requirements_authority: "code"` the Go registry is the
only requirement authority — `apply-proposal`/`land` cannot hand-author
Requirement proposals for the domain — and `requirements.go` holds only
REJECTED entries, explicit overrides and rules no test can run (prose, see
[DESCRIBING-ANY-SPEC.md](DESCRIBING-ANY-SPEC.md#requirements-that-cannot-be-run)). IDs default to
`R-<receiver-kebab>-<method-kebab>`. After renaming a method or a type run
`sync-domain`: it lists every requirement that lost its method and prints the
registry entries for both ways out — keep the old ID (only the code was
renamed) or reject it with a `replaces` relation on its successor (the rule
changed). The graph remains append-only. Tests under `spec/model/` are discovered recursively,
requirements follow source order, and each command runs the tests once, afresh.
See the
[contract §11](AUTHORED-SPEC-CONTRACT.md#11-code-authority-requirements-as-go-code-sync-domain)
and the root [README](../README.md)'s `sync-domain` entry for the full
`vendor-ontology` / `scaffold-registrydump` / `sync-domain` command
reference.

`"review_skips_guarded": true` limits the review calendar (`hotam due`, the
`what-now` advisory) to requirements nothing else would reopen: an ENFORCED one
and one with `blocked_on` read as GUARDED instead of overdue. Leave it out if
`review_after` holds real external deadlines.

### What's next

- [DESCRIBING-ANY-SPEC.md](DESCRIBING-ANY-SPEC.md) — how to describe functions
  with parameters, state changes, tables of cases, prose-only rules and rejected
  decisions; how to find missing examples (`hotam gaps`), check a phrase against
  its code (`hotam mirror`) and record the analyst's acceptance.
- [Worked examples](demo/README.md) — small complete domains that CI runs.
- [MANIFEST-REFERENCE.md](MANIFEST-REFERENCE.md) — every key of `manifest.json`: purpose, goals, languages, stricter rules.
- [PROPOSAL-REFERENCE.md](PROPOSAL-REFERENCE.md) — the full JSON reference for every proposal kind.
- The root [README.md](../README.md) — build instructions, the full command
  list, and repository layout.
