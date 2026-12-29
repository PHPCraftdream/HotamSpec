// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Entity (EntityType/EntityField/EntityInstance).
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-entity-checks-by-iteration", ontology.Requirement{
	ID:    "R-entity-checks-by-iteration",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "The check_entity_* invariant family shall cover every declared EntityType by iterating g.EntityTypes, requiring no new check_* code per additional type.",
		"ru": "Семейство инвариантов check_entity_* охватывает каждый объявленный EntityType, перебирая g.EntityTypes, и для нового типа не требует нового кода check_*.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "One invariant that iterates all types covers today's and tomorrow's types. Per-type checks would grow with every domain addition and force framework edits, the inverse of a content-free design.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_entity_type_lifecycle_wellformed"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/invariants/entity_checks.go"},
	DeclOrder:      178,
})

var _ = Requirements.MustRegister("R-entity-derived-requirement", ontology.Requirement{
	ID:    "R-entity-derived-requirement",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Each EntityType in the domain's graph shall be projected as R-entity-<slug> in the domain's FRAMEWORK-INVARIANTS.md, with enforced_by listing the check_entity_* family covering it.",
		"ru": "Каждый EntityType графа домена отображается в FRAMEWORK-INVARIANTS.md домена как R-entity-<slug>, а его enforced_by перечисляет охватывающие его проверки check_entity_*.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "An EntityType is its own requirement: removing or changing it removes or changes the projected line, which closes the prose gap between a rule about an entity and the type implementing it. No check verifies the projection in the file on disk; the section is empty for a domain with no EntityType.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	BlockedOn:      "blocked on a check that reads the generated FRAMEWORK-INVARIANTS.md from disk; it does not exist yet",
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/entities.go", "internal/generator/frameworkinvariants.go"},
	DeclOrder:      175,
})

