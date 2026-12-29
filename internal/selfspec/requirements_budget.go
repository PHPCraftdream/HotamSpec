// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Context Budget and Measurement.
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-budget-measure", ontology.Requirement{
	ID:    "R-budget-measure",
	Topic: "operator",
	ClaimTexts: ontology.LocalizedText{
		"en": "A context budget with measure CRYSTAL_CHARS shall be compared with the size in characters of the domain's generated crystal.",
		"ru": "Бюджет контекста с мерой CRYSTAL_CHARS сравнивается с размером созданного кристалла домена в символах.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Resolver verdict 2026-07-02: the budget is probably the size of business requirements, better in bytes or tokens. Counting nodes charges an operator for the crystallized substrate, which is meant to be free, so it remains only as a legacy opt-in; tokens wait for a host that exposes them.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-claude-md-budget-phi-cap"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_operator_within_budget"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/operator.go", "internal/invariants/lifecycle_checks.go"},
	DeclOrder:      59,
})

var _ = Requirements.MustRegister("R-context-budget-rule", ontology.Requirement{
	ID:             "R-context-budget-rule",
	Topic:          "operator",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "An operator must be told when what it holds in context outgrows its limit. The metered thing is the resident crystal, not the graph node count, which would penalize the very act of crystallizing or keeping rejected history. Only a limit in crystal characters or in nodes is measured; one in tokens or complexity is recorded, and nothing compares it.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_operator_within_budget"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      34,
	ImplementedBy:  []string{"internal/rules/operator.go:Load.IsWithinLimit"},
})

var _ = Requirements.MustRegister("R-context-hook-piggybacks-cah-stamp", ontology.Requirement{
	ID:             "R-context-hook-piggybacks-cah-stamp",
	Claim:          "The project-local hook (context_producer.py, wired via PostToolUse + Stop in .claude/settings.local.json) shall read a context-cache.json written by the global statusline script and write spec/.runtime/context.json.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-work-within-launch-dir + the local-only context bridge. The claim required the project-local hook to READ a context-cache.json written by the global statusline script — i.e. it depended on patching/reading the sovereign host (~/.claude/cah-bin). Resolver verdict 2026-07-05 (verbatim): 'cah вообще нельзя трогать - он ведь обновится всё сотрет. И он в праве быть собой, без наших вмешательств'. The --patch-global mechanism and the global-cache read were removed from setup_context_hook.py / context_producer.py; the honest local design is: context_producer reads ctx_pct ONLY from the local stdin payload, writing nothing when absent. This claim is now structurally impossible under R-work-within-launch-dir and is preserved for history. — (was: Design refined by the 2026-07-02 --patch-global investigation: the global cah-stamp/cah-status pipeline had NO existing on-disk cache for ctx_pct (rate-limits.json holds only 5h/weekly/effort, never context %) -- so this cannot honestly 'read the global cah-stamp cache' as originally worded. Instead spec/tools/setup_context_hook.py --patch-global (a separate, user-run, opt-in tool -- never applied automatically) surgically patches the global cah-status.js to ALSO write a sibling ~/.claude/cah-bin/cache/context-cache.json = {ctx_pct, model, stamp}; context_producer.py now reads that path (CAH_CONTEXT_CACHE override) as a fallback when its stdin payload lacks ctx_pct. Stays DRAFT: the patch exists and is tested hermetically, but no user has yet run --patch-global --apply against the real global script, so the end-to-end chain is not yet proven live. BUILD-TRIGGER unchanged: R-setup-claude-generates-settings has landed.)",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      100,
})

