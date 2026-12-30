// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Land and Gate (tiered commit gate, land protocol).
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-commit-boundary-checkable", ontology.Requirement{
	ID:    "R-commit-boundary-checkable",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "A gate-status command shall answer, from a runtime land-log, whether a full T2 verification has landed at-or-after the most recent T1-gated land, exiting 0 (boundary satisfied) or 1 (boundary not satisfied, printing the unverified T1-gated targets) -- this is the mechanically checkable SLICE of R-tiered-gate-not-a-commit-gate's claim; it does not itself verify that a resolver runs it, nor detect an imminent commit, nor replace R-tiered-gate-not-a-commit-gate's human-invoked procedural discipline.",
		"ru": "Команда состояния проверок отвечает по журналу land, прошла ли полная проверка T2 не раньше последней записи, проверенной только по T1: код выхода 0 — граница соблюдена, 1 — не соблюдена, с перечнем целей T1 без полной проверки. Это проверяемая ЧАСТЬ требования R-tiered-gate-not-a-commit-gate: команда не проверяет, что её запустили, не замечает предстоящий коммит и не заменяет дисциплину, которую R-tiered-gate-not-a-commit-gate возлагает на человека.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "No check can force a human to run the full suite before committing, but whether a covering full run was logged can be answered after the fact. It is a separate atom so that R-tiered-gate-not-a-commit-gate is not claimed as machine-verified. Not implemented: the gate-status command and the land-log do not exist.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-tiered-gate-not-a-commit-gate"}, {Kind: "refines", Target: "R-land-tier-trace"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/methodology/tools_data.go"},
	DeclOrder:      213,
	BlockedOn:      "blocked on the gate_status tool (Planned) + the land-log it reads (absent)",
})

var _ = Requirements.MustRegister("R-gate-cohort-explicit-denominator", ontology.Requirement{
	ID:    "R-gate-cohort-explicit-denominator",
	Topic: "stage",
	ClaimTexts: ontology.LocalizedText{
		"en": "When a domain declares gate_cohort, a gate_signoff_count assert MUST count a cohort requirement that was never assessed at the stage as not passed, and MUST refuse to add up signoffs of different pipeline runs unless it names the run.",
		"ru": "Когда домен объявил gate_cohort, проверка gate_signoff_count считает требование этой группы, которое на этапе ни разу не оценивали, непройденным и отказывается складывать подтверждения разных прогонов, если не назван прогон.",
	},
	Owner:          "framework-author",
	Status:         "DRAFT",
	Why:            "A requirement that was never assessed at a stage has no signoff record, so it is neither signed nor deferred and 'all passed' can be true while it was skipped. The cohort is declared explicitly because counting every requirement would include rejected ones and meta-requirements that never pass through the pipeline. Without gate_cohort the denominator stays signed plus deferred, so a never-assessed requirement remains invisible. Mixing pipeline runs silently would conflate distinct executions.",
	Assumptions:    nil,
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-orientation-faq-answerable"}},
	Enforcement:    "PROSE",
	EnforcedBy:     nil,
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-23",
	SettledAt:      "",
	SourceRefs:     []string{"internal/loader/gate_cohort.go", "internal/loader/orientation_faq.go", "internal/graphfacts/facts.go", "internal/invariants/orientation_faq_assert.go"},
	DeclOrder:      0,
	ImplementedBy:  []string{"internal/graphfacts/facts.go:CohortCount", "internal/invariants/orientation_faq_assert.go:evalOrientationAssert"},
	VerifiedBy:     []string{"internal/invariants/orientation_faq_assert_test.go:TestCheckOrientationFAQAnswered_GateCohort_NeverEvaluatedMemberFailsAll"},
})

var _ = Requirements.MustRegister("R-gate-signoff-single-carrier", ontology.Requirement{
	ID:            "R-gate-signoff-single-carrier",
	Topic:         "stage",
	Why:           "When gate passage is recorded as prose in History entries, manifest goals and Process why-texts, the copies drift apart. So each passage is recorded only as a gate_signoffs entry on the requirement, and this rule keeps the entries of one run in order. A stage once signed in the run counts as passed, even if a later entry puts it off. The order is checked only for a domain that declares gate_stage_order; hotam-spec-self declares none and carries no gate_signoffs.",
	EnforcedBy:    []string{"check_gate_signoff_monotonic"},
	CreatedAt:     "2026-07-21",
	SettledAt:     "2026-07-21",
	SourceRefs:    []string{"internal/ontology/gate_signoff.go", "internal/loader/gate_stage_order.go", "internal/invariants/gate_signoff_checks.go", "internal/proposal/types.go", "internal/proposal/history.go"},
	ImplementedBy: []string{"internal/rules/stage.go:Step.IsInOrder"},
})

