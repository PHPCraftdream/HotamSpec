// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Operator.
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-operator-acting-facet", ontology.Requirement{
	ID:             "R-operator-acting-facet",
	Claim:          "An Operator shall be a Stakeholder's ACTING facet: it owns a bounded DomainScope, carries a ContextBudget and capabilities, and may have a parent Operator.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-operator-is-frozen-dataclass + R-operator-references-stakeholder + R-operator-has-context-budget + R-operator-may-have-parent per atomicity discipline (R-requirement-claim-is-atomic). The original claim mixed four concerns: type identity, stakeholder reference, budget, hierarchy.",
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
	DeclOrder:      29,
})

var _ = Requirements.MustRegister("R-operator-backend-protocol", ontology.Requirement{
	ID:             "R-operator-backend-protocol",
	Claim:          "The framework's tools shall talk to the acting agent through a single OperatorBackend protocol (get_context_state / request_resolver_approval / delegate), so the methodology does not hard-depend on which coding-agent or model drives it.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED -- REPLACES by R-backend-scope (SETTLED). M37 resolver verdict 2026-07-02 (verbatim): «не важно -- каждый умный агент под себя допишет» (English: 'it doesn't matter -- every smart agent will adapt it for itself'). The resolver explicitly declined to build a designed OperatorBackend protocol (get_context_state / request_resolver_approval / delegate): the core surface (spec/tools/*.py CLIs, JSON Proposed* shapes, pytest verification) already has no dependency on any one agent's runtime and stays backend-neutral BY CONSTRUCTION, not by an abstraction layer built ahead of a second real backend. Building the protocol now would be exactly the speculative-engineering-against-hypothetical-backends R-speculative-aspects-frozen already warns against. R-backend-scope (SETTLED, PROSE) already carries this verdict verbatim in its why and is the surviving atom; R-operator-backend-protocol is rejected rather than left DRAFT so the graph does not carry a dead aspiration as open debt. — (was: Today tools/ implicitly assume Claude Code (Agent tool, Bash, chat-resolver). BUILD-TRIGGER: a SECOND concrete backend becomes real (CI runner, a different coding agent, or a programmatic resolver). Until then, abstracting for hypothetical backends is the big-bang-up-front antipattern (weight ∝ cost of an unnoticed conflict). See OPEN R-backend-scope (which backends are real?).)",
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
	DeclOrder:      70,
})

var _ = Requirements.MustRegister("R-operator-crystal-embeds-thinking", ontology.Requirement{
	ID:             "R-operator-crystal-embeds-thinking",
	Claim:          "The operator's CLAUDE.md shall embed the full content of its scope-relevant thinking documentation inline, not as markdown links, so the operator holds the methodology itself rather than a table of contents.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-operator-crystal-embeds-thinking-distilled: full-text embedding contradicted R-crystal-reload-by-reference and breached the 150k host limit (CLAUDE.md reached ~200k chars); the crystal now carries a RULE+WHY distillate + Tier-3 pointer instead. — (was: A link the operator must separately fetch is a re-derivation tax on every turn; inlining the methodology content means it is present in the loaded substrate from the first token (R-operator-prompt-from-substrate). Task #98 (A1) built the EMBEDDED-THINKING block; ENFORCED by test_embedded_thinking_sentinels_present (sentinels exist) and test_embedded_thinking_contains_full_topic_content (content is the full topic text, not a link).)",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"test_embedded_thinking_tools.py::test_embedded_thinking_sentinels_present", "test_embedded_thinking_tools.py::test_embedded_thinking_contains_full_topic_content"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-01",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      189,
})

