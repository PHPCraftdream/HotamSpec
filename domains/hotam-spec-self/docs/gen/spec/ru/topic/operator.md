<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Операторы и их пределы

[Содержание](../../../SPEC.ru.md)

## OperatorStage

OperatorStage — текст жизненного цикла оператора.

**Поля:** Lifecycle (`string`)

<a id="rule-R-lifecycle-validates-operator"></a>

### Оператор действует, перегружен, передал работу или завершил её

**Объект и операция:** `OperatorStage.IsKnown`

| Случай | Lifecycle | Результат |
|---|---|---|
| operator-active | ACTIVE | да |
| operator-saturated | SATURATED | да |
| operator-delegated | DELEGATED | да |
| operator-retired | RETIRED | да |
| operator-unknown-state | ASLEEP | нет |

**Исполненные проверки:** успешно 5; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-lifecycle-validates-operator`

**Зачем:** The state says whether an operator can take work. An unknown one leaves that undecided.

**Код:** [`OperatorStage.IsKnown`](../../../../../../../internal/rules/operator.go) · **Доказано:** [`TestOperatorStageIsKnown`](../../../../../../../internal/rules/operator_test.go), `check_operator_lifecycle_in_lifecycle`

## Actor

Actor — оператор рядом с людьми его графа.

**Поля:** Stakeholder (`string`), Stakeholders (`[]string`)

<a id="rule-R-operator-references-stakeholder"></a>

### Оператор действует за заинтересованную сторону графа

**Объект и операция:** `Actor.ActsForStakeholder`

| Случай | Stakeholder | Stakeholders | Результат |
|---|---|---|---|
| actor-for-stakeholder | carol | [alice, carol] | да |
| actor-for-stranger | mallory | [alice, carol] | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-operator-references-stakeholder`

**Зачем:** An operator acts for a person. Without a real stakeholder behind it, no one answers for what it does.

**Код:** [`Actor.ActsForStakeholder`](../../../../../../../internal/rules/operator.go) · **Доказано:** [`TestActorActsForStakeholder`](../../../../../../../internal/rules/operator_test.go), `check_no_dangling_operator_refs`

## Delegate

Delegate — оператор рядом с тем, кому он отвечает.

**Поля:** ID (`string`), HasParent (`bool`), Parent (`string`), Operators (`[]string`)

<a id="rule-R-operator-may-have-parent"></a>

### Оператор — корневой или отвечает другому оператору графа

**Объект и операция:** `Delegate.HasPlace`

| Случай | ID | HasParent | Parent | Operators | Результат |
|---|---|---|---|---|---|
| delegate-root | OP-director | нет | "" | [OP-director] | да |
| delegate-child | OP-billing | да | OP-director | [OP-director, OP-billing] | да |
| delegate-orphan | OP-billing | да | OP-gone | [OP-director, OP-billing] | нет |
| delegate-of-itself | OP-billing | да | OP-billing | [OP-director, OP-billing] | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-operator-may-have-parent`

**Зачем:** Structural via the Operator.parent field type.

**Код:** [`Delegate.HasPlace`](../../../../../../../internal/rules/operator.go) · **Доказано:** [`TestDelegateHasPlace`](../../../../../../../internal/rules/operator_test.go), `check_no_dangling_operator_refs`

## Load

Load — сколько оператор держит в контексте рядом с его пределом.

**Поля:** Limit (`int`), Size (`int`)

<a id="rule-R-context-budget-rule"></a>

### То, что оператор держит в контексте, не превышает его предела; предел 0 или меньше означает, что предела нет

**Объект и операция:** `Load.IsWithinLimit`

| Случай | Limit | Size | Результат |
|---|---|---|---|
| load-below | 100 | 99 | да |
| load-at-limit | 100 | 100 | да |
| load-unlimited | 0 | 5000 | да |
| load-negative-limit | -1 | 5000 | да |
| load-over | 100 | 101 | нет |

**Исполненные проверки:** успешно 5; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-context-budget-rule`

**Зачем:** An operator must be told when what it holds in context outgrows its limit. The metered thing is the resident crystal, not the graph node count, which would penalize the very act of crystallizing or keeping rejected history. Only a limit in crystal characters or in nodes is measured; one in tokens or complexity is recorded, and nothing compares it.

**Код:** [`Load.IsWithinLimit`](../../../../../../../internal/rules/operator.go) · **Доказано:** [`TestLoadIsWithinLimit`](../../../../../../../internal/rules/operator_test.go), `check_operator_within_budget`

## Требования

<a id="rule-R-operator-is-frozen-dataclass"></a>

### `R-operator-is-frozen-dataclass`

Id каждого оператора несёт типизированный якорь 'OP-'.

**Зачем:** Operator is its own type with its own anchor. The '-frozen-dataclass' part of the ID is historical: Go has no frozen types, and changing fields only through proposals is covered by R-no-hand-edit-graph.

**Доказано:** `check_typed_anchors_operator`

<a id="rule-R-operator-has-context-budget"></a>

