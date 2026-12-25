package methodology

func init() {
	// Real `hotam` subcommands (the command table of cmd/hotam/main.go).

	Tools.MustRegister("gen_spec", Tool{
		Command:  "gen_spec",
		Canon:    "§Generator",
		Usage:    `gen-spec [--domain <path>] [--spec] [--claude-md <path>] [--profile consumer|full] [--today YYYY-MM-DD]`,
		Purpose:  "Regenerates docs/gen/*.md + graph.json for a domain graph from the executable model (internal/generator + internal/ontology), making drift structurally impossible.",
		Status:   Implemented,
		Claim:    "regenerates docs/gen/ from the executable model (methodology + graph), making drift structurally impossible.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("what_now", Tool{
		Command:  "what_now",
		Canon:    "§Harness",
		Usage:    `what-now [--domain <path>] [--limit N] [--today YYYY-MM-DD] [--json]`,
		Purpose:  "Derives the prioritized next correct action from any graph state (internal/diagnose), making being-lost structurally impossible.",
		Status:   Implemented,
		Claim:    "derives the prioritized next correct action from any graph state, making being-lost structurally impossible.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("apply_proposal", Tool{
		Command:  "apply_proposal",
		Canon:    "§Proposal",
		Usage:    `apply-proposal <proposal.json> [--batch <dir>] [--domain <path>] --today YYYY-MM-DD [--ack-conflict <C-id>] [--decision-ref "..."]`,
		Purpose:  "Mechanical writer for resolver-approved JSON proposals (internal/proposal): consumes an approved Proposed* JSON and applies the change to a domain graph.json.",
		Status:   Implemented,
		Claim:    "mechanical writer for resolver-approved JSON proposals.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("gate", Tool{
		Command:  "gate",
		Canon:    "§Closure",
		Usage:    `gate <target-anchor> [--domain <path>] [--json]`,
		Purpose:  "T1 tiered LAND gate (internal/gate): selects a targeted enforcer subset for a target node instead of the full test suite.",
		Status:   Implemented,
		Claim:    "T1 tiered LAND gate: select a targeted enforcer subset instead of the full suite.",
		Enforcer: "test_tool_gate",
		Run:      nil,
	})
	Tools.MustRegister("all_violations", Tool{
		Command:  "all_violations",
		Canon:    "§Invariants",
		Usage:    `all-violations [--domain <path>] [--json]`,
		Purpose:  "Prints all invariant violations for a domain graph (internal/invariants); exits 1 if any are found.",
		Status:   Implemented,
		Claim:    "prints all invariant violations for a domain graph, exiting 1 if any are found.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("req", Tool{
		Command:  "req",
		Canon:    "§Requirement",
		Usage:    `req <show|list|search|context|related> [args] [--domain <path>] [--json]`,
		Purpose:  "Compact agentic read interface over the domain graph (internal/query): answers 'what is R-x' / 'what touches R-x' without loading the full graph.json or a generated doc.",
		Status:   Implemented,
		Claim:    "compact agentic read interface over the domain graph, answering 'what is R-x' / 'what touches R-x' without loading the full graph.json or a generated doc.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("brief", Tool{
		Command:  "brief",
		Canon:    "§Requirement",
		Usage:    `brief <anchor-id> [--domain <path>] [--today YYYY-MM-DD] [--json]`,
		Purpose:  "Single-call aggregation of everything an agent needs to fully orient on one anchor (internal/query.Brief): the full card + one-hop neighborhood + freshness classification for Requirements, replacing the 3-4 separate round-trips (req show + req context + req related + due). Works for Requirement, Conflict, and Assumption anchors alike.",
		Status:   Implemented,
		Claim:    "single-call orientation aggregator for any anchor: the full card + one-hop neighborhood + freshness (for Requirements), replacing the separate req show + req context + req related + due round-trips.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("due", Tool{
		Command:  "due",
		Canon:    "§Requirement",
		Usage:    `due [--domain <path>] [--today YYYY-MM-DD] [--json]`,
		Purpose:  "Advisory report of OVERDUE and NEVER-REVIEWED SETTLED requirements (internal/freshness); never gates, exit code always 0.",
		Status:   Implemented,
		Claim:    "advisory report of OVERDUE and NEVER-REVIEWED SETTLED requirements; never gates, exit code always 0.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("status", Tool{
		Command:  "status",
		Canon:    "§Operator",
		Usage:    `status [--domain <path>] [--today YYYY-MM-DD] [--json]`,
		Purpose:  "Single-shot compact summary combining what-now's top action + debt (internal/diagnose), due's freshness counts (internal/freshness), and all-violations' violation count (internal/invariants), so an agent doesn't need to run all three separately. Never gates; exit code always 0.",
		Status:   Implemented,
		Claim:    "single-shot compact summary combining what-now's top action + debt, due's freshness counts, and all-violations' violation count, so an agent doesn't need to run all three separately.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("inspect", Tool{
		Command:  "inspect",
		Canon:    "§Conflict",
		Usage:    `inspect [--domain <path>] [--limit N] [--min-score N] [--json]`,
		Purpose:  "Advisory listing of semantic conflict candidates with evidence (internal/diagnose): shared-assumption clusters, entity-state suspects, lexical claim overlap, axis co-reference. --min-score (default 5) suppresses low-signal candidates; 0 shows all. Never gates; exit code always 0.",
		Status:   Implemented,
		Claim:    "advisory listing of semantic conflict candidates with evidence: shared-assumption clusters, entity-state suspects, lexical claim overlap, axis co-reference.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("confront", Tool{
		Command:  "confront",
		Canon:    "§Loop",
		Usage:    `confront <text> [--file <path>] [--proposal <proposal.json>] [--domain <path>] [--json]`,
		Purpose:  "CONFRONT step of the mediation loop (internal/diagnose): checks a candidate claim for lexical overlap with SETTLED requirements (duplicate guard) and REJECTED history (anti-relitigation) before anything is written. <text> is a quoted positional; --file <path> reads a long draft. Reuses the inspect overlap engine. Never gates; exit code always 0.",
		Status:   Implemented,
		Claim:    "the CONFRONT step's tool: ranks a candidate claim's lexical overlap against SETTLED reality and REJECTED history before anything is written.",
		Enforcer: "test_tool_confront",
		Run:      nil,
	})
	Tools.MustRegister("land", Tool{
		Command:  "land",
		Canon:    "§Closure",
		Usage:    `land <proposal.json> [--batch <dir>] [--domain <path>] --today YYYY-MM-DD [--claude-md <path>] [--ack-conflict <C-id>] [--decision-ref "..."] [--json]`,
		Purpose:  "Single CLI entry point over apply-proposal -> gen-spec -> all-violations (internal/proposal + internal/generator + internal/invariants).",
		Status:   Implemented,
		Claim:    "single CLI entry point over gate/gate_status/closure.",
		Enforcer: "test_tool_land",
		Run:      nil,
	})
	Tools.MustRegister("init", Tool{
		Command:  "init",
		Canon:    "§Domain",
		Usage:    `init <dir> [--name <domain-name>] [--profile consumer|full] [--parent <parent-domain-name>] [--require-provenance] [--today YYYY-MM-DD]`,
		Purpose:  "Scaffolds a new domain: minimal graph.json (seed Stakeholder + seed SETTLED Requirement, all-violations=0 immediately), manifest.json, docs/gen/, and a README.md pointing at the next commands to run. <dir> may be anywhere on disk.",
		Status:   Implemented,
		Claim:    "scaffolds a new domain with a minimal graph.json (seed Stakeholder + seed SETTLED Requirement, all-violations=0 immediately), manifest.json, docs/gen/, and a README.md.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("init_project", Tool{
		Command:  "init_project",
		Canon:    "§Domain",
		Usage:    `init-project <dir> [--domain <name>] [--owner <stakeholder-id>] [--discipline full|""] [--require-provenance] [--today YYYY-MM-DD]`,
		Purpose:  "Bootstraps an external business project's full Hotam-Spec layout in one call: scaffolds a base domain under <dir>/domains/<name> (default main) via init, writes the project-root marker (.hotam-spec-project), and renders the root crystal (CLAUDE.md/AGENTS.md/GEMINI.md) + all docs/gen/* via gen-spec. Refuses, before writing anything, if the project marker, a hand-written CLAUDE.md, AGENTS.md or GEMINI.md, or a scaffold file it would overwrite already exists.",
		Status:   Implemented,
		Claim:    "bootstraps an external business project's full Hotam-Spec layout in one call: scaffolds a base domain, writes the project-root marker, and renders the root crystal + all docs/gen/* via gen-spec.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("use", Tool{
		Command:  "use",
		Canon:    "§Domain",
		Usage:    `use <domain-name>`,
		Purpose:  "Sets the active-domain preference for the current project: records {\"active_domain\": \"<name>\"} in the project-root marker so a bare `hotam <command>` (no --domain) targets the chosen domain. Refuses if <root>/domains/<name>/graph.json does not exist.",
		Status:   Implemented,
		Claim:    "sets the active-domain preference for the current project by recording it in the project-root marker, so a bare `hotam <command>` targets the chosen domain.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("propose", Tool{
		Command:  "propose",
		Canon:    "§Proposal",
		Usage:    `propose <requirement|rejection|stakeholder|axis|assumption|conflict> [flags] [--domain <path>] [--today YYYY-MM-DD] [--out <path>] [--land] [--claude-md <path>] [--json]`,
		Purpose:  "Drafts valid proposal JSON from flags (schema knowledge in the tool, not agent memory), runs an automatic confront check before writing, and optionally --land (apply+regen+reverify) in the same call. Other complex kinds (ConflictTransition, EntityType, …) keep the hand-authored-JSON path (hotam land <file.json>).",
		Status:   Implemented,
		Claim:    "drafts valid proposal JSON from flags and runs an automatic confront check before writing, collapsing the draft→confront→write→(land) workflow into one invocation.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("version", Tool{
		Command:  "version",
		Canon:    "§Operator",
		Usage:    `version`,
		Purpose:  "Prints the hotam binary's version, commit, and build date (build-time defaults \"dev\"/\"unknown\"/\"unknown\", overridable via -ldflags -X main.version/commit/buildDate).",
		Status:   Implemented,
		Claim:    "prints the hotam binary's version, commit, and build date.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("sync_self", Tool{
		Command:  "sync_self",
		Canon:    "§Requirement",
		Usage:    `sync-self [--domain <path>] [--today YYYY-MM-DD] [--confirm-hash <hex>] [--reason "..."] [--ack-conflict <C-id>] [--decision-ref "..."] [--json]`,
		Purpose:  "Mirrors the engine's own Go requirements registry onto the self-hosting domain's graph.json, this repository's own domain only. Default dry-run computes the pending ADDED/CHANGED sync report, previews the confront/pre-post-violation/append-only gates, and prints a diff-hash; --confirm-hash re-verifies against the current on-disk state and, if every gate passes, writes graph.json, regenerates docs, and re-verifies with all-violations (rolling back on any post-write failure).",
		Status:   Implemented,
		Claim:    "mirrors the engine's own Go requirements registry onto its self-hosting domain graph, gated by a confirm-hash dry-run/confirm handshake plus confront/violation/append-only gates.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("vendor_ontology", Tool{
		Command:  "vendor_ontology",
		Canon:    "§Requirement",
		Usage:    `vendor-ontology [--domain <path>]`,
		Purpose:  "Copies the engine's canonical minimal Requirement + Registry[T] mirror (internal/ontology/canon) into <domain>/spec/hotamontology/{requirement,registry}.go, banner-stamped do-not-edit. Requires <domain>/spec/go.mod to already exist (the domain's own Go module for its authored spec/ tree); idempotent, always overwrites with the current canon.",
		Status:   Implemented,
		Claim:    "vendors the engine's canonical minimal Requirement+Registry mirror into a consumer domain's own spec/ Go module, the RAC2 (task #365) infrastructure prerequisite for a domain to author its own Go requirements registry.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("scaffold_registrydump", Tool{
		Command:  "scaffold_registrydump",
		Canon:    "§Requirement",
		Usage:    `scaffold-registrydump [--domain <path>]`,
		Purpose:  "Writes <domain>/spec/registrydump/main.go, a minimal Go program that imports the domain's own spec/ module root package's Requirements registry plus the vendored spec/hotamontology package, and prints json.Marshal(Requirements.All()) to stdout. Requires spec/go.mod and an already-vendored spec/hotamontology (hotam vendor-ontology run first); idempotent.",
		Status:   Implemented,
		Claim:    "scaffolds the domain-side registrydump program that bridges a consumer domain's spec/ Go module boundary for hotam sync-domain to read (task #366).",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("sync_domain", Tool{
		Command:  "sync_domain",
		Canon:    "§Requirement",
		Usage:    `sync-domain [--domain <path>] [--today YYYY-MM-DD] [--confirm-hash <hex>] [--reason "..."] [--ack-conflict <C-id>] [--decision-ref "..."] [--json]`,
		Purpose:  "Mirrors a CONSUMER domain's own Go requirements registry (spec/requirements.go, read via a `go run ./registrydump` subprocess inside the domain's own spec/ module) onto that domain's graph.json — the domain-scoped generalization of hotam sync-self (task #366, RAC2 Phase B). Same dry-run-by-default / --confirm-hash handshake and confront/violation/append-only gate order as sync-self.",
		Status:   Implemented,
		Claim:    "mirrors a consumer domain's own Go requirements registry onto its graph.json, generalizing hotam sync-self's mechanism to any domain that has adopted the Go-code-only authority path, gated by the same confirm-hash dry-run/confirm handshake plus confront/violation/append-only gates.",
		Enforcer: "",
		Run:      nil,
	})

	Tools.MustRegister("evidence", Tool{
		Command:  "evidence",
		Canon:    "§Requirement",
		Usage:    `evidence [--domain <path>] [--write] [--json]`,
		Purpose:  "Collects source checks and per-test observations into a fresh evidence report; --write emits docs/gen/EVIDENCE.md, FINDINGS.md, and evidence.json without changing the graph, including when real checks fail.",
		Status:   Implemented,
		Claim:    "collects fresh source-to-method-to-test evidence and preserves observed discrepancies alongside passing proof without changing the source graph.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("findings", Tool{
		Command:  "findings",
		Canon:    "§Requirement",
		Usage:    `findings <list|show|review> [args] [--domain <path>] [--json]`,
		Purpose:  "Reads findings from the latest generated evidence report and stores explicit human classifications, statuses, rationale, and decision references separately from the immutable observed evidence.",
		Status:   Implemented,
		Claim:    "lets a human inspect observed findings and record explicit review notes separately without inferring semantic blame or changing proof payloads.",
		Enforcer: "",
		Run:      nil,
	})

	Tools.MustRegister("mirror", Tool{
		Command:  "mirror",
		Canon:    "§Requirement",
		Usage:    `mirror <show|record|accept|stale|todo> [args] [--domain <path>]`,
		Purpose:  "Records a human or LLM reading that a requirement's phrase matches its code and test; the engine never issues the verdict and reports a reading as stale when the pair changed.",
		Status:   Implemented,
		Claim:    "records readings and acceptances of a requirement's phrase against its code and test; the engine never issues the verdict.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("gaps", Tool{
		Command:  "gaps",
		Canon:    "§Requirement",
		Usage:    `gaps [<requirement-id>...] [--changed] [--model] [--domain <path>] [--json]`,
		Purpose:  "Advisory cards for atom domains: what the recorded examples leave out.",
		Status:   Implemented,
		Claim:    "shows, per atom, what the recorded examples leave out; advisory, never gates.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("upgrade", Tool{
		Command:  "upgrade",
		Canon:    "§Generator",
		Usage:    `upgrade [--domain <path>] [--today YYYY-MM-DD]`,
		Purpose:  "After an engine upgrade: re-vendors the recorder and ontology mirror, refreshes an engine-generated registrydump, regenerates docs and crystal, then prints all violations.",
		Status:   Implemented,
		Claim:    "brings a domain up to the current engine: re-vendors engine copies, regenerates docs, prints violations.",
		Enforcer: "",
		Run:      nil,
	})
	Tools.MustRegister("vendor_recorder", Tool{
		Command:  "vendor_recorder",
		Canon:    "§Requirement",
		Usage:    `vendor-recorder [--domain <path>]`,
		Purpose:  "Copies the engine's canonical hotamspec scenario recorder into <domain>/spec/hotamspec/hotamspec.go, banner-stamped do-not-edit. Requires <domain>/spec/go.mod.",
		Status:   Implemented,
		Claim:    "vendors the engine's canonical scenario recorder into a consumer domain's own spec/ Go module.",
		Enforcer: "",
		Run:      nil,
	})
	registerPlanned()
}