var _ = Requirements.MustRegister("R-operator-crystal-embeds-thinking-distilled", ontology.Requirement{
	ID:    "R-operator-crystal-embeds-thinking-distilled",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "Under the full gen profile (the self-hosting domains; the lightweight consumer profile omits the thinking block), the operator's CLAUDE.md shall embed one RULE sentence per thinking topic (sourced from Section.Canon, guarded via shortForm) plus a path link to domains/<domain>/docs/gen/thinking/<slug>.md, not a multi-line RULE+WHY distillate.",
		"ru": "При полном профиле генерации (собственные домены движка; облегчённый профиль потребителя блок мышления пропускает) CLAUDE.md оператора содержит по одному предложению-правилу на каждую тему мышления (из Section.Canon, через shortForm) и ссылку на domains/<domain>/docs/gen/thinking/<slug>.md, а не многострочную выжимку правила и обоснования.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Embedding multi-paragraph rule-and-why text for every topic costs too much resident context. One rule sentence from Section.Canon, the same registry the full thinking docs are generated from, keeps a single source and leaves the detail on disk.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-operator-crystal-embeds-thinking"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestRenderEmbeddedThinkingBlock_DistillsCanonPerSection", "TestRenderEmbeddedThinkingBlock_NoMidWordTruncation", "TestRenderEmbeddedThinkingBlock_CrystalWithinBudget"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/claudemd.go", "internal/methodology/sections_data.go", "internal/generator/thinkingdocs.go"},
	DeclOrder:      193,
})

var _ = Requirements.MustRegister("R-operator-crystal-embeds-tools", ontology.Requirement{
	ID:             "R-operator-crystal-embeds-tools",
	Claim:          "The operator's CLAUDE.md shall embed the full content of its scope-relevant tool documentation inline, not as markdown links.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-operator-crystal-embeds-tools-distilled: full-text embedding contradicted R-crystal-reload-by-reference and breached the 150k host limit (CLAUDE.md reached ~200k chars); the crystal now carries a RULE+WHY distillate + Tier-3 pointer instead. — (was: Same rationale as R-operator-crystal-embeds-thinking applied to tool docs: an operator deciding whether to invoke apply_proposal.py should not have to fetch a separate file to learn its contract. ENFORCED by test_embedded_tools_sentinels_present (sentinels exist) and test_embedded_tools_contains_full_tool_content (content is the full tool doc text, not a link); test_embedded_blocks_regen_byte_identical guards against drift between the embedded copy and the regenerated source.)",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"test_embedded_thinking_tools.py::test_embedded_tools_sentinels_present", "test_embedded_thinking_tools.py::test_embedded_tools_contains_full_tool_content", "test_embedded_thinking_tools.py::test_embedded_blocks_regen_byte_identical"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-01",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      190,
})

var _ = Requirements.MustRegister("R-operator-crystal-embeds-tools-distilled", ontology.Requirement{
	ID:    "R-operator-crystal-embeds-tools-distilled",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "Under the full gen profile (the self-hosting domains; the lightweight consumer profile omits the tools block and writes no framework/tools/), the operator's CLAUDE.md shall embed an EMBEDDED-TOOLS block that reports the Implemented and Planned tool counts from the methodology.Tool registry and directs the operator to `hotam -h`, `hotam status --json`, `hotam req`, `hotam brief`, and framework/tools/INDEX.md for on-demand detail — a compact pointer reference, not a per-tool distillation.",
		"ru": "При полном профиле генерации (собственные домены движка; облегчённый профиль потребителя блок инструментов пропускает и framework/tools/ не пишет) CLAUDE.md оператора содержит блок EMBEDDED-TOOLS: в нём число инструментов со статусами Implemented и Planned из реестра methodology.Tool и отсылка к `hotam -h`, `hotam status --json`, `hotam req`, `hotam brief` и framework/tools/INDEX.md за подробностями. Это краткий указатель, а не пересказ каждого инструмента.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The per-tool list repeats what hotam -h, hotam req and hotam brief give on demand, so the resident crystal keeps only the counts (the size of the tool surface) and pointers. The block is still rendered from the registry, never maintained by hand.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-operator-crystal-embeds-tools"}, {Kind: "replaces", Target: "R-repo-map-generated"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestRenderEmbeddedToolsBlock_PointerOneLiner"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/claudemd.go", "internal/methodology/tool.go", "internal/generator/tooldocs.go"},
	DeclOrder:      194,
})

