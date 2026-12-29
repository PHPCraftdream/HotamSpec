// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Attention (agent-agnostic signal registry).
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-attention-agent-agnostic-core", ontology.Requirement{
	ID:    "R-attention-agent-agnostic-core",
	Topic: "attention",
	ClaimTexts: ontology.LocalizedText{
		"en": "The attention core shall name no agent-platform token (Claude/Anthropic/hook/model name) so a platform adapter is one consumer, never the owner.",
		"ru": "Ядро внимания не называет ни одной платформы агентов (Claude, Anthropic, hook, имя модели), поэтому адаптер платформы — лишь один из потребителей и никогда не владелец.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Resolver verdict 2026-07-03: the solution must be universal for any agent, with the Claude-specific part as an API at the seam, so a platform adapter is a thin wrapper outside the core. The attention layer is not built yet.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-backend-scope"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-04",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      252,
	BlockedOn:      "blocked on the internal/attention package (absent on disk)",
})

var _ = Requirements.MustRegister("R-attention-claude-adapter", ontology.Requirement{
	ID:             "R-attention-claude-adapter",
	Claim:          "The committed sensorium generator shall wire the Claude attention adapter onto UserPromptSubmit, and that adapter shall delegate to the attention core rather than re-implement sensing.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — the Claude UserPromptSubmit adapter (tools/attention_hook.py, wired by tools/setup_hooks.py) no longer exists: commit f61a574 removed the Python hooks from the committed .claude/settings.json, and R-sensorium-committed (the generator it refined) is REJECTED for the same reason. The agent-agnostic core requirements (R-attention-agent-agnostic-core, R-attention-registry) stay; a future platform adapter would be a new requirement. — (was: resolver verdict 2026-07-03 'at the seam make an API for Claude': a thin UserPromptSubmit hook calling the attention core's collect() and printing the rendered list to stdout.)",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-sensorium-committed"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-04",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      254,
})

var _ = Requirements.MustRegister("R-attention-registry", ontology.Requirement{
	ID:    "R-attention-registry",
	Topic: "attention",
	ClaimTexts: ontology.LocalizedText{
		"en": "An agent-agnostic attention-source registry shall exist whose collect() runs every registered source and returns typed AttentionSignal records, with the graph-source diagnosis deterministic across runs.",
		"ru": "Есть реестр источников внимания, не зависящий от платформы агента: его collect() запускает каждый зарегистрированный источник и возвращает типизированные записи AttentionSignal, а диагностика по графу одинакова от запуска к запуску.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Resolver verdict 2026-07-03: \"pay attention here\" signals were scattered, with no single agent-agnostic place any agent could call. The graph diagnosis must be deterministic because it feeds the byte-stable substrate. The registry is not built yet.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-04",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      251,
	BlockedOn:      "blocked on the internal/attention package (absent) + the attention tool (Planned in internal/methodology/planned_tools.go)",
})

var _ = Requirements.MustRegister("R-attention-superset-of-diagnose", ontology.Requirement{
	ID:    "R-attention-superset-of-diagnose",
	Topic: "attention",
	ClaimTexts: ontology.LocalizedText{
		"en": "The live attention list collect(g) shall be a superset of the deterministic graph subset diagnose(g), equal to it exactly when no runtime-fs sources are injected.",
		"ru": "Живой список внимания collect(g) включает всё, что даёт детерминированная диагностика графа diagnose(g), и равен ей ровно тогда, когда не подключено ни одного источника, читающего файлы во время работы.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Generated files must stay byte-stable, so they use only the graph diagnosis; a live agent also wants file-system signals (pending proposals, open tickets, stale audit), which are non-deterministic. Injecting them at run time gives both. The attention layer is not built yet.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-attention-registry"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-04",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      253,
	BlockedOn:      "blocked on the internal/attention package (absent) — the superset relationship is only testable once both sides exist",
})