var _ = Requirements.MustRegister("R-entity-field-kind-known", ontology.Requirement{
	ID:    "R-entity-field-kind-known",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every EntityField.kind shall be in ENTITY_FIELD_KINDS (string | number | enum | reference | state).",
		"ru": "EntityField.kind всегда один из ENTITY_FIELD_KINDS (string | number | enum | reference | state).",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Atom of §Entity aspect (field-kind concern). An unknown kind breaks the discriminant for kind-specific invariants and future machine-checkable field validation.",
	Assumptions:    []string{"A-text-grounded-in-models", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_entity_field_kind_known"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      134,
})

var _ = Requirements.MustRegister("R-entity-instance-id-prefix", ontology.Requirement{
	ID:    "R-entity-instance-id-prefix",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every EntityInstance.id shall start with 'ENT-<entity_type>-' (typed-anchor discipline).",
		"ru": "EntityInstance.id всегда начинается с 'ENT-<entity_type>-' (правило типизированных якорей).",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Atom of §Entity aspect (typed-anchor concern). Encodes both type and entity kind in the id, enabling unambiguous cross-reference (R-anchor-everything).",
	Assumptions:    []string{"A-text-grounded-in-models", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_entity_instance_id_prefix", "check_typed_anchors_entity"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      132,
})

var _ = Requirements.MustRegister("R-entity-instance-refs-resolve", ontology.Requirement{
	ID:    "R-entity-instance-refs-resolve",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every EntityInstance reference field shall resolve in the graph according to its ref_target.",
		"ru": "Каждое поле-ссылка EntityInstance ведёт на существующий узел графа, как велит его ref_target.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Atom of §Entity aspect (referential integrity concern). A dangling reference field is the entity-level equivalent of a dangling Conflict member.",
	Assumptions:    []string{"A-text-grounded-in-models", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_entity_instance_refs_resolve"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      133,
})

var _ = Requirements.MustRegister("R-entity-instance-required-fields", ontology.Requirement{
	ID:    "R-entity-instance-required-fields",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every EntityInstance shall provide values for all EntityFields with required=True.",
		"ru": "У каждого EntityInstance заданы значения всех полей EntityField с required=True.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Atom of §Entity aspect (required-fields concern). A missing required field violates the declared EntityType schema and makes downstream traversal unreliable.",
	Assumptions:    []string{"A-text-grounded-in-models", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_entity_instance_required_fields"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      131,
})

var _ = Requirements.MustRegister("R-entity-instance-state-in-lifecycle", ontology.Requirement{
	ID:    "R-entity-instance-state-in-lifecycle",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every EntityInstance.state shall be a valid state in the corresponding EntityType.lifecycle.",
		"ru": "EntityInstance.state всегда допустимое состояние жизненного цикла EntityType.lifecycle своего типа.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Atom of §Entity aspect (state validity concern). An instance with an unknown state is structurally invalid — mirrors check_requirement_status_in_lifecycle for requirements.",
	Assumptions:    []string{"A-text-grounded-in-models", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_entity_instance_state_in_lifecycle"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      130,
})

var _ = Requirements.MustRegister("R-entity-is-declarative", ontology.Requirement{
	ID:    "R-entity-is-declarative",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "The framework shall supply no built-in EntityType values: every entity type is declared by a domain in its graph.",
		"ru": "Фреймворк не поставляет встроенных значений EntityType: каждый тип сущности объявляет домен в своём графе.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Entity types are domain knowledge, not framework knowledge; built-in types would break the blank-kit rule (R-content-free-no-business-data) and couple the framework to one domain model.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestEntityTypesAreDeclarative"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      176,
})

var _ = Requirements.MustRegister("R-entity-reuses-lifecycle", ontology.Requirement{
	ID:    "R-entity-reuses-lifecycle",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Each EntityType.Lifecycle shall be a Lifecycle value (the §Lifecycle keystone) with no parallel state machinery introduced.",
		"ru": "EntityType.Lifecycle каждого типа — это значение Lifecycle (опорный тип §Lifecycle); параллельного механизма состояний нет.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Every stateful aspect (Process, Entity, Goal, Operator) reuses one Lifecycle mechanism. Parallel state machinery would fracture the invariant surface and double maintenance for each new aspect.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_entity_type_lifecycle_wellformed"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/invariants/entity_checks.go", "internal/ontology/lifecycle.go"},
	DeclOrder:      177,
})

var _ = Requirements.MustRegister("R-entity-state-conflict-surfaced", ontology.Requirement{
	ID:    "R-entity-state-conflict-surfaced",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Two processes driving one EntityType to disjoint terminal or quiescent states shall surface as a P5 LATENT_CONNECTOR action via entity_state_conflict_suspects().",
		"ru": "Когда два процесса ведут один EntityType в несовместимые конечные или спокойные состояния, это всплывает действием P5 LATENT_CONNECTOR через entity_state_conflict_suspects().",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Process-induced state conflicts on a shared entity are a category of hidden dependency (the third invisibility the methodology surfaces). Routing them to P5 keeps them visible without premature closure — the detector returns suspects, never decisions.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestEntityStateConflictSuspects"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      179,
})

var _ = Requirements.MustRegister("R-entity-type-lifecycle-wellformed", ontology.Requirement{
	ID:    "R-entity-type-lifecycle-wellformed",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every EntityType.lifecycle shall be a well-formed Lifecycle validated by check_entity_type_lifecycle_wellformed.",
		"ru": "EntityType.lifecycle каждого типа — правильно построенный Lifecycle; это проверяет check_entity_type_lifecycle_wellformed.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Atom of §Entity aspect (lifecycle wellformedness concern). An EntityType with an invalid lifecycle is structurally broken — check_entity_type_lifecycle_wellformed reuses check_lifecycle_wellformed (the §Lifecycle keystone) for zero-parallel machinery (M12).",
	Assumptions:    []string{"A-text-grounded-in-models", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_entity_type_lifecycle_wellformed"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      129,
})

var _ = Requirements.MustRegister("R-entity-typed-anchors", ontology.Requirement{
	ID:    "R-entity-typed-anchors",
	Topic: "entity",
	ClaimTexts: ontology.LocalizedText{
		"en": "check_typed_anchors shall validate the ENT- prefix for EntityInstance nodes.",
		"ru": "check_typed_anchors проверяет префикс ENT- у узлов EntityInstance.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Atom of §Entity aspect (typed-anchors concern). Without prefix validation, EntityInstance nodes escape the anchoring discipline (R-anchor-everything).",
	Assumptions:    []string{"A-text-grounded-in-models", "A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_typed_anchors_entity"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-06-30",
	SourceRefs:     []string{},
	DeclOrder:      135,
})
