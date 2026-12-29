// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Crystal (CLAUDE.md rendering, template, tree).
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-claude-md-budget-phi-cap", ontology.Requirement{
	ID:             "R-claude-md-budget-phi-cap",
	Claim:          "CLAUDE.md (the director's crystal) shall not exceed 1_000_000 / φ ≈ 618033 tokens; on approach, the operator crystallizes/splits rather than letting the crystal swell.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED -- REPLACES by R-budget-measure + R-working-vs-substrate-budget (both SETTLED/ENFORCED) via CRYSTAL_CHARS. The phi-cap claim hardcoded a numeric ceiling (1_000_000 / phi ~= 618033 tokens) picked before the operator had any real measure of its own crystal size, and it named TOKENS while the operator's actual context arithmetic (check_operator_within_budget) counts CHARS against a host cap -- a unit mismatch that would have silently lied the moment anyone tried to wire a check against it. R-budget-measure already settles the honest unit (bytes/chars, not node counts, not a borrowed-constant token cap) and R-working-vs-substrate-budget already settles what the budget bounds (the WORKING store, leaving crystallized substrate free). check_operator_within_budget's CRYSTAL_CHARS measure (root CLAUDE.md char-length vs a declared host cap, currently 150000) is the real, live, already-ENFORCED mechanism; the phi-cap was a speculative alternate arithmetic that never had an enforcer and would have required reconciling two different budget units had it ever been built. R-claude-md-tree-of-crystals's trigger is retargeted from this dead cap onto the CRYSTAL_CHARS warn threshold in a separate proposal. — (was: The context-bounded-delegation law (R-context-bounded-delegation) applied to the operator's OWN body, not just the graph. BUILD-TRIGGER: CLAUDE.md crosses ~50% of the φ-cap (~309K tokens) — today it is ~7K (~1%), so a budget CHECK now would be machinery guarding a condition that cannot fire. The LIVE-STATE block already reports φ-headroom; the check + the REFLECTION P0 wiring land when headroom actually narrows.)",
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
	DeclOrder:      71,
})

var _ = Requirements.MustRegister("R-claude-md-consolidates-when-single-agent", ontology.Requirement{
	ID:    "R-claude-md-consolidates-when-single-agent",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "While a repository has one domain and no sub-agents, the rendered root CLAUDE.md shall contain all operator-prompt blocks.",
		"ru": "Пока в репозитории один домен и нет подагентов, корневой CLAUDE.md содержит все блоки инструкции оператора.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Splitting the operator prompt before a second concurrent operator needs its own crystal is premature: scaffold files nobody reads would have to be kept in sync.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-agent-has-own-crystal"}, {Kind: "replaces", Target: "R-domain-owns-claude-md"}, {Kind: "replaces", Target: "R-framework-claude-md-is-domain-free"}, {Kind: "replaces", Target: "R-root-claude-md-contains-domain-crystal"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestRenderClaudeMDFromTemplate_SingleDomainConsolidatesToOneCrystal"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-01",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/claudemd.go", "cmd/hotam/gen_spec.go"},
	DeclOrder:      188,
})

var _ = Requirements.MustRegister("R-claude-md-current", ontology.Requirement{
	ID:    "R-claude-md-current",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "A domain's committed root or local CLAUDE.md, once the crystal convention is adopted for its project, shall keep its generated portion (everything up to and including the durable-notes marker line) byte-identical to a fresh hotam gen-spec render of the current graph, mechanically checked by check_domain_claude_md_current; content the operator authors below that marker line is outside this check's scope.",
		"ru": "Закоммиченный корневой или местный CLAUDE.md домена, если проект принял кристалл, держит созданную часть (всё до строки-маркера постоянных заметок включительно) побайтно равной свежему результату hotam gen-spec для текущего графа; это проверяет check_domain_claude_md_current. Написанное оператором ниже маркера проверка не трогает.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The crystal is what every session reads first, so a stale one misleads silently. Operator notes below the marker line are deliberately ignored.",
	Assumptions:    nil,
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-operator-prompt-loaded-at-session-start"}, {Kind: "replaces", Target: "R-post-compact-regen-from-substrate"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_domain_claude_md_current"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-22",
	SettledAt:      "2026-07-22",
	SourceRefs:     nil,
	DeclOrder:      0,
})

