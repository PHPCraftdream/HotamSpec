<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Сущности, процессы и цели (заморожены)

[Содержание](../../../SPEC.ru.md)

## Требования

<a id="rule-R-goal-is-first-class-type"></a>

### `R-goal-is-first-class-type`

Goal — самостоятельная структура, а не сторона Requirement, с типизированным якорем 'GOAL-'.

**Зачем:** A goal is a target state with its own lifecycle, not a property of a requirement, so it is a separate type with its own typed anchor.

**Доказано:** `check_typed_anchors_goal`

<a id="rule-R-goal-target-kind-known"></a>

### `R-goal-target-kind-known`

Goal.target_state.kind — один из объявленных TARGET_KINDS.

**Зачем:** How far a goal is from its target is measured differently for each kind of target, so an unknown kind gives no gap to work on.

**Доказано:** `check_goal_target_kind_known`

<a id="rule-R-goal-owner-is-operator"></a>

### `R-goal-owner-is-operator`

Goal.owner ссылается на существующий Operator.id.

**Зачем:** A goal nobody is named to pursue is a wish: the gap between the target and today has no one to close it.

**Доказано:** `check_goal_owner_is_operator`, `check_no_dangling_operator_refs`

<a id="rule-R-goal-type-vs-facet"></a>

### `R-goal-type-vs-facet`

Goal — самостоятельная структура, а не сторона Requirement, с типизированным якорем 'GOAL-' и собственным GoalLifecycle.

**Зачем:** The gap between a goal and the current state differs in meaning from a static requirement claim; as a Requirement facet it would lose the target-state meaning and the burn-down to zero. Decided 2026-06-30.

**Доказано:** `check_typed_anchors_goal`

<a id="rule-R-process-types-exist"></a>

### `R-process-types-exist`

В internal/ontology/process.go определены структуры Process, Step, Goal и TargetState и канонические жизненные циклы ProcessLifecycle и GoalLifecycle.

**Зачем:** These types are the behavioral surface of the first opt-in aspect, so they and their canonical lifecycles have to exist in the ontology.

**Доказано:** `TestCanonicalLifecyclesSanity`

<a id="rule-R-process-opt-in"></a>

### `R-process-opt-in`

Процессы необязательны: граф, который не объявил ни одного Process, не имеет ни одного.

**Зачем:** Domains that do not model processes must not pay their cost.

**Доказано:** `TestProcessIsOptIn`

<a id="rule-R-process-lifecycle-wellformed-aspect"></a>

### `R-process-lifecycle-wellformed-aspect`

У каждого узла Process правильно построенный жизненный цикл; это проверяет check_process_lifecycle_wellformed.

**Зачем:** A Process with an invalid lifecycle is structurally broken.

**Доказано:** `check_process_lifecycle_wellformed`

<a id="rule-R-process-roles-declared-aspect"></a>

### `R-process-roles-declared-aspect`

Каждая роль, названная в шаге процесса, объявлена в roles_required этого процесса.

**Зачем:** Undeclared roles are dangling references in the behavioral model.

**Доказано:** `check_process_roles_declared`

<a id="rule-R-process-goal-owner-is-operator-aspect"></a>

### `R-process-goal-owner-is-operator-aspect`

Каждый Goal.owner ссылается на существующий Operator.id; это проверяет check_goal_owner_is_operator.

**Зачем:** A Goal without a valid operator owner is unresolverable.

**Доказано:** `check_goal_owner_is_operator`

<a id="rule-R-process-typed-anchors-extended"></a>

### `R-process-typed-anchors-extended`

check_typed_anchors проверяет префиксы PR- и GOAL- у узлов Process и Goal.

**Зачем:** Without prefix validation, Process and Goal nodes escape the anchoring discipline.

**Доказано:** `check_typed_anchors_process`, `check_typed_anchors_goal`

<a id="rule-R-entity-type-lifecycle-wellformed"></a>

### `R-entity-type-lifecycle-wellformed`

EntityType.lifecycle каждого типа — правильно построенный Lifecycle; это проверяет check_entity_type_lifecycle_wellformed.

**Зачем:** Atom of §Entity aspect (lifecycle wellformedness concern). An EntityType with an invalid lifecycle is structurally broken — check_entity_type_lifecycle_wellformed reuses check_lifecycle_wellformed (the §Lifecycle keystone) for zero-parallel machinery (M12).

**Доказано:** `check_entity_type_lifecycle_wellformed`

<a id="rule-R-entity-instance-state-in-lifecycle"></a>

### `R-entity-instance-state-in-lifecycle`

EntityInstance.state всегда допустимое состояние жизненного цикла EntityType.lifecycle своего типа.

**Зачем:** Atom of §Entity aspect (state validity concern). An instance with an unknown state is structurally invalid — mirrors check_requirement_status_in_lifecycle for requirements.

**Доказано:** `check_entity_instance_state_in_lifecycle`

<a id="rule-R-entity-instance-required-fields"></a>

### `R-entity-instance-required-fields`

У каждого EntityInstance заданы значения всех полей EntityField с required=True.

**Зачем:** Atom of §Entity aspect (required-fields concern). A missing required field violates the declared EntityType schema and makes downstream traversal unreliable.

**Доказано:** `check_entity_instance_required_fields`

