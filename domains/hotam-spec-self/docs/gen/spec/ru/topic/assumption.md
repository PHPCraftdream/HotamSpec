<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Допущения

[Содержание](../../../SPEC.ru.md)

## Doubt

Doubt — допущение и число требований, которые на нём держатся.

**Поля:** Status (`string`), Dependents (`int`)

<a id="rule-R-doubt-threshold"></a>

### Сколько требований должно держаться на неопределённом допущении, прежде чем о нём спросят решающего — 5.

**Объект и операция:** `Doubt.Threshold`

| Результат |
|---|
| 5 |

**Исполненные проверки:** успешно 1; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-doubt-threshold`

**Зачем:** The number keeps small doubts out of the list of next actions, so that doubt which many requirements rest on stands out.

**Код:** [`Doubt.Threshold`](../../../../../../../internal/rules/attention.go) · **Доказано:** [`TestDoubtThreshold`](../../../../../../../internal/rules/attention_test.go), `TestDiagnoseSignals_P4UncertainAgingHighFanOut`, `TestDiagnoseSignals_P4UncertainAgingLowFanOut`

<a id="rule-R-uncertain-assumptions-surface"></a>

### Неопределённое допущение, на котором держится достаточно требований, выносится решающему

**Объект и операция:** `Doubt.NeedsResolver`

| Случай | Status | Dependents | Результат |
|---|---|---|---|
| doubt-under-many | UNCERTAIN | 5 | да |
| doubt-under-few | UNCERTAIN | 4 | нет |
| doubt-none | HOLDS | 9 | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-uncertain-assumptions-surface`

**Зачем:** A dead assumption raises drift fallout and a holding one is calm, but an uncertain one aged unnoticed even with dozens of requirements resting on it. The threshold of 5 dependents keeps low-impact doubt quiet and points the resolver to kill or re-affirm the assumption.