var _ = Requirements.MustRegister("R-operator-crystal-is-claude-md", ontology.Requirement{
	ID:             "R-operator-crystal-is-claude-md",
	Claim:          "Each operator's crystallized substrate shall be its own CLAUDE.md — an anchored map of its bounded sub-domain that it reloads BY REFERENCE rather than re-carrying; the director-operator's CLAUDE.md holds the overall graph and references each sub-operator's CLAUDE.md.",
	Owner:          "ai-agent",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES split into R-crystal-is-claude-md + R-crystal-reload-by-reference + R-crystal-tree-hierarchy (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-crystal-is-claude-md + R-crystal-reload-by-reference + R-crystal-tree-hierarchy (wave 2, decided by framework-author 2026-06-30) — (was: SETTLED (P7): the crystal exists as substrate. The Director's Map in CLAUDE.md indexes the whole graph and provides the anchored map for the director-operator. docs/gen/CONSTITUTION.md is the generated reconstitution from the laws — a fresh agent reading it reconstitutes as operator without relying on a session checkpoint. The discipline is structural via: the Director's Map is the crystal (CLAUDE.md); CONSTITUTION.md is generated from the SETTLED laws; the boot-sequence in §6 names the exact steps to reconstitute. Per the anchoring super-rule it cites code handles (R-/C-/§/file) so understanding is regained fast; the delegation hierarchy is therefore a TREE of CLAUDE.md crystals (exactly how Claude Code nests CLAUDE.md per directory), one per operator, each bounded by its context budget. Implementation: docs/gen/CONSTITUTION.md + CLAUDE.md.))",
	Assumptions:    []string{"A-compaction-loses-working", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{"test_constitution_gen.py"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      43,
})

var _ = Requirements.MustRegister("R-operator-has-context-budget", ontology.Requirement{
	ID:    "R-operator-has-context-budget",
	Topic: "operator",
	ClaimTexts: ontology.LocalizedText{
		"en": "An Operator shall carry a ContextBudget: a limit, where 0 means unbounded, and a measure; an operator over a positive limit is a violation.",
		"ru": "У оператора есть ContextBudget: предел, где 0 означает «без предела», и мера; оператор сверх положительного предела — нарушение.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "An operator's load must be bounded and visible; check_operator_within_budget validates the budget. A budget of 0 means unbounded, and the check skips it.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-operator-acting-facet"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_operator_within_budget"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      32,
})

var _ = Requirements.MustRegister("R-operator-is-frozen-dataclass", ontology.Requirement{
	ID:    "R-operator-is-frozen-dataclass",
	Topic: "operator",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every Operator id shall carry the typed anchor 'OP-'.",
		"ru": "Id каждого оператора несёт типизированный якорь 'OP-'.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Operator is its own type with its own anchor. The '-frozen-dataclass' part of the ID is historical: Go has no frozen types, and changing fields only through proposals is covered by R-no-hand-edit-graph.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-operator-acting-facet"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_typed_anchors_operator"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/operator.go", "internal/invariants/typed_anchors.go", "internal/proposal/mutate.go"},
	DeclOrder:      30,
})

var _ = Requirements.MustRegister("R-operator-may-have-parent", ontology.Requirement{
	ID:             "R-operator-may-have-parent",
	Topic:          "operator",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Structural via the Operator.parent field type.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-operator-acting-facet"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_no_dangling_operator_refs"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      33,
	ImplementedBy:  []string{"internal/rules/operator.go:Delegate.HasPlace"},
})

var _ = Requirements.MustRegister("R-operator-not-self-approve", ontology.Requirement{
	ID:             "R-operator-not-self-approve",
	Topic:          "decision",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "M36 — the reflexive twin of check_resolver_not_a_member_owner. An Operator is the acting facet of a Stakeholder; the resolver-distinct boundary applies through that facet so an Operator cannot self-ratify decisions on its own party's side. Structurally enforced.",
	Assumptions:    []string{"A-stakeholders-care"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_operator_resolver_not_self"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      35,
	ImplementedBy:  []string{"internal/rules/conflict.go:ActingJudge.IsOutside"},
})

var _ = Requirements.MustRegister("R-operator-prompt-from-substrate", ontology.Requirement{
	ID:    "R-operator-prompt-from-substrate",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "The operator-prompt CLAUDE.md shall include a generated CONSTITUTION block that indexes the SETTLED requirements without repeating their claims.",
		"ru": "В CLAUDE.md, инструкции оператора, есть созданный блок CONSTITUTION: он перечисляет утверждённые требования, не повторяя их формулировок.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "The operator prompt is generated from the graph, not hand-maintained, so what the operator reads cannot drift from the substrate. The crystal carries only a per-category summary to save context; the full roster stays on disk.",
	Assumptions:    []string{"A-compaction-loses-working", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestRenderClaudeMDFromTemplate_SingleDomainConsolidatesToOneCrystal", "TestConstitutionIsAnIndexNotACatalog"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/claudemd_constitutionindex.go", "internal/generator/constitution.go", "cmd/hotam/gen_spec.go"},
	DeclOrder:      82,
})

var _ = Requirements.MustRegister("R-operator-prompt-loaded-at-session-start", ontology.Requirement{
	ID:             "R-operator-prompt-loaded-at-session-start",
	Claim:          "A SessionStart hook shall run `hotam gen-spec` before the operator's first turn of any session, ensuring root CLAUDE.md is current substrate-derived state.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-claude-md-current: the committed crystal stays byte-identical to a fresh render (check_domain_claude_md_current, and the CI gen-spec-idempotency job), so a fresh session loads a current crystal without a hook; a regen at every session start would also cost a diagnosis run before the first turn. Decided 2026-12-15 under delegation DG-6 (delegations/DG-6.md). The crystal can be stale only between an edit and its regen, and in that window an automatic gen-spec does harm: it rewrites generated files while a test run or check-gen holds the tree, builds an engine that may be half-edited, and changes generated files the operator did not ask to regenerate. After an edit the session regenerates by hand, as the LAND step prescribes (gen-spec after every change), once no test run or check-gen holds the tree. — (was: Not yet implemented: the Go CLI (cmd/hotam) is a pure command-line tool with no host-hook / SessionStart integration, so there is no mechanism that automatically runs gen-spec at session boot. Closes the boot edge of the sensor-substrate inversion (R-operator-prompt-from-substrate): without SessionStart regen, the host may auto-load a stale CLAUDE.md whose DOMAIN-CRYSTAL / LIVE-STATE blocks reflect an older graph state. The equivalent would invoke `hotam gen-spec` from a host-side hook, but no such hook is wired. (Historical Python mechanism: a SessionStart hook in .claude/settings.local.json ran gen_spec.py.) PROSE (not ENFORCED): no enforcer exists. settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84.)",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{"cmd/hotam/gen_spec.go"},
	DeclOrder:      182,
})

var _ = Requirements.MustRegister("R-operator-references-stakeholder", ontology.Requirement{
	ID:             "R-operator-references-stakeholder",
	Topic:          "operator",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "An operator acts for a person. Without a real stakeholder behind it, no one answers for what it does.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-operator-acting-facet"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_no_dangling_operator_refs"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      31,
	ImplementedBy:  []string{"internal/rules/operator.go:Actor.ActsForStakeholder"},
})

var _ = Requirements.MustRegister("R-operator-type-vs-facet", ontology.Requirement{
	ID:    "R-operator-type-vs-facet",
	Topic: "operator",
	ClaimTexts: ontology.LocalizedText{
		"en": "An Operator shall be its own graph node, not a Stakeholder facet, with an 'OP-' id, a context budget and an optional parent operator.",
		"ru": "Оператор — самостоятельный узел графа, а не сторона Stakeholder: с id 'OP-', бюджетом контекста и необязательным родительским оператором.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A Stakeholder facet cannot carry a context budget or own a Goal, and keeping the party apart from the acting facet prevents conflating the two. The checks cover the anchor, the budget limit and the parent reference. Decided 2026-06-30.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_typed_anchors_operator", "check_operator_within_budget", "check_no_dangling_operator_refs"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/operator.go", "internal/ontology/stakeholder.go", "internal/invariants/typed_anchors.go"},
	DeclOrder:      62,
})
