package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
)

// Build-time metadata, injected via -ldflags:
//
//	go build -ldflags \
//	  "-X main.version=v0.1.0 -X main.commit=abc1234 -X main.buildDate=2026-07-12" ...
//
// Left as defaults for local/unreleased builds (go run, plain go build,
// go install without -ldflags).
var (
	version   = "dev"
	commit    = "unknown"
	buildDate = "unknown"
)

// versionString renders the single line printed by `hotam version` /
// `hotam --version`.
func versionString() string {
	return fmt.Sprintf("hotam %s (commit: %s, built: %s)", version, commit, buildDate)
}

// cmdVersion is the Run-shaped (func(args []string) error) wrapper around
// versionString, so `version` can be registered as an Implemented tool in
// internal/methodology/tools_data.go and wired via tool_wiring.go. runCLI
// maps the "--version" spelling onto it.
func cmdVersion(args []string) error {
	if err := parseCommandFlags(newFlagSet("version"), args, 0); err != nil {
		return err
	}
	fmt.Println(versionString())
	return nil
}

// clearInheritedVerifiedByGuard unconditionally removes
// HOTAM_VERIFIED_BY_EXEC_GUARD (internal/gate's recursionGuardEnv) from this
// process's own environment before any subcommand runs -- the CLI-side half
// of the NEW-1 fix (@fh's second adversarial re-review: the first fix, a
// marker file vouching for a random nonce, was itself forgeable because the
// marker lived at a predictable, world-writable path -- see
// internal/gate/test_exec.go's recursionGuardEnv doc comment for the full
// history).
//
// Every top-level `hotam` invocation is, BY DEFINITION, the ROOT of any
// hotam-managed recursion: it can never legitimately be a NESTED child of a
// RunVerifiedByTest-spawned `go test` subprocess, because that spawned child
// is a compiled `go test` binary, not another cmd/hotam CLI process -- it
// never goes through this main() at all. So a `hotam` process observing a
// non-empty HOTAM_VERIFIED_BY_EXEC_GUARD in its OWN ambient (inherited)
// environment can only mean one thing: something OUTSIDE this process
// (an operator's shell, a CI script, or an attacker) exported it before
// invoking this binary directly -- e.g. the exact kill-switch shape
// `HOTAM_VERIFIED_BY_EXEC_GUARD=<anything> hotam all-violations --domain
// <red-domain>` that must NOT make verified_by execution silently no-op.
// Clearing it here, unconditionally, before cmd dispatch, means
// internal/gate.RunVerifiedByTest can never observe an inherited value at the
// top of a `hotam` process's own call graph -- inRecursionGuard only ever
// sees a non-empty value for a REAL nested `go test` child that the session runner
// itself spawned and stamped with a fresh crypto/rand nonce AFTER this point,
// never one inherited from outside. No corroborating secret (nonce, marker
// file) is needed on the gate side any more: the untrusted input is
// discarded at the door, not verified.
func clearInheritedVerifiedByGuard() {
	gate.ClearInheritedRecursionGuard()
}

// command is one `hotam <name>` subcommand.
type command struct {
	name string
	run  func(args []string) error
	help string // its block in `hotam -h`
}

// commands is the one table of real commands, in `hotam -h` order: dispatch,
// usage and the tool registry wiring (tool_wiring.go) come from it. Each name
// also has a descriptive entry in internal/methodology/tools_data.go.
var commands []command