**Код:** [`Doubt.NeedsResolver`](../../../../../../../internal/rules/attention.go) · **Доказано:** [`TestDoubtNeedsResolver`](../../../../../../../internal/rules/attention_test.go), `TestDiagnoseSignals_P4UncertainAgingHighFanOut` · **Опирается на:** [`R-agent-never-lost`](attention.md#rule-R-agent-never-lost)

## Footing

Footing — обеспеченное или необеспеченное требование и допущения, на которых оно держится.

**Поля:** Enforcement (`string`), Rests (`[]Belief`)

<a id="rule-R-stale-substrate"></a>

### Обеспеченное требование, которое держится на опровергнутом допущении, устарело: его проверка может охранять неверное правило

**Объект и операция:** `Footing.IsStale`

| Случай | Enforcement | Rests | Результат |
|---|---|---|---|
| footing-dead | ENFORCED | [Status: HOLDS, Status: DEAD] | да |
| footing-alive | ENFORCED | [Status: HOLDS] | нет |
| footing-unenforced | PROSE | [Status: DEAD] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-stale-substrate`

**Зачем:** A bad habit: an enforced rule keeps running after its premise has died. Surfacing it lets the resolver notice that the check may now guard a wrong rule.

**Код:** [`Footing.IsStale`](../../../../../../../internal/rules/attention.go) · **Доказано:** [`TestFootingIsStale`](../../../../../../../internal/rules/attention_test.go), `TestReflectDeadAssumptionOnEnforcer_Fires`

## Belief

Belief — статус допущения.

**Поля:** Status (`string`)

<a id="rule-R-assumption-implements-state"></a>

### Допущение подтверждено, неопределённо, опровергнуто или служит целью, к которой идут

**Объект и операция:** `Belief.IsKnown`

| Случай | Status | Результат |
|---|---|---|
| belief-holds | HOLDS | да |
| belief-uncertain | UNCERTAIN | да |
| belief-dead | DEAD | да |
| belief-aim | IMPLEMENTS | да |
| belief-unknown | PROBABLY | нет |

**Исполненные проверки:** успешно 5; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-assumption-implements-state`

**Зачем:** Resolver verdict 2026-07-03: a status is needed for what we are trying and want to make true. HOLDS, UNCERTAIN and DEAD answer "is this true?"; IMPLEMENTS answers "do we want it true and work toward it?". So it is not unresolved doubt or a broken premise, and every change into or out of it needs a human signature, except a move to UNCERTAIN.

**Код:** [`Belief.IsKnown`](../../../../../../../internal/rules/node.go) · **Доказано:** [`TestBeliefIsKnown`](../../../../../../../internal/rules/node_test.go), `check_assumption_status_valid` · **Опирается на:** [`R-conflict-is-connector-node`](conflict.md#rule-R-conflict-is-connector-node)

## Formula

Formula — машинная проверка, записанная рядом с допущением, если она есть.

**Поля:** Written (`bool`), Text (`string`)

<a id="rule-R-machine-check-syntactic"></a>

### Машинной проверки у допущения либо нет, либо она не пуста; движок её не запускает

**Объект и операция:** `Formula.IsAbsentOrReal`

| Случай | Written | Text | Результат |
|---|---|---|---|
| formula-absent | нет | "" | да |
| formula-written | да | latency_ms < 200 | да |
| formula-blank | да |   | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-machine-check-syntactic`

**Зачем:** The field machine_check is the seam for a later layer that evaluates assumptions; a set-but-blank value would claim a formula exists where none does. The check rejects only that: the engine does not parse or run the formula.

**Код:** [`Formula.IsAbsentOrReal`](../../../../../../../internal/rules/node.go) · **Доказано:** [`TestFormulaIsAbsentOrReal`](../../../../../../../internal/rules/node_test.go), `check_assumption_machine_checks_syntactic` · **Опирается на:** [`R-stale-substrate`](#rule-R-stale-substrate)

## Aspiration

Aspiration — допущение, к которому идут, и число дней с последней отметки о нём.

**Поля:** AgeDays (`int`)

<a id="rule-R-aspiration-decay-days"></a>

### Сколько дней стремление может стоять без нового подтверждения — 14.

**Объект и операция:** `Aspiration.DecayDays`

| Результат |
|---|
| 14 |

**Исполненные проверки:** успешно 1; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-aspiration-decay-days`

**Зачем:** An aspiration is never counted as doubt or as a dead premise, so only age brings it back. The limit sets how long it may go unaffirmed.

**Код:** [`Aspiration.DecayDays`](../../../../../../../internal/rules/signal.go) · **Доказано:** [`TestAspirationDecayDays`](../../../../../../../internal/rules/signal_test.go), `TestReflectImplementsDecay_Fires`, `TestReflectImplementsDecay_DoesNotFireRecent`

<a id="rule-R-aspiration-is-decayed"></a>

### Стремление, которое слишком долго не подтверждали, выносится читателю: подтвердить или отказаться

**Объект и операция:** `Aspiration.IsDecayed`

| Случай | AgeDays | Результат |
|---|---|---|
| aspiration-old | 15 | да |
| aspiration-recent | 14 | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-aspiration-is-decayed`

**Зачем:** An aspiration nobody affirms ages silently. Without this rule an abandoned aim would stay on the books as work in progress.

**Код:** [`Aspiration.IsDecayed`](../../../../../../../internal/rules/signal.go) · **Доказано:** [`TestAspirationIsDecayed`](../../../../../../../internal/rules/signal_test.go), `TestReflectImplementsDecay_Fires`, `TestReflectImplementsDecay_NonImplementsSkipped`

## Требования

<a id="rule-R-assumption-transition-kind-exists"></a>

### `R-assumption-transition-kind-exists`

В протоколе предложений есть вид ProposedAssumptionTransition (kind='AssumptionTransition'): через `hotam apply-proposal` он меняет статус существующего допущения (HOLDS/UNCERTAIN/DEAD/IMPLEMENTS) на месте, дописывает причину к его тексту и никогда не удаляет узел.

**Зачем:** Without a way to change status, a dead assumption could never be marked and its fallout would never fire; the reason is appended so the falsification trail survives. DEAD and HOLDS need a human signature because they kill a premise or silence a review signal; UNCERTAIN only raises a question, so the agent may present it alone.

**Доказано:** `TestApply_AssumptionTransition_Dead` · **Опирается на:** [`R-conflict-is-connector-node`](conflict.md#rule-R-conflict-is-connector-node)

<a id="rule-R-confront-includes-aspirations"></a>

### `R-confront-includes-aspirations`

На шаге CONFRONT оператор сверяет каждое изменение не только с правилами SETTLED, но и с целями графа, стремлениями IMPLEMENTS и ценностями, и сообщает о любом противоречии до записи.

**Зачем:** An aspiration stays alive only if it is checked at the moment of each change; a calendar timer cannot measure that (resolver verdict 2026-07-05). The lexical confront tool cannot see a contradiction with values, so this is the operator's own discipline.

**Судит человек**
