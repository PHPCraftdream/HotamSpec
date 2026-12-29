// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Tension Audit and History.
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-history-from-rejected-markers", ontology.Requirement{
	ID:             "R-history-from-rejected-markers",
	Claim:          "docs/gen/HISTORY.md shall be generated from REJECTED markers in requirement WHY blocks and from DECIDED/REVISIT_WHEN lifecycle states on Conflicts.",
	Owner:          "ai-agent",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES split into R-history-generated-from-rejected + R-history-generated-from-decided (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-history-generated-from-rejected + R-history-generated-from-decided (wave 2, decided by framework-author 2026-06-30) — (was: The historian artifact is now real: build_history() in tools/gen_spec.py materializes REJECTED requirements and DECIDED/REVISIT_WHEN conflicts into docs/gen/HISTORY.md. Anti-drift enforced by test_history_md_up_to_date; content coverage enforced by test_history_gen.py.))",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"test_history_gen.py", "test_docs_gen.py::test_history_md_up_to_date"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      24,
})

var _ = Requirements.MustRegister("R-history-generated-from-decided", ontology.Requirement{
	ID:             "R-history-generated-from-decided",
	Topic:          "history",
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "Conflict decisions are the historian's primary source for resolved tensions.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-history-from-rejected-markers"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildHistory_ByteIdenticalToFixture"},
	ImplementedBy:  []string{"internal/rules/crystal.go:Ruling.IsHistory"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      117,
})

var _ = Requirements.MustRegister("R-history-generated-from-rejected", ontology.Requirement{
	ID:             "R-history-generated-from-rejected",
	Topic:          "history",
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "REJECTED requirements are the historian's primary source for design dead-ends.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-history-from-rejected-markers"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildHistory_ByteIdenticalToFixture"},
	ImplementedBy:  []string{"internal/rules/crystal.go:Discard.IsHistory"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      116,
})

var _ = Requirements.MustRegister("R-recently-rejected-surfaced", ontology.Requirement{
	ID:             "R-recently-rejected-surfaced",
	Topic:          "history",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Before proposing an architectural change the operator sees what was already rejected, so dead ideas are not re-derived without citing their replacement.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestRenderRecentlyRejectedBlock_SurfacesEveryMarkerCarrier"},
	ImplementedBy:  []string{"internal/rules/crystal.go:Rejection.IsSurfaced"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      181,
})

var _ = Requirements.MustRegister("R-rejected-preserved-not-deleted", ontology.Requirement{
	ID:    "R-rejected-preserved-not-deleted",
	Topic: "history",
	ClaimTexts: ontology.LocalizedText{
		"en": "Requirements that are rejected shall be marked REJECTED and kept in the graph for history, never deleted.",
		"ru": "Отклонённые требования помечаются REJECTED и остаются в графе как история; их никогда не удаляют.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Anti-relitigation. Without preserved REJECTED, the same dead ideas re-surface every quarter. The historian role depends on this preservation.",
	Assumptions:    []string{"A-stakeholders-care"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestApply_Rejection"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      9,
	ImplementedBy:  []string{"cmd/hotam/sync_lost.go:refuseLostAtoms", "internal/selfspec/sync.go:SyncGraphFrom"},
	VerifiedBy:     []string{"cmd/hotam/sync_lost_test.go:TestSync_LostRequirementIsRefusedThenKeptRejected"},
})

var _ = Requirements.MustRegister("R-review-mark-carries-evidence", ontology.Requirement{
	ID:             "R-review-mark-carries-evidence",
	Topic:          "attention",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Without evidence a review mark is indistinguishable from an administrative date backfill. The gate proves only that a non-blank evidence string exists, not that the review was truthful; substance is judged by the resolver (R-review-mark-requires-substantive-review). It constrains proposals only: existing nodes with empty evidence remain valid.",
	Assumptions:    nil,
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-review-mark-requires-substantive-review"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestApply_ReviewMark_WithoutEvidenceFails", "TestApply_ReviewMark_WhitespaceEvidenceFails"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-13",
	SettledAt:      "2026-07-13",
	SourceRefs:     nil,
	DeclOrder:      0,
	ImplementedBy:  []string{"internal/rules/requirement.go:Attestation.IsGiven"},
})

var _ = Requirements.MustRegister("R-review-mark-requires-substantive-review", ontology.Requirement{
	ID:    "R-review-mark-requires-substantive-review",
	Topic: "attention",
	ClaimTexts: ontology.LocalizedText{
		"en": "A SETTLED requirement's last_reviewed_at shall be updated only after its claim/why/evidence/source_refs have actually been read and checked against current code/graph reality; a blanket date backfill with no substantive check is not a review and must not set last_reviewed_at.",
		"ru": "last_reviewed_at утверждённого требования обновляется только после того, как его claim, why, evidence и source_refs действительно прочитаны и сверены с текущим кодом и графом. Массовая простановка дат без такой сверки — не просмотр и last_reviewed_at не меняет.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A date set without reading the content makes hotam due report stale requirements as fresh, which defeats the purpose of a freshness field. No check can verify that text was actually read and understood, so the resolver upholds this by reviewing what the evidence says.",
	Assumptions:    nil,
	Relations:      nil,
	Enforcement:    "PROSE",
	EnforcedBy:     nil,
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-07-12",
	SettledAt:      "2026-07-12",
	SourceRefs:     nil,
	DeclOrder:      0,
})

var _ = Requirements.MustRegister("R-revisit-markers-evaluated", ontology.Requirement{
	ID:    "R-revisit-markers-evaluated",
	Topic: "conflict",
	ClaimTexts: ontology.LocalizedText{
		"en": "The what-now harness shall surface a CLI-only action for each DECIDED conflict whose revisit_marker has never been evaluated or was last evaluated more than the staleness delta of SETTLED atoms ago.",
		"ru": "what-now показывает отдельное действие (только в CLI) для каждого решённого конфликта, revisit_marker которого ни разу не оценивали или оценивали так давно, что с тех пор прибавилось больше допустимого числа утверждённых атомов.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A revisit marker names the condition for reopening a decision; if nobody looks at it again, the decision silently ossifies although the condition may already hold. Evaluating a marker is an observation; reopening is a separate proposal by the resolver. Not implemented: the marker is stored, but evaluations are not tracked or surfaced.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/diagnose/signal.go", "internal/proposal/mutate.go"},
	DeclOrder:      239,
	BlockedOn:      "blocked on the mark_revisit_evaluated tool (Planned) + the what-now signal",
})

var _ = Requirements.MustRegister("R-tension-audit-presents-only", ontology.Requirement{
	ID:    "R-tension-audit-presents-only",
	Topic: "conflict",
	ClaimTexts: ontology.LocalizedText{
		"en": "Building the tension shortlist shall not modify the graph it reads; every surfaced pair is a suspect for review, never a decided conflict.",
		"ru": "Составление списка возможных напряжений не меняет граф, который читает; каждая показанная пара — подозрение для просмотра, а не решённый конфликт.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Seeing a candidate is not deciding it: a tool that wrote Conflict nodes would decide that a tension exists (R-ai-presents-not-decides). The sweep is advisory, never blocks and leaves drafting a ProposedConflict to the resolver.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "depends_on", Target: "R-tension-audit-shortlist-tool"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestInspect_PresentsOnly_NeverMutatesGraph"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/diagnose/inspect.go", "cmd/hotam/inspect.go"},
	DeclOrder:      237,
})

var _ = Requirements.MustRegister("R-tension-audit-shortlist-tool", ontology.Requirement{
	ID:    "R-tension-audit-shortlist-tool",
	Topic: "conflict",
	ClaimTexts: ontology.LocalizedText{
		"en": "A tool shall emit a deterministic, LLM-free shortlist of SETTLED requirement pairs that might hide an unmediated tension.",
		"ru": "Инструмент выдаёт детерминированный, без участия языковой модели, короткий список пар утверждённых требований, за которыми может скрываться неразрешённое напряжение.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The framework holds tensions but does not find them by itself; a sweep of the whole settled graph provides that first act of sight. It is deterministic and never gates. Lexical overlap ignores words common across the domain's SETTLED claims to cut noise, so a real tension sharing only such words can be missed; that tradeoff is accepted because the tool's purpose is surfacing new candidates.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestInspect_DeterministicShortlist"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/diagnose/inspect.go", "internal/diagnose/inspect_test.go", "cmd/hotam/inspect.go"},
	DeclOrder:      236,
})

var _ = Requirements.MustRegister("R-tension-audit-staleness-visible", ontology.Requirement{
	ID:    "R-tension-audit-staleness-visible",
	Topic: "conflict",
	ClaimTexts: ontology.LocalizedText{
		"en": "The what-now harness shall surface a CLI-only action on the 'generative-audit' meter when the tension audit has never run or the live SETTLED graph has grown by more than GENERATIVE_AUDIT_STALE_DELTA atoms since the last recorded sweep.",
		"ru": "what-now показывает действие (только в CLI) по счётчику 'generative-audit', когда аудит напряжений ни разу не запускался или число утверждённых требований выросло после последнего записанного прохода больше чем на GENERATIVE_AUDIT_STALE_DELTA.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The sweep lapses if left to memory as the graph grows. The signal reads the filesystem, so it stays in the CLI and out of diagnose(g), which must remain deterministic for generated docs. Not implemented yet.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "depends_on", Target: "R-tension-audit-shortlist-tool"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      238,
	BlockedOn:      "blocked on the audit_tensions tool (Planned) + the what-now staleness signal",
})
