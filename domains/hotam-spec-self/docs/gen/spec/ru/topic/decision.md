<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Решения и подтверждения

[Содержание](../../../SPEC.ru.md)

## Judge

Judge — человек, который решает конфликт, и владельцы его требований.

**Поля:** Person (`string`), MemberOwners (`[]string`)

<a id="rule-R-resolver-distinct-from-owners"></a>

### Конфликт решает человек, который не владеет ни одним из его требований

**Объект и операция:** `Judge.IsOutside`

| Случай | Person | MemberOwners | Результат |
|---|---|---|---|
| judge-outsider | carol | [alice, bob] | да |
| judge-owns-a-side | alice | [alice, bob] | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-resolver-distinct-from-owners`

**Зачем:** A tension lives BETWEEN stakeholders; if the resolver owned a side, the tension would be judged by an interested party and quietly resolved in their favor. The structural twin of R-ai-presents-not-decides. That the resolver is a stakeholder of the graph at all is checked apart, by check_no_dangling_conflict_refs.

**Код:** [`Judge.IsOutside`](../../../../../../../internal/rules/conflict.go) · **Доказано:** [`TestJudgeIsOutside`](../../../../../../../internal/rules/conflict_test.go), `check_resolver_not_a_member_owner`

## ActingJudge

ActingJudge — оператор, названный решающим, и операторы, которые действуют за владельцев требований конфликта.

**Поля:** Resolver (`string`), MemberOperators (`[]string`)

<a id="rule-R-operator-not-self-approve"></a>

### Оператор не решает конфликт, в котором требованием владеет сторона, за которую он действует

**Объект и операция:** `ActingJudge.IsOutside`

| Случай | Resolver | MemberOperators | Результат |
|---|---|---|---|
| operator-outsider | OP-carol | [OP-alice] | да |
| operator-approves-itself | OP-alice | [OP-alice] | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-operator-not-self-approve`

**Зачем:** M36 — the reflexive twin of check_resolver_not_a_member_owner. An Operator is the acting facet of a Stakeholder; the resolver-distinct boundary applies through that facet so an Operator cannot self-ratify decisions on its own party's side. Structurally enforced.

**Код:** [`ActingJudge.IsOutside`](../../../../../../../internal/rules/conflict.go) · **Доказано:** [`TestActingJudgeIsOutside`](../../../../../../../internal/rules/conflict_test.go), `check_operator_resolver_not_self`

## Outcome

Outcome — чем кончился конфликт и что из него вышло.

**Поля:** Lifecycle (`string`), Derived (`[]string`)

<a id="rule-R-decided-conflict-justifies-itself"></a>

### Решённый конфликт записывает причину в скобках или называет требование, к которому он привёл

**Объект и операция:** `Outcome.IsJustified`

| Случай | Lifecycle | Derived | Результат |
|---|---|---|---|
| outcome-with-reason | DECIDED(ship weekly) | [] | да |
| outcome-with-derived | DECIDED | [R-ship-weekly] | да |
| outcome-not-decided-yet | DETECTED | [] | да |
| outcome-silent | DECIDED | [] | нет |
| outcome-empty-reason | DECIDED( ) | [] | нет |
| outcome-reason-without-parentheses | DECIDED: ship weekly | [] | нет |

**Исполненные проверки:** успешно 6; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-decided-conflict-justifies-itself`

**Зачем:** Anti-relitigation — a DECIDED conflict without recorded reasoning gets re-litigated. Distinct from R-decided-needs-human-signoff (about decided_by attribution) — this is about the resolution's justification.

**Код:** [`Outcome.IsJustified`](../../../../../../../internal/rules/conflict.go) · **Доказано:** [`TestOutcomeIsJustified`](../../../../../../../internal/rules/conflict_test.go), `check_decided_has_rationale_or_derived`

## Decider

Decider — человек, названный у конфликта, который люди решили, отложили или держат открытым.

**Поля:** Lifecycle (`string`), DecidedBy (`string`), Stakeholders (`[]string`)

<a id="rule-R-decided-needs-human-signoff"></a>

### Решённый, отложенный или удерживаемый открытым конфликт называет человека, который это сделал

**Объект и операция:** `Decider.IsNamed`

| Случай | Lifecycle | DecidedBy | Stakeholders | Результат |
|---|---|---|---|---|
| decider-named | DECIDED(ship weekly) | carol | [] | да |
| decider-not-needed-yet | ACKNOWLEDGED | "" | [] | да |
| decider-missing-decided | DECIDED(ship weekly) | "" | [] | нет |
| decider-blank-name | DECIDED(ship weekly) |   | [] | нет |
| decider-missing-parked | REVISIT_WHEN(a defect ships) | "" | [] | нет |
| decider-missing-held | HELD(both sides stand) | "" | [] | нет |

**Исполненные проверки:** успешно 6; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-decided-needs-human-signoff`

