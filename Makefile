.PHONY: check-gen build test test-affected test-race test-fast test-cmd-hotam test-cmd-inner test-cmd-docs test-cmd-sync test-cmd-external test-cmd-corpus test-race-scoped test-other vet fmt fmt-check check gen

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

# The test slices CI runs (.github/workflows/ci.yml). RACE_PKGS is the
# only list of race-tested packages.
RACE_PKGS = ./internal/gate/... ./internal/generator/... ./internal/invariants/... ./internal/fsio/... ./internal/gaps/...
CMD_PKGS = ./cmd/hotam/...

# RACE_PART splits the list between two CI machines: "heavy" takes RACE_HEAVY,
# "rest" everything else, nothing the whole list.
RACE_HEAVY = ./internal/generator/...
RACE_PICK_heavy = filter
RACE_PICK_rest = filter-out
test-race-scoped:
	go test -race -count=1 -timeout 30m $(if $(RACE_PART),$(call $(RACE_PICK_$(RACE_PART)),$(RACE_HEAVY),$(RACE_PKGS)),$(RACE_PKGS))

test-cmd-hotam:
	go test -count=1 -timeout 30m $(CMD_PKGS)

# The same package in five parts for five CI machines: consumer projects, the
# corpus of small consumer domains (longer than all the others together), the
# documents and checks of the framework's own domain, the sync and status
# commands, and the rest, which skips the patterns of the others, so no test
# falls between them.
CMD_EXTERNAL = ^TestExternal_
CMD_CORPUS = ^TestExternal_UniversalityCorpus$$
CMD_DOCS = ^Test(All|Build|Check|Crystal|Gen|What)
CMD_SYNC = ^Test(CmdSync|CmdStatus|CmdMirror|Sync)
test-cmd-inner:
	go test -count=1 -timeout 30m -skip '$(CMD_EXTERNAL)|$(CMD_DOCS)|$(CMD_SYNC)' $(CMD_PKGS)

test-cmd-docs:
	go test -count=1 -timeout 30m -run '$(CMD_DOCS)' $(CMD_PKGS)

test-cmd-sync:
	go test -count=1 -timeout 30m -run '$(CMD_SYNC)' $(CMD_PKGS)

test-cmd-external:
	go test -count=1 -timeout 30m -run '$(CMD_EXTERNAL)' -skip '$(CMD_CORPUS)' $(CMD_PKGS)

test-cmd-corpus:
	go test -count=1 -timeout 30m -run '$(CMD_CORPUS)' $(CMD_PKGS)

# A list that go could not finish must not pass for a short one.
test-other:
	@all=$$(go list ./...) && taken=$$(go list $(RACE_PKGS) $(CMD_PKGS)) && \
	rest=$$(printf '%s\n' "$$all" | grep -vxF "$$taken") && \
	go test -count=1 -timeout 30m $$rest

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
	@files=$$(gofmt -l .) || exit 1; \
	if [ -n "$$files" ]; then \
		echo "gofmt would reformat:"; echo "$$files"; gofmt -d .; exit 1; \
	fi

gen:
	go run ./cmd/hotam gen-spec --domain domains/hotam-spec-self --claude-md CLAUDE.md

# Same script as CI's gen-spec-idempotency job, then all-violations. It rewrites stale generated files in place.
check-gen:
	@rc=0; bash scripts/check-gen.sh || rc=$$?; \
	go run ./cmd/hotam all-violations --domain domains/hotam-spec-self || rc=1; \
	exit $$rc

check: build fmt-check vet test-race
	@echo "All checks passed."