var _ = Requirements.MustRegister("R-deferred-gate-names-its-reason", ontology.Requirement{
	ID:            "R-deferred-gate-names-its-reason",
	Topic:         "stage",
	Why:           "A deferral without a reason cannot be reopened when the reason goes away.",
	Relations:     []ontology.Relation{{Kind: "refines", Target: "R-gate-signoff-single-carrier"}},
	EnforcedBy:    []string{"check_gate_signoff_deferred_reason_present"},
	CreatedAt:     "2026-12-25",
	SettledAt:     "2026-12-25",
	SourceRefs:    []string{"docs/reviews/2026-12-25-framework-review.md"},
	ImplementedBy: []string{"internal/rules/stage.go:Postponement.HasReason"},
})

var _ = Requirements.MustRegister("R-signed-gate-names-its-signer", ontology.Requirement{
	ID:            "R-signed-gate-names-its-signer",
	Topic:         "stage",
	Why:           "A signature nobody can be asked about is not a decision.",
	Relations:     []ontology.Relation{{Kind: "refines", Target: "R-gate-signoff-single-carrier"}},
	EnforcedBy:    []string{"check_gate_signoff_signed_has_provenance"},
	CreatedAt:     "2026-12-25",
	SettledAt:     "2026-12-25",
	SourceRefs:    []string{"docs/reviews/2026-12-25-framework-review.md"},
	ImplementedBy: []string{"internal/rules/stage.go:Passage.NamesSigner"},
})

var _ = Requirements.MustRegister("R-land-gate-tier-selector", ontology.Requirement{
	ID:    "R-land-gate-tier-selector",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "hotam gate (internal/gate.SelectTier1), when invoked for a target anchor, shall resolve the T1 targeted-enforcer subset from the target's enforced_by tuple (union of resolved check_*/Test* names) instead of requiring the full test suite for that lookup.",
		"ru": "hotam gate (internal/gate.SelectTier1) для заданного якоря выбирает набор T1 — целевые проверки из enforced_by этой цели (объединение найденных имён check_* и Test*) — и не требует для этого полного набора тестов.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Resolving a target's enforcers lets a change be verified by the tests that guard it rather than the whole suite. This covers only the standalone `hotam gate <anchor>` command: hotam land does not call the selector (see R-t1-selector-as-land-default).",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-verify-closure-per-action"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestSelectTier1_CheckNameResolves", "TestSelectTier1_TestFuncNameResolves", "TestSelectTier1_MultipleChecksUnion"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/gate/gate.go", "cmd/hotam/gate_cmd.go"},
	DeclOrder:      206,
})

var _ = Requirements.MustRegister("R-land-gate-tier-selector-fails-closed", ontology.Requirement{
	ID:            "R-land-gate-tier-selector-fails-closed",
	Topic:         "change",
	Why:           "A selector that guesses would silently skip verification, so any uncertainty must fall back to the full suite. This covers only what the selector itself decides: it has no special treatment for rejections or new nodes, so a rejection of an existing target resolves through that target's enforced_by.",
	Relations:     []ontology.Relation{{Kind: "refines", Target: "R-land-gate-tier-selector"}},
	EnforcedBy:    []string{"TestSelectTier1_FailClosed_TargetNotFound", "TestSelectTier1_FailClosed_EmptyEnforcedBy", "TestSelectTier1_FailClosed_ConflictTarget", "TestSelectTier1_FailClosed_PythonTestPathUnresolved", "TestSelectTier1_FailClosed_BareTestFuncUnresolved", "TestSelectTier1_FailClosed_PartiallyUnresolved", "TestSelectTier1_FailClosed_CheckWithNoTestCoverage"},
	CreatedAt:     "2026-07-02",
	SettledAt:     "2026-07-12",
	SourceRefs:    []string{"internal/gate/gate.go", "cmd/hotam/gate_cmd.go"},
	ImplementedBy: []string{"internal/rules/selection.go:Selection.IsConfident"},
})