var _ = Requirements.MustRegister("R-agent-context-md-current", ontology.Requirement{
	ID:    "R-agent-context-md-current",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "A domain's committed docs/gen/AGENT-CONTEXT.md, once generated, shall stay byte-identical to a fresh hotam gen-spec render of the current graph -- the render embedding the SAME publication violation snapshot gen-spec threads into the file (its live-state pulse and top actions), never the full pre-write AllViolations set whose disk-projection signals the same run's publication makes false -- mechanically checked by check_agent_context_md_current; a domain that has never generated the file is an honest no-op.",
		"ru": "Закоммиченный docs/gen/AGENT-CONTEXT.md домена, раз созданный, побайтно совпадает со свежим результатом hotam gen-spec для текущего графа. В него входит ТОТ ЖЕ снимок нарушений публикации, который gen-spec подставляет в файл (сводка состояния и верхние действия), и никогда не полный набор AllViolations до записи: его сигналы о файлах на диске та же публикация делает неверными. Это проверяет check_agent_context_md_current; домен, где файла никогда не было, ничего не обязан.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Without a freshness check `all-violations` could return 0 while the committed file lists violations. It must embed the publication snapshot, because signals computed before publishing are made false by the same run, and an unrelated transient disk projection must not fire the check.",
	Assumptions:    nil,
	Relations:      nil,
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_agent_context_md_current"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-10-06",
	SettledAt:      "2026-10-06",
	SourceRefs:     []string{"cmd/hotam/gen_spec.go", "internal/generator/agentcontext.go", "internal/invariants/agent_context_current.go", "cmd/hotam/agent_context_current_wiring.go", "internal/invariants/publication_snapshot.go"},
	DeclOrder:      0,
})

var _ = Requirements.MustRegister("R-live-state-md-current", ontology.Requirement{
	ID:    "R-live-state-md-current",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "A domain's committed docs/gen/live-state.md, once the standalone projection is written at all, shall stay byte-identical to a fresh hotam gen-spec render of the current graph -- the render embedding the SAME publication violation snapshot gen-spec threads into the file and pinned to the generation date the file stamps itself with (`- **generated:** <date>`), so a content-identical file never goes stale at midnight -- mechanically checked by check_live_state_md_current; a domain that never gets the file (empty graph, or explicit language configurations) is an honest no-op.",
		"ru": "Закоммиченный docs/gen/live-state.md домена, если он вообще создаётся, побайтно совпадает со свежим результатом hotam gen-spec для текущего графа. В него входит ТОТ ЖЕ снимок нарушений публикации, который gen-spec подставляет в файл, а дата берётся та, что стоит в самом файле (`- **generated:** <дата>`), поэтому неизменённый файл не устаревает в полночь. Это проверяет check_live_state_md_current; домен, где файл не создаётся (пустой граф или явно объявленные языки), ничего не обязан.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The committed file could be overwritten with garbage and no check noticed. The render depends on today's date, so the file stamps its generation date and is compared as of that date.",
	Assumptions:    nil,
	Relations:      nil,
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_live_state_md_current"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-10-06",
	SettledAt:      "2026-10-06",
	SourceRefs:     []string{"cmd/hotam/gen_spec.go", "internal/generator/livestate.go", "internal/invariants/live_state_current.go", "cmd/hotam/live_state_current_wiring.go", "internal/invariants/publication_snapshot.go"},
	DeclOrder:      0,
})

var _ = Requirements.MustRegister("R-claude-md-live-state-generated", ontology.Requirement{
	ID:    "R-claude-md-live-state-generated",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "The live numeric state in CLAUDE.md (top action, debt counts, graph size, crystal headroom, context) shall be generated by gen-spec into a sentinel-delimited block, never hand-written.",
		"ru": "Живые числа в CLAUDE.md (верхнее действие, долг, размер графа, запас кристалла, контекст) создаёт gen-spec в блоке между маркерами; их никогда не пишут руками.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Commit 36ceabd hand-wrote 'Today: 15 unenforced' into CLAUDE.md — the auto-loaded file — and it drifted to 16 within one phase. The U5 lesson (single source + generated mirror) applied to the operator's own crystal. gen_spec is the 'hook that updates it with the logic run'.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildLiveState_RendersOnFixture"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      68,
})

var _ = Requirements.MustRegister("R-claude-md-template-driven", ontology.Requirement{
	ID:    "R-claude-md-template-driven",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "CLAUDE.md shall be generated by substituting <!-- mind --> and <!-- business --> placeholders in CLAUDE.md.template.txt with rendered content, preserving all other template text verbatim.",
		"ru": "CLAUDE.md создаётся подстановкой готового содержания вместо <!-- mind --> и <!-- business --> в CLAUDE.md.template.txt; остальной текст шаблона сохраняется дословно.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Editing many marker pairs inside an existing file risked clobbering hand-written notes. Substituting only two placeholders keeps every other line, including human notes, through each regeneration, with the same anti-drift guarantee for the generated parts.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestRenderClaudeMDFromTemplate_SubstitutesPlaceholdersPreservesRest"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-01",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      192,
})

