<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Что такое HotamSpec

[Содержание](../../../SPEC.ru.md)

## Standoff

Standoff — состояние конфликта, его требования и утверждённые требования графа.

**Поля:** Lifecycle (`string`), Members (`[]string`), Settled (`[]string`)

<a id="rule-R-constituting-requirements-converge"></a>

### Ни один конфликт, который только обнаружен или признан, не стоит между двумя утверждёнными требованиями фреймворка

**Объект и операция:** `Standoff.IsConverged`

| Случай | Lifecycle | Members | Settled | Результат |
|---|---|---|---|---|
| standoff-decided | DECIDED(ship weekly) | [R-ship-fast, R-verify-all] | [R-ship-fast, R-verify-all] | да |
| standoff-held-open | HELD(both sides stand) | [R-ship-fast, R-verify-all] | [R-ship-fast, R-verify-all] | да |
| standoff-one-settled | DETECTED | [R-ship-fast, R-draft] | [R-ship-fast, R-verify-all] | да |
| standoff-two-settled | DETECTED | [R-ship-fast, R-verify-all] | [R-ship-fast, R-verify-all] | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-constituting-requirements-converge`

**Зачем:** The constitution presents settled requirements as truth, so an unresolved conflict between two of them would make it incoherent. This binds only the self-hosting graph: in a business domain such a conflict is a normal held tension awaiting its resolver.

**Код:** [`Standoff.IsConverged`](../../../../../../../internal/rules/signoff.go) · **Доказано:** [`TestStandoffIsConverged`](../../../../../../../internal/rules/signoff_test.go), `check_constituting_not_in_unresolved_conflict`

## Требования

<a id="rule-R-two-altitude-ontology"></a>

### `R-two-altitude-ontology`

В методологии ОДНА онтология на двух высотах: оператор для методологии — то же, что действующее лицо для бизнеса (плоскость методологии — это плоскость бизнеса, применённая к самой себе).

**Зачем:** Realized in THIS meta-domain — Hotam-Spec modeling its own design IS the proof that one ontology serves both altitudes. D3 (decided by domain-user 2026-06-30): downgraded STRUCTURAL→PROSE — no structural enforcer exists; the claim is discipline, not check.

**Судит человек**

<a id="rule-R-content-layout-evolution"></a>

### `R-content-layout-evolution`

Содержание доменов лежит в отдельных каталогах, domains/\<name>/graph.json, и объединение нескольких доменов построено на этой раскладке domains/.

**Зачем:** A directory per domain, each owning its own graph.json, settles the 'one file or split' question and lets several domains coexist (decided 2026-06-30). No check verifies the layout on disk today.

**Пока не доказано, ждёт:** blocked on a check of the domains/ layout on disk; it does not exist yet

<a id="rule-R-crystallize-knowledge-to-code"></a>

### `R-crystallize-knowledge-to-code`

Оператор постоянно кристаллизует рабочее знание в код требований (субстрат): это его способ разгрузки, потому что кристаллизованное знание не занимает контекст.

**Зачем:** Crystallized knowledge leaves working context, and the apply, regenerate, verify pipeline makes it auditable: docs cannot drift and the change is re-verified. What to crystallize stays the resolver's call, and the pipeline does not check that an applied proposal removed the diagnosis that triggered it.

**Судит человек**

<a id="rule-R-uncrystallizable-is-missing-type"></a>

### `R-uncrystallizable-is-missing-type`

Знание, которое оператор не может выразить ни одним существующим узлом, ЗАПИСЫВАЕТСЯ как кандидат в недостающие типы онтологии и ждёт рассмотрения решающим (resolver); само по себе оно ни к чему не приводит.

**Зачем:** A gap in the ontology must not be lost: the operator records it and the resolver decides whether to add the type. Nothing detects such a gap automatically; a person notices it.

**Судит человек**

<a id="rule-R-observation-evidence-scope"></a>

### `R-observation-evidence-scope`

Познание оператора (наблюдения, убеждения, рассуждения) живёт в рабочем диалоге и кристаллизуется в субстрат только по просьбе.

**Зачем:** Resolver verdict 2026-07-02: think in the chat and write thoughts down on request. This rejects modeling belief drift as new node types. It is a fact about a conversation, not the graph, so no check can verify it.

**Судит человек**

<a id="rule-R-rules-as-data"></a>

### `R-rules-as-data`

Однородные семейства инвариантов (одинаковые структурные проверки для каждого узла: висячие ссылки, типизированные якоря, принадлежность состояния жизненному циклу) КЛАССИФИЦИРУЮТСЯ как табличные данные отдельно от несводимо особых инвариантов (вывод идентичности, взаимные соответствия между узлами, согласованность описания и тела, арифметика бюджета). Вывод тел функций check_* из такой таблицы явно отложен.

**Зачем:** Homogeneous checks and irreducibly bespoke ones carry different maintenance costs. No classification table exists (the difference lives only in code structure), so nothing can be checked against it, and deriving check bodies from a table is deferred. Resolver decision 2026-07-02: whatever is most convenient for agents.

**Пока не доказано, ждёт:** blocked on the rules-as-data classification table; it does not exist yet, so nothing can be compared

<a id="rule-R-uncrystallizable-automated"></a>

### `R-uncrystallizable-automated`

Распознать, что «знание, которое не удаётся кристаллизовать, — это недостающий тип», может только человек: оператор записывает кандидата в граф требованием OPEN (или DRAFT), а resolver решает, добавлять ли тип в онтологию.

**Зачем:** Deciding to add an ontology type is the resolver's judgment, and automating it would violate R-ai-presents-not-decides. No check can enforce that judgment.

**Судит человек**

<a id="rule-R-content-free-no-business-data"></a>

### `R-content-free-no-business-data`

Фреймворк не поставляет бизнес-данных: вне кода приёма содержания ни одна строка его исходников на Go (internal/*, cmd/hotam/*) не называет ось или заинтересованную сторону какого-либо домена.

**Зачем:** Business data in framework packages would couple them to one domain and break content-free neutrality; requirements, axes and stakeholders belong in per-domain graphs.

**Доказано:** `TestContentFree_NoBusinessData`

<a id="rule-R-content-free-no-examples"></a>

### `R-content-free-no-examples`

В исходных модулях фреймворка нет показательного содержания графа; разобранные примеры живут в graph.json доменов и принадлежат пользователю.

**Зачем:** Example data in source drifts from the user's real content and misleads adopters into thinking it is real.

**Доказано:** `TestContentFree_NoExamples`

<a id="rule-R-content-free-no-seed-graph"></a>

### `R-content-free-no-seed-graph`

Во фреймворк не встроен начальный граф: LoadGraph (internal/loader) находит граф пользователя по соглашению, в domains/\<name>/graph.json.

**Зачем:** A baked-in seed graph forces every adopter to delete example data before starting and risks silent merge conflicts.

**Доказано:** `TestContentFree_NoSeedGraph`

<a id="rule-R-critical-core-methodology"></a>

### `R-critical-core-methodology`

Критическое ядро самой методологии — шесть инвариантов, названных в criticalCoreNames (internal/generator/constitution.go).

**Зачем:** These invariants guard the main paths by which a contradiction could slip in unseen. The names check_typed_anchors and check_no_dangling_ids stand for families of narrower checks.

**Доказано:** `check_resolver_not_a_member_owner`, `check_operator_resolver_not_self`, `check_decided_has_decided_by`, `check_typed_anchors`, `check_no_dangling_ids`, `check_open_has_question`, `check_no_dangling_assumption_owner`, `check_no_dangling_requirement_owner`, `check_no_dangling_requirement_assumptions`, `check_no_dangling_requirement_relations`, `check_no_dangling_conflict_refs`

<a id="rule-R-critical-core-per-domain"></a>

### `R-critical-core-per-domain`

Критическое ядро бизнес-домена (деньги, доступ, SLA) настраивается отдельно в каждом домене и фреймворком не навязывается.

**Зачем:** Each domain has its own cost-of-unnoticed-conflict profile; the framework must not impose the methodology's own critical core onto business domains.

**Судит человек**

<a id="rule-R-project-name-hotam-spec"></a>

### `R-project-name-hotam-spec`

Проект называется Hotam-Spec: путь модуля Go намеренно github.com/PHPCraftdream/HotamSpec, каталог собственного домена — domains/hotam-spec-self, а CLI — cmd/hotam.

**Зачем:** The name matches the repository and the user's chosen identity. The module path keeps PascalCase to match the real git remote; renaming it would reverse a deliberate choice. The test pins the module path and directory names; the display name in prose stays discipline.

**Доказано:** `TestProjectIdentityHotamSpec`

<a id="rule-R-speculative-aspects-frozen"></a>

### `R-speculative-aspects-frozen`

Сущности, объединение нескольких доменов и рекурсия подагентов не развиваются, пока заморожены; размораживает их только настоящий бизнес-домен, который показал конкретную нужду.

**Зачем:** This machinery was built ahead of demand: speculative generality, frozen by the resolver 2026-07-02. A snapshot test fails on an inward edit until a resolver unfreezes it and updates the baseline. The open question stays in conflict C-8600b1b8; being able to transition it does not mean it is resolved.

**Доказано:** `TestFrozenAspectsSnapshot`

<a id="rule-R-initiator-supplies-domain-content"></a>

### `R-initiator-supplies-domain-content`

Агент получает содержание домена от своего инициатора при запуске и кристаллизует его в спецификацию-код домена (graph.json).

**Зачем:** It resolves the tension between a content-free framework and an agent that is never lost: the initiator (a human or calling process) supplies domain content at boot, and the agent records it in the graph through the proposal pipeline instead of inventing it. Resolver decision 2026-07-02. No check can verify what was supplied at boot.

**Судит человек**

<a id="rule-R-no-observation-type"></a>

### `R-no-observation-type`

В онтологии (internal/ontology) нет структур Observation и Evidence: единственный узел, который несёт убеждение, — Assumption.

**Зачем:** Assumption must remain the only belief-carrying node type. This is the mechanically checkable half of R-observation-evidence-scope, split out so it can be ENFORCED while the dialogue discipline stays unproven by code.

**Доказано:** `TestNoObservationType` · **Опирается на:** [`R-observation-evidence-scope`](#rule-R-observation-evidence-scope)

<a id="rule-R-framework-owned-by-no-agent"></a>

### `R-framework-owned-by-no-agent`

Телом фреймворка (деревом пакетов `internal/`) не владеет ни один агент: это общая инфраструктура, которую может импортировать код любого агента.

**Зачем:** The framework body is shared infrastructure. This is an ownership convention that no check can verify.

**Судит человек**
