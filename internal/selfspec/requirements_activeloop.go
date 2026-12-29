// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Active Loop (State-Diagnosis-Action closed loop).
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-active-loop-apply-tool", ontology.Requirement{
	ID:    "R-active-loop-apply-tool",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "`hotam apply-proposal` shall apply an approved Proposed* JSON proposal to the domain's graph.json through internal/proposal.Apply.",
		"ru": "`hotam apply-proposal` применяет одобренное JSON-предложение Proposed* к graph.json домена через internal/proposal.Apply.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "An approved change reaches the graph only if a tool applies it: graph.json is plain data, so applying a proposal is a mechanical JSON write, never a hand-edit.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-active-loop-playbooks"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestApply_Requirement_UpdateAppendsHistory", "TestCmdApplyProposal_Batch"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"cmd/hotam/apply_proposal.go", "cmd/hotam/land.go", "internal/proposal/apply.go"},
	DeclOrder:      20,
	ImplementedBy:  []string{"cmd/hotam/apply_proposal.go:cmdApplyProposal"},
	VerifiedBy:     []string{"cmd/hotam/batch_test.go:TestCmdApplyProposal_Batch"},
})

var _ = Requirements.MustRegister("R-sync-writes-what-was-shown", ontology.Requirement{
	ID:    "R-sync-writes-what-was-shown",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "`hotam sync-domain` and `hotam sync-self` write requirements from the code to the graph in two steps: the first shows the change and its hash and writes nothing, the second writes only when it is given the hash of the change as it is now.",
		"ru": "`hotam sync-domain` и `hotam sync-self` переносят требования из кода в граф в два шага: первый показывает изменение и его хэш и ничего не записывает, второй записывает, только если ему дали хэш изменения в его нынешнем виде.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The person who approves a change must have seen that very change: code edited between the look and the approval would otherwise land unseen.",
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-ai-presents-not-decides"}},
	Enforcement:    "ENFORCED",
	Enforceability: "ENFORCEABLE",
	CreatedAt:      "2026-12-29",
	SettledAt:      "2026-12-29",
	ImplementedBy:  []string{"cmd/hotam/sync_common.go:computeSyncDiffHash", "cmd/hotam/sync_domain.go:syncDomain", "cmd/hotam/sync_self.go:syncSelf"},
	VerifiedBy:     []string{"cmd/hotam/sync_both_ways_test.go:TestSync_WritesOnlyWhatWasShown"},
})

var _ = Requirements.MustRegister("R-upgrade-keeps-authored-code", ontology.Requirement{
	ID:    "R-upgrade-keeps-authored-code",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "`hotam upgrade` replaces the engine's copies in a project -- the recorder, the ontology mirror and a registrydump that carries the engine's banner -- with the current ones, edits by hand included; it keeps every other Go file under spec/, and a registrydump without the banner, which it names. A second upgrade with the same engine and code changes nothing.",
		"ru": "`hotam upgrade` заменяет в проекте копии файлов движка — рекордер, зеркало онтологии и registrydump с пометкой движка — текущими, в том числе исправленные вручную. Остальные Go-файлы в spec/ он сохраняет, как и registrydump без пометки, который называет. Повторное обновление с тем же движком и кодом ничего не меняет.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A project follows the engine only if upgrading is safe to repeat and never touches the author's own model. The copies are marked do-not-edit and must equal the engine's, so an edit there is not kept; removing the banner from registrydump is how an author takes that file over.",
	Enforcement:    "ENFORCED",
	Enforceability: "ENFORCEABLE",
	CreatedAt:      "2026-12-29",
	SettledAt:      "2026-12-29",
	ImplementedBy:  []string{"cmd/hotam/upgrade.go:runUpgradeSteps"},
	VerifiedBy:     []string{"cmd/hotam/upgrade_test.go:TestUpgrade_RefreshesEngineCopiesAndKeepsAuthoredCode"},
})

var _ = Requirements.MustRegister("R-active-loop-playbook-doc", ontology.Requirement{
	ID:    "R-active-loop-playbook-doc",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "At least one band-specific playbook shall exist under docs/playbooks/ describing the agent's role for that band.",
		"ru": "В docs/playbooks/ есть хотя бы одна инструкция для отдельной полосы приоритета, где описана роль агента в этой полосе.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "A written playbook lets any operator work a priority band the same way instead of inventing the steps each time. The first one is docs/playbooks/P4-OPEN-ITEM.md.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-active-loop-playbooks"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestActiveLoopPlaybook_AtLeastOneBandPlaybook"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      21,
})

