<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Поэтапные просмотры

[Содержание](../../../SPEC.ru.md)

## Postponement

Postponement — этап, который требование ещё не прошло, и конфликты его графа.

**Поля:** State (`string`), Reason (`string`), Conflicts (`[]string`)

<a id="rule-R-deferred-gate-names-its-reason"></a>

### Отложенный этап называет свою причину

**Объект и операция:** `Postponement.HasReason`

| Случай | State | Reason | Conflicts | Результат |
|---|---|---|---|---|
| postponed-with-reason | DEFERRED | waits for the load test | [] | да |
| postponed-not-at-all | SIGNED | "" | [] | да |
| postponed-silently | DEFERRED |   | [] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-deferred-gate-names-its-reason`

**Зачем:** A deferral without a reason cannot be reopened when the reason goes away.

**Код:** [`Postponement.HasReason`](../../../../../../../internal/rules/stage.go) · **Доказано:** [`TestPostponementHasReason`](../../../../../../../internal/rules/stage_test.go), `check_gate_signoff_deferred_reason_present` · **Опирается на:** [`R-gate-signoff-single-carrier`](#rule-R-gate-signoff-single-carrier)

<a id="rule-R-deferred-gate-names-a-real-conflict"></a>

### Каждый конфликт, названный в причине отложенного этапа, существует

**Объект и операция:** `Postponement.NamesRealConflict`

| Случай | State | Reason | Conflicts | Результат |
|---|---|---|---|---|
| postponed-by-a-part-number | DEFERRED | waits for USB-C-2 certification | [] | да |
| postponed-by-a-document | DEFERRED | waits for RFC-20251231 | [] | да |
| postponed-by-a-conflict-with-a-wrong-letter | DEFERRED | blocked by C-0e8eb1bg | [C-0e8eb1bb] | нет |
| postponed-by-a-mistyped-conflict | DEFERRED | blocked by C-0e8eb1b | [C-0e8eb1bb] | нет |
| postponed-by-conflict | DEFERRED | blocked by C-0e8eb1bb | [C-0e8eb1bb] | да |
| postponed-naming-no-conflict | DEFERRED | waits for the load test | [] | да |
| passed-stage-ignores-the-conflict | SIGNED | blocked by C-00000001 | [] | да |
| postponed-by-missing-conflict | DEFERRED | blocked by C-00000001 | [C-0e8eb1bb] | нет |
| postponed-by-one-missing-of-two | DEFERRED | blocked by C-0e8eb1bb and C-00000001 | [C-0e8eb1bb] | нет |

**Исполненные проверки:** успешно 9; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-deferred-gate-names-a-real-conflict`

**Зачем:** A reference to a missing conflict looks resolved and leads nowhere. Any word that starts with C- and has a digit counts as a reference, so a mistyped id is caught too.

