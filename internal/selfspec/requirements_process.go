// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Process and Pipeline (staged behavior, gate passage).
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-dependency-drives-parallel", ontology.Requirement{
	ID:    "R-dependency-drives-parallel",
	Topic: "requirement",
	ClaimTexts: ontology.LocalizedText{
		"en": "Independent sub-graphs in the dependency network may be delegated to parallel sub-operators.",
		"ru": "Независимые части сети зависимостей можно передать параллельным подоператорам.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Independent components can run concurrently without coordination overhead. No check proves this: the only test covers a helper that no command calls.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-dependency-graph-parallelism"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	BlockedOn:      "blocked on a command that plans delegation from ontology.IndependentSubgraphs; nothing calls it yet",
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      139,
})

var _ = Requirements.MustRegister("R-dependency-drives-sequential", ontology.Requirement{
	ID:    "R-dependency-drives-sequential",
	Topic: "requirement",
	ClaimTexts: ontology.LocalizedText{
		"en": "Dependency chains in the network shall be processed sequentially.",
		"ru": "Цепочки зависимостей в сети обрабатываются последовательно.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Coupled requirements need ordering to avoid stale inputs. No check proves this: the only test covers a helper that no command calls.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-dependency-graph-parallelism"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	BlockedOn:      "blocked on a command that orders work by ontology.DependencyChains; nothing calls it yet",
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      140,
})

var _ = Requirements.MustRegister("R-dependency-graph-parallelism", ontology.Requirement{
	ID:             "R-dependency-graph-parallelism",
	Claim:          "The system shall track the dependency network between requirements/operators/entities (building on Requirement.relations depends_on/supports/refines) so that independent sub-graphs may be delegated to PARALLEL sub-operators while dependency chains are processed SEQUENTIALLY.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES split into R-dependency-tracked + R-dependency-drives-parallel + R-dependency-drives-sequential (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-dependency-tracked + R-dependency-drives-parallel + R-dependency-drives-sequential (wave 2, decided by framework-author 2026-06-30) — (was: SETTLED (P8): Requirement.relations (depends_on/supports/refines) is the live dependency network; the U‖/A‖/B‖ parallel commits demonstrate the principle operationally — independent sub-graphs ran in parallel, dependency chains ran sequentially. Parallel-vs-sequential is decided by the dependency topology (independent components vs chains), not guessed; this makes delegation sound. Implementation: hotam_spec.requirement.Relation + docs/playbooks/ + tools/what_now.py.))",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      42,
})

var _ = Requirements.MustRegister("R-dependency-tracked", ontology.Requirement{
	ID:    "R-dependency-tracked",
	Topic: "requirement",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every entry of Requirement.relations shall use a known relation kind and name an existing requirement.",
		"ru": "Каждая запись Requirement.relations использует известный вид связи и называет существующее требование.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Relations are the data that makes dependency-driven delegation possible. The 'replaces' kind is for anti-relitigation and is not part of the dependency network.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-dependency-graph-parallelism"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_no_dangling_requirement_relations"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-10",
	SourceRefs:     []string{},
	DeclOrder:      138,
})

var _ = Requirements.MustRegister("R-pipeline-live-state-from-typed-carriers", ontology.Requirement{
	ID:    "R-pipeline-live-state-from-typed-carriers",
	Topic: "document",
	ClaimTexts: ontology.LocalizedText{
		"en": "PIPELINE.md's current-status content (which stage a domain's requirements have reached, how many are SIGNED/DEFERRED at each declared gate stage, how many Conflicts are DECIDED/HELD/UNRESOLVED) MUST be generated from typed carriers ON EVERY `hotam gen-spec` run -- Requirement.gate_signoffs and Conflict lifecycle state, read live via internal/graphfacts's GateSignoffTally/GateFrontier/ConflictLifecycleTally -- NEVER carried as a point-in-time snapshot embedded in a Process's or Step's authored `why` prose. Authored `why` text holds DURABLE rationale only (why a stage exists, why this order, why this process matters) -- a live tally or a dated status claim frozen into that prose inevitably goes stale, because nothing regenerates prose the way `hotam gen-spec` regenerates a projection.",
		"ru": "Текущее состояние в PIPELINE.md (до какого этапа дошли требования домена, сколько из них SIGNED или DEFERRED на каждом объявленном этапе, сколько конфликтов DECIDED, HELD или UNRESOLVED) создаётся из типизированных полей ПРИ КАЖДОМ запуске `hotam gen-spec`: из Requirement.gate_signoffs и состояния жизненного цикла конфликтов, прочитанных вживую через GateSignoffTally, GateFrontier и ConflictLifecycleTally из internal/graphfacts, — и НИКОГДА не хранится снимком на дату в тексте `why` процесса или шага. Текст `why` хранит только ДОЛГОВЕЧНОЕ обоснование: зачем этап, почему такой порядок, чем важен процесс. Живой подсчёт или датированный статус в таком тексте неизбежно устаревает: проекцию `hotam gen-spec` пересоздаёт, а прозу — никто.",
	},
	Owner:          "framework-author",
	Status:         "DRAFT",
	Why:            "A status tally or dated claim frozen into authored why-text goes stale, because nothing regenerates prose, and it then contradicts the live graph. Authored why holds only durable rationale. The related lint on Process and Step why-texts is advisory: it never blocks and does not look at Requirement.Why.",
	Assumptions:    nil,
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-domain-overview-projection"}},
	Enforcement:    "PROSE",
	EnforcedBy:     nil,
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-23",
	SettledAt:      "",
	SourceRefs:     []string{"internal/generator/pipeline.go", "internal/invariants/authored_prose_snapshot.go", "internal/graphfacts/facts.go", "cmd/hotam/all_violations.go"},
	DeclOrder:      0,
	ImplementedBy:  []string{"internal/generator/pipeline.go:renderPipelineLiveState", "internal/invariants/authored_prose_snapshot.go:checkAuthoredProseSnapshot"},
	VerifiedBy:     []string{"internal/generator/pipeline_livestate_test.go:TestBuildPipeline_LiveStateRendersDedupedGateTallyAndConflictLifecycle", "internal/invariants/authored_prose_snapshot_test.go:TestCheckAuthoredProseSnapshot_FiresOnGlobexShapedSentence"},
})

var _ = Requirements.MustRegister("R-process-aspect-first", ontology.Requirement{
	ID:             "R-process-aspect-first",
	Claim:          "hotam_spec.process shall be the FIRST opt-in behavioral aspect — Lifecycle + Steps + roles_required + drives_entities — added after the keystone Lifecycle abstraction lands.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES split into R-process-types-exist + R-process-opt-in + R-process-lifecycle-wellformed-aspect + R-process-roles-declared-aspect + R-process-goal-owner-is-operator-aspect + R-process-typed-anchors-extended (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-process-types-exist + R-process-opt-in + R-process-lifecycle-wellformed-aspect + R-process-roles-declared-aspect + R-process-goal-owner-is-operator-aspect + R-process-typed-anchors-extended (wave 2, decided by framework-author 2026-06-30) — (was: SETTLED (P9): hotam_spec/process.py ships Process + Step + Goal + TargetState + PROCESS_LIFECYCLE + GOAL_LIFECYCLE. The §Process aspect is opt-in (TensionGraph.processes defaults to empty). PR-closed-loop instantiates ONE worked example at the meta-domain level. Three new invariants enforce the behavioral surface: check_process_lifecycle_wellformed, check_process_roles_declared, and check_goal_owner_is_operator. check_typed_anchors extended for PR- and GOAL- prefixes. M12 resolved: Lifecycle is core; Process is the first opt-in aspect that proves the keystone supports new aspects without parallel machinery.))",
	Assumptions:    []string{"A-text-grounded-in-models", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"test_process.py", "check_process_lifecycle_wellformed", "check_process_roles_declared", "check_typed_anchors"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      27,
})

var _ = Requirements.MustRegister("R-process-drives-existing-entities", ontology.Requirement{
	ID:    "R-process-drives-existing-entities",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every entity slug referenced in a Process.drives_entities shall resolve to a declared EntityType slug in g.entity_types.",
		"ru": "Каждое имя сущности в Process.drives_entities соответствует EntityType, объявленному в g.entity_types.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Atom of §Process/§Entity coupling (referential integrity concern). A Process that references undeclared entity types is structurally broken — the coupling between the behavioral aspect and the entity aspect must be referentially sound.",
	Assumptions:    []string{"A-text-grounded-in-models", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_process_drives_existing_entities"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      136,
})

var _ = Requirements.MustRegister("R-process-goal-owner-is-operator-aspect", ontology.Requirement{
	ID:    "R-process-goal-owner-is-operator-aspect",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every Goal.owner shall reference an existing Operator.id, validated by check_goal_owner_is_operator.",
		"ru": "Каждый Goal.owner ссылается на существующий Operator.id; это проверяет check_goal_owner_is_operator.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A Goal without a valid operator owner is unresolverable.",
	Assumptions:    []string{"A-text-grounded-in-models", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-process-aspect-first"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_goal_owner_is_operator"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      127,
})

var _ = Requirements.MustRegister("R-process-lifecycle-wellformed-aspect", ontology.Requirement{
	ID:    "R-process-lifecycle-wellformed-aspect",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every Process node shall have a well-formed lifecycle validated by check_process_lifecycle_wellformed.",
		"ru": "У каждого узла Process правильно построенный жизненный цикл; это проверяет check_process_lifecycle_wellformed.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A Process with an invalid lifecycle is structurally broken.",
	Assumptions:    []string{"A-text-grounded-in-models", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-process-aspect-first"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_process_lifecycle_wellformed"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      125,
})

var _ = Requirements.MustRegister("R-process-opt-in", ontology.Requirement{
	ID:    "R-process-opt-in",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "The Process aspect shall be opt-in: a graph that declares no Process has none.",
		"ru": "Процессы необязательны: граф, который не объявил ни одного Process, не имеет ни одного.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Domains that do not model processes must not pay their cost.",
	Assumptions:    []string{"A-text-grounded-in-models", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-process-aspect-first"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestProcessIsOptIn"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      124,
})

var _ = Requirements.MustRegister("R-process-roles-declared-aspect", ontology.Requirement{
	ID:    "R-process-roles-declared-aspect",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every role referenced in a Process step shall be declared in the Process roles_required tuple.",
		"ru": "Каждая роль, названная в шаге процесса, объявлена в roles_required этого процесса.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Undeclared roles are dangling references in the behavioral model.",
	Assumptions:    []string{"A-text-grounded-in-models", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-process-aspect-first"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_process_roles_declared"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      126,
})

var _ = Requirements.MustRegister("R-process-typed-anchors-extended", ontology.Requirement{
	ID:    "R-process-typed-anchors-extended",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "check_typed_anchors shall validate PR- and GOAL- prefixes for Process and Goal nodes.",
		"ru": "check_typed_anchors проверяет префиксы PR- и GOAL- у узлов Process и Goal.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Without prefix validation, Process and Goal nodes escape the anchoring discipline.",
	Assumptions:    []string{"A-text-grounded-in-models", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-process-aspect-first"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_typed_anchors_process", "check_typed_anchors_goal"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      128,
})

var _ = Requirements.MustRegister("R-process-types-exist", ontology.Requirement{
	ID:    "R-process-types-exist",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "internal/ontology/process.go shall define Process, Step, Goal, TargetState structs, plus ProcessLifecycle and GoalLifecycle canonical lifecycle variables.",
		"ru": "В internal/ontology/process.go определены структуры Process, Step, Goal и TargetState и канонические жизненные циклы ProcessLifecycle и GoalLifecycle.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "These types are the behavioral surface of the first opt-in aspect, so they and their canonical lifecycles have to exist in the ontology.",
	Assumptions:    []string{"A-text-grounded-in-models", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-process-aspect-first"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestCanonicalLifecyclesSanity"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/ontology/process.go", "internal/ontology/graph_smoke_test.go"},
	DeclOrder:      123,
})

var _ = Requirements.MustRegister("R-step-invokes-known-transition", ontology.Requirement{
	ID:    "R-step-invokes-known-transition",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every Step.transition (when non-empty) shall name a transition event declared in the driven EntityType.lifecycle.",
		"ru": "Непустой Step.transition всегда называет событие перехода, объявленное в EntityType.lifecycle ведомого типа.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Atom of §Process/§Entity coupling (step-transition concern). A Step that invokes an undeclared transition is a structural dead-end — the lifecycle machine cannot process it.",
	Assumptions:    []string{"A-text-grounded-in-models", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_step_invokes_known_transition"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      137,
})