// Assigned in init: some commands reach printUsage, which reads the table.
func init() {
	commands = []command{
		{"init", cmdInit, `  init <dir> [--name <domain-name>] [--profile consumer|full] [--require-provenance] [--parent <parent-domain-name>]
        Scaffold a new domain: minimal graph.json (seed Stakeholder + seed
        SETTLED Requirement, all-violations=0 immediately), manifest.json
        (defaults to the consumer gen-spec profile, matching init-project,
        and "parent": null — a root domain by default, 
        the scenario-spec design), docs/gen/, and a README.md pointing at the
        next commands to run. --profile full overrides to the heavier
        framework-self-hosting doc set. --require-provenance sets
        require_provenance: true in manifest.json, requiring source_refs/
        last_reviewed_at/review_after on every SETTLED requirement landed
        into this domain. --parent <name> declares this domain a child of
        <name> instead of a root (writes "parent": "<name>"; not validated
        against a live filesystem lookup). <dir> may be anywhere on disk —
        it does not need to live under this repository or contain a
        domains/ ancestor.
`},
		{"init-project", cmdInitProject, `  init-project <dir> [--domain <name>] [--today YYYY-MM-DD] [--require-provenance]
        Bootstrap an external business project's full Hotam-Spec layout in one
        call: scaffold a base domain under <dir>/domains/<name> (default
        <name>=main), write the project-root marker (.hotam-spec-project), and
        render the root crystal (CLAUDE.md/AGENTS.md/GEMINI.md) + all docs/gen/*
        via gen-spec. --require-provenance sets require_provenance: true in
        the base domain's manifest.json. Refuses to overwrite an existing
        project marker or CLAUDE.md. <dir> may be anywhere on disk.
`},
		{"use", cmdUse, `  use <domain-name>
        Set the active-domain preference for the current project: records
        {"active_domain": "<name>"} in the project-root marker so a bare
        hotam <command> (no --domain) targets the chosen domain. Refuses if
        <root>/domains/<name>/graph.json does not exist.
`},
		{"gen-spec", cmdGenSpec, `  gen-spec [--domain <path>] [--profile consumer|full]
        Generate all docs/gen/*.md + graph.json for a domain graph. --profile
        selects the output set: "full" (default, resolved from manifest.json
        when absent) writes every file including thinking/*.md and Planned
        tool docs; "consumer" skips framework-self-documentation noise
        (thinking/*.md, Planned tool docs, empty atoms docs) for external
        business projects.
`},
		{"evidence", cmdEvidence, `  evidence [--domain <path>] [--json] [--write]
        Collect fresh specification-to-method-to-test evidence. --write saves
        compact EVIDENCE/FINDINGS views and per-requirement/per-case detail pages,
        including failures. --json emits the full report; --json --write also
        saves the optional docs/gen/evidence.json machine packet.
`},
		{"findings", cmdFindings, `  findings <list|show|review> [args] [--domain <path>] [--json]
        Inspect findings in the latest generated evidence report. Review notes
        require explicit human classification, status, rationale, and
        decision reference; they are stored separately under docs/reviews/.
`},
		{"mirror", cmdMirror, `  mirror <show|record|stale|todo> [args] [--domain <path>]
        Record a human's or an LLM's reading that a requirement's phrase
        matches its code and test. The engine never issues the verdict: it
        shows the pair, stores the reading (docs/reviews/mirror-marks.json)
        and reports STALE when the pair changed after it was read; todo
        lists the atoms nobody has read and the readings to redo or to ask
        the analyst about.
`},
		{"gaps", cmdGaps, `  gaps [<requirement-id>...] [--changed] [--json] [--domain <path>]
        Atom domains: one card per atom (claim, method, helpers, recorded
        examples) with advisory hints about what the examples leave out: an
        unreached line, a yes/no shown on one side, a threshold without both
        sides of the edge, an unused enum value, a case without its input.
`},
		{"vendor-recorder", cmdVendorRecorder, `  vendor-recorder [--domain <path>]
        Copy the engine's canonical hotamspec scenario-recorder source
        (internal/recorder/canon/hotamspec.go) into
        <domain>/spec/hotamspec/hotamspec.go, banner-stamped do-not-edit.
        Requires <domain>/spec/go.mod to already exist. Re-run after an
        engine upgrade to pick up a newer canon; check_recorder_current
        (hotam all-violations) flags a vendored copy that has drifted from
        the engine's own canon.
`},
		{"vendor-ontology", cmdVendorOntology, `  vendor-ontology [--domain <path>]
        Copy the engine's canonical minimal Requirement + Registry ontology
        mirror (internal/ontology/canon/requirement.go + registry.go) into
        <domain>/spec/hotamontology/{requirement.go,registry.go},
        banner-stamped do-not-edit. Requires <domain>/spec/go.mod to already
        exist. Re-run after an engine upgrade to pick up a newer canon;
        check_ontology_vendor_current (hotam all-violations) flags a
        vendored copy that has drifted from the engine's own canon.
`},
		{"scaffold-registrydump", cmdScaffoldRegistrydump, `  scaffold-registrydump [--domain <path>]
        Write <domain>/spec/registrydump/main.go — a generated program that
        imports the domain's own spec/ module root package (expected to
        declare a package-level Requirements registry, mirroring
        internal/selfspec.Requirements' own shape) plus the vendored
        spec/hotamontology, and prints
        json.Marshal(Requirements.All()) to stdout. Requires <domain>/spec/go.mod
        AND an already-vendored spec/hotamontology (run vendor-ontology first).
        This is the domain-side half of the module-boundary bridge sync-domain
        uses to read a consumer domain's own Go-authored Requirement registry.
`},
		{"upgrade", cmdUpgrade, `  upgrade [--domain <path>] [--today YYYY-MM-DD]
        After an engine upgrade: re-vendor recorder + ontology mirror,
        refresh an engine-generated registrydump, regenerate docs + crystal,
        then print all-violations. Skips (does not fail) domains that don't
        vendor these; refuses to overwrite a hand-modified registrydump (no
        engine banner).
`},
		{"what-now", cmdWhatNow, `  what-now [--domain <path>] [--limit N] [--today YYYY-MM-DD] [--json]
        Print top-N diagnosed signals (default 20). With --json, emit the
        underlying signal slice as machine-readable JSON.
`},
		{"apply-proposal", cmdApplyProposal, `  apply-proposal <proposal.json> --domain <path> --today YYYY-MM-DD [--batch <dir>]
        Apply a proposal to a domain graph. Low-level: does not regenerate
        docs — run gen-spec after, or use land instead. With --batch <dir>,
        every *.json in <dir> is applied atomically in filename order
        (all-or-nothing): if any proposal fails the graph is untouched.
`},
		{"land", cmdLand, `  land <proposal.json> --domain <path> --today YYYY-MM-DD [--claude-md <path>] [--batch <dir>]
        Apply a proposal, then regenerate docs/gen for the domain, then
        re-check all invariants. Steps 1-2 are the primary pipeline; step 3
        (all-violations) is a safety-net re-verification, not the main gate
        — apply-proposal already refuses to write a graph that would
        introduce new invariant violations (internal/proposal/apply.go), so
        a non-zero exit here signals drift from gen-spec itself or a
        concurrent change, not a bad proposal. With --batch <dir>, every
        *.json in <dir> is applied atomically in filename order and docs are
        regenerated exactly once (not once per proposal).
`},
		{"gate", cmdGate, `  gate <target-anchor> [--domain <path>] [--json]
        Select Tier-1 tests for a target node. With --json, emit the
        GateResult (confident, node_ids, reason) as machine-readable JSON.
`},
		{"all-violations", cmdAllViolations, `  all-violations [--domain <path>] [--json]
        Print all invariant violations; exit 1 if any. With --json, emit the
        violation slice as machine-readable JSON. Exit code is identical
        with or without --json (1 if any violations, 0 if clean).
`},
		{"req", cmdReq, `  req <show|list|search|context|related> [args] [--domain <path>] [--json]
        Compact agentic read interface over the domain graph (hotam req -h for details).
`},
		{"brief", cmdBrief, `  brief <anchor-id> [--domain <path>] [--today YYYY-MM-DD] [--json]
        Single-call orientation brief for any anchor (Requirement, Conflict,
        or Assumption): full card + one-hop neighborhood + freshness (for
        Requirements), replacing req show + req context + req related + due.
`},
		{"due", cmdDue, `  due [--domain <path>] [--today YYYY-MM-DD] [--json]
        Advisory report of OVERDUE and NEVER-REVIEWED SETTLED requirements.
`},
		{"status", cmdStatus, `  status [--domain <path>] [--today YYYY-MM-DD] [--json]
        Single-shot compact summary combining what-now's top action + debt,
        due's freshness counts, and all-violations' violation count, so an
        agent doesn't need to run all three separately. Never gates; exit
        code always 0.
`},
		{"inspect", cmdInspect, `  inspect [--domain <path>] [--json] [--limit N] [--min-score N]
        Advisory listing of semantic conflict candidates with evidence
        (shared-assumption clusters, entity-state suspects, lexical claim
        overlap, axis co-reference). --min-score (default 5) suppresses
        low-signal candidates; 0 shows all. Never gates; exit code always 0.
`},
		{"confront", cmdConfront, `  confront <text> [--domain <path>] [--file <path>] [--json]
        CONFRONT step of the mediation loop: checks a candidate claim for
        lexical overlap with SETTLED requirements (duplicate guard) and
        REJECTED history (anti-relitigation) before anything is written.
        <text> is a quoted positional; --file <path> reads a long draft.
        Reuses the inspect overlap engine. Never gates; exit code always 0.
`},
		{"propose", cmdPropose, `  propose <requirement|rejection|stakeholder|axis|assumption|conflict> [flags]
        Draft a proposal JSON from flags (schema knowledge lives in the tool,
        not the agent's memory), run an automatic CONFRONT check before
        writing, and optionally --land (apply+regen+reverify) in the same call.
        Kinds: requirement (--id, --claim, --owner, --status, …), rejection
        (--requirement-id, --reason, --replaced-by), stakeholder (--id,
        --name, --stakeholder-domain, --why), axis (--slug, --description),
        assumption (--id, --statement, --status, --owner), conflict (--axis,
        --context, --members, --resolver). --domain always means the
        TARGET GRAPH DIRECTORY across every kind (including stakeholder).
        Other complex kinds (ConflictTransition, EntityType, …) keep the
        hand-authored-JSON path (hotam land <file.json>).
`},
		{"sync-self", cmdSyncSelf, `  sync-self [--domain <path>] [--today YYYY-MM-DD] [--confirm-hash <hex>] [--reason "..."] [--ack-conflict <C-id>] [--decision-ref "..."] [--json]
        Mirror internal/selfspec.Requirements (the Go registry, requirements_
        <topic>.go) onto domains/hotam-spec-self/graph.json — the engine's own
        self-hosting domain, and ONLY that domain (refuses any --domain whose
        manifest.json does not set self_hosting: true). Default mode is
        DRY-RUN: computes the pending ADDED/CHANGED SyncReport, previews the
        confront/pre-post-violation/append-only gates, and prints a
        "diff-hash: <hex>" — writes nothing. Pass the printed hash back via
        --confirm-hash (with --today) to write for real: graph.json + docs
        are only touched after the diff-hash is re-verified against the
        CURRENT on-disk state, every gate passes, and a stale-binary check
        confirms this binary's embedded internal/selfspec source matches
        what's on disk (run via "go run ./cmd/hotam sync-self" to always be
        fresh). --ack-conflict/--decision-ref override a confront-gate
        refusal, mirroring "hotam land"'s same two flags.
`},
		{"sync-domain", cmdSyncDomain, `  sync-domain [--domain <path>] [--today YYYY-MM-DD] [--confirm-hash <hex>] [--reason "..."] [--ack-conflict <C-id>] [--decision-ref "..."] [--json]
        The sync-self command generalized to any consumer domain that has
        adopted the spec/requirements.go Go-authoring path (see
        scaffold-registrydump above): subprocess-execs "go run ./registrydump"
        inside <domain>/spec (its own separate Go module) to read the
        domain's current Go-authored Requirement registry, then mirrors it
        onto <domain>/graph.json — same dry-run-by-default / --confirm-hash
        handshake and the same confront/pre-post-violation/append-only gate
        order as sync-self. Unlike sync-self, it carries no stale-binary
        guard: every run re-executes "go run" fresh, so there is no
        embedded-in-binary registry that could go stale.
`},
		{"version", cmdVersion, `  version, --version
        Print the hotam binary version.

`},
	}
	for _, c := range commands {
		wireToolRun(strings.ReplaceAll(c.name, "-", "_"), c.run)
	}
}