**Код:** [`Postponement.NamesRealConflict`](../../../../../../../internal/rules/stage.go) · **Доказано:** [`TestPostponementNamesRealConflict`](../../../../../../../internal/rules/stage_test.go), `check_gate_signoff_deferred_conflict_resolves` · **Опирается на:** [`R-gate-signoff-single-carrier`](#rule-R-gate-signoff-single-carrier)

## Passage

Passage — этап, через который человек пропустил требование.

**Поля:** State (`string`), DecidedBy (`string`), Words (`string`), Evidence (`[]string`), Stakeholders (`[]string`)

<a id="rule-R-signed-gate-names-its-signer"></a>

### Пройденный этап называет, кто дал решение

**Объект и операция:** `Passage.NamesSigner`

| Случай | State | DecidedBy | Words | Evidence | Stakeholders | Результат |
|---|---|---|---|---|---|---|
| passage-signed | SIGNED | carol | "" | [] | [] | да |
| passage-postponed-needs-no-signer | DEFERRED | "" | "" | [] | [] | да |
| passage-by-nobody | SIGNED | "" | Approved. | [] | [] | нет |
| passage-by-a-blank-name | SIGNED |   | "" | [] | [] | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-signed-gate-names-its-signer`

**Зачем:** A signature nobody can be asked about is not a decision.

**Код:** [`Passage.NamesSigner`](../../../../../../../internal/rules/stage.go) · **Доказано:** [`TestPassageNamesSigner`](../../../../../../../internal/rules/stage_test.go), `check_gate_signoff_signed_has_provenance` · **Опирается на:** [`R-gate-signoff-single-carrier`](#rule-R-gate-signoff-single-carrier)

<a id="rule-R-signed-gate-keeps-the-words"></a>

### Пройденный этап хранит слова решения

**Объект и операция:** `Passage.KeepsWords`

| Случай | State | DecidedBy | Words | Evidence | Stakeholders | Результат |
|---|---|---|---|---|---|---|
| passage-with-words | SIGNED | "" | Approved. | [] | [] | да |
| passage-postponed-needs-no-words | DEFERRED | "" | "" | [] | [] | да |
| passage-without-words | SIGNED | "" |   | [] | [] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-signed-gate-keeps-the-words`

**Зачем:** The words show what was actually approved.

**Код:** [`Passage.KeepsWords`](../../../../../../../internal/rules/stage.go) · **Доказано:** [`TestPassageKeepsWords`](../../../../../../../internal/rules/stage_test.go), `check_gate_signoff_signed_has_provenance` · **Опирается на:** [`R-gate-signoff-single-carrier`](#rule-R-gate-signoff-single-carrier)

<a id="rule-R-signed-gate-carries-evidence"></a>

### Пройденный этап несёт хотя бы одно непустое свидетельство

**Объект и операция:** `Passage.CarriesEvidence`

| Случай | State | DecidedBy | Words | Evidence | Stakeholders | Результат |
|---|---|---|---|---|---|---|
| passage-with-evidence | SIGNED | "" | "" | [docs/review.md] | [] | да |
| passage-postponed-needs-no-evidence | DEFERRED | "" | "" | [] | [] | да |
| passage-blank-evidence | SIGNED | "" | "" | [ ] | [] | нет |
| passage-without-evidence | SIGNED | "" | "" | [] | [] | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-signed-gate-carries-evidence`

**Зачем:** Evidence lets a later reader check why the stage was passed.

**Код:** [`Passage.CarriesEvidence`](../../../../../../../internal/rules/stage.go) · **Доказано:** [`TestPassageCarriesEvidence`](../../../../../../../internal/rules/stage_test.go), `check_gate_signoff_signed_has_provenance` · **Опирается на:** [`R-gate-signoff-single-carrier`](#rule-R-gate-signoff-single-carrier)

<a id="rule-R-signed-gate-signer-is-known"></a>

### Человек, который пропустил требование через этап, — заинтересованная сторона графа

**Объект и операция:** `Passage.IsByStakeholder`

| Случай | State | DecidedBy | Words | Evidence | Stakeholders | Результат |
|---|---|---|---|---|---|---|
| passage-by-stakeholder | SIGNED | carol | "" | [] | [alice, carol] | да |
| passage-postponed-by-stranger | DEFERRED | mallory | "" | [] | [] | да |
| passage-signer-not-named | SIGNED | "" | "" | [] | [] | да |
| passage-by-stranger | SIGNED | mallory | "" | [] | [alice, carol] | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-signed-gate-signer-is-known`

**Зачем:** A name the graph does not know cannot be traced to an accountable person.

**Код:** [`Passage.IsByStakeholder`](../../../../../../../internal/rules/stage.go) · **Доказано:** [`TestPassageIsByStakeholder`](../../../../../../../internal/rules/stage_test.go), `check_gate_signoff_decided_by_is_known_stakeholder` · **Опирается на:** [`R-gate-signoff-single-carrier`](#rule-R-gate-signoff-single-carrier)

## Step

Step — один этап, пройденный в прогоне, порядок этапов и уже пройденные.

**Поля:** Stage (`string`), Order (`[]string`), Passed (`[]string`)

<a id="rule-R-gate-signoff-single-carrier"></a>

### Если этап подписан в прогоне, все более ранние этапы подписаны в том же прогоне

**Объект и операция:** `Step.IsInOrder`

| Случай | Stage | Order | Passed | Результат |
|---|---|---|---|---|
| step-first | draft | [draft, review, release] | [] | да |
| step-next | review | [draft, review, release] | [draft] | да |
| step-skips-review | release | [draft, review, release] | [draft] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-gate-signoff-single-carrier`

**Зачем:** When gate passage is recorded as prose in History entries, manifest goals and Process why-texts, the copies drift apart. So each passage is recorded only as a gate_signoffs entry on the requirement, and this rule keeps the entries of one run in order. A stage once signed in the run counts as passed, even if a later entry puts it off. The order is checked only for a domain that declares gate_stage_order; hotam-spec-self declares none and carries no gate_signoffs.

**Код:** [`Step.IsInOrder`](../../../../../../../internal/rules/stage.go) · **Доказано:** [`TestStepIsInOrder`](../../../../../../../internal/rules/stage_test.go), `check_gate_signoff_monotonic`

## GatePlace

GatePlace — подписанный этап и порядок этапов, который объявляет домен.

**Поля:** Stage (`string`), Order (`[]string`)

<a id="rule-R-acceptance-stage-outside-gate-order"></a>

### Подписанный этап из объявленного порядка проверяется в свою очередь; приёмка может стоять вне порядка, любой другой пропущенный в нём этап считается необъявленным

**Объект и операция:** `GatePlace.Treatment`

| Случай | Stage | Order | Результат |
|---|---|---|---|
| gate-place-declared | review | [draft, review] | проверяется по порядку |
| gate-place-acceptance-declared | acceptance | [draft, acceptance] | проверяется по порядку |
| gate-place-acceptance-outside | acceptance | [draft, review] | стоит вне порядка |
| gate-place-typo | reveiw | [draft, review] | не объявлен |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-acceptance-stage-outside-gate-order`

**Зачем:** T-21: decision T-8 lets a domain make acceptance a gate by declaring it in its gate_stage_order and keeps it a signal otherwise. Without this exception a domain with its own stages (P-G0..P-G4) could not record that its analyst accepted a rule, because an undeclared stage reads as a typo. Decided under delegation DG-5. check_gate_signoff_monotonic applies it to SIGNED gate_signoffs against gate_stage_order: an undeclared stage is reported, the acceptance signal is not.

**Код:** [`GatePlace.Treatment`](../../../../../../../internal/rules/stage.go) · **Доказано:** [`TestGatePlaceTreatment`](../../../../../../../internal/rules/stage_test.go), `check_gate_signoff_monotonic`, `TestCheckGateSignoffMonotonic_AcceptanceOutsideTheOrderIsASignal` · **Опирается на:** [`R-gate-signoff-single-carrier`](#rule-R-gate-signoff-single-carrier)

## Требования

<a id="rule-R-gate-cohort-explicit-denominator"></a>

### `R-gate-cohort-explicit-denominator`

Когда домен объявил gate_cohort, проверка gate_signoff_count считает требование этой группы, которое на этапе ни разу не оценивали, непройденным и отказывается складывать подтверждения разных прогонов, если не назван прогон.

_Ещё не принято: DRAFT._

**Зачем:** A requirement that was never assessed at a stage has no signoff record, so it is neither signed nor deferred and 'all passed' can be true while it was skipped. The cohort is declared explicitly because counting every requirement would include rejected ones and meta-requirements that never pass through the pipeline. Without gate_cohort the denominator stays signed plus deferred, so a never-assessed requirement remains invisible. Mixing pipeline runs silently would conflate distinct executions.

**Код:** [`CohortCount`](../../../../../../../internal/graphfacts/facts.go), [`evalOrientationAssert`](../../../../../../../internal/invariants/orientation_faq_assert.go) · **Пока не доказано** · **Опирается на:** [`R-orientation-faq-answerable`](crystal.md#rule-R-orientation-faq-answerable)
