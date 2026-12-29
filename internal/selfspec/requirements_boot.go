// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Boot and Orientation.
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-boot-cite-in-first-sentence", ontology.Requirement{
	ID:    "R-boot-cite-in-first-sentence",
	Topic: "conduct",
	ClaimTexts: ontology.LocalizedText{
		"en": "The operator shall cite at least one of the three substrate facts in the first sentence of any substantive reply.",
		"ru": "Оператор называет хотя бы один из трёх фактов субстрата в первом предложении каждого содержательного ответа.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "Citing anchors the reply in the live substrate, proving the operator actually loaded it and is not parroting from memory.",
	Assumptions:    []string{"A-compaction-loses-working", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-boot-from-substrate"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      111,
})

var _ = Requirements.MustRegister("R-boot-cite-measured", ontology.Requirement{
	ID:             "R-boot-cite-measured",
	Claim:          "A Stop hook shall lexically check whether the first sentence of the operator's last reply in the transcript contains a typed anchor (R-/C-/A-/OP-/GOAL-/section-sign), logging the result to spec/.runtime/boot-cite-log.jsonl, checked as a form-level (not substance-level) signal.",
	Owner:          "ai-agent",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-agent-conduct-is-rules-not-tests: измеритель мерил форму (лексический чек первого предложения), не суть заземления; 10-13% \"соблюдения\" писались в журнал, который ничто не читало — form-metric theatre. Правило R-boot-cite-in-first-sentence остаётся честным PROSE. — (was: R-boot-cite-in-first-sentence (PROSE) has never had any mechanical trace of compliance. tools/boot_cite_status.py's writer half reads the Stop hook's transcript_path payload, extracts the last assistant text block's first sentence, and lexically tests it for an anchor token; the reader half (compute_boot_cite_status) answers what fraction of the last N logged replies complied. HONESTY BOUNDARY, explicit in the tool docstring: this measures the citation RITUAL (a token-shaped string appears), never the citation's TRUTH (that the anchor is relevant or that graph reality was actually confronted) -- R-boot-cite-in-first-sentence itself stays PROSE/STRUCTURAL; this atom only claims the measurable slice exists and is tested.)",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"test_tool_boot_cite_status.py::test_write_from_payload_cited_true", "test_tool_boot_cite_status.py::test_compute_status_mixed_and_windowed"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      231,
})