### `R-operator-has-context-budget`

У оператора есть ContextBudget: предел, где 0 означает «без предела», и мера; оператор сверх положительного предела — нарушение.

**Зачем:** An operator's load must be bounded and visible; check_operator_within_budget validates the budget. A budget of 0 means unbounded, and the check skips it.

**Доказано:** `check_operator_within_budget`

<a id="rule-R-context-bounded-delegation"></a>

### `R-context-bounded-delegation`

Оператору, который превысил бюджет, предлагается сначала кристаллизовать знание, а если этого мало — передать ограниченный поддомен подоператору (горизонтальный рычаг).

**Зачем:** This makes the methodology scale-free: an agent is never overloaded. The engine only reports the breach and names the way out; it does not split a domain, and spawning sub-operators is a frozen aspect.

**Доказано:** `check_operator_within_budget`, `TestReflectOverBudgetOperators_NodeCountFires`

<a id="rule-R-crystallize-before-split"></a>

### `R-crystallize-before-split`

При перегрузке оператор сначала кристаллизует, затем измеряет заново и передаёт часть работы, только если бюджет всё ещё превышен.

**Зачем:** Splitting is for irreducible size, crystallizing is for knowledge not yet offloaded: splitting first fragments knowledge that could have been freed in place, so delegation is the lever of last resort.

**Судит человек**

<a id="rule-R-working-vs-substrate-budget"></a>

### `R-working-vs-substrate-budget`

Бюджет контекста ограничивает только РАБОЧИЙ запас ещё не кристаллизованных знаний; кристаллизованный субстрат свободен и не ограничен.

**Зачем:** Only knowledge not yet offloaded competes for context; bounding the substrate would punish crystallizing, the act the budget is meant to reward. This is a design principle no test could prove; its mechanical teeth are in R-context-budget-rule.

**Судит человек**

<a id="rule-R-budget-measure"></a>

### `R-budget-measure`

Бюджет контекста с мерой CRYSTAL_CHARS сравнивается с размером созданного кристалла домена в символах.

**Зачем:** Resolver verdict 2026-07-02: the budget is probably the size of business requirements, better in bytes or tokens. Counting nodes charges an operator for the crystallized substrate, which is meant to be free, so it remains only as a legacy opt-in; tokens wait for a host that exposes them.

**Доказано:** `check_operator_within_budget`

<a id="rule-R-operator-type-vs-facet"></a>

### `R-operator-type-vs-facet`

Оператор — самостоятельный узел графа, а не сторона Stakeholder: с id 'OP-', бюджетом контекста и необязательным родительским оператором.

**Зачем:** A Stakeholder facet cannot carry a context budget or own a Goal, and keeping the party apart from the acting facet prevents conflating the two. The checks cover the anchor, the budget limit and the parent reference. Decided 2026-06-30.

**Доказано:** `check_typed_anchors_operator`, `check_operator_within_budget`, `check_no_dangling_operator_refs`

<a id="rule-R-backend-scope"></a>

### `R-backend-scope`

Фреймворк не называет целевых сред: ядро (граф, JSON-предложения, CLI, тесты Go) нейтрально к ним по построению, а подстройка оболочки — забота агента, который фреймворк принимает.

**Зачем:** Building a backend protocol now would be speculative engineering against hypothetical backends; each adopting agent can adapt the surface itself (resolver verdict 2026-07-02). This is a design stance no check can verify; its checkable part, no third-party imports, is R-core-imports-stdlib-or-hotam-spec-only.

**Судит человек**

<a id="rule-R-scope-is-projection"></a>

### `R-scope-is-projection`

Поддомен оператора — вычисляемая ПРОЕКЦИЯ (набор id, отобранный по префиксу из общего графа) и никогда не копия узлов.

**Зачем:** A strict partition forbids shared objects and so deliberate cross-cutting delegation, while hand-declared borders drift from the graph. A view computed by id prefix copies nothing and cannot fork from the single source.

**Доказано:** `TestProjectScopeIsIDProjectionNotCopy`

<a id="rule-R-scope-overlap-generated"></a>

### `R-scope-overlap-generated`

Когда области двух операторов содержат один узел, пересечение вычисляется, а не скрывается и не сливается молча; показ этого пересечения в кристалле каждого оператора отложен, пока не появится настоящий второй оператор.

**Зачем:** A hidden or silently merged overlap would let two operators treat one node as solely theirs. The overlap is computed today; there is no per-agent crystal to render it into while only one operator exists.

**Доказано:** `TestScopeOverlapNodeIDs_DeterministicIntersection`

<a id="rule-R-overlap-single-presenter"></a>

### `R-overlap-single-presenter`

Для каждого узла, на который претендуют области двух и более операторов, однозначно определяется ровно один представляющий.

**Зачем:** A contested node needs one presenter chosen by a stable rule, independent of declaration order: the lexicographically first operator id. No check proves this: the existing one can never report a violation.

**Пока не доказано, ждёт:** blocked on a second operator with an overlapping scope (frozen aspect); until then no check can observe two presenters