var _ = Requirements.MustRegister("R-claude-md-tree-of-crystals", ontology.Requirement{
	ID:    "R-claude-md-tree-of-crystals",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "When the root CLAUDE.md's resident CRYSTAL_CHARS size approaches the operator's declared host cap, the operator shall move sections into nested <subdir>/CLAUDE.md crystals and keep only a heading + a when-to-read pointer in the root -- a tree of crystals, one per sub-domain.",
		"ru": "Когда размер корневого CLAUDE.md по мере CRYSTAL_CHARS подходит к объявленному пределу оператора, оператор переносит разделы во вложенные кристаллы <подкаталог>/CLAUDE.md, а в корне оставляет заголовок и указание, когда читать: получается дерево кристаллов, по одному на поддомен.",
	},
	Owner:          "framework-author",
	Status:         "DRAFT",
	Why:            "The delegation hierarchy is naturally a tree of crystals, loaded by directory. The splitting mechanism is premature until resident size approaches the host cap, by the same CRYSTAL_CHARS measure the operator already checks.",
	Assumptions:    []string{"A-finite-context-operators", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-tree-of-crystals-cognitive-trigger"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      72,
})

var _ = Requirements.MustRegister("R-crystal-carries-mediation-loop", ontology.Requirement{
	ID:    "R-crystal-carries-mediation-loop",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "Under the full gen profile, the MEDIATION-LOOP block of the crystal shall name the six input-processing steps (ORIENT, LOCATE, CONFRONT, TRANSLATE, PRESENT, LAND) and cite only registered hotam commands.",
		"ru": "При полном профиле генерации блок MEDIATION-LOOP кристалла называет шесть шагов обработки ввода (ORIENT, LOCATE, CONFRONT, TRANSLATE, PRESENT, LAND) и упоминает только зарегистрированные команды hotam.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The loop is the operator's procedure for any input and binds its role to real commands, so it stays executable rather than aspirational; a pass that writes nothing is a valid conclusion.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-agent-never-lost"}, {Kind: "refines", Target: "R-ai-presents-not-decides"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestRenderMediationLoopBlock_NamesSixStepsAndRealTools"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/claudemd.go", "internal/generator/claudemd_static.go"},
	DeclOrder:      196,
})

var _ = Requirements.MustRegister("R-crystal-carries-recursion-seed", ontology.Requirement{
	ID:    "R-crystal-carries-recursion-seed",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "Under the full gen profile (the self-hosting domains; the lightweight consumer profile omits this block), root CLAUDE.md shall contain a generated OPERATOR-RECURSION sentinel block describing sub-operator spawning as this same seed narrowed to a sub-scope.",
		"ru": "При полном профиле генерации (собственные домены движка; облегчённый профиль потребителя этот блок пропускает) корневой CLAUDE.md содержит созданный блок OPERATOR-RECURSION, где описано, как порождать подоператора: то же семя, суженное до части области.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Recursion is a capability of the sole operator, not a set of files: while there is one domain and no active sub-agent, agent crystals must not exist, so the crystal describes how to spawn, with a narrower scope and a conclusions-only return. The spawn commands are not built yet.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-context-bounded-delegation"}, {Kind: "refines", Target: "R-sub-agent-crystal-triad"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestRenderOperatorRecursionBlock_SameSeedNarrowed"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/claudemd.go", "internal/methodology/tools_data.go"},
	DeclOrder:      197,
})

var _ = Requirements.MustRegister("R-crystal-carries-role-seed", ontology.Requirement{
	ID:    "R-crystal-carries-role-seed",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "Under the full gen profile, the OPERATOR-ROLE block of the crystal shall state the operator's scope, the guardian-of-consistency role across spec, tests and business intent, and the generative law of the methodology.",
		"ru": "При полном профиле генерации блок OPERATOR-ROLE кристалла называет область оператора, его роль хранителя согласованности между спецификацией, тестами и намерением бизнеса и порождающий закон методологии.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The operator's identity (requirements as executable code, guarded for consistency of spec, tests and business intent) must be the first resident content. It is generated, so the root stays free of hand-written prose and the same seed can narrow to a sub-operator.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-crystal-is-claude-md"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestRenderOperatorRoleBlock_CarriesScopeGuardianLaw"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      195,
})

var _ = Requirements.MustRegister("R-crystal-carries-short-form", ontology.Requirement{
	ID:             "R-crystal-carries-short-form",
	Topic:          "crystal",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Resolver verdict 2026-07-05: what gets truncated must instead have a short version. A mid-word cut looks like knowledge but is an illusion. This governs crystal rendering, not CLI previews. The end is plain when a capital letter or a new line follows it, or when the mark is a full-width one; it is not after a known abbreviation, a word of one or two letters or a number that opens the text.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestShortForm_SummaryPriority", "TestFirstWholeSentence_SentenceBoundary", "TestShortForm_NoMidWordEllipsis", "TestSummaryForTarget", "TestDomainPulse_SummaryPreferredWhenTargetResolves", "TestDomainPulse_LongMessageUsesFirstSentence"},
	ImplementedBy:  []string{"internal/rules/text.go:Abridged.Short"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-05",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/claudemd.go", "internal/ontology/requirement.go"},
	DeclOrder:      262,
})