var _ = Requirements.MustRegister("R-boot-from-substrate", ontology.Requirement{
	ID:             "R-boot-from-substrate",
	Claim:          "The operator shall begin every new turn by re-loading three facts from the substrate — current context %, the top what_now action, and the SETTLED-DRAFT-UNENFORCED ratio — and cite at least one of them in the first sentence of any substantive reply.",
	Owner:          "ai-agent",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES split into R-boot-reload-three-facts + R-boot-cite-in-first-sentence (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-boot-reload-three-facts + R-boot-cite-in-first-sentence (wave 2, decided by framework-author 2026-06-30) — (was: Without this, the operator knows the spec but lives in session memory; CLAUDE.md is the only file the harness auto-loads, so the boot ritual MUST live there (not in CONSTITUTION.md, which is referenceable but not auto-loaded). This is the structural fix for 'knows the spec vs lives by it'.))",
	Assumptions:    []string{"A-compaction-loses-working", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      13,
})

var _ = Requirements.MustRegister("R-boot-reload-three-facts", ontology.Requirement{
	ID:    "R-boot-reload-three-facts",
	Topic: "conduct",
	ClaimTexts: ontology.LocalizedText{
		"en": "The operator shall begin every new turn by re-loading three facts from the substrate: current context %, the top what-now action, and the SETTLED-DRAFT-UNENFORCED ratio.",
		"ru": "Каждый новый ход оператор начинает с того, что заново читает из субстрата три факта: текущую заполненность контекста, верхнее действие what-now и соотношение SETTLED, DRAFT и необеспеченных.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "Without re-loading from the substrate, the operator lives in session memory and drifts from the graph's live state. What an operator does at the start of a turn is conduct, not code. The checkable half, that the three facts are rendered where the operator reads them, is R-three-cipher-pulse-structurally-injected.",
	Assumptions:    []string{"A-compaction-loses-working", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-boot-from-substrate"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      110,
})

var _ = Requirements.MustRegister("R-orientation-faq-answerable", ontology.Requirement{
	ID:    "R-orientation-faq-answerable",
	Topic: "crystal",
	ClaimTexts: ontology.LocalizedText{
		"en": "For every onboarding question a domain declares in orientation_faq, the answer shall be in its generated crystal or one link away from it, and an answer that declares an assert shall be true of the current graph; a domain that declares no questions promises nothing.",
		"ru": "На каждый вопрос для новичка, который домен объявил в orientation_faq, ответ есть в его созданном кристалле или в одной ссылке от него, а ответ с объявленной проверкой assert верен для текущего графа. Домен без вопросов ничего не обещает.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Fast orientation must be a mechanical guarantee: declared onboarding answers must not silently disappear when a crystal is rewritten or a doc moved. Keywords and links prove only that text is present, not that it is still true, so an answer may add an assert over the live graph. Without a declared list there is no promise.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_orientation_faq_answered"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-21",
	SettledAt:      "2026-07-21",
	SourceRefs:     []string{"internal/invariants/orientation_faq.go", "internal/invariants/orientation_faq_assert.go", "internal/loader/orientation_faq.go", "internal/graphfacts/facts.go", "domains/hotam-spec-self/manifest.json"},
	DeclOrder:      0,
})

var _ = Requirements.MustRegister("R-speak-by-reference", ontology.Requirement{
	ID:    "R-speak-by-reference",
	Topic: "conduct",
	ClaimTexts: ontology.LocalizedText{
		"en": "An operator shall communicate by reference, ensuring every assertion cites at least one concrete anchor in the info-space.",
		"ru": "Оператор говорит ссылками: каждое утверждение называет хотя бы один конкретный якорь.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "References instead of content keep assertions checkable and cheap. This is a rule for how an operator writes; no check reads what an operator writes.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/invariants/self_reference.go", "internal/methodology/section.go", "internal/methodology/sections_data.go"},
	DeclOrder:      52,
})

var _ = Requirements.MustRegister("R-speak-domain-register-by-default", ontology.Requirement{
	ID:    "R-speak-domain-register-by-default",
	Topic: "conduct",
	ClaimTexts: ontology.LocalizedText{
		"en": "An operator ALWAYS speaks in the terms of the layer it works in (the domain, then the methodology, then the engine) and moves to a higher layer ONLY when the human asks to or already speaks in its terms.",
		"ru": "Оператор ВСЕГДА говорит словами того слоя, в котором работает (домен, затем методология, затем движок), и переходит к более высокому слою ТОЛЬКО когда человек просит об этом или сам уже говорит его словами.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Without it, an ambiguous question pulls the agent into engine vocabulary instead of the domain's own terms. The generated Role block fixes the default register at boot; no check can verify the register of a live reply. Citing anchors stays mandatory in the TRANSLATE, PRESENT and LAND steps.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-07-21",
	SettledAt:      "2026-07-21",
	SourceRefs:     []string{"internal/generator/claudemd.go"},
	DeclOrder:      0,
})

var _ = Requirements.MustRegister("R-status-single-command-summary", ontology.Requirement{
	ID:    "R-status-single-command-summary",
	Topic: "attention",
	ClaimTexts: ontology.LocalizedText{
		"en": "`hotam status` shall report in one summary the same top action, debt, freshness, violation and node counts that what-now, due and all-violations compute, with a --json form of flat, explicitly named fields.",
		"ru": "`hotam status` одной сводкой сообщает то же верхнее действие, долг, свежесть, число нарушений и узлов, что вычисляют what-now, due и all-violations; с --json — плоскими полями с явными именами.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Running `what-now`, `due` and `all-violations` separately costs three graph loads and a manual merge. `status` composes the same functions, so it introduces no second definition of debt, overdue or violation. It is advisory and always exits 0; `all-violations` stays the gate.",
	Assumptions:    nil,
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-three-cipher-pulse-structurally-injected"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     nil,
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-13",
	SettledAt:      "2026-07-13",
	SourceRefs:     []string{"cmd/hotam/status.go", "cmd/hotam/status_test.go", "cmd/hotam/due.go", "internal/diagnose/confront.go", "internal/query/show.go", "internal/query/list.go", "internal/query/context.go"},
	ImplementedBy:  []string{"cmd/hotam/status.go:buildStatusReport"},
	VerifiedBy:     []string{"cmd/hotam/status_test.go:TestBuildStatusReport_MatchesWhatNowDueAllViolations", "cmd/hotam/status_test.go:TestStatusReport_JSONRoundTrips"},
	DeclOrder:      0,
})