var _ = Requirements.MustRegister("R-measure-context-size", ontology.Requirement{
	ID:             "R-measure-context-size",
	Claim:          "The operator's working-context fullness shall be MEASURED from a runtime stamp, not estimated, so the three-cipher pulse cites a real number.",
	Owner:          "ai-agent",
	Status:         "REJECTED",
	Why:            "REJECTED — premise requires installing/wiring a hook in the user's global ~/.claude configuration to emit context %, which R-work-within-launch-dir (SETTLED/ENFORCED) explicitly forbids (\"never modifying anything outside it — including ... the global ~/.claude configuration\"). This is the same resolver-cited reason (2026-07-05: \"cah вообще нельзя трогать — он ведь обновится всё сотрет\") that already REJECTED the sibling R-context-hook-piggybacks-cah-stamp. An honest successor already exists and is SETTLED/ENFORCED: R-unmeasured-cipher-names-host-boundary, which measures context only when the local stdin payload honestly carries ctx_pct and otherwise reports UNMEASURED — exactly the scope this DRAFT wanted, without crossing the host boundary. Resolver decision 2026-07-12, independently confirmed by two agents (crush and fm) reading the same graph evidence. — (was: tools/context.py reads spec/.runtime/context.json; the producing hook lives in the user's global ~/.claude settings (cah-stamp emits context %) — installing it is a RESOLVER decision outside the framework body, so this stays DRAFT until the hook is approved and wired.)",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{"tools/context.py"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      69,
})

var _ = Requirements.MustRegister("R-three-cipher-pulse-structurally-injected", ontology.Requirement{
	ID:    "R-three-cipher-pulse-structurally-injected",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "The three-cipher pulse (top action / debt / context) shall be present in the generated LIVE-STATE block.",
		"ru": "Сводка из трёх показателей (верхнее действие, долг, контекст) есть в созданном блоке LIVE-STATE.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A pulse that is always present keeps the operator from forgetting to orient. It is only rendered in LIVE-STATE: there is no automatic per-turn hook, so the operator reads it by hand.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildLiveState_ThreeCipherPulsePresent"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/livestate.go", "internal/generator/claudemd.go", "cmd/hotam/land.go"},
	DeclOrder:      183,
})

var _ = Requirements.MustRegister("R-unmeasured-cipher-names-host-boundary", ontology.Requirement{
	ID:    "R-unmeasured-cipher-names-host-boundary",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "While the context cipher is UNMEASURED, the generated LIVE-STATE shall honestly explain that measuring working-context requires host cooperation the framework will not touch, naming no command-to-call.",
		"ru": "Пока показатель контекста не измерен (UNMEASURED), созданный блок LIVE-STATE честно объясняет, что для измерения рабочего контекста нужно содействие среды запуска, которую фреймворк не трогает, и не называет команды, которую следовало бы вызвать.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "Measuring working context needs cooperation from the host's statusline or global configuration, which the framework will not touch (resolver verdict 2026-07-05). Naming a command that does not exist would be dishonest, so the line states the boundary. It measures only if the local stdin payload honestly carries ctx_pct.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-unmeasured-cipher-names-user-action"}, {Kind: "replaces", Target: "R-measure-context-size"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildLiveState_ContextLineNamesHostBoundaryNoCommand"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-05",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/livestate.go", "internal/generator/testdata/fixture/live-state.md"},
	DeclOrder:      258,
})

var _ = Requirements.MustRegister("R-unmeasured-cipher-names-user-action", ontology.Requirement{
	ID:             "R-unmeasured-cipher-names-user-action",
	Claim:          "While the context cipher is UNMEASURED, the generated LIVE-STATE shall name the exact user-run command that activates measurement.",
	Owner:          "ai-agent",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-unmeasured-cipher-names-host-boundary. The claim required the UNMEASURED cipher to name the EXACT user-run command that activates measurement — but the only such command was setup_context_hook.py --patch-global --apply, which patched the sovereign host and is now forbidden (R-work-within-launch-dir, resolver verdict 2026-07-05). There is no in-bounds command that activates measurement, so naming one would be dishonest. The replacement claims the honest form: while UNMEASURED, the cipher explains WHY there is no number (host cooperation the framework will not touch), naming no command-to-call. — (was: R-ai-presents-not-decides means the operator cannot self-install a hook that touches the user's GLOBAL ~/.claude config -- that is a resolver decision (spec/tools/setup_context_hook.py --patch-global --apply). Leaving the UNMEASURED cipher as a bare status word made the gap invisible: the operator knew context was unmeasured but never told the user what to run to fix it, so the gap persisted turn after turn with no forcing function. tools/context.py's render_line() now embeds the exact command in the UNMEASURED line itself, and gen_spec's LIVE-STATE + emit_cipher's pulse both surface it verbatim (R-boot-cite-in-first-sentence then forces the operator to cite it every turn until the user runs the command and the cipher measures for real).)",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"test_tool_context.py::test_absent_stamp_reads_unmeasured", "test_tool_context.py::test_stamp_without_pct_renders_unmeasured_line"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      214,
})

var _ = Requirements.MustRegister("R-working-vs-substrate-budget", ontology.Requirement{
	ID:    "R-working-vs-substrate-budget",
	Topic: "operator",
	ClaimTexts: ontology.LocalizedText{
		"en": "The context budget shall bound only the WORKING store of active uncrystallized knowledge, leaving the crystallized substrate free and unbounded.",
		"ru": "Бюджет контекста ограничивает только РАБОЧИЙ запас ещё не кристаллизованных знаний; кристаллизованный субстрат свободен и не ограничен.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Only knowledge not yet offloaded competes for context; bounding the substrate would punish crystallizing, the act the budget is meant to reward. This is a design principle no test could prove; its mechanical teeth are in R-context-budget-rule.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-claude-md-budget-phi-cap"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/diagnose/finding.go", "internal/generator/livestate.go"},
	DeclOrder:      54,
})
