# Test-suite speed, 2026-12-15 — what was done, and why splitting by domain does not help

Status: measurement note. Records one finished speed-up arc and one experiment that
was tried and discarded. Nothing in the repository changed because of the experiment.

## 1. Where the full suite stands

| Point | Full suite, this 4-core machine |
|---|---|
| Before the speed-up work | 45+ minutes (`cmd/hotam` alone hit the 30 minute timeout) |
| After the first wave (parallel stdout-free command tests, small domains for binary JSON tests) | about 17 minutes |
| After commit 771e53e (record-mode memo, test-file facts by content, one input hash per request) | about 4 minutes (235 s wall, 14.5 min CPU, peak 1.6 GB) |

The run is CPU-bound (about 3.6 of 4 cores busy), so reordering or more parallelism
gains nothing; only less total work does. `cmd/hotam` is the longest package
(about 186 s); the slowest single tests are end-to-end ones that copy the whole
self domain and run `gen-spec` on it, 30-50 s each.

Inside a sprint the loop stays `make test-affected SHORT=1`; the full suite runs once
at the end (see `CONTRIBUTING.md`).

## 2. The experiment: split each package's tests by the domain they read

Idea: Go's test cache keeps one result per `go test` invocation of a package. If the
tests that read a given domain run in their own invocation, an unchanged domain
should keep its cached result while another domain is edited.

What was built (as an opt-in `-full` mode of `scripts/affected`, since removed):
each test was assigned to the set of data roots it reaches (`domains/<name>`, or
the generated documents: root crystals, `docs/`, `proposals/`), using the same
reach analysis the sprint selection uses. Each distinct set became its own
`go test` invocation, with `-run` naming its tests; the remaining tests ran with
`-skip` naming all of them, so the invocations of one package add up to its whole
test list exactly. A package whose `TestMain` reaches a root ran whole in that
segment. The 32 packages became 54 invocations, run 4 at a time.

Measured, with the same tree and a cleaned test cache at the start:

| Run | Result |
|---|---|
| Cold | PASS, 54 segments, 4 min 51 s (about a minute slower than the 235 s unsegmented run: the package `cmd/hotam` now runs as 4 invocations, each with its own set-up) |
| Second run, nothing changed | PASS, 6 min 06 s. 44 of 54 segments were served from the cache; the other 10 were re-executed |
| Third run, one file under `domains/hotam-dev/docs/gen` touched | PASS, 5 min 23 s. Same 10 re-executed, plus one |

The 10 segments that never stayed cached are exactly the heavy ones: the
real-graph tests of `gate`, `generator`, `diagnose`, `invariants` and `cmd/hotam`.
The 44 that cached were the cheap ones, so the cache saved little.

## 3. Why it fails

Go's test log for the `diagnose` real-graph tests (the four that read the
self domain) records about 650,000 file-system calls over about 2,100 distinct
paths. They are not confined to `domains/`: they cover `cmd/hotam`,
`internal/invariants`, `internal/generator`, `internal/gate`, `proposals/`,
`docs/`, `tickets/` and more. The cause is the diagnosis itself: it discovers
every requirement's `verified_by` tests, which means reading the Go sources and
test sources of the whole repository.

So these tests are not "tests of a domain". They are tests of the whole
repository, and Go's cache is right to treat any change anywhere under it as
a change to their inputs. A split by data root cannot separate them. The same
tests, run alone with identical arguments, do cache on a quiet tree
(`GODEBUG=gocachetest=1` shows the hit), so the cache itself works; it is the
input set that is wide. Why even an untouched tree re-ran the 10 segments was not
pinned down to a single file. The wide input set is the established cause; the
exact file that moved between two runs was not found.

Other things established on the way, so they need not be measured again:

- `cmd/hotam` tests do not write into the repository tree during a run (a poll of
  modification times every 0.25 s saw nothing outside `.git`).
- Without `cmd/hotam`, the other domain-reading packages (`diagnose`, `generator`,
  `gate`, `invariants`, `selfspec`, `loader`, `repohygiene`) run in about 65 s cold
  and about 10 s warm: they cache correctly when run together on a quiet tree.
- `/usr/bin/time` is absent in this environment; use the shell `time` keyword.
- `GODEBUG=gocachetest=1` itself changes the cache key, so a run with it set starts
  cold against runs without it.

## 4. What can work instead

1. **A separate layer for the tests that check the real repository.** Tests that
   assert facts about the live graph and code (`all-violations`, drift between spec,
   tests and code, the real-domain smoke renders) are guards, not unit tests. Mark
   them (a build tag or a naming rule) and run them at the end of a sprint and in CI.
   The default `go test ./...` would keep the checks that run on small frozen
   fixture domains; those depend only on their own inputs, so Go caches them and a
   change to the live domains does not re-run them. Cost: the default `go test ./...`
   would no longer check the live graph by itself, so `make check` and CI must run
   the guard layer explicitly. That is a decision about what the default run covers,
   and it belongs to the owner.
2. **Make the heaviest tests smaller.** The three `generator` real-domain renders
   (about 50 s each) and the `cmd/hotam` end-to-end tests that copy the full self
   domain can run on a reduced domain where they only need "a domain". Coverage
   stays; the gain is smaller (a rough estimate is one minute of the four).

Neither is started. The first step of either is a list of which heavy tests need
the live repository and which only need some domain.