var _ = Requirements.MustRegister("R-land-is-transactional", ontology.Requirement{
	ID:    "R-land-is-transactional",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "hotam land shall leave a domain's graph.json and generated docs mutually consistent even when a later stage (doc regeneration or the post-regen violations check) fails after the proposal apply stage already wrote a new graph.json — a failure rolls back to the pre-land state rather than leaving the graph and docs divergent.",
		"ru": "hotam land оставляет graph.json домена и созданные документы согласованными, даже если более поздний шаг (пересоздание документов или проверка нарушений после него) сорвался, когда новый graph.json уже записан: сбой возвращает состояние до land, а не оставляет граф и документы разошедшимися.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "If apply writes a new graph.json and a later step fails, the new graph sits next to stale docs, the very drift that land exists to prevent. The rollback restores the saved bytes instead of rendering again, so it also works when the code can no longer render the previous state.",
	Assumptions:    nil,
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-active-loop-apply-tool"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestCmdLand_GenSpecFailure_RollsBackGraphJSON", "TestRollbackLand_RestoresFilesAndRegeneratesDocs", "TestCmdLand_SuccessPathDoesNotRollBack"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-13",
	SettledAt:      "2026-07-13",
	SourceRefs:     nil,
	DeclOrder:      0,
	ImplementedBy:  []string{"cmd/hotam/land.go:landProposalValue", "cmd/hotam/write_tx.go:writeSnapshot.restore"},
	VerifiedBy:     []string{"cmd/hotam/land_test.go:TestCmdLand_GenSpecFailure_RollsBackGraphJSON"},
})

var _ = Requirements.MustRegister("R-land-tier-trace", ontology.Requirement{
	ID:    "R-land-tier-trace",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every applied proposal that reaches the LAND verify step shall append its verification tier (T1 targeted or T2 full-suite), selected test node-ids (or the literal 'full'), and verify/closure outcome to a runtime land-log, written AFTER the verify step so the record states what actually ran.",
		"ru": "Каждое применённое предложение, дошедшее до шага проверки LAND, дописывает в журнал land уровень проверки (T1 — целевая, T2 — полный набор), выбранные тесты (или слово 'full') и итог проверки и закрытия; запись делается ПОСЛЕ проверки, поэтому она говорит о том, что действительно выполнялось.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Recording the tier after verification answers later what was actually verified, not what was planned. Not implemented: no command writes a land-log.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-land-gate-tier-selector"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/methodology/tools_data.go"},
	DeclOrder:      212,
	BlockedOn:      "blocked on the .runtime/land-log.jsonl writer (absent) + the gate_status tool (Planned)",
})

var _ = Requirements.MustRegister("R-land-tier-trace-best-effort", ontology.Requirement{
	ID:    "R-land-tier-trace-best-effort",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "A broken or unwritable runtime land-log location shall never fail an otherwise-green apply; the write is best-effort and only warns.",
		"ru": "Испорченный или недоступный для записи журнал land никогда не срывает применение, у которого всё остальное успешно: запись делается по возможности и только предупреждает.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The trace is diagnostic, so a filesystem problem while writing it must never turn a successful apply into a failure. Not implemented: no command writes a land-log.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-land-tier-trace"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      234,
	BlockedOn:      "blocked on the .runtime/land-log.jsonl writer (absent)",
})

var _ = Requirements.MustRegister("R-land-tier-trace-skips-dry-run", ontology.Requirement{
	ID:    "R-land-tier-trace-skips-dry-run",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "A dry-run proposal shall never write a runtime land-log record.",
		"ru": "Пробный запуск предложения никогда не пишет в журнал land.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A dry run never reaches verification, so a log entry would falsely claim that a tier ran. Not implemented: no command writes a land-log.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-land-tier-trace"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      233,
	BlockedOn:      "blocked on the .runtime/land-log.jsonl writer (absent)",
})