func lookupCommand(name string) func(args []string) error {
	for _, c := range commands {
		if c.name == name {
			return c.run
		}
	}
	return nil
}

func main() {
	os.Exit(runCLI(os.Args[1:]))
}

func runCLI(argv []string) (code int) {
	clearInheritedVerifiedByGuard()
	defer func() {
		if err := gate.CloseExecutionSessions(); err != nil {
			fmt.Fprintf(os.Stderr, "hotam: compile-cache cleanup: %v\n", err)
			if code == 0 {
				code = 1
			}
		}
	}()
	if len(argv) == 0 {
		printUsage(os.Stderr)
		return 2
	}
	cmd := argv[0]
	if err := checkFlagValues(argv[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "hotam %s: %v\n", cmd, err)
		return 2
	}
	args := reorderFlagsFirst(argv[1:])
	switch cmd {
	case "-h", "--help", "help":
		printUsage(os.Stdout)
		return 0
	case "--version":
		cmd = "version"
	}
	run := lookupCommand(cmd)
	if run == nil {
		fmt.Fprintf(os.Stderr, "hotam: unknown command %q\n", cmd)
		printUsage(os.Stderr)
		return 2
	}
	err := run(args)
	if err != nil {
		var exit *commandExit
		if errors.As(err, &exit) {
			return exit.code
		}
		fmt.Fprintf(os.Stderr, "hotam %s: %v\n", cmd, err)
		return 1
	}
	return 0
}