**Зачем:** This makes the hard boundary structural at the decision moment: the AI cannot silently write DECIDED without naming a human who is outside the conflict's members. REVISIT_WHEN also stops a conflict from blocking, so it carries the same lock.

**Код:** [`Decider.IsNamed`](../../../../../../../internal/rules/conflict.go) · **Доказано:** [`TestDeciderIsNamed`](../../../../../../../internal/rules/conflict_test.go), `check_decided_has_nonempty_decided_by`, `check_decided_by_is_known_stakeholder`, `check_decided_by_not_member_owner`

<a id="rule-R-trust-anchor-mechanism"></a>

### Человек, который решил, отложил или держит открытым конфликт, — заинтересованная сторона графа

**Объект и операция:** `Decider.IsKnown`

| Случай | Lifecycle | DecidedBy | Stakeholders | Результат |
|---|---|---|---|---|
| decider-stakeholder | DECIDED(ship weekly) | carol | [alice, carol] | да |
| decider-names-nobody | DECIDED(ship weekly) | "" | [alice, carol] | да |
| decider-stranger-before-a-decision | DETECTED | mallory | [alice, carol] | да |
| decider-stranger | DECIDED(ship weekly) | mallory | [alice, carol] | нет |
| decider-stranger-holds | HELD(both sides stand) | mallory | [alice, carol] | нет |

**Исполненные проверки:** успешно 5; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-trust-anchor-mechanism`

**Зачем:** The resolver ruled that decided_by plus commit authorship, given per decision, is anchor enough and no cryptographic layer is required today (resolver verdict 2026-07-02). The checks prove only that the name is present and is a known Stakeholder, not that the person signed; commit authorship is read by people, not by the engine.

**Код:** [`Decider.IsKnown`](../../../../../../../internal/rules/conflict.go) · **Доказано:** [`TestDeciderIsKnown`](../../../../../../../internal/rules/conflict_test.go), `check_decided_has_nonempty_decided_by`, `check_decided_by_is_known_stakeholder`

## Choice

Choice — удерживаемый открытым конфликт и записанные для него выходы.

**Поля:** Lifecycle (`string`), Variants (`[]string`)

<a id="rule-R-held-carries-variants"></a>

### У конфликта, который держат открытым, есть хотя бы два выхода на выбор, и у каждого свой id

**Объект и операция:** `Choice.IsOpen`

| Случай | Lifecycle | Variants | Результат |
|---|---|---|---|
| choice-two-ways | HELD(both sides stand) | [V-weekly, V-daily] | да |
| choice-not-held | DETECTED | [] | да |
| choice-one-way | HELD(both sides stand) | [V-weekly] | нет |
| choice-same-way-twice | HELD(both sides stand) | [V-weekly, V-weekly] | нет |
| choice-no-way | HELD(both sides stand) | [] | нет |
| choice-one-way-repeated | HELD(both sides stand) | [V-weekly, V-daily, V-weekly] | нет |

**Исполненные проверки:** успешно 6; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-held-carries-variants`

**Зачем:** A variant is payload on the Conflict, not a graph node, for the same reason axis and context are fields. At least two distinct variants are needed for a real choice, and each has a typed V- id so it can be cited.

**Код:** [`Choice.IsOpen`](../../../../../../../internal/rules/conflict.go) · **Доказано:** [`TestChoiceIsOpen`](../../../../../../../internal/rules/conflict_test.go), `check_held_has_min_two_variants`, `check_typed_anchors_variant`, `check_held_has_nonempty_decided_by`, `check_held_by_is_known_stakeholder`, `check_held_by_not_member_owner`

## ChosenWay

ChosenWay — вариант, выбранный в подтверждении, и варианты его конфликта.

**Поля:** Chosen (`string`), Variants (`[]string`)

<a id="rule-R-chosen-way-is-on-record"></a>

### Вариант, выбранный в подтверждении, — ровно один из вариантов его конфликта

**Объект и операция:** `ChosenWay.IsOnRecord`