var _ = Requirements.MustRegister("R-crystal-is-claude-md", ontology.Requirement{
	ID:    "R-crystal-is-claude-md",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "Each operator's crystallized substrate shall be its own CLAUDE.md file.",
		"ru": "Кристаллизованный субстрат каждого оператора — его собственный файл CLAUDE.md.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "The harness auto-loads CLAUDE.md, which makes it the natural crystal location. This is a naming decision that a test could only restate.",
	Assumptions:    []string{"A-compaction-loses-working", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-operator-crystal-is-claude-md"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      141,
})

var _ = Requirements.MustRegister("R-crystal-reload-by-reference", ontology.Requirement{
	ID:    "R-crystal-reload-by-reference",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "An operator shall reload its crystal (CLAUDE.md) by reference rather than re-carrying it in working context.",
		"ru": "Оператор перечитывает свой кристалл (CLAUDE.md) по ссылке, а не носит его содержимое в рабочем контексте.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "Re-carrying wastes context budget; reloading by reference is the offload instrument. RECLASSIFIED 2026-07-13: enforceability ENFORCEABLE -> INHERENTLY_PROSE (agent consultation, fm) -- this describes runtime behavior of a live agent's own working-context management, which is unobservable to this repository's test suite by construction: no test process can inspect what a session's context window is carrying versus re-fetching.",
	Assumptions:    []string{"A-compaction-loses-working", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-operator-crystal-is-claude-md"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      142,
})

var _ = Requirements.MustRegister("R-crystal-tree-hierarchy", ontology.Requirement{
	ID:    "R-crystal-tree-hierarchy",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "The delegation hierarchy shall be a tree of CLAUDE.md crystals, one per operator, each bounded by its context budget.",
		"ru": "Иерархия делегирования — дерево кристаллов CLAUDE.md, по одному на оператора, и каждый ограничен бюджетом контекста своего оператора.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "The tree structure mirrors the delegation hierarchy and is natively supported by Claude Code nested CLAUDE.md loading.",
	Assumptions:    []string{"A-compaction-loses-working", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-operator-crystal-is-claude-md"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      143,
	BlockedOn:      "blocked on the create_agent/spawn_agent/invoke_agent tools (Planned) — no second operator exists to form a tree",
})

var _ = Requirements.MustRegister("R-root-claude-md-contains-domain-crystal", ontology.Requirement{
	ID:             "R-root-claude-md-contains-domain-crystal",
	Claim:          "Root CLAUDE.md shall embed the full content of the active domain's CLAUDE.md inside a DOMAIN-CRYSTAL sentinel block generated by gen_spec.py.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES R-claude-md-consolidates-when-single-agent. This claim described embedding a SEPARATE domains/hotam-spec-self/CLAUDE.md inside root CLAUDE.md via a DOMAIN-CRYSTAL sentinel block. That separate file no longer exists (deleted in task #101's consolidation) — there is nothing left to embed, since the domain content is generated directly into the single root CLAUDE.md rather than composed from a nested crystal. The two-file DOMAIN-CRYSTAL composition pattern returns only when a second domain is created and root CLAUDE.md can no longer hold all domains inline. — (was: Closes the sensor-substrate gap: Claude Code auto-loads root CLAUDE.md on session start; embedding the domain's CLAUDE.md (the canonical entry point of the domain, and the base from which all sub-agents derive scoped versions) means the operator boots from substrate (R-operator-prompt-from-substrate) rather than from raw weights + session memory. The substrate writes the operator's prompt physically, not aspirationally.)",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"test_domain_crystal_contains_domains_claude_md_content"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      180,
})

var _ = Requirements.MustRegister("R-root-claude-md-is-sentinel-only", ontology.Requirement{
	ID:    "R-root-claude-md-is-sentinel-only",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "The root CLAUDE.md (and its AGENTS.md/GEMINI.md siblings) shall be rendered by gen-spec from a template whose body is a minimal framework-identity header plus sentinel-bounded generated blocks, with no hand-written prose between sentinels.",
		"ru": "Корневой CLAUDE.md и его двойники AGENTS.md и GEMINI.md создаёт gen-spec из шаблона, в теле которого только краткая шапка фреймворка и созданные блоки между маркерами, без написанного руками текста между ними.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Hand-written prose drifts; the root is a thin shell that gen-spec rewrites wholesale from the template and the graph, so hand edits between sentinels do not survive.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestRenderClaudeMDFromTemplate_NoProseBetweenSentinels"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/claudemd.go", "internal/generator/claudemd_sentinel.go", "cmd/hotam/gen_spec.go"},
	DeclOrder:      173,
})
