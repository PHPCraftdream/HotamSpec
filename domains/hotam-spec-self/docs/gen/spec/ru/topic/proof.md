<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Как доказывают требование

[Содержание](../../../SPEC.ru.md)

## Citation

Citation — что называет implemented_by требования: код, который можно выполнить, и голые типы.

**Поля:** Status (`string`), FullDiscipline (`bool`), Runnable (`int`), Types (`int`)

<a id="rule-R-citation-has-runnable-code"></a>

### Утверждённое требование домена с полной дисциплиной не называет своей реализацией одни голые типы

**Объект и операция:** `Citation.HasRunnableCode`

| Случай | Status | FullDiscipline | Runnable | Types | Результат |
|---|---|---|---|---|---|
| citation-with-method | SETTLED | да | 1 | 1 | да |
| citation-draft | DRAFT | да | 0 | 1 | да |
| citation-soft-discipline | SETTLED | нет | 0 | 1 | да |
| citation-types-only | SETTLED | да | 0 | 1 | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-citation-has-runnable-code`

**Зачем:** A type has no executable lines, so no test run can show it was executed. Without this a settled requirement could claim an implementation that the coverage proof never checks.

**Код:** [`Citation.HasRunnableCode`](../../../../../../../internal/rules/domain.go) · **Доказано:** [`TestCitationHasRunnableCode`](../../../../../../../internal/rules/domain_test.go), `check_scenario_executes_impl`

## Enforcement

Enforcement — насколько твёрдо, по его словам, держится требование.

**Поля:** Level (`string`)

<a id="rule-R-enforcement-levels-declared"></a>

### Требование говорит, чем оно держится: проверкой, структурой или только текстом

**Объект и операция:** `Enforcement.IsKnown`

| Случай | Level | Результат |
|---|---|---|
| enforcement-enforced | ENFORCED | да |
| enforcement-structural | STRUCTURAL | да |
| enforcement-prose | PROSE | да |
| enforcement-unknown | MAYBE | нет |
| enforcement-unsaid | "" | нет |

**Исполненные проверки:** успешно 5; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-enforcement-levels-declared`

**Зачем:** The three levels make 'how deeply crystallized' measurable and auditable.

**Код:** [`Enforcement.IsKnown`](../../../../../../../internal/rules/requirement.go) · **Доказано:** [`TestEnforcementIsKnown`](../../../../../../../internal/rules/requirement_test.go), `check_enforced_names_invariant`

## Enforceability

Enforceability — может ли проверка вообще удержать требование.

**Поля:** Kind (`string`)

<a id="rule-R-enforceability-kind-declared"></a>

### Требование говорит, может ли его доказать проверка или судить о нём может только человек

**Объект и операция:** `Enforceability.IsKnown`

| Случай | Kind | Результат |
|---|---|---|
| enforceability-check | ENFORCEABLE | да |
| enforceability-person | INHERENTLY_PROSE | да |
| enforceability-unsaid | "" | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-enforceability-kind-declared`

**Зачем:** The enforcement-gradient P0 REFLECTION conflated two categories: requirements that could have a check_* but don't yet (real debt) and requirements that are fundamentally judgment calls no check_* could ever verify (permanent discipline). Without this distinction the debt metric never converges -- inherent-prose rules were counted as debt forever. Splitting the two makes the P0 REFLECTION an honest, closeable signal.

**Код:** [`Enforceability.IsKnown`](../../../../../../../internal/rules/requirement.go) · **Доказано:** [`TestEnforceabilityIsKnown`](../../../../../../../internal/rules/requirement_test.go), `check_enforceability_kind_known`

## Proof

Proof — на чём держится обеспеченное требование. В Checks не входят проверки, которые не могут не пройти.

**Поля:** Enforcement (`string`), Checks (`[]string`), Code (`[]string`), Tests (`[]string`)

<a id="rule-R-enforced-requires-enforcer-or-authored-link"></a>

### Обеспеченное требование называет действующую проверку либо и код, который его воплощает, и тест, который его доказывает

**Объект и операция:** `Proof.IsReal`

| Случай | Enforcement | Checks | Code | Tests | Результат |
|---|---|---|---|---|---|
| proof-check | ENFORCED | [check_open_has_question] | [] | [] | да |
| proof-code-and-test | ENFORCED | [] | [spec/model/risk.go:Risk.Owner] | [spec/model/risk_test.go:TestRiskOwner] | да |
| proof-not-promised | PROSE | [] | [] | [] | да |
| proof-code-without-test | ENFORCED | [] | [spec/model/risk.go:Risk.Owner] | [] | нет |
| proof-test-without-code | ENFORCED | [] | [] | [spec/model/risk_test.go:TestRiskOwner] | нет |
| proof-blank-check | ENFORCED | [ ] | [] | [] | нет |
| proof-nothing | ENFORCED | [] | [] | [] | нет |

**Исполненные проверки:** успешно 7; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-enforced-requires-enforcer-or-authored-link`