var _ = Requirements.MustRegister("R-active-loop-playbooks", ontology.Requirement{
	ID:             "R-active-loop-playbooks",
	Claim:          "Each what_now priority band shall have a documented agent PLAYBOOK plus a tools/apply_proposal.py that mechanically applies a resolver-approved JSON proposal to spec/content/.",
	Owner:          "ai-agent",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-active-loop-protocol + R-active-loop-apply-tool + R-active-loop-playbook-doc per atomicity discipline (R-requirement-claim-is-atomic). The original claim mixed three concerns: data-model, tool, documentation.",
	Assumptions:    []string{"A-stakeholders-care", "A-text-grounded-in-models"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      18,
})

var _ = Requirements.MustRegister("R-active-loop-protocol", ontology.Requirement{
	ID:    "R-active-loop-protocol",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "A set of Proposed* struct kinds (ProposedRequirement, ProposedConflictTransition, ProposedRejection, ProposedConflict, ProposedAssumptionTransition, et al.) shall exist in `internal/proposal` as the typed protocol for resolver-approved operator changes, decoded strictly (snake_case json tags, unknown fields rejected).",
		"ru": "В `internal/proposal` есть набор структур Proposed* (ProposedRequirement, ProposedConflictTransition, ProposedRejection, ProposedConflict, ProposedAssumptionTransition и другие) — типизированный протокол изменений, которые оператор предлагает, а resolver одобряет. Они разбираются строго: json-теги snake_case, неизвестные поля отвергаются.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "`internal/proposal/types.go` defines the Proposed* structs (12 kinds today: Requirement, ConflictTransition, Rejection, Conflict, OperatorBudget, Axis, Stakeholder, Assumption, AssumptionTransition, ConflictMemberUpdate, EntityType, ReviewMark). Each struct carries its own validate() (validate.go) and mutate() (mutate.go) that apply it to the graph; the original three-kind protocol grew as the graph gained first-class types.",
	Assumptions:    []string{"A-stakeholders-care", "A-text-grounded-in-models"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-active-loop-playbooks"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestParseProposal_UnknownFieldRejected", "TestParseProposal_CamelCaseOldFormatRejected"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/proposal/types.go", "internal/proposal/mutate.go", "internal/proposal/validate.go"},
	DeclOrder:      19,
})

var _ = Requirements.MustRegister("R-crystallize-before-split", ontology.Requirement{
	ID:    "R-crystallize-before-split",
	Topic: "operator",
	ClaimTexts: ontology.LocalizedText{
		"en": "On overload, an operator shall crystallize first, re-measure, and delegate (split) only if still over budget.",
		"ru": "При перегрузке оператор сначала кристаллизует, затем измеряет заново и передаёт часть работы, только если бюджет всё ещё превышен.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "Splitting is for irreducible size, crystallizing is for knowledge not yet offloaded: splitting first fragments knowledge that could have been freed in place, so delegation is the lever of last resort.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/proposal/apply.go", "internal/diagnose/finding.go", "internal/generator/constitution.go"},
	DeclOrder:      53,
})

var _ = Requirements.MustRegister("R-crystallize-knowledge-to-code", ontology.Requirement{
	ID:    "R-crystallize-knowledge-to-code",
	Topic: "principles",
	ClaimTexts: ontology.LocalizedText{
		"en": "An operator shall continuously crystallize working knowledge into requirement-code (the substrate) as the offload instrument, since crystallized knowledge does not count against context.",
		"ru": "Оператор постоянно кристаллизует рабочее знание в код требований (субстрат): это его способ разгрузки, потому что кристаллизованное знание не занимает контекст.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "Crystallized knowledge leaves working context, and the apply, regenerate, verify pipeline makes it auditable: docs cannot drift and the change is re-verified. What to crystallize stays the resolver's call, and the pipeline does not check that an applied proposal removed the diagnosis that triggered it.",
	Assumptions:    []string{"A-compaction-loses-working"},
	Relations:      []ontology.Relation{},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/proposal/apply.go", "cmd/hotam/land.go", "internal/methodology/tools_data.go"},
	DeclOrder:      49,
})

var _ = Requirements.MustRegister("R-post-compact-regen-from-substrate", ontology.Requirement{
	ID:             "R-post-compact-regen-from-substrate",
	Claim:          "A PostCompact hook shall run `hotam gen-spec` after every auto-compact so the post-compact prompt reload reads fresh substrate-derived CLAUDE.md, not the stale pre-compact version.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES by R-claude-md-current: the committed crystal stays byte-identical to a fresh render (check_domain_claude_md_current, and the CI gen-spec-idempotency job). The host re-reads CLAUDE.md from disk when it compacts, so a compacted session does not keep the pre-compact crystal. Decided 2026-12-15 under delegation DG-6 (delegations/DG-6.md). The crystal can be stale only between an edit and its regen, and in that window an automatic gen-spec does harm: it rewrites generated files while a test run or check-gen holds the tree, builds an engine that may be half-edited, and changes generated files the operator did not ask to regenerate. After an edit the session regenerates by hand, as the LAND step prescribes (gen-spec after every change), once no test run or check-gen holds the tree. — (was: Not yet implemented: the Go CLI (cmd/hotam) is a pure command-line tool with no host-hook / PostCompact integration, so there is no mechanism that automatically runs gen-spec after an auto-compact event. Auto-compact rewrites session context but does not re-read CLAUDE.md unless triggered. Without this hook, the operator post-compact runs on summary + stale CLAUDE.md. The equivalent would invoke `hotam gen-spec` from a host-side hook, but no such hook is wired. (Historical Python mechanism: a PostCompact hook in .claude/settings.local.json ran gen_spec.py.) PROSE (not ENFORCED): no enforcer exists. settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84.)",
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
	DeclOrder:      184,
})

var _ = Requirements.MustRegister("R-verify-closure-per-action", ontology.Requirement{
	ID:    "R-verify-closure-per-action",
	Topic: "change",
	ClaimTexts: ontology.LocalizedText{
		"en": "Once an applied proposal resolves a diagnosed condition, a fresh diagnosis of the same graph shall no longer report it.",
		"ru": "Когда применённое предложение устраняет найденное диагностикой состояние, новая диагностика того же графа больше о нём не сообщает.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "Without per-action closure an apply can land green while the same diagnosis comes back, and the loop spins without advancing. No command compares the diagnosis before and after a write: the operator re-runs `hotam what-now`, and the test proves only that this re-run is meaningful.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestApply_ThenDiagnose_ClosesTriggeringAction"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/diagnose/finding.go", "cmd/hotam/land.go"},
	DeclOrder:      50,
	ImplementedBy:  []string{"internal/diagnose/signal.go:DiagnoseSignals"},
	VerifiedBy:     []string{"internal/proposal/closure_test.go:TestApply_ThenDiagnose_ClosesTriggeringAction"},
})