func printUsage(w *os.File) {
	fmt.Fprint(w, usageHead)
	for _, c := range commands {
		fmt.Fprint(w, c.help)
	}
	fmt.Fprint(w, usageFoot)
}

const usageHead = `hotam — Hotam-Spec CLI

Usage:
  hotam <command> [flags] [args]

Commands:
`

const usageFoot = `
  --domain resolution: an explicit --domain <path> always wins; otherwise
  HOTAM_DOMAIN env names a domain by name; otherwise the active_domain
  recorded in .hotam-spec-project (set via "hotam use <name>", or by
  init-project at scaffold time) is used; only then does it fall back to
  domains/hotam-spec-self (this repository's own default).
`

// boolFlagNames is the flat, package-wide set of flag names that take NO value
// (registered via fs.Bool somewhere in cmd/hotam), so reorderFlagsFirst never
// swallows the following token as a flag value. Go's stdlib flag package cannot
// be consulted here: reorderFlagsFirst is a pre-processing step over raw
// os.Args that runs BEFORE subcommand dispatch, with no per-subcommand FlagSet
// in scope yet. "--version" is deliberately excluded: main()'s switch handles
// it at os.Args[1] (the command slot) before reorderFlagsFirst even runs on
// os.Args[2:], so it can never appear here as a flag-with-a-value.
//
// KEEP THIS LIST IN SYNC with every fs.Bool(...) call in cmd/hotam/*.go: adding
// a new boolean flag to a subcommand's FlagSet without adding its name here
// reintroduces the exact bug this map fixes (the new bool flag would eat the
// next positional token as its "value"). internal/selfcheck's
// TestBoolFlagNames_SyncedWithRegistrations enforces this statically — it
// scans every fs.Bool(...) call site and fails the build if this map drifts.
//
// "h" and "help" are a SPECIAL case: they are NOT registered via any
// fs.Bool(...) call anywhere in this codebase — they are Go's stdlib flag
// package's OWN built-in help recognition, valid on every FlagSet regardless
// of what that FlagSet explicitly registers (Parse prints usage and returns
// flag.ErrHelp for -h/-help; the CLI exits after cleanup). They are listed here
// anyway because this map's OTHER consumer, reorderFlagsFirst below, and
// cmdPropose's own kind-scanner (propose.go) both use it as a generic
// "does this flag take a value" oracle over raw argv BEFORE any FlagSet
// exists to ask — without "h"/"help" here, `hotam propose requirement -h`
// gets misparsed: -h looks value-taking, swallows "requirement" as its
// "value", and the kind is never found, so the per-flag help synthesized by
// the subcommand's own FlagSet.Parse(["-h"]) is never reached.
var boolFlagNames = map[string]bool{
	"json":               true,
	"write":              true,
	"land":               true,
	"require-provenance": true,
	"spec":               true,
	"changed":            true,
	"model":              true,
	"h":                  true,
	"help":               true,
}