<a id="rule-R-entity-instance-id-prefix"></a>

### `R-entity-instance-id-prefix`

EntityInstance.id всегда начинается с 'ENT-\<entity_type>-' (правило типизированных якорей).

**Зачем:** Atom of §Entity aspect (typed-anchor concern). Encodes both type and entity kind in the id, enabling unambiguous cross-reference (R-anchor-everything).

**Доказано:** `check_entity_instance_id_prefix`, `check_typed_anchors_entity`

<a id="rule-R-entity-instance-refs-resolve"></a>

### `R-entity-instance-refs-resolve`

Каждое поле-ссылка EntityInstance ведёт на существующий узел графа, как велит его ref_target.

**Зачем:** Atom of §Entity aspect (referential integrity concern). A dangling reference field is the entity-level equivalent of a dangling Conflict member.

**Доказано:** `check_entity_instance_refs_resolve`

<a id="rule-R-entity-field-kind-known"></a>

### `R-entity-field-kind-known`

EntityField.kind всегда один из ENTITY_FIELD_KINDS (string \| number \| enum \| reference \| state).

**Зачем:** Atom of §Entity aspect (field-kind concern). An unknown kind breaks the discriminant for kind-specific invariants and future machine-checkable field validation.

**Доказано:** `check_entity_field_kind_known`

<a id="rule-R-entity-typed-anchors"></a>

### `R-entity-typed-anchors`

check_typed_anchors проверяет префикс ENT- у узлов EntityInstance.

**Зачем:** Atom of §Entity aspect (typed-anchors concern). Without prefix validation, EntityInstance nodes escape the anchoring discipline (R-anchor-everything).

**Доказано:** `check_typed_anchors_entity`

<a id="rule-R-process-drives-existing-entities"></a>

### `R-process-drives-existing-entities`

Каждое имя сущности в Process.drives_entities соответствует EntityType, объявленному в g.entity_types.

**Зачем:** Atom of §Process/§Entity coupling (referential integrity concern). A Process that references undeclared entity types is structurally broken — the coupling between the behavioral aspect and the entity aspect must be referentially sound.

**Доказано:** `check_process_drives_existing_entities`

<a id="rule-R-step-invokes-known-transition"></a>

### `R-step-invokes-known-transition`

Непустой Step.transition всегда называет событие перехода, объявленное в EntityType.lifecycle ведомого типа.

**Зачем:** Atom of §Process/§Entity coupling (step-transition concern). A Step that invokes an undeclared transition is a structural dead-end — the lifecycle machine cannot process it.

**Доказано:** `check_step_invokes_known_transition`

<a id="rule-R-entity-derived-requirement"></a>

### `R-entity-derived-requirement`

Каждый EntityType графа домена отображается в FRAMEWORK-INVARIANTS.md домена как R-entity-\<slug>, а его enforced_by перечисляет охватывающие его проверки check_entity_*.

**Зачем:** An EntityType is its own requirement: removing or changing it removes or changes the projected line, which closes the prose gap between a rule about an entity and the type implementing it. No check verifies the projection in the file on disk; the section is empty for a domain with no EntityType.

**Пока не доказано, ждёт:** blocked on a check that reads the generated FRAMEWORK-INVARIANTS.md from disk; it does not exist yet

<a id="rule-R-entity-is-declarative"></a>

### `R-entity-is-declarative`

Фреймворк не поставляет встроенных значений EntityType: каждый тип сущности объявляет домен в своём графе.

**Зачем:** Entity types are domain knowledge, not framework knowledge; built-in types would break the blank-kit rule (R-content-free-no-business-data) and couple the framework to one domain model.

**Доказано:** `TestEntityTypesAreDeclarative`

<a id="rule-R-entity-reuses-lifecycle"></a>

### `R-entity-reuses-lifecycle`

EntityType.Lifecycle каждого типа — это значение Lifecycle (опорный тип §Lifecycle); параллельного механизма состояний нет.

**Зачем:** Every stateful aspect (Process, Entity, Goal, Operator) reuses one Lifecycle mechanism. Parallel state machinery would fracture the invariant surface and double maintenance for each new aspect.

**Доказано:** `check_entity_type_lifecycle_wellformed`

<a id="rule-R-entity-checks-by-iteration"></a>

### `R-entity-checks-by-iteration`

Семейство инвариантов check_entity_* охватывает каждый объявленный EntityType, перебирая g.EntityTypes, и для нового типа не требует нового кода check_*.

**Зачем:** One invariant that iterates all types covers today's and tomorrow's types. Per-type checks would grow with every domain addition and force framework edits, the inverse of a content-free design.

**Доказано:** `check_entity_type_lifecycle_wellformed`

<a id="rule-R-entity-state-conflict-surfaced"></a>

### `R-entity-state-conflict-surfaced`

Когда два процесса ведут один EntityType в несовместимые конечные или спокойные состояния, это всплывает действием P5 LATENT_CONNECTOR через entity_state_conflict_suspects().

**Зачем:** Process-induced state conflicts on a shared entity are a category of hidden dependency (the third invisibility the methodology surfaces). Routing them to P5 keeps them visible without premature closure — the detector returns suspects, never decisions.

**Доказано:** `TestEntityStateConflictSuspects`