var _ = Requirements.MustRegister("R-t1-selector-as-land-default", ontology.Requirement{
	ID:    "R-t1-selector-as-land-default",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "hotam land shall, by default, invoke internal/gate.SelectTier1 for its target anchor and run only the resolved T1 enforcer subset (falling back to the full suite on any selector uncertainty, per R-land-gate-tier-selector-fails-closed's contract) instead of relying solely on all-violations, so each proposal apply pays only the verification cost its own enforced_by tuple demands.",
		"ru": "hotam land по умолчанию вызывает internal/gate.SelectTier1 для своего якоря и запускает только найденный набор проверок T1, а при любом сомнении в выборе — полный набор (по правилу R-land-gate-tier-selector-fails-closed); он не полагается на одни all-violations. Так каждое применение оплачивает лишь ту проверку, которой требует его собственный enforced_by.",
	},
	Owner:          "framework-author",
	Status:         "DRAFT",
	Why:            "Most proposals touch one node whose enforced_by already names its enforcers, so paying for the full suite on each apply is avoidable. Open questions for the resolver: whether the 'full suite' fallback means go test ./... or only all-violations, and whether a per-land go test subprocess is really faster than the current path (needs benchmarking). Not implemented; land runs apply, gen-spec and all-violations without the selector.",
	Assumptions:    nil,
	Relations:      nil,
	Enforcement:    "PROSE",
	EnforcedBy:     nil,
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-12",
	SettledAt:      "",
	SourceRefs:     nil,
	DeclOrder:      0,
})

var _ = Requirements.MustRegister("R-tiered-gate-not-a-commit-gate", ontology.Requirement{
	ID:    "R-tiered-gate-not-a-commit-gate",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "The full go test ./... suite shall remain the mandatory verification gate before a change is merged, and CI runs it on the pull request; a full local run is not required -- the T1 targeted-enforcer tier (hotam gate / internal/gate.SelectTier1) is a standalone advisory selection tool, never a substitute for the full-suite run CI performs.",
		"ru": "Полный набор go test ./... остаётся обязательной проверкой перед вливанием изменения, и CI запускает его для pull request; полный локальный прогон не требуется. Уровень T1 с целевыми проверками (hotam gate / internal/gate.SelectTier1) — самостоятельный вспомогательный инструмент выбора и никогда не заменяет полный прогон в CI.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A targeted pass on one proposal does not prove it did not break something an earlier proposal touched, so the whole suite must pass before merge. When each tier is run is human procedure that no check can verify. One CI run on the pull request is enough because the owner keeps builds and tests off the working machine (decided 2026-12-25).",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-verify-closure-per-action"}},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"cmd/hotam/land.go", "cmd/hotam/gate_cmd.go", "internal/gate"},
	DeclOrder:      208,
})

var _ = Requirements.MustRegister("R-write-carries-debt-it-did-not-introduce", ontology.Requirement{
	ID:    "R-write-carries-debt-it-did-not-introduce",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "hotam land, hotam sync-domain and hotam sync-self shall roll back a write only when the regenerated domain shows an invariant violation that the graph did not show before the write; a violation the domain already had is carried over and listed in the write's output, so a write never has to clear unrelated debt first and never adds to it.",
		"ru": "hotam land, hotam sync-domain и hotam sync-self откатывают запись только тогда, когда в пересозданном домене появилось нарушение, которого до записи граф не показывал. Прежнее нарушение переносится и перечисляется в выводе. Поэтому запись не обязана сначала закрыть посторонний долг и никогда его не увеличивает.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Refusing any violation after a write rolls back valid work because of unrelated debt, for example linking atoms for some clauses while another clause is still open. So the result is compared with the pre-write baseline by check, node and message: a new breakage under an old key counts as new, a partly repaired list does not. Stale generated files still fail the write.",
	Assumptions:    nil,
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-land-is-transactional"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     nil,
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-12-15",
	SettledAt:      "2026-12-15",
	SourceRefs:     []string{"docs/PLAN-analyst-atoms.md", "cmd/hotam/land.go", "cmd/hotam/sync_domain.go", "cmd/hotam/sync_self.go", "internal/proposal/apply.go"},
	ImplementedBy:  []string{"cmd/hotam/carried_violations.go:splitCarried"},
	VerifiedBy:     []string{"cmd/hotam/carried_violations_test.go:TestSplitCarried", "cmd/hotam/carried_violations_test.go:TestCmdLand_CarriesDebtItDidNotIntroduce"},
	DeclOrder:      0,
})