// isFlagToken reports whether a raw argv token is a flag rather than a value: a
// "-" followed by an ASCII letter or another "-". A negative number and a text
// such as "- item" are values.
func isFlagToken(token string) bool {
	if len(token) < 2 || token[0] != '-' {
		return false
	}
	c := token[1] | 0x20
	return token[1] == '-' || c >= 'a' && c <= 'z'
}

// checkFlagValues refuses a value-taking flag followed by nothing or by another
// flag. Tokens after "--" are not inspected.
func checkFlagValues(args []string) error {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			break
		}
		if !isFlagToken(a) || isBoolFlag(a) || strings.Contains(a, "=") {
			continue
		}
		if i+1 >= len(args) || isFlagToken(args[i+1]) {
			return fmt.Errorf("flag %s needs a value (write %s=<value> for a value that starts with \"-\")", a, a)
		}
		i++
	}
	return nil
}

// reorderFlagsFirst moves every token starting with "-" (and its value, if it
// takes one) ahead of the positional args, because Go's stdlib flag package
// stops parsing flags at the first non-flag token. A flag consumes the
// following token as its value only when it is NOT a known boolean
// (boolFlagNames) and is written bare (no "="); boolean flags never consume
// the next token, so `--json <positional>` keeps the positional in place.
func reorderFlagsFirst(args []string) []string {
	var flags, positional []string
	i := 0
	for i < len(args) {
		a := args[i]
		if strings.HasPrefix(a, "-") && a != "-" {
			flags = append(flags, a)
			if isBoolFlag(a) {
				i++
				continue
			}
			if !strings.Contains(a, "=") && i+1 < len(args) && !isFlagToken(args[i+1]) {
				flags = append(flags, args[i+1])
				i += 2
				continue
			}
			i++
		} else {
			positional = append(positional, a)
			i++
		}
	}
	return append(flags, positional...)
}

// isBoolFlag reports whether a raw argv token (e.g. "--json", "-json", or
// "--json=true") names a known value-less boolean flag. It strips the leading
// dashes and any "=value" suffix before consulting boolFlagNames.
func isBoolFlag(token string) bool {
	name := strings.TrimLeft(token, "-")
	if eq := strings.IndexByte(name, '='); eq >= 0 {
		name = name[:eq]
	}
	return boolFlagNames[name]
}