| Случай | Chosen | Variants | Результат |
|---|---|---|---|
| chosen-listed | V-weekly | [V-weekly, V-daily] | да |
| chosen-none | "" | [V-weekly, V-daily] | да |
| chosen-absent | V-monthly | [V-weekly, V-daily] | нет |
| chosen-twice | V-weekly | [V-weekly, V-weekly, V-daily] | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-chosen-way-is-on-record`

**Зачем:** A signed choice means something only among the variants that were offered. Without this a signoff could record a way out that the conflict never had.

**Код:** [`ChosenWay.IsOnRecord`](../../../../../../../internal/rules/signoff.go) · **Доказано:** [`TestChosenWayIsOnRecord`](../../../../../../../internal/rules/signoff_test.go), `check_signoff_chosen_variant_resolves`

## SignedDecision

SignedDecision — человек, которого называет конфликт, рядом с человеком, которого называет его подтверждение.

**Поля:** Lifecycle (`string`), DecidedBy (`string`), SignedBy (`string`)

<a id="rule-R-signed-decision-is-consistent"></a>

### Подтверждение решённого, отложенного или удерживаемого конфликта называет того же человека, что и сам конфликт

**Объект и операция:** `SignedDecision.IsConsistent`

| Случай | Lifecycle | DecidedBy | SignedBy | Результат |
|---|---|---|---|---|
| signed-same-person | DECIDED(ship weekly) | carol | carol | да |
| signed-not-closed | DETECTED | "" | carol | да |
| signed-other-person | HELD(both sides stand) | carol | alice | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-signed-decision-is-consistent`

**Зачем:** The conflict and its signoff both say who decided. If they could differ, the record would not show who is accountable. A missing signoff is allowed.

**Код:** [`SignedDecision.IsConsistent`](../../../../../../../internal/rules/signoff.go) · **Доказано:** [`TestSignedDecisionIsConsistent`](../../../../../../../internal/rules/signoff_test.go), `check_decided_conflict_carries_signoff`

## Testimony

Testimony — что говорит подтверждение в истории узла, рядом с заинтересованными сторонами графа.

**Поля:** DecidedBy (`string`), Words (`string`), Stakeholders (`[]string`)

<a id="rule-R-testimony-is-attributed"></a>

### Подтверждение в истории узла называет, кто решил

**Объект и операция:** `Testimony.NamesDecider`

| Случай | DecidedBy | Words | Stakeholders | Результат |
|---|---|---|---|---|
| testimony-named | carol | "" | [] | да |
| testimony-nameless | "" | land it | [] | нет |
| testimony-blank-name |   | "" | [] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-testimony-is-attributed`

**Зачем:** A signoff with no name is an unattributed silent pass.

**Код:** [`Testimony.NamesDecider`](../../../../../../../internal/rules/signoff.go) · **Доказано:** [`TestTestimonyNamesDecider`](../../../../../../../internal/rules/signoff_test.go), `check_history_signoff_has_provenance`

<a id="rule-R-testimony-keeps-the-words"></a>

### Подтверждение в истории узла хранит то, что сказал человек

**Объект и операция:** `Testimony.KeepsWords`

| Случай | DecidedBy | Words | Stakeholders | Результат |
|---|---|---|---|---|
| testimony-quoted | "" | land it | [] | да |
| testimony-wordless | carol | "" | [] | нет |
| testimony-blank-words | "" |   | [] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-testimony-keeps-the-words`

**Зачем:** Without the words nobody can tell what was approved.

**Код:** [`Testimony.KeepsWords`](../../../../../../../internal/rules/signoff.go) · **Доказано:** [`TestTestimonyKeepsWords`](../../../../../../../internal/rules/signoff_test.go), `check_history_signoff_has_provenance`

<a id="rule-R-testimony-is-by-stakeholder"></a>

### Человек, которого называет подтверждение в истории узла, — заинтересованная сторона графа

**Объект и операция:** `Testimony.IsByStakeholder`