var _ = Requirements.MustRegister("R-deferred-gate-names-a-real-conflict", ontology.Requirement{
	ID:            "R-deferred-gate-names-a-real-conflict",
	Topic:         "stage",
	Why:           "A reference to a missing conflict looks resolved and leads nowhere. Any word that starts with C- and has a digit counts as a reference, so a mistyped id is caught too.",
	Relations:     []ontology.Relation{{Kind: "refines", Target: "R-gate-signoff-single-carrier"}},
	EnforcedBy:    []string{"check_gate_signoff_deferred_conflict_resolves"},
	CreatedAt:     "2026-12-28",
	SettledAt:     "2026-12-28",
	ImplementedBy: []string{"internal/rules/stage.go:Postponement.NamesRealConflict"},
})

var _ = Requirements.MustRegister("R-signed-gate-keeps-the-words", ontology.Requirement{
	ID:            "R-signed-gate-keeps-the-words",
	Topic:         "stage",
	Why:           "The words show what was actually approved.",
	Relations:     []ontology.Relation{{Kind: "refines", Target: "R-gate-signoff-single-carrier"}},
	EnforcedBy:    []string{"check_gate_signoff_signed_has_provenance"},
	CreatedAt:     "2026-12-28",
	SettledAt:     "2026-12-28",
	ImplementedBy: []string{"internal/rules/stage.go:Passage.KeepsWords"},
})

var _ = Requirements.MustRegister("R-signed-gate-carries-evidence", ontology.Requirement{
	ID:            "R-signed-gate-carries-evidence",
	Topic:         "stage",
	Why:           "Evidence lets a later reader check why the stage was passed.",
	Relations:     []ontology.Relation{{Kind: "refines", Target: "R-gate-signoff-single-carrier"}},
	EnforcedBy:    []string{"check_gate_signoff_signed_has_provenance"},
	CreatedAt:     "2026-12-28",
	SettledAt:     "2026-12-28",
	ImplementedBy: []string{"internal/rules/stage.go:Passage.CarriesEvidence"},
})

var _ = Requirements.MustRegister("R-signed-gate-signer-is-known", ontology.Requirement{
	ID:            "R-signed-gate-signer-is-known",
	Topic:         "stage",
	Why:           "A name the graph does not know cannot be traced to an accountable person.",
	Relations:     []ontology.Relation{{Kind: "refines", Target: "R-gate-signoff-single-carrier"}},
	EnforcedBy:    []string{"check_gate_signoff_decided_by_is_known_stakeholder"},
	CreatedAt:     "2026-12-28",
	SettledAt:     "2026-12-28",
	ImplementedBy: []string{"internal/rules/stage.go:Passage.IsByStakeholder"},
})

var _ = Requirements.MustRegister("R-write-needs-a-verdict", ontology.Requirement{
	ID:    "R-write-needs-a-verdict",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "hotam apply-proposal, hotam land, hotam sync-domain and hotam sync-self shall keep a change of the graph only when the checks reached a verdict both before and after it; checks without a verdict are never taken for old debt.",
		"ru": "hotam apply-proposal, hotam land, hotam sync-domain и hotam sync-self сохраняют изменение графа, только если проверки дали заключение и до него, и после. Проверки без заключения никогда не считаются старым долгом.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A write is judged by the difference between two lists of violations. Checks that reached no verdict give the same one line before and after, the difference is empty, and an unchecked graph would be written as a sound one. One test that writes into its own module is enough for that.",
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-land-is-transactional"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestProposalWithoutAVerdictIsNotWritten", "TestProposalOverUnreadableCodeIsNotWritten", "TestSyncWithoutAVerdictIsRefused", "TestSyncWithoutAVerdictAfterwardsIsRolledBack", "TestLandWithoutAVerdictAfterwardsIsRolledBack"},
	Enforceability: "ENFORCEABLE",
	CreatedAt:      "2026-12-30",
	SettledAt:      "2026-12-30",
	SourceRefs:     []string{"docs/reviews/2026-12-30-round-11.md", "internal/proposal/apply.go", "cmd/hotam/sync_common.go", "cmd/hotam/land.go"},
	ImplementedBy:  []string{"internal/invariants/baseline.go:NewBaseline"},
	VerifiedBy:     []string{"internal/invariants/baseline_test.go:TestNoVerdictIsNotOldDebt"},
})
