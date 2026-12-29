<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# История и отклонённые идеи

[Содержание](../../../SPEC.ru.md)

## Rejection

Rejection — статус требования, записанное обоснование и требования, которые его заменяют.

**Поля:** Status (`string`), Why (`string`), Successors (`[]string`)

<a id="rule-R-recently-rejected-surfaced"></a>

### Отклонённое требование с записанной заменой годится для короткого списка недавно отклонённых

**Объект и операция:** `Rejection.IsSurfaced`

| Случай | Status | Why | Successors | Результат |
|---|---|---|---|---|
| rejection-replaced | REJECTED | "" | [R-ship-weekly] | да |
| rejection-marked | REJECTED | REJECTED — REPLACES R-ship-daily | [] | да |
| rejection-without-successor | REJECTED | nobody wants it | [] | нет |
| rejection-not-rejected | SETTLED | "" | [R-ship-weekly] | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-recently-rejected-surfaced`

**Зачем:** Before proposing an architectural change the operator sees what was already rejected, so dead ideas are not re-derived without citing their replacement.

**Код:** [`Rejection.IsSurfaced`](../../../../../../../internal/rules/crystal.go) · **Доказано:** [`TestRejectionIsSurfaced`](../../../../../../../internal/rules/crystal_test.go), `TestRenderRecentlyRejectedBlock_SurfacesEveryMarkerCarrier`

## Discard

Discard — статус требования.

**Поля:** Status (`string`)

<a id="rule-R-history-generated-from-rejected"></a>

### История хранит каждое отклонённое требование

**Объект и операция:** `Discard.IsHistory`

| Случай | Status | Результат |
|---|---|---|
| history-rejected | REJECTED | да |
| history-settled | SETTLED | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-history-generated-from-rejected`

**Зачем:** REJECTED requirements are the historian's primary source for design dead-ends.

**Код:** [`Discard.IsHistory`](../../../../../../../internal/rules/crystal.go) · **Доказано:** [`TestDiscardIsHistory`](../../../../../../../internal/rules/crystal_test.go), `TestBuildHistory_ByteIdenticalToFixture`

## Ruling

Ruling — текст жизненного цикла конфликта.

**Поля:** Lifecycle (`string`)

<a id="rule-R-history-generated-from-decided"></a>

### История перечисляет каждый конфликт, который сейчас решён или отложен

**Объект и операция:** `Ruling.IsHistory`

| Случай | Lifecycle | Результат |
|---|---|---|
| history-decided | DECIDED(ship weekly) | да |
| history-parked | REVISIT_WHEN(the team doubles) | да |
| history-detected | DETECTED | нет |
| history-held-open | HELD(both sides stand) | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-history-generated-from-decided`

**Зачем:** Conflict decisions are the historian's primary source for resolved tensions.

**Код:** [`Ruling.IsHistory`](../../../../../../../internal/rules/crystal.go) · **Доказано:** [`TestRulingIsHistory`](../../../../../../../internal/rules/crystal_test.go), `TestBuildHistory_ByteIdenticalToFixture`

## Revision

Revision — одна запись истории требования и последняя дата перед ней.

**Поля:** At (`string`), Summary (`string`), Previous (`string`)

<a id="rule-R-revision-is-dated"></a>

### Запись истории требования несёт свою дату

**Объект и операция:** `Revision.IsDated`

| Случай | At | Summary | Previous | Результат |
|---|---|---|---|---|
| revision-dated | 2026-07-01 | "" | "" | да |
| revision-undated | "" | claim reworded | "" | нет |
| revision-date-is-a-word | TBD | "" | "" | нет |
| revision-date-with-a-tail | 2026-07-01banana | "" | "" | нет |
| revision-with-time-of-day | 2026-07-01T10:00:00Z | "" | "" | да |
| revision-blank-date |   | "" | "" | нет |

**Исполненные проверки:** успешно 6; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-revision-is-dated`

**Зачем:** An undated entry has no place in the history.

**Код:** [`Revision.IsDated`](../../../../../../../internal/rules/history.go) · **Доказано:** [`TestRevisionIsDated`](../../../../../../../internal/rules/history_test.go), `check_requirement_history_wellformed`

<a id="rule-R-revision-says-what-changed"></a>

### Запись истории требования говорит, что изменилось

**Объект и операция:** `Revision.SaysWhatChanged`

| Случай | At | Summary | Previous | Результат |
|---|---|---|---|---|
| revision-told | "" | claim reworded | "" | да |
| revision-silent | 2026-07-01 | "" | "" | нет |
| revision-blank-summary | "" |   | "" | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-revision-says-what-changed`

**Зачем:** An entry that says nothing does not explain the change.

**Код:** [`Revision.SaysWhatChanged`](../../../../../../../internal/rules/history.go) · **Доказано:** [`TestRevisionSaysWhatChanged`](../../../../../../../internal/rules/history_test.go), `check_requirement_history_wellformed`

<a id="rule-R-revision-is-not-backdated"></a>

### Датированная запись истории требования не старше предыдущих дат

**Объект и операция:** `Revision.IsInOrder`

| Случай | At | Summary | Previous | Результат |
|---|---|---|---|---|
| revision-same-day-without-time | 2026-07-01 | "" | 2026-07-01T10:00:00Z | да |
| revision-later | 2026-07-02 | "" | 2026-07-01 | да |
| revision-same-day | 2026-07-01 | "" | 2026-07-01 | да |
| revision-without-a-place | "" | "" | 2026-07-01 | да |
| revision-backwards | 2026-06-30 | "" | 2026-07-01 | нет |

**Исполненные проверки:** успешно 5; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-revision-is-not-backdated`

**Зачем:** The history is append-only, so its dates never go back.

**Код:** [`Revision.IsInOrder`](../../../../../../../internal/rules/history.go) · **Доказано:** [`TestRevisionIsInOrder`](../../../../../../../internal/rules/history_test.go), `check_requirement_history_wellformed`

## Требования

<a id="rule-R-rejected-preserved-not-deleted"></a>

### `R-rejected-preserved-not-deleted`

Отклонённые требования помечаются REJECTED и остаются в графе как история; их никогда не удаляют.

**Требование, потерявшее свой код, не может исчезнуть: оно остаётся в графе отклонённым**

- Дано: граф с одним утверждённым требованием, которое получено из кода (requirement=Total — 5.)
- Дано: затем этот код удаляют
- Когда синхронизация сравнивает код с графом
- Тогда синхронизация отказана — **выполнено**
- Тогда отказ называет потерянное требование и просит объявить его отклонённым — **выполнено**
- Когда автор объявляет требование отклонённым и запускает сравнение снова
- Тогда синхронизация больше не отказана — **выполнено**
- Когда граф синхронизируют
- Тогда требование по-прежнему в графе — **выполнено**
- Тогда оно помечено отклонённым и сохраняет свою формулировку — **выполнено**
- Когда более поздняя синхронизация его уже не упоминает
- Тогда отклонённое требование всё равно не удалено — **выполнено**

**Зачем:** Anti-relitigation. Without preserved REJECTED, the same dead ideas re-surface every quarter. The historian role depends on this preservation.

**Код:** [`refuseLostAtoms`](../../../../../../../cmd/hotam/sync_lost.go), [`SyncGraphFrom`](../../../../../../../internal/selfspec/sync.go) · **Доказано:** [`TestSync_LostRequirementIsRefusedThenKeptRejected`](../../../../../../../cmd/hotam/sync_lost_test.go), `TestApply_Rejection`
