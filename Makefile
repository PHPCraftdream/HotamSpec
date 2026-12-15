.PHONY: check-gen build test test-affected test-race test-fast test-cmd-hotam test-race-scoped test-other vet fmt fmt-check check gen

build:
	go build -o bin/hotam ./cmd/hotam

# -timeout 30m: cmd/hotam's e2e/killswitch tests spawn real `go build`/`go
# test` subprocesses (already kept to ONE shared binary build per process via
# testbinary_test.go's buildSharedHotamBinary — the per-test rebuild that
# used to dominate is already gone). The REMAINING wall-clock floor is a
# small set of tests that call t.Setenv (domain_flag_chain_test.go's
# TestCmdLand_OmittedDomainFallsThroughActiveDomainChain and siblings) and
# so cannot use t.Parallel (Go panics if t.Setenv races with a parallel
# sibling) — they run serially, each doing a real gen-spec regeneration /
# `land` verified_by gate against the full hotam-spec-self domain graph.
# Measured on this dev machine (2026-07, -count=1, no other load): TWO
# consecutive full `go test ./cmd/hotam/` runs took 1079s and 1174s
# (~18-19.6 min) — a 20m budget would leave only ~1-2 minutes of margin,
# not "large margin". 30m keeps real headroom without masking a genuine
# hang; if this package's wall-clock grows further, the next lever is
# de-serializing those t.Setenv tests (e.g. via HOTAM_SPEC_PROJECT_ROOT
# passed through cmd.Env to an exec'd subprocess instead of t.Setenv on the
# in-process test), not a bigger timeout.
test:
	go test -timeout 30m ./...

test-race:
	go test -race -timeout 30m ./...

# Sprint-time loop: test only the tests the change since BASE can reach —
# the packages (reverse-dependency closure + real-domain readers + a
# package's own data), and inside them the tests that reach a changed
# declaration or name a changed data file; see scripts/affected. WHOLE=1
# runs every test of the selected packages. The full `make test` runs once,
# at the end of the sprint. Examples:
#   make test-affected            # vs origin/master
#   make test-affected BASE=HEAD~3 SHORT=1
BASE ?= origin/master
test-affected:
	go run ./scripts/affected -base $(BASE) $(if $(SHORT),-short,) $(if $(WHOLE),-whole,)

# The following three targets mirror CI's split (.github/workflows/ci.yml,
# task #327 stage 2) for local-dev parity: run just the slice you're
# iterating on instead of the full `test`/`test-race` (which stay as-is
# above for anyone/anything that already invokes them for full-suite
# semantics). See ci.yml's own job comments for the full "why" on the
# race/no-race package split.
test-race-scoped:
	go test -race -timeout 30m ./internal/gate/... ./internal/generator/... ./internal/invariants/... ./internal/fsio/...

test-cmd-hotam:
	go test -timeout 30m ./cmd/hotam/...

test-other:
	go test -timeout 30m $(shell go list ./... | grep -v -E 'cmd/hotam$$|internal/gate$$|internal/generator$$|internal/invariants$$|internal/fsio$$')

# Quick local iteration loop: skips cmd/hotam's slow e2e/killswitch tests
# entirely (they self-skip under -short, see testing.Short() checks in
# cmd/hotam/*_e2e_test.go) and skips -race, so this is the fastest possible
# "did I obviously break something" signal. NOT a substitute for `check`
# before pushing.
# Timeout headroom note: the sync-self round-trip tests (TestCmdSyncSelf_*)
# still run under -short and inflate wall time on a loaded machine (measured
# 4-8 minutes total under load, ~1 minute without them).
test-fast:
	go test -timeout 10m -short ./...

vet:
	go vet ./...

fmt:
	gofmt -w .

fmt-check:
	@files=$$(gofmt -l .); \
	if [ -n "$$files" ]; then \
		echo "gofmt would reformat:"; echo "$$files"; exit 1; \
	fi

gen:
	go run ./cmd/hotam gen-spec --domain domains/hotam-spec-self --claude-md CLAUDE.md

# check-gen mirrors CI's "gen-spec idempotency" job on this machine: regenerate
# the root crystals and docs/gen/ with a PLAIN gen-spec, the --today the committed
# docs already carry, and require that nothing differs from what is staged. Run it
# after `git add -A` and before pushing: any engine edit moves the fingerprint in
# docs/gen/ENGINE-VERSION.md, and CI will refuse a tree that was not regenerated.
# Both domains must also be violation-free (hotam-dev carries its own fingerprint).
check-gen:
	@pinned=$$(grep -oE '\(as of [0-9]{4}-[0-9]{2}-[0-9]{2}\)' domains/hotam-spec-self/docs/gen/AGENT-CONTEXT.md | grep -oE '[0-9]{4}-[0-9]{2}-[0-9]{2}'); \
	if [ -z "$$pinned" ]; then echo "cannot read the committed today-date from AGENT-CONTEXT.md"; exit 1; fi; \
	pinned_dev=$$(grep -oE '\(as of [0-9]{4}-[0-9]{2}-[0-9]{2}\)' domains/hotam-dev/docs/gen/AGENT-CONTEXT.md | grep -oE '[0-9]{4}-[0-9]{2}-[0-9]{2}'); \
	go run ./cmd/hotam gen-spec --domain domains/hotam-spec-self --claude-md CLAUDE.md --today "$$pinned" >/dev/null && \
	go run ./cmd/hotam gen-spec --domain domains/hotam-dev --today "$${pinned_dev:-$$pinned}" >/dev/null && \
	git diff --exit-code -- CLAUDE.md AGENTS.md GEMINI.md domains/ && \
	go run ./cmd/hotam all-violations --domain domains/hotam-spec-self && \
	go run ./cmd/hotam all-violations --domain domains/hotam-dev && \
	echo "check-gen: regenerated tree is identical to the staged tree"

check: build fmt-check vet test-race
	@echo "All checks passed."
