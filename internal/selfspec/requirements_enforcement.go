// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Enforcement and Check Discipline.
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-atomicity-ratchet-no-growth", ontology.Requirement{
	ID:    "R-atomicity-ratchet-no-growth",
	Topic: "requirement",
	ClaimTexts: ontology.LocalizedText{
		"en": "The set of requirement claims and check_* invariants flagged COMPOUND by the atomicity-audit classification shall never grow beyond the frozen baseline.",
		"ru": "Набор формулировок требований и инвариантов check_*, которые аудит атомарности отметил как составные (COMPOUND), никогда не становится больше замороженной базы.",
	},
	Owner:          "framework-reviewer",
	Status:         "SETTLED",
	Why:            "Splitting compound claims and checks is human judgment that no check can force wholesale, but whether that debt is growing can be checked mechanically with a ratchet against a frozen baseline. Not implemented yet: the audit-atomicity tool and the baseline do not exist.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-requirement-claim-is-atomic"}, {Kind: "refines", Target: "R-check-method-is-atomic"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      221,
	BlockedOn:      "blocked on the audit_atomicity tool (Planned) — the ratchet needs the audit baseline the tool produces",
})

var _ = Requirements.MustRegister("R-audit-atomicity-tool", ontology.Requirement{
	ID:    "R-audit-atomicity-tool",
	Topic: "requirement",
	ClaimTexts: ontology.LocalizedText{
		"en": "An audit of substrate atomicity (compound requirements + compound check_* invariants + R↔enforcer bijection + orphan analysis) shall be performed by a deterministic tool, not by a one-off hand invocation.",
		"ru": "Аудит атомарности субстрата (составные требования, составные инварианты check_*, взаимное соответствие требований и проверок, поиск осиротевших) выполняет детерминированный инструмент, а не разовый запуск руками.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A deterministic tool recomputes the compound sets and the requirement-to-enforcer bijection on every run, so the audit does not silently rot as a one-off human pass would. Its output is advisory, not a blocking invariant. The audit-atomicity command is not implemented yet.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      99,
	BlockedOn:      "blocked on the audit_atomicity tool (Planned in internal/methodology/planned_tools.go)",
})

var _ = Requirements.MustRegister("R-bijection-r-to-enforcer", ontology.Requirement{
	ID:    "R-bijection-r-to-enforcer",
	Topic: "proof",
	ClaimTexts: ontology.LocalizedText{
		"en": "The check_* names of SETTLED ENFORCED requirements and the invariant registry shall match both ways: each name is registered, and each registered check that is neither a stub nor a delegator is named.",
		"ru": "Имена check_* у требований SETTLED ENFORCED и реестр инвариантов совпадают в обе стороны: каждое имя зарегистрировано, и каждая зарегистрированная проверка, кроме заглушек и делегирующих, названа.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Each atomic claim must point to its actual machine verifier (R-operator-prompt-from-substrate). Unresolvable enforcer names break the link between claim and check and hide compoundness.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_bijection_r_to_enforcer"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/invariants/self_reference.go", "internal/invariants/enforcement.go"},
	DeclOrder:      148,
})

var _ = Requirements.MustRegister("R-bijection-r-to-enforcer-draft", ontology.Requirement{
	ID:             "R-bijection-r-to-enforcer-draft",
	Claim:          "Each ENFORCED Requirement shall name exactly one enforcer in its `enforced_by` after atomization is complete.",
	Owner:          "framework-reviewer",
	Status:         "REJECTED",
	Why:            "REJECTED — SUPERSEDED by R-bijection-r-to-enforcer SETTLED (wave 3 outcome). The SETTLED version generalizes this claim: every SETTLED/ENFORCED requirement must name an existing check_* in ALL_INVARIANTS or a real test_*, enforced by check_bijection_r_to_enforcer. The original id was duplicated with the SETTLED version; renamed to R-bijection-r-to-enforcer-draft for history preservation.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      86,
})

var _ = Requirements.MustRegister("R-binary-enforcement-gradient", ontology.Requirement{
	ID:             "R-binary-enforcement-gradient",
	Claim:          "The three-level enforcement gradient (PROSE/STRUCTURAL/ENFORCED) shall be collapsed into a binary ENFORCED/NOT_ENFORCED distinction plus a separate inherently_prose flag, because the middle STRUCTURAL tier is redundant.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by enforceability (ENFORCEABLE | INHERENTLY_PROSE) + Requirement.is_closeable_debt(). The ratchet pressure the binarization was meant to deliver is ALREADY binary and lives on a different axis than the descriptive enforcement gradient. is_closeable_debt() returns `enforcement != ENFORCED and enforceability == ENFORCEABLE` — it ignores the PROSE-vs-STRUCTURAL distinction entirely and keys the only normative pressure (real, closeable debt) off enforceability, not off which of the three descriptive tiers a claim sits in. Concretely: most STRUCTURAL nodes already carry enforceability=INHERENTLY_PROSE and are therefore NOT counted as debt; after Этап T (#122) real closeable debt is down to 2 nodes. Binarizing PROSE/STRUCTURAL/ENFORCED would be a ~50-site code refactor (proposal.py, apply_proposal.py, gen_spec.py, PROPOSAL-REFERENCE.md, ~270 existing graph nodes) for exactly zero change to the debt metric. The three-level enforcement value is retained as a DESCRIPTIVE, non-normative scale (how deeply a claim is crystallized: recorded / addressable / auto-checked) — useful for reading and reporting — while all normative convergence pressure stays on the already-binary enforceability + is_closeable_debt() pair. REVISIT WHEN a second, independent normative consumer of the STRUCTURAL tier appears (something that must treat STRUCTURAL differently from PROSE for a gate/metric, not merely for display). — (was: external-review backlog item D3 — binarize the enforcement gradient.) — (was: External-review backlog item D3. Proposed to binarize the enforcement scale.)",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-10",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      274,
})

var _ = Requirements.MustRegister("R-check-method-is-atomic", ontology.Requirement{
	ID:    "R-check-method-is-atomic",
	Topic: "proof",
	ClaimTexts: ontology.LocalizedText{
		"en": "Each `check_*` invariant shall enforce exactly one rule, with multi-rule enforcers split into separate `check_*` functions.",
		"ru": "Каждый инвариант `check_*` обеспечивает ровно одно правило; проверка нескольких правил делится на отдельные функции `check_*`.",
	},
	Owner:          "framework-reviewer",
	Status:         "SETTLED",
	Why:            "One rule per check keeps each enforcer auditable. Whether a function enforces exactly one rule is a judgment about its meaning that no parser can prove, so this is editorial discipline.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/methodology/tools_data.go"},
	DeclOrder:      85,
})

var _ = Requirements.MustRegister("R-enforced-by-resolvable", ontology.Requirement{
	ID:    "R-enforced-by-resolvable",
	Topic: "proof",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every enforced_by entry of a SETTLED ENFORCED requirement shall resolve to a registered check_* invariant or to a top-level Test* function under internal/ or cmd/.",
		"ru": "Каждая запись enforced_by требования SETTLED ENFORCED ведёт к зарегистрированному инварианту check_* или к функции Test* верхнего уровня в internal/ или cmd/.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A non-empty enforced_by can still name a renamed test or a stale check. The graph then claims an enforcer that does not exist, and this shows up only when a targeted gate run falls back to the full suite. Resolvability does not prove that the test has teeth.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-verify-closure-per-action"}, {Kind: "refines", Target: "R-enforcement-first-class"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_enforced_by_resolvable"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/invariants/enforcement.go", "internal/gate/gate.go"},
	DeclOrder:      211,
})