**Зачем:** ENFORCED must rest on something real, by either of two paths: an engine enforcer (enforced_by) or authored code and tests (implemented_by and verified_by). Accepting both spares each side from inventing a fake reference of the other kind. One of implemented_by or verified_by alone does not count: embodied is not proven. SETTLED without code remains allowed as honest roadmap debt. Whether a named check exists is looked up only for a SETTLED requirement.

**Код:** [`Proof.IsReal`](../../../../../../../internal/rules/requirement.go) · **Доказано:** [`TestProofIsReal`](../../../../../../../internal/rules/requirement_test.go), `check_enforced_requires_enforcer_or_authored_link` · **Опирается на:** [`R-enforced-names-enforcer`](#rule-R-enforced-names-enforcer), [`R-authored-spec-links-mechanically-checked`](#rule-R-authored-spec-links-mechanically-checked)

## Требования

<a id="rule-R-authored-spec-layer-progression"></a>

### `R-authored-spec-layer-progression`

Написанное вручную покрытие spec/ домена растёт слоями, от общего к частному, — тот же порядок «сначала скелет», который R-domain-founded-in-wave-order задаёт для закладки графа: (1) МОДЕЛИ — сначала весь скелет объектной модели домена, каждый агрегат, сущность и объект-значение, прежде чем прорабатывать любой из них; (2) ПОЛЯ — затем поля каждой модели; (3) МЕТОДЫ — затем операции и ВСЕ взаимодействия между моделями (поведение, инварианты, пути ошибок), а не методы одной модели; (4) ТЕСТЫ — затем исполняемые тесты, которые доказывают требования на этом коде. Агент, который пишет spec/, НЕ ведёт одно требование от модели до теста, прежде чем взяться за следующее: он завершает слой по ВСЕМУ домену и только потом переходит к следующему.

**Зачем:** The whole picture of the models comes before detail; this is the code-writing counterpart of R-domain-founded-in-wave-order. Finished code looks the same whatever was written first, so only a person can judge the order.

**Судит человек** · **Опирается на:** [`R-domain-founded-in-wave-order`](domain.md#rule-R-domain-founded-in-wave-order)

<a id="rule-R-authored-spec-links-mechanically-checked"></a>

### `R-authored-spec-links-mechanically-checked`

Каждая запись implemented_by и verified_by (ссылки с путём file:symbol и file:test в написанное вручную дерево spec/ домена) проверяется механически. Названный символ или тест существует. Тест в verified_by не пуст: в нём есть настоящее утверждение или проверяющее ветвление, а не один t.Log, и нет безусловного t.Skip на верхнем уровне. Одну и ту же запись verified_by не указывают два и более требования, которые не все связаны между собой через Relations. Найденный, непустой и непропущенный тест действительно ПРОХОДИТ при сборке и запуске через `go test`, а не просто похож на доказательство.

**Проверка замечает символ в implemented_by, которого больше нет в коде, и замолкает, когда он возвращается**

- Дано: написанный вручную каталог spec/, в котором есть NewRisk — символ из implemented_by (symbol=NewRisk)
- Когда проверяют нетронутый каталог
- Тогда ни о чём не сообщается: символ найден — **выполнено**
- Дано: NewRisk удаляют, и ссылка implemented_by повисает (removed_symbol=NewRisk)
- Когда проверяют изменённый каталог
- Тогда о требовании R-1 сообщается: его ссылка больше никуда не ведёт — **выполнено**
- Значение (violation_count_after_mutation=1)
- Дано: NewRisk возвращают
- Когда проверяют восстановленный каталог
- Тогда снова ни о чём не сообщается — **выполнено**

**Зачем:** A stale, hollow, skipped, widely reused or never-run reference would let ENFORCED mean nothing for a domain's own code and tests; a test can look right and still fail or not compile, so it is really run. These checks hold only the structural floor: they cannot verify that a test proves the claim, which stays a reader's mirror audit. They do nothing when both link fields are empty.

**Код:** [`checkImplementedBySymbolResolvable`](../../../../../../../internal/invariants/authored_links.go) · **Доказано:** [`TestCheckImplementedBySymbolResolvable_MUTATION_StalenessRoundTrip`](../../../../../../../internal/invariants/authored_links_test.go), `check_implemented_by_symbol_resolvable`, `check_verified_by_test_resolvable`, `check_verified_by_test_has_teeth`, `check_verified_by_test_no_skip`, `check_verified_by_no_unrelated_reuse`, `check_verified_by_test_passes` · **Опирается на:** [`R-enforced-by-resolvable`](#rule-R-enforced-by-resolvable)

<a id="rule-R-changed-code-is-proven-again"></a>

### `R-changed-code-is-proven-again`

Успех теста действителен только для того кода и тех данных, на которых его увидели: если в модуле меняется авторский файл, будь то код или данные теста, связанные с требованиями тесты запускаются заново.

**Зачем:** One command shares a run between its checks. A file left out of the comparison would let a pass outlive the code it was about: directories called vendor and test data named like a build output were such files.

**Доказано:** `TestLinkedRunIsSharedUntilSomethingChanges`, `TestAChangeInVendorOrTestDataAsksForANewRun`

<a id="rule-R-checks-answer-for-one-state-of-the-code"></a>

### `R-checks-answer-for-one-state-of-the-code`

Проверки одного запуска отвечают за одно состояние кода: если код меняется во время проверок и не перестаёт меняться, запуск сообщает об этом вместо результата.

**Если код не перестаёт меняться, результата нет**

- Дано: код, который меняется при каждом проходе проверок
- Когда проверки проходят
- Тогда их находки отброшены, а единственная строка говорит, что код продолжал меняться — **выполнено**
- Когда код больше не меняется, и проверки проходят снова
- Тогда их находки и есть результат — **выполнено**

**Зачем:** Otherwise one check speaks of the code before an edit and another of the code after it, and their common result is true of neither. The comparison is made at the start and at the end, so a file changed and put back in between is not seen.

**Код:** [`runViolations`](../../../../../../../internal/invariants/all_violations.go) · **Доказано:** [`TestChecksAnswerForOneStateOfTheCode`](../../../../../../../internal/invariants/linked_run_once_test.go), `TestSteadyInputsRepeatTheWorkWhenTheCodeChanged`, `TestOverlappingPhasesConfirmThemselves`, `TestChecksOfCodeThatKeepsChangingSaySo` · **Опирается на:** [`R-changed-code-is-proven-again`](#rule-R-changed-code-is-proven-again)

<a id="rule-R-implementation-is-executed-by-its-test"></a>

### `R-implementation-is-executed-by-its-test`

Каждую функцию или метод, которые требование называет в implemented_by, выполняет хотя бы один из его тестов в verified_by.

**Зачем:** A link to code the test never runs proves nothing; the check measures real `go test` coverage. It holds in every domain, not only under discipline "full".

**Доказано:** `check_scenario_executes_impl` · **Опирается на:** [`R-scenario-spec-obligations-mechanically-enforced`](opt-in.md#rule-R-scenario-spec-obligations-mechanically-enforced)

<a id="rule-R-requirement-generation-mechanized-by-registry"></a>

### `R-requirement-generation-mechanized-by-registry`

Каждое утверждённое требование собственного домена движка написано именованным объявлением Go в internal/selfspec, а не только узлом JSON в графе; `hotam sync-self` механически проверяет, что оно побайтно совпадает с узлом графа.

**Зачем:** A requirement kept only as a JSON node can be hand-edited unnoticed; a Go declaration compared with the graph makes any disagreement fail `hotam all-violations`.

**Доказано:** `check_self_requirements_match_registry`, `TestMergeIntoGraph_ByteIdenticalRoundTrip`, `TestMergeIntoGraph_AllRequirementsRegistered`

<a id="rule-R-shared-test-state-has-one-factory"></a>

### `R-shared-test-state-has-one-factory`

Объект в состоянии, которое нужно нескольким тестам атомов движка, создаёт одна функция, названная по этому состоянию, и при каждом вызове создаёт его заново. Рабочий пример поведения показывает то же самое.

**Зачем:** A test then says which state it is about, and a state that changes its meaning changes in one place. A shared variable would not do: a slice inside it is shared by every test that reads it. The test finds a state written out twice and an object kept in a variable; whether the name fits the state is for a reader to judge.

**Доказано:** `TestSharedTestStatesHaveOneFactory`, `TestUnsharedStatesAreHeldToTheLetter`

<a id="rule-R-spec-link-embodied-vs-proven"></a>

### `R-spec-link-embodied-vs-proven`

Связь требования с написанным вручную кодом состоит из двух НЕЗАВИСИМЫХ полей, которые никогда не сливаются в одно. implemented_by называет, ГДЕ требование ВОПЛОЩЕНО (ссылка file:symbol с путём в дереве spec/ домена, модель или метод, который осуществляет формулировку), а verified_by — ГДЕ оно ДОКАЗАНО (ссылка file:test с путём, исполняемый тест, который показывает, что формулировка верна). Символ без доказывающего теста и тест без символа, который он проверяет, — неполная связь: для ENFORCED нужны обе половины (см. R-enforced-requires-enforcer-or-authored-link). Но поля отвечают на два РАЗНЫХ вопроса, их никогда не объединяют и не считают синонимами.

**Зачем:** Where a requirement is embodied and where it is proven are different questions, so one field or aliases would hide a symbol with no test or a test with no symbol. It also gives an agent modeling a domain a node to cite for what the two fields mean; how they are checked is covered elsewhere.

**Код:** [`resolveImplementedBy`](../../../../../../../internal/proposal/mutate.go), [`resolveVerifiedBy`](../../../../../../../internal/proposal/mutate.go) · **Доказано:** [`TestApply_Requirement_ImplementedByAndVerifiedByAreOrthogonal`](../../../../../../../internal/proposal/proposal_test.go) · **Опирается на:** [`R-authored-spec-links-mechanically-checked`](#rule-R-authored-spec-links-mechanically-checked), [`R-enforced-requires-enforcer-or-authored-link`](#rule-R-enforced-requires-enforcer-or-authored-link)

<a id="rule-R-structural-floor-vs-mirror-audit"></a>

### `R-structural-floor-vs-mirror-audit`

Движок удостоверяет только, что названные символ и тест существуют, выполняются и не пусты. Что тест доказывает именно сказанное в формулировке, удостоверяет читатель, и эвристика по ключевым словам НИКОГДА его не заменяет.

**Зачем:** The floor stops a hollow always-green test, but cannot stop a real passing test that tests the wrong thing; only a reader catches that. The temptation to add a keyword heuristic as one more check is the failure this stands against.

**Код:** [`checkVerifiedByTestHasTeeth`](../../../../../../../internal/invariants/authored_links.go) · **Доказано:** [`TestStructuralFloorDoesNotCatchSemanticMismatch`](../../../../../../../internal/invariants/authored_links_test.go) · **Опирается на:** [`R-authored-spec-links-mechanically-checked`](#rule-R-authored-spec-links-mechanically-checked)

<a id="rule-R-requirement-enforced"></a>

### `R-requirement-enforced`

Об утверждённом требовании, которое не называет обеспечения и при этом не является по природе прозой и ничего не ждёт, сообщается как о необеспеченном долге.

**Зачем:** A SETTLED promise with no enforcer is not actually offloaded — the operator must still watch it by hand. UNENFORCED marks the gap between a claim and its reflex so it can be closed.

**Доказано:** `TestReflectUnenforcedSettled_Fires`, `TestReflectUnenforcedSettled_InherentlyProseDoesNotCount`, `TestReflectUnenforcedSettled_FeatureBlockedDoesNotTripP0`

<a id="rule-R-enforcement-first-class"></a>

### `R-enforcement-first-class`

Уровень обеспечения (PROSE / STRUCTURAL / ENFORCED) — самостоятельное поле Requirement, а якоря в enforced_by называют инвариант check_* или функцию Test*, которые гарантируют формулировку.

**Зачем:** A stored field is authoritative: the requirement-to-enforcer bijection needs it, and a derived report would disagree with that check. Decided 2026-06-30.

**Доказано:** `check_enforced_names_invariant`, `check_bijection_r_to_enforcer`

<a id="rule-R-check-method-is-atomic"></a>

### `R-check-method-is-atomic`

Каждый инвариант `check_*` обеспечивает ровно одно правило; проверка нескольких правил делится на отдельные функции `check_*`.

**Зачем:** One rule per check keeps each enforcer auditable. Whether a function enforces exactly one rule is a judgment about its meaning that no parser can prove, so this is editorial discipline.

**Судит человек**

<a id="rule-R-enforced-names-enforcer"></a>

### `R-enforced-names-enforcer`

Требование ENFORCED называет, что его обеспечивает: проверку или тест в enforced_by либо код в implemented_by вместе с его тестом в verified_by.

**Зачем:** Naming the enforcer is what makes the guarantee auditable rather than merely claimed.

**Доказано:** `check_enforced_names_invariant`

<a id="rule-R-bijection-r-to-enforcer"></a>

### `R-bijection-r-to-enforcer`

Имена check_* у требований SETTLED ENFORCED и реестр инвариантов совпадают в обе стороны: каждое имя зарегистрировано, и каждая зарегистрированная проверка, кроме заглушек и делегирующих, названа.

**Зачем:** Each atomic claim must point to its actual machine verifier (R-operator-prompt-from-substrate). Unresolvable enforcer names break the link between claim and check and hide compoundness.

**Доказано:** `check_bijection_r_to_enforcer`

<a id="rule-R-enforced-by-resolvable"></a>

### `R-enforced-by-resolvable`

Каждая запись enforced_by требования SETTLED ENFORCED ведёт к зарегистрированному инварианту check_* или к функции Test* верхнего уровня в internal/ или cmd/.

**Зачем:** A non-empty enforced_by can still name a renamed test or a stale check. The graph then claims an enforcer that does not exist, and this shows up only when a targeted gate run falls back to the full suite. Resolvability does not prove that the test has teeth.

**Доказано:** `check_enforced_by_resolvable` · **Опирается на:** [`R-verify-closure-per-action`](change.md#rule-R-verify-closure-per-action), [`R-enforcement-first-class`](#rule-R-enforcement-first-class)

<a id="rule-R-enforcement-perimeter-baselines-guarded"></a>

### `R-enforcement-perimeter-baselines-guarded`

Сторож в среде запуска запрещает напрямую править файлы базы периметра обеспечения (базы тестов-храповиков, закрепление активного домена); разрешённые обновления идут через отдельный инструмент обновления базы.

**Зачем:** Without a guard, a ratchet can be silently defeated by editing its baseline to include the offending id, so the judged party rewrites the judge. Not implemented: the CLI has no host-hook integration and no baseline-update tool.

**Пока не доказано, ждёт:** blocked on a baseline-update tool (unregistered) + host PreToolUse hooks (not committed) · **Опирается на:** [`R-no-hand-edit-graph`](change.md#rule-R-no-hand-edit-graph)

<a id="rule-R-enforcement-perimeter-visible"></a>

### `R-enforcement-perimeter-visible`

Хэш содержимого закрепляет файлы кода периметра обеспечения: при любом изменении проверка становится КРАСНОЙ, пока базу сознательно не обновят отдельным инструментом.

**Зачем:** Enforcement code is edited legitimately, so a hard deny would be wrong, but silent weakening (such as a check that now returns nil) must be visible in the diff through a consciously updated baseline. Not implemented: there is neither a hash pin nor a baseline-update tool.

**Пока не доказано, ждёт:** blocked on a content-hash pin mechanism + a baseline-update tool (both unregistered) · **Опирается на:** [`R-no-hand-edit-graph`](change.md#rule-R-no-hand-edit-graph)