| Случай | DecidedBy | Words | Stakeholders | Результат |
|---|---|---|---|---|
| testimony-stakeholder | carol | "" | [alice, carol] | да |
| testimony-names-nobody | "" | "" | [alice, carol] | да |
| testimony-stranger | mallory | "" | [alice, carol] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-testimony-is-by-stakeholder`

**Зачем:** A free-text name (a typo, a role label) cannot be traced to an accountable person. A signoff with no name is left to the attribution rule.

**Код:** [`Testimony.IsByStakeholder`](../../../../../../../internal/rules/signoff.go) · **Доказано:** [`TestTestimonyIsByStakeholder`](../../../../../../../internal/rules/signoff_test.go), `check_history_signoff_decided_by_is_known_stakeholder`

## Требования

<a id="rule-R-requirement-update-signoff-typed"></a>

### `R-requirement-update-signoff-typed`

Правка требования или переписывание допущения, за которыми стоит настоящее решение человека, ОБЯЗАНЫ нести в получившейся записи истории типизированное подтверждение (ontology.Signoff: decided_by, date, verbatim, instrument), где decided_by — объявленная заинтересованная сторона. Свободный текст --decision-ref остаётся только для механических пометок (например, привязки существующего теста к существующему требованию) и никогда не заменяет подтверждение настоящего решения.

_Ещё не принято: DRAFT._

**Зачем:** A real human approval recorded only as free text leaves HistoryEntry.DecidedBy empty, so it cannot be audited from the graph. The engine can already carry and validate a typed signoff; making it mandatory is a new authoring duty that the resolver has not adopted yet. hotam-spec-self declares no Stakeholder for the project owner by name, so first use here needs a new Stakeholder or a decision on which id is honest.

**Код:** [`resolveHistorySignoff`](../../../../../../../internal/proposal/mutate.go), [`validateHistorySignoffShape`](../../../../../../../internal/proposal/validate.go) · **Пока не доказано** · **Опирается на:** [`R-signoff-preserved-in-substrate`](#rule-R-signoff-preserved-in-substrate), [`R-decided-needs-human-signoff`](#rule-R-decided-needs-human-signoff)

<a id="rule-R-ai-presents-not-decides"></a>

### `R-ai-presents-not-decides`

ИИ-агент НИКОГДА не закрывает конфликт молча: он представляет варианты с обоснованием и оставляет каждое решение человеку (resolver).

**Зачем:** The hard boundary. If the AI resolves contradictions itself, invisibility returns — now AI-created. Made structural by check_resolver_not_a_member_owner.

**Судит человек**

<a id="rule-R-trust-anchor-delegation-explicit-only"></a>

### `R-trust-anchor-delegation-explicit-only`

Передать агенту обязанность личной подписи можно ТОЛЬКО ЯВНО — для отдельного случая или заранее для объявленной серии; она никогда не подразумевается и не действует постоянно по умолчанию.

**Зачем:** The human signs personally unless he explicitly delegates, per case or for a campaign declared in advance (resolver verdict 2026-07-02); write access never implies delegation. No check can detect an implied delegation, and the delegate tool and delegation files do not exist yet.

**Судит человек** · **Опирается на:** [`R-delegation-is-a-file`](delegation.md#rule-R-delegation-is-a-file)

<a id="rule-R-variant-choice-is-decision"></a>

### `R-variant-choice-is-decision`

Производное требование создаётся из удерживаемого конфликта (HELD) только после того, как ConflictTransition решающего назовёт выбранный вариант и переведёт конфликт из HELD в DECIDED.

**Зачем:** The AI presents variants, but only the resolver's decision selects which becomes real. No check can verify that the rationale names one of the variant ids; checks require only that some rationale or derived requirement exists, the rest is resolver review.

**Судит человек**

<a id="rule-R-decided-by-verifiable-signature"></a>

### `R-decided-by-verifiable-signature`

Подпись decided_by остаётся свободной строкой, которой доверяют через просмотр; привязать её к проверяемому признаку (автору коммита, криптографической подписи) — дело внешней системы удостоверения, для которой в Signoff оставлено поле instrument.

**Зачем:** Resolver verdict 2026-07-10: the framework builds no signature verification; that is the job of an external identity system, and Signoff.Instrument is its seam, so a new system changes the value, not the record shape. Revisit when a second human resolver appears, as trust in a free string then matters more.

**Судит человек**

<a id="rule-R-signoff-preserved-in-substrate"></a>

### `R-signoff-preserved-in-substrate`

Подписанный человеком ConflictTransition или AssumptionTransition сохраняет в узле графа подтверждение (Signoff) с именем решившего.

**Зачем:** A signature that lives only in gitignored proposal files cannot be audited from the graph, and the variant chosen when a HELD conflict is decided, along with the rejected ones, must survive to prevent relitigation. Decisions made without a signoff stay valid (no forced migration). This does not bind the signature to git or cryptography (R-decided-by-verifiable-signature is open).

**Доказано:** `check_signoff_chosen_variant_resolves`, `check_decided_conflict_carries_signoff`, `check_history_signoff_has_provenance`, `check_history_signoff_decided_by_is_known_stakeholder`, `TestApply_ConflictTransition_Decided`, `TestApply_AssumptionTransition_Dead`