var _ = Requirements.MustRegister("R-enforced-names-enforcer", ontology.Requirement{
	ID:    "R-enforced-names-enforcer",
	Topic: "proof",
	ClaimTexts: ontology.LocalizedText{
		"en": "An ENFORCED requirement shall name what enforces it: a check or a test in enforced_by, or the code in implemented_by with its test in verified_by.",
		"ru": "Требование ENFORCED называет, что его обеспечивает: проверку или тест в enforced_by либо код в implemented_by вместе с его тестом в verified_by.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Naming the enforcer is what makes the guarantee auditable rather than merely claimed.",
	Assumptions:    []string{"A-most-knowledge-crystallizable"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-enforcement-gradient"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_enforced_names_invariant"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      145,
})

var _ = Requirements.MustRegister("R-enforced-requires-enforcer-or-authored-link", ontology.Requirement{
	ID:            "R-enforced-requires-enforcer-or-authored-link",
	Topic:         "proof",
	Why:           "ENFORCED must rest on something real, by either of two paths: an engine enforcer (enforced_by) or authored code and tests (implemented_by and verified_by). Accepting both spares each side from inventing a fake reference of the other kind. One of implemented_by or verified_by alone does not count: embodied is not proven. SETTLED without code remains allowed as honest roadmap debt. Whether a named check exists is looked up only for a SETTLED requirement.",
	Relations:     []ontology.Relation{{Kind: "refines", Target: "R-enforced-names-enforcer"}, {Kind: "refines", Target: "R-authored-spec-links-mechanically-checked"}},
	EnforcedBy:    []string{"check_enforced_requires_enforcer_or_authored_link"},
	CreatedAt:     "2026-07-16",
	SettledAt:     "2026-07-16",
	SourceRefs:    []string{"internal/invariants/authored_links.go", "internal/invariants/authored_links_test.go"},
	ImplementedBy: []string{"internal/rules/requirement.go:Proof.IsReal"},
})

var _ = Requirements.MustRegister("R-enforcement-first-class", ontology.Requirement{
	ID:    "R-enforcement-first-class",
	Topic: "proof",
	ClaimTexts: ontology.LocalizedText{
		"en": "The enforcement level (PROSE / STRUCTURAL / ENFORCED) shall be a first-class Requirement field with enforced_by anchors naming the check_* invariant or Test* function that guarantees the claim.",
		"ru": "Уровень обеспечения (PROSE / STRUCTURAL / ENFORCED) — самостоятельное поле Requirement, а якоря в enforced_by называют инвариант check_* или функцию Test*, которые гарантируют формулировку.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A stored field is authoritative: the requirement-to-enforcer bijection needs it, and a derived report would disagree with that check. Decided 2026-06-30.",
	Assumptions:    []string{"A-most-knowledge-crystallizable"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-binary-enforcement-gradient"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_enforced_names_invariant", "check_bijection_r_to_enforcer"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/requirement.go", "internal/invariants/enforcement.go", "internal/invariants/self_reference.go"},
	DeclOrder:      65,
})

var _ = Requirements.MustRegister("R-enforcement-gradient", ontology.Requirement{
	ID:             "R-enforcement-gradient",
	Claim:          "A requirement shall carry an enforcement level PROSE | STRUCTURAL | ENFORCED, and ENFORCED requirements shall name their enforcing invariant/test.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES split into R-enforcement-levels-declared + R-enforced-names-enforcer (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-enforcement-levels-declared + R-enforced-names-enforcer (wave 2, decided by framework-author 2026-06-30) — (was: Makes 'how deeply crystallized' measurable; pushes knowledge down toward enforced reflexes. A PROSE requirement is a wish; an ENFORCED one is a guarantee — naming the enforcer is what makes the difference auditable. When DRAFT >= SETTLED/2, the REFLECTION band fires on `burn-down` (M35: SETTLED:DRAFT ratio + UNENFORCED count). Promote, don't accrue.))",
	Assumptions:    []string{"A-most-knowledge-crystallizable"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_enforced_names_invariant", "test_docs_gen.py::test_unenforced_md_up_to_date"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      55,
})

var _ = Requirements.MustRegister("R-enforcement-levels-declared", ontology.Requirement{
	ID:            "R-enforcement-levels-declared",
	Topic:         "proof",
	Why:           "The three levels make 'how deeply crystallized' measurable and auditable.",
	Assumptions:   []string{"A-most-knowledge-crystallizable"},
	Relations:     []ontology.Relation{{Kind: "replaces", Target: "R-enforcement-gradient"}},
	EnforcedBy:    []string{"check_enforced_names_invariant"},
	CreatedAt:     "2026-06-30",
	SettledAt:     "2026-06-30",
	ImplementedBy: []string{"internal/rules/requirement.go:Enforcement.IsKnown"},
})

var _ = Requirements.MustRegister("R-enforcement-perimeter-baselines-guarded", ontology.Requirement{
	ID:    "R-enforcement-perimeter-baselines-guarded",
	Topic: "proof",
	ClaimTexts: ontology.LocalizedText{
		"en": "A host-hook guard shall deny direct Edit/Write to enforcement-perimeter baseline files (ratchet-test baselines, the active-domain pin), with sanctioned updates routed through a dedicated baseline-update tool.",
		"ru": "Сторож в среде запуска запрещает напрямую править файлы базы периметра обеспечения (базы тестов-храповиков, закрепление активного домена); разрешённые обновления идут через отдельный инструмент обновления базы.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Without a guard, a ratchet can be silently defeated by editing its baseline to include the offending id, so the judged party rewrites the judge. Not implemented: the CLI has no host-hook integration and no baseline-update tool.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-no-hand-edit-graph"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-05",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      260,
	BlockedOn:      "blocked on a baseline-update tool (unregistered) + host PreToolUse hooks (not committed)",
})

var _ = Requirements.MustRegister("R-enforcement-perimeter-visible", ontology.Requirement{
	ID:    "R-enforcement-perimeter-visible",
	Topic: "proof",
	ClaimTexts: ontology.LocalizedText{
		"en": "A content-hash pin shall cover the enforcement-perimeter code files, failing RED on any content change until the baseline is consciously updated via a dedicated baseline-update tool.",
		"ru": "Хэш содержимого закрепляет файлы кода периметра обеспечения: при любом изменении проверка становится КРАСНОЙ, пока базу сознательно не обновят отдельным инструментом.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Enforcement code is edited legitimately, so a hard deny would be wrong, but silent weakening (such as a check that now returns nil) must be visible in the diff through a consciously updated baseline. Not implemented: there is neither a hash pin nor a baseline-update tool.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-no-hand-edit-graph"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-05",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      261,
	BlockedOn:      "blocked on a content-hash pin mechanism + a baseline-update tool (both unregistered)",
})

var _ = Requirements.MustRegister("R-machine-check-syntactic", ontology.Requirement{
	ID:            "R-machine-check-syntactic",
	Topic:         "assumption",
	Why:           "The field machine_check is the seam for a later layer that evaluates assumptions; a set-but-blank value would claim a formula exists where none does. The check rejects only that: the engine does not parse or run the formula.",
	Relations:     []ontology.Relation{{Kind: "refines", Target: "R-stale-substrate"}},
	EnforcedBy:    []string{"check_assumption_machine_checks_syntactic"},
	CreatedAt:     "2026-07-03",
	SettledAt:     "2026-07-12",
	ImplementedBy: []string{"internal/rules/node.go:Formula.IsAbsentOrReal"},
})

var _ = Requirements.MustRegister("R-method-matches-docstring", ontology.Requirement{
	ID:             "R-method-matches-docstring",
	Claim:          "Each check_* function registered in the invariant registry shall carry a Claim/Rule/Why text that shares non-trivial lexical overlap with its Violation messages.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — no check compares the wording, and none is planned: an invariant keeps its Claim, Rule, Why and Check in one registry entry, reviewed in one diff, so check_method_matches_docstring is a declared no-op.",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/invariants/self_reference.go", "internal/invariants/invariant.go"},
	DeclOrder:      172,
})

var _ = Requirements.MustRegister("R-requirement-claim-is-atomic", ontology.Requirement{
	ID:    "R-requirement-claim-is-atomic",
	Topic: "requirement",
	ClaimTexts: ontology.LocalizedText{
		"en": "Each Requirement.claim shall assert exactly one concern, with conjunctions of distinct concerns decomposed into separate requirements.",
		"ru": "Каждая формулировка Requirement.claim утверждает ровно одно; соединённые союзом разные предметы делятся на отдельные требования.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A compound claim hides several obligations behind one status and one enforcer. Whether a claim asserts exactly one concern is a semantic judgment no parser can prove, so it is kept by review; growth of the debt is the subject of R-atomicity-ratchet-no-growth.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-task-spawn-is-ephemeral"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      84,
})

var _ = Requirements.MustRegister("R-requirement-enforced", ontology.Requirement{
	ID:    "R-requirement-enforced",
	Topic: "proof",
	ClaimTexts: ontology.LocalizedText{
		"en": "A SETTLED requirement that names no enforcer and is neither inherently prose nor blocked shall be reported as unenforced debt.",
		"ru": "Об утверждённом требовании, которое не называет обеспечения и при этом не является по природе прозой и ничего не ждёт, сообщается как о необеспеченном долге.",
	},
	Owner:          "framework-reviewer",
	Status:         "SETTLED",
	Why:            "A SETTLED promise with no enforcer is not actually offloaded — the operator must still watch it by hand. UNENFORCED marks the gap between a claim and its reflex so it can be closed.",
	Assumptions:    []string{"A-most-knowledge-crystallizable"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestReflectUnenforcedSettled_Fires", "TestReflectUnenforcedSettled_InherentlyProseDoesNotCount", "TestReflectUnenforcedSettled_FeatureBlockedDoesNotTripP0"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      56,
})

var _ = Requirements.MustRegister("R-requirement-freshness-fields", ontology.Requirement{
	ID:    "R-requirement-freshness-fields",
	Topic: "requirement",
	ClaimTexts: ontology.LocalizedText{
		"en": "A Requirement carries optional freshness fields (last_reviewed_at, review_after, evidence, source_refs) and a DERIVED, append-only per-node change history (history: slice of HistoryEntry), where each HistoryEntry is written by the proposal system from the field diff on every UPDATE of an already-existing node (never at first creation, never hand-authored), and the history trail is STRUCTURALLY well-formed: every entry has a non-empty at-stamp and summary, and stamps are monotonically non-decreasing.",
		"ru": "У требования есть необязательные поля свежести (last_reviewed_at, review_after, evidence, source_refs) и ПРОИЗВОДНАЯ история изменений узла, которая только дополняется (history: набор HistoryEntry). Каждую запись HistoryEntry пишет система предложений из разницы полей при каждом изменении уже существующего узла: никогда при первом создании и никогда руками. История СТРУКТУРНО правильна: у каждой записи непустые отметка времени и описание, а отметки не убывают.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Git blame tracks source lines, not changes of meaning, and runtime files are ephemeral, so each node's change history lives in the committed graph. The check is syntactic only: scoring the substance of a freshness record would be form-metric theatre. Setting last_reviewed_at or review_after through any proposal requires non-empty evidence, so a freshness stamp cannot ride along with an unrelated content edit.",
	Assumptions:    []string{"A-most-knowledge-crystallizable"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_requirement_history_wellformed"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-10",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/requirement.go", "internal/proposal/mutate.go", "internal/proposal/proposal_test.go"},
	DeclOrder:      271,
	ImplementedBy:  []string{"internal/ontology/requirement.go:HistoryEntry"},
	VerifiedBy:     []string{"internal/proposal/proposal_test.go:TestApply_Requirement_UpdateAppendsHistory"},
})

var _ = Requirements.MustRegister("R-requirement-update-signoff-typed", ontology.Requirement{
	ID:    "R-requirement-update-signoff-typed",
	Topic: "decision",
	ClaimTexts: ontology.LocalizedText{
		"en": "A Requirement UPDATE or Assumption rewrite that records a real human decision MUST carry a typed signoff (ontology.Signoff -- decided_by/date/verbatim/instrument) on the resulting HistoryEntry, whose decided_by resolves to a declared Stakeholder; free-text --decision-ref remains only for mechanical acknowledgments (e.g. a traceability-completion fix binding an existing test to an existing requirement), never a substitute for a typed signoff on a real judgment-call decision.",
		"ru": "Правка требования или переписывание допущения, за которыми стоит настоящее решение человека, ОБЯЗАНЫ нести в получившейся записи истории типизированное подтверждение (ontology.Signoff: decided_by, date, verbatim, instrument), где decided_by — объявленная заинтересованная сторона. Свободный текст --decision-ref остаётся только для механических пометок (например, привязки существующего теста к существующему требованию) и никогда не заменяет подтверждение настоящего решения.",
	},
	Owner:          "framework-author",
	Status:         "DRAFT",
	Why:            "A real human approval recorded only as free text leaves HistoryEntry.DecidedBy empty, so it cannot be audited from the graph. The engine can already carry and validate a typed signoff; making it mandatory is a new authoring duty that the resolver has not adopted yet. hotam-spec-self declares no Stakeholder for the project owner by name, so first use here needs a new Stakeholder or a decision on which id is honest.",
	Assumptions:    nil,
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-signoff-preserved-in-substrate"}, {Kind: "depends_on", Target: "R-decided-needs-human-signoff"}},
	Enforcement:    "PROSE",
	EnforcedBy:     nil,
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-23",
	SettledAt:      "",
	SourceRefs:     []string{"internal/ontology/requirement.go", "internal/ontology/signoff.go", "internal/proposal/types.go", "internal/proposal/validate.go", "internal/proposal/mutate.go", "internal/invariants/history_signoff_checks.go", "cmd/hotam/semantic_gate.go"},
	DeclOrder:      0,
	ImplementedBy:  []string{"internal/proposal/mutate.go:resolveHistorySignoff", "internal/proposal/validate.go:validateHistorySignoffShape"},
	VerifiedBy:     []string{"internal/proposal/history_signoff_test.go:TestApply_Requirement_UpdateWithSignoff_LandsIntoHistory", "internal/invariants/history_signoff_checks_test.go:TestHistorySignoffChecks_CleanOnRealGraph"},
})

var _ = Requirements.MustRegister("R-rules-as-data", ontology.Requirement{
	ID:    "R-rules-as-data",
	Topic: "principles",
	ClaimTexts: ontology.LocalizedText{
		"en": "Regular invariant families (homogeneous per-entity structural checks such as dangling-refs, typed-anchors, and lifecycle-membership) shall be CLASSIFIED as table-driven data distinct from irreducibly bespoke invariants (identity derivation, cross-entity bijections, docstring/body coherence, budget arithmetic) -- with derivation of check_* function bodies from any such table explicitly deferred.",
		"ru": "Однородные семейства инвариантов (одинаковые структурные проверки для каждого узла: висячие ссылки, типизированные якоря, принадлежность состояния жизненному циклу) КЛАССИФИЦИРУЮТСЯ как табличные данные отдельно от несводимо особых инвариантов (вывод идентичности, взаимные соответствия между узлами, согласованность описания и тела, арифметика бюджета). Вывод тел функций check_* из такой таблицы явно отложен.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Homogeneous checks and irreducibly bespoke ones carry different maintenance costs. No classification table exists (the difference lives only in code structure), so nothing can be checked against it, and deriving check bodies from a table is deferred. Resolver decision 2026-07-02: whatever is most convenient for agents.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	BlockedOn:      "blocked on the rules-as-data classification table; it does not exist yet, so nothing can be compared",
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/invariants/self_reference.go", "internal/invariants/self_reference_test.go"},
	DeclOrder:      64,
})

var _ = Requirements.MustRegister("R-review-calendar-skips-guarded", ontology.Requirement{
	ID:            "R-review-calendar-skips-guarded",
	Topic:         "attention",
	Why:           "When hundreds of review dates fall due at once, re-reading them all turns into ritual, and a date rolled forward unread is a false attestation. A proven requirement is reopened by its failing enforcer and a feature-blocked one by the arrival of its blocker, so the calendar is needed only for judgment no check can watch. It is opt-in because a consumer may put a real external deadline into review_after of a proven requirement and must not lose it; without the declaration every review date counts.",
	Relations:     []ontology.Relation{{Kind: "refines", Target: "R-requirement-freshness-fields"}},
	EnforcedBy:    []string{"TestClassifyGraph_ReviewSkipsGuarded"},
	CreatedAt:     "2026-12-25",
	SettledAt:     "2026-12-25",
	SourceRefs:    []string{"internal/freshness/classify.go", "cmd/hotam/due.go"},
	ImplementedBy: []string{"internal/freshness/review.go:Review.IsGuarded"},
})

var _ = Requirements.MustRegister("R-revision-is-well-formed", ontology.Requirement{
	ID:             "R-revision-is-well-formed",
	Claim:          "An entry of a requirement's history is dated, says what changed and is not older than the entries before it.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-revision-is-dated + R-revision-says-what-changed + R-revision-is-not-backdated: three rules that the check reports one by one.",
	Enforcement:    "PROSE",
	Enforceability: "ENFORCEABLE",
})

var _ = Requirements.MustRegister("R-revision-is-dated", ontology.Requirement{
	ID:            "R-revision-is-dated",
	Topic:         "history",
	Why:           "An undated entry has no place in the history.",
	Relations:     []ontology.Relation{{Kind: "replaces", Target: "R-revision-is-well-formed"}},
	EnforcedBy:    []string{"check_requirement_history_wellformed"},
	CreatedAt:     "2026-12-28",
	SettledAt:     "2026-12-28",
	ImplementedBy: []string{"internal/rules/history.go:Revision.IsDated"},
})

var _ = Requirements.MustRegister("R-revision-says-what-changed", ontology.Requirement{
	ID:            "R-revision-says-what-changed",
	Topic:         "history",
	Why:           "An entry that says nothing does not explain the change.",
	Relations:     []ontology.Relation{{Kind: "replaces", Target: "R-revision-is-well-formed"}},
	EnforcedBy:    []string{"check_requirement_history_wellformed"},
	CreatedAt:     "2026-12-28",
	SettledAt:     "2026-12-28",
	ImplementedBy: []string{"internal/rules/history.go:Revision.SaysWhatChanged"},
})

var _ = Requirements.MustRegister("R-revision-is-not-backdated", ontology.Requirement{
	ID:            "R-revision-is-not-backdated",
	Topic:         "history",
	Why:           "The history is append-only, so its dates never go back.",
	Relations:     []ontology.Relation{{Kind: "replaces", Target: "R-revision-is-well-formed"}},
	EnforcedBy:    []string{"check_requirement_history_wellformed"},
	CreatedAt:     "2026-12-28",
	SettledAt:     "2026-12-28",
	ImplementedBy: []string{"internal/rules/history.go:Revision.IsInOrder"},
})
