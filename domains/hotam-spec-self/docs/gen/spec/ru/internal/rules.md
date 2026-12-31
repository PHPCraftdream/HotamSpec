<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Спецификация предметной области

Правила предметной области заданы исполняемыми методами модели и сгруппированы по объектам, к которым относятся. Каждое правило формулирует обязательное поведение; его примеры показывают случай, вход и требуемый результат, а неуспешная проверка показывает, что вернул код. Контекст исполнения и полные наблюдения вынесены в технические свидетельства. Успешные примеры не доказывают исчерпывающего покрытия.

**Предметных правил:** 86; **с записанными проверками:** 86; **без объявленной проверки:** 0.

---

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

<a id="rule-R-uncertain-assumptions-surface"></a>

### Неопределённое допущение, на котором держится достаточно требований, выносится решающему

**Объект и операция:** `Doubt.NeedsResolver`

| Случай | Status | Dependents | Результат |
|---|---|---|---|
| doubt-under-many | UNCERTAIN | 5 | да |
| doubt-under-few | UNCERTAIN | 4 | нет |
| doubt-none | HOLDS | 9 | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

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

## Tension

Tension — то, что знает конфликт и чего не знает ни одно из его требований.

**Поля:** Axis (`string`), Context (`string`), Resolver (`string`)

<a id="rule-R-conflict-names-its-axis"></a>

### Конфликт называет ось, на которой сталкиваются его стороны

**Объект и операция:** `Tension.HasAxis`

| Случай | Axis | Context | Resolver | Результат |
|---|---|---|---|---|
| tension-with-axis | speed-vs-rigor | "" | "" | да |
| tension-blank-axis |   | the first release | "" | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-conflict-names-its-context"></a>

### Конфликт описывает обстоятельства, в которых сталкиваются его стороны

**Объект и операция:** `Tension.HasContext`

| Случай | Axis | Context | Resolver | Результат |
|---|---|---|---|---|
| tension-with-context | "" | the first release | "" | да |
| tension-blank-context | speed-vs-rigor |   | "" | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-conflict-names-its-resolver"></a>

### Конфликт называет того, кто его решает

**Объект и операция:** `Tension.HasResolver`

| Случай | Axis | Context | Resolver | Результат |
|---|---|---|---|---|
| tension-with-resolver | "" | "" | carol | да |
| tension-no-resolver | speed-vs-rigor | the first release | "" | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## Sides

Sides — требования, между которыми стоит конфликт.

**Поля:** Members (`[]string`)

<a id="rule-R-conflict-min-two-members"></a>

### Конфликт стоит по меньшей мере между двумя разными требованиями

**Объект и операция:** `Sides.AreAtLeastTwo`

| Случай | Members | Результат |
|---|---|---|
| sides-two | [R-ship-fast, R-verify-all] | да |
| sides-same-twice | [R-ship-fast, R-ship-fast] | нет |
| sides-one | [R-ship-fast] | нет |
| sides-none | [] | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## AxisChoice

AxisChoice — ось конфликта и оси, объявленные в его графе.

**Поля:** Axis (`string`), Declared (`[]string`)

<a id="rule-R-axis-controlled-vocab"></a>

### Ось конфликта — одна из осей, объявленных в графе

**Объект и операция:** `AxisChoice.IsDeclared`

| Случай | Axis | Declared | Результат |
|---|---|---|---|
| axis-declared | speed-vs-rigor | [cost-vs-quality, speed-vs-rigor] | да |
| axis-invented | fast-vs-careful | [cost-vs-quality, speed-vs-rigor] | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## Identity

Identity — id конфликта рядом с напряжением, которое он обозначает.

**Поля:** ID (`string`), Axis (`string`), Context (`string`)

<a id="rule-R-stable-conflict-identity"></a>

### Id конфликта выводится из его оси и контекста, поэтому переживает смену сторон

**Объект и операция:** `Identity.IsDerived`

| Случай | ID | Axis | Context | Результат |
|---|---|---|---|---|
| identity-derived | C-0e8eb1bb | speed-vs-rigor | first release cadence | да |
| identity-by-hand | C-00000001 | speed-vs-rigor | first release cadence | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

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

## Stage

Stage — текст жизненного цикла конфликта.

**Поля:** Conflict (`string`)

<a id="rule-R-lifecycle-validates-conflict"></a>

### Конфликт обнаружен, признан, решён, удерживается открытым или отложен

**Объект и операция:** `Stage.IsConflictStage`

| Случай | Conflict | Результат |
|---|---|---|
| stage-detected | DETECTED | да |
| stage-acknowledged | ACKNOWLEDGED | да |
| stage-decided | DECIDED(ship weekly) | да |
| stage-held | HELD(both sides stand) | да |
| stage-parked | REVISIT_WHEN(a defect ships) | да |
| stage-unknown | CLOSED | нет |

**Исполненные проверки:** успешно 6; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## Placement

Placement — статус требования и то, описывает ли оно внутренние механизмы фреймворка.

**Поля:** Status (`string`), Plumbing (`bool`)

<a id="rule-R-constitution-separates-plumbing"></a>

### В указатель конституции входят утверждённые требования, кроме внутренних механизмов фреймворка

**Объект и операция:** `Placement.IsIndexed`

| Случай | Status | Plumbing | Результат |
|---|---|---|---|
| index-business | SETTLED | нет | да |
| index-plumbing | SETTLED | да | нет |
| index-draft | DRAFT | нет | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-placement-is-framework-invariant"></a>

### Утверждённое требование о внутренних механизмах фреймворка перечислено на странице его инвариантов

**Объект и операция:** `Placement.IsFrameworkInvariant`

| Случай | Status | Plumbing | Результат |
|---|---|---|---|
| invariants-plumbing | SETTLED | да | да |
| invariants-business | SETTLED | нет | нет |
| invariants-draft | DRAFT | да | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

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

## Jurisdiction

Jurisdiction — проверка графа и то, что объявляет домен этого графа.

**Поля:** FrameworkOnly (`bool`), SelfHosting (`bool`)

<a id="rule-R-domain-self-hosting-flag"></a>

### Проверка внутренних механизмов фреймворка работает только на графе, домен которого объявил, что моделирует сам фреймворк

**Объект и операция:** `Jurisdiction.IsInForce`

| Случай | FrameworkOnly | SelfHosting | Результат |
|---|---|---|---|
| jurisdiction-framework | да | да | да |
| jurisdiction-common-check | нет | нет | да |
| jurisdiction-business-domain | да | нет | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## ClaimAuthority

ClaimAuthority — что домен объявляет о том, откуда берутся тексты требований.

**Поля:** Atoms (`bool`), FullDiscipline (`bool`), ScenarioClaims (`bool`)

<a id="rule-R-claim-authority-is-binding"></a>

### Текст требования обязан совпадать с тем, что даёт его доказательство, в домене самоисполняющихся атомов или в домене полной дисциплины, который берёт формулировки из сценариев

**Объект и операция:** `ClaimAuthority.IsBinding`

| Случай | Atoms | FullDiscipline | ScenarioClaims | Результат |
|---|---|---|---|---|
| authority-atoms | да | нет | нет | да |
| authority-scenarios | нет | да | да | да |
| authority-discipline-alone | нет | да | нет | нет |
| authority-without-discipline | нет | нет | да | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## Body

Body — размер кода атома или его помощника.

**Поля:** Statements (`int`), Depth (`int`)

<a id="rule-R-body-fits-statement-limit"></a>

### Строгая форма ограничивает тело пятью операторами, считая вложенные

**Объект и операция:** `Body.FitsStatements`

| Случай | Statements | Depth | Результат |
|---|---|---|---|
| body-five-statements | 5 | 0 | да |
| body-six-statements | 6 | 0 | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-body-fits-branch-depth"></a>

### Строгая форма допускает один уровень ветвления

**Объект и операция:** `Body.FitsDepth`

| Случай | Statements | Depth | Результат |
|---|---|---|---|
| body-one-branch-level | 0 | 1 | да |
| body-nested-branch | 0 | 2 | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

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

## Door

Door — переключатель манифеста, каким его помнит graph.lock и каким его сейчас показывает манифест.

**Поля:** Pinned (`bool`), Open (`bool`)

<a id="rule-R-door-stays-open"></a>

### Переключатель, с которым домен однажды видели, остаётся объявленным в его манифесте

**Объект и операция:** `Door.StaysOpen`

| Случай | Pinned | Open | Результат |
|---|---|---|---|
| door-kept | да | да | да |
| door-never-pinned | нет | нет | да |
| door-dropped | да | нет | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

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

<a id="rule-R-revision-says-what-changed"></a>

### Запись истории требования говорит, что изменилось

**Объект и операция:** `Revision.SaysWhatChanged`

| Случай | At | Summary | Previous | Результат |
|---|---|---|---|---|
| revision-told | "" | claim reworded | "" | да |
| revision-silent | 2026-07-01 | "" | "" | нет |
| revision-blank-summary | "" |   | "" | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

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

## Machine

Machine — жизненный цикл: откуда он начинается, его состояния, те, в которых он может остановиться, и переходы между ними.

**Поля:** Start (`string`), States (`[]string`), Rests (`[]string`), Moves (`[]Move`), Cyclic (`bool`)

<a id="rule-R-statemachine-deterministic"></a>

### В одном состоянии событие ведёт в одно место: у двух переходов с одним событием условия разные и есть у обоих

**Объект и операция:** `Machine.IsDeterministic`

### Проверенные примеры поведения

**Вход**

```json5
{
  Cyclic: false,
  Moves: [
    "new -pay-\u003e paid",
    "paid -ship-\u003e shipped"
  ],
  Rests: [
    "shipped"
  ],
  Start: "new",
  States: [
    "new",
    "paid",
    "shipped"
  ]
}
```

**Ожидаемый результат**

```json5
true
```

**Вход**

```json5
{
  Cyclic: false,
  Moves: [
    "new -pay-\u003e paid if the card is accepted",
    "paid -ship-\u003e shipped",
    "new -pay-\u003e new if the card is refused"
  ],
  Rests: [
    "shipped"
  ],
  Start: "new",
  States: [
    "new",
    "paid",
    "shipped"
  ]
}
```

**Ожидаемый результат**

```json5
true
```

**Вход**

```json5
{
  Cyclic: false,
  Moves: [
    "new -pay-\u003e paid",
    "paid -ship-\u003e shipped",
    "new -pay-\u003e new if the card is refused"
  ],
  Rests: [
    "shipped"
  ],
  Start: "new",
  States: [
    "new",
    "paid",
    "shipped"
  ]
}
```

**Ожидаемый результат**

```json5
false
```

**Вход**

```json5
{
  Cyclic: false,
  Moves: [
    "new -pay-\u003e paid",
    "paid -ship-\u003e shipped",
    "new -pay-\u003e shipped"
  ],
  Rests: [
    "shipped"
  ],
  Start: "new",
  States: [
    "new",
    "paid",
    "shipped"
  ]
}
```

**Ожидаемый результат**

```json5
false
```

**Вход**

```json5
{
  Cyclic: false,
  Moves: [
    "new -pay-\u003e paid",
    "paid -ship-\u003e shipped",
    "new -pay-\u003e paid"
  ],
  Rests: [
    "shipped"
  ],
  Start: "new",
  States: [
    "new",
    "paid",
    "shipped"
  ]
}
```

**Ожидаемый результат**

```json5
false
```

**Вход**

```json5
{
  Cyclic: false,
  Moves: [
    "new -pay-\u003e paid",
    "paid -ship-\u003e shipped",
    "new -pay-\u003e shipped if  "
  ],
  Rests: [
    "shipped"
  ],
  Start: "new",
  States: [
    "new",
    "paid",
    "shipped"
  ]
}
```

**Ожидаемый результат**

```json5
false
```

**Исполненные проверки:** успешно 6; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-statemachine-reachable"></a>

### До каждого состояния автомата можно дойти от его начала

**Объект и операция:** `Machine.IsReachable`

| Случай | Start | States | Rests | Moves | Cyclic | Результат |
|---|---|---|---|---|---|---|
| machine-connected | new | [new, paid, shipped] | [shipped] | [new -pay-> paid, paid -ship-> shipped] | нет | да |
| machine-island | new | [new, paid, shipped, returned] | [shipped] | [new -pay-> paid, paid -ship-> shipped] | нет | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-statemachine-terminal-or-cyclic"></a>

### Автомат объявлен циклическим или может дойти до состояния, в котором разрешено остановиться

**Объект и операция:** `Machine.CanRest`

| Случай | Вход | Результат |
|---|---|---|
| machine-ends | Cyclic: нет, Moves: [new -pay-> paid, paid -ship-> shipped], Rests: [shipped], Start: new, States: [new, paid, shipped] | да |
| machine-goes-round | Cyclic: да, Moves: [new -pay-> paid, paid -ship-> shipped, shipped -reorder-> new], Rests: [], Start: new, States: [new, paid, shipped] | да |
| machine-never-rests | Cyclic: нет, Moves: [new -pay-> paid, paid -ship-> shipped], Rests: [], Start: new, States: [new, paid, shipped] | нет |
| machine-end-out-of-reach | Cyclic: нет, Moves: [new -pay-> paid], Rests: [shipped], Start: new, States: [new, paid, shipped] | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## GuardPremise

GuardPremise — допущение, на котором держится условие перехода, если оно названо, и допущения графа.

**Поля:** Assumption (`string`), Declared (`[]string`)

<a id="rule-R-statemachine-guard-on-assumption"></a>

### Допущение, на котором, по словам перехода, держится его условие, объявлено в графе

**Объект и операция:** `GuardPremise.IsOnRecord`

| Случай | Assumption | Declared | Результат |
|---|---|---|---|
| premise-declared | A-stock-is-counted | [A-stock-is-counted] | да |
| premise-unnamed | "" | [A-stock-is-counted] | да |
| premise-undeclared | A-never-declared | [A-stock-is-counted] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## Anchor

Anchor — id узла рядом с видом этого узла.

**Поля:** Kind (`string`), ID (`string`)

<a id="rule-R-anchor-everything"></a>

### Id узла начинается с префикса его вида

**Объект и операция:** `Anchor.NamesItsKind`

| Случай | Kind | ID | Результат |
|---|---|---|---|
| anchor-requirement | Requirement | R-ship-fast | да |
| anchor-assumption | Assumption | A-weekly-is-fine | да |
| anchor-conflict | Conflict | C-0e8eb1bb | да |
| anchor-variant | Variant | V-weekly | да |
| anchor-operator | Operator | OP-director | да |
| anchor-process | Process | PR-release | да |
| anchor-goal | Goal | GOAL-no-debt | да |
| anchor-entity | Entity | ENT-release-1 | да |
| anchor-bare | Requirement | ship-fast | нет |
| anchor-of-another-kind | Requirement | A-ship-fast | нет |

**Исполненные проверки:** успешно 10; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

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

## GoalStage

GoalStage — текст жизненного цикла цели.

**Поля:** Lifecycle (`string`)

<a id="rule-R-lifecycle-validates-goal"></a>

### Цель действует, достигнута или оставлена

**Объект и операция:** `GoalStage.IsKnown`

| Случай | Lifecycle | Результат |
|---|---|---|
| goal-active | ACTIVE | да |
| goal-met | MET | да |
| goal-abandoned | ABANDONED | да |
| goal-unknown-state | PAUSED | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## Reading

Reading — один записанный вердикт о том, говорит ли фраза то, что делает её код.

**Поля:** ReviewerKind (`string`), Reviewer (`string`), Verdict (`string`), Rationale (`string`)

<a id="rule-R-reading-by-person-or-model"></a>

### Прочтение делает человек или языковая модель и никогда — движок

**Объект и операция:** `Reading.HasReaderKind`

| Случай | ReviewerKind | Reviewer | Verdict | Rationale | Результат |
|---|---|---|---|---|---|
| reading-by-person | human | "" | "" | "" | да |
| reading-by-model | llm | "" | "" | "" | да |
| reading-by-engine | engine | "" | "" | "" | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-reading-names-its-reader"></a>

### Прочтение называет, кто читал

**Объект и операция:** `Reading.HasReader`

| Случай | ReviewerKind | Reviewer | Verdict | Rationale | Результат |
|---|---|---|---|---|---|
| reading-named-reader | "" | carol | "" | "" | да |
| reading-by-nobody | "" |   | "" | "" | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-reading-gives-known-verdict"></a>

### Прочтение даёт один из четырёх вердиктов: совпадает, совпадает частично, не совпадает или судить нельзя

**Объект и операция:** `Reading.HasVerdict`

| Случай | ReviewerKind | Reviewer | Verdict | Rationale | Результат |
|---|---|---|---|---|---|
| reading-matches | "" | "" | matches | "" | да |
| reading-partial | "" | "" | partial | "" | да |
| reading-mismatch | "" | "" | mismatch | "" | да |
| reading-cannot-judge | "" | "" | cannot_judge | "" | да |
| reading-unknown-verdict | "" | "" | fine | "" | нет |

**Исполненные проверки:** успешно 5; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-reading-gives-its-reason"></a>

### Прочтение говорит, почему вердикт такой

**Объект и операция:** `Reading.HasReason`

| Случай | ReviewerKind | Reviewer | Verdict | Rationale | Результат |
|---|---|---|---|---|---|
| reading-with-reason | "" | "" | "" | The edge is shown. | да |
| reading-without-reason | "" | "" | "" |   | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## Qualification

Qualification — что автор говорит о требовании, которое не просто проверено.

**Поля:** Status (`string`), Rationale (`string`), Profile (`string`), Sources (`int`)

<a id="rule-R-coverage-qualification-is-authored"></a>

### Автор может назвать требование только неподдерживаемым, недостижимым или непроверенным

**Объект и операция:** `Qualification.IsAuthored`

| Случай | Status | Rationale | Profile | Sources | Результат |
|---|---|---|---|---|---|
| qualified-unsupported | unsupported_recommendation | "" | "" | 0 | да |
| qualified-unreachable | unreachable | "" | "" | 0 | да |
| qualified-unverified | unverified | "" | "" | 0 | да |
| qualified-as-verified | verified | trust me | "" | 0 | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-coverage-qualification-gives-its-reason"></a>

### Оговорка о покрытии называет свою причину

**Объект и операция:** `Qualification.HasRationale`

| Случай | Status | Rationale | Profile | Sources | Результат |
|---|---|---|---|---|---|
| qualified-with-reason | unverified | no device to test on | "" | 0 | да |
| qualified-without-reason | unverified |   | "" | 0 | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-unreachable-coverage-names-its-profile"></a>

### Требование, названное недостижимым, называет профиль, в котором до него не дойти

**Объект и операция:** `Qualification.NamesProfile`

| Случай | Status | Rationale | Profile | Sources | Результат |
|---|---|---|---|---|---|
| qualified-with-profile | unreachable | "" | wasm32 | 0 | да |
| qualified-needs-no-profile | unverified | "" | "" | 0 | да |
| qualified-without-profile | unreachable | "" |   | 0 | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-coverage-qualification-names-its-source"></a>

### Требование, названное неподдерживаемым или недостижимым, называет хотя бы один источник

**Объект и операция:** `Qualification.NamesSource`

| Случай | Status | Rationale | Profile | Sources | Результат |
|---|---|---|---|---|---|
| qualified-with-source | unsupported_recommendation | "" | "" | 1 | да |
| qualified-needs-no-source | unverified | "" | "" | 0 | да |
| qualified-verified-needs-no-source | verified | "" | "" | 0 | да |
| qualified-without-source | unsupported_recommendation | "" | "" | 0 | нет |
| qualified-unreachable-without-source | unreachable | "" | "" | 0 | нет |

**Исполненные проверки:** успешно 5; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## Introduction

Introduction — что домен говорит о себе в манифесте.

**Поля:** Purpose (`string`), Goals (`[]string`), Director (`string`)

<a id="rule-R-domain-manifest-states-purpose"></a>

### Манифест домена говорит, для чего этот домен

**Объект и операция:** `Introduction.HasPurpose`

| Случай | Purpose | Goals | Director | Результат |
|---|---|---|---|---|
| introduction-with-purpose | a lending library | [] | "" | да |
| introduction-no-purpose |   | [] | alice | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-domain-manifest-states-a-goal"></a>

### Манифест домена называет хотя бы одну цель

**Объект и операция:** `Introduction.HasGoal`

| Случай | Purpose | Goals | Director | Результат |
|---|---|---|---|---|
| introduction-with-goal | "" | [no book is lost] | "" | да |
| introduction-blank-goal | "" | [ ] | "" | нет |
| introduction-no-goal | a lending library | [] | "" | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-domain-manifest-names-its-director"></a>

### Манифест домена называет, кто им руководит

**Объект и операция:** `Introduction.HasDirector`

| Случай | Purpose | Goals | Director | Результат |
|---|---|---|---|---|
| introduction-with-director | "" | [] | alice | да |
| introduction-no-director | a lending library | [] |   | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## MarkedPair

MarkedPair — пара, по которой сделано последнее прочтение требования, если оно есть, и та же пара сейчас.

**Поля:** Marked (`bool`), Read (`string`), Now (`string`)

<a id="rule-R-marked-pair-state"></a>

### Прочтение текущее, пока прочитанная пара не изменилась, устарело, как только она изменилась, и отсутствует, пока ни одного не записано

**Объект и операция:** `MarkedPair.State`

| Случай | Marked | Read | Now | Результат |
|---|---|---|---|---|
| reading-state-same-pair | да | a1 | a1 | текущее (CURRENT) |
| reading-state-edited-pair | да | a1 | b2 | устарело (STALE) |
| reading-state-unread | нет | "" | a1 | отсутствует (NONE) |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## Acceptance

Acceptance — последняя запись о приёмке требования, пара, которую она называет, и та же пара сейчас.

**Поля:** State (`string`), Named (`string`), Now (`string`)

<a id="rule-R-acceptance-standing"></a>

### Последняя подписанная приёмка держится, пока называет текущую пару, а иначе читается как изменённая; если она не подписана или её нет, правило не принято

**Объект и операция:** `Acceptance.Standing`

| Случай | State | Named | Now | Результат |
|---|---|---|---|---|
| acceptance-same-pair | SIGNED | a1 | a1 | принято |
| acceptance-edited-pair | SIGNED | a1 | b2 | изменено после приёмки |
| acceptance-names-no-pair | SIGNED | "" | a1 | изменено после приёмки |
| acceptance-declined | DEFERRED | a1 | a1 | не принято |
| acceptance-none | "" | "" | a1 | не принято |

**Исполненные проверки:** успешно 5; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## RequirementStage

RequirementStage — текст статуса требования.

**Поля:** Status (`string`)

<a id="rule-R-lifecycle-validates-requirement"></a>

### Требование — черновик, утверждено, открыто или отклонено

**Объект и операция:** `RequirementStage.IsKnown`

| Случай | Status | Результат |
|---|---|---|
| requirement-draft | DRAFT | да |
| requirement-settled | SETTLED | да |
| requirement-open | OPEN(who pays?) | да |
| requirement-open-without-question | OPEN | да |
| requirement-rejected | REJECTED | да |
| requirement-unknown-status | DONE | нет |

**Исполненные проверки:** успешно 6; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## Question

Question — чего ждёт открытое требование.

**Поля:** Status (`string`)

<a id="rule-R-open-states-question"></a>

### Открытое требование называет вопрос, ответа на который оно ждёт

**Объект и операция:** `Question.IsStated`

| Случай | Status | Результат |
|---|---|---|
| question-stated | OPEN(who pays?) | да |
| question-not-needed | SETTLED | да |
| question-missing | OPEN | нет |
| question-blank | OPEN( ) | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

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

## DecisionTag

DecisionTag — номер открытого решения у требования; TakenBy — другие требования с той же меткой.

**Поля:** Tag (`string`), Status (`string`), TakenBy (`[]string`)

<a id="rule-R-m-tag-format-valid"></a>

### Метка решения — это M и за ней положительное число без нулей впереди

**Объект и операция:** `DecisionTag.HasForm`

| Случай | Tag | Status | TakenBy | Результат |
|---|---|---|---|---|
| tag-first | M1 | "" | [] | да |
| tag-two-digits | M12 | "" | [] | да |
| tag-zero | M0 | "" | [] | нет |
| tag-leading-zero | M012 | "" | [] | нет |
| tag-empty | "" | "" | [] | нет |

**Исполненные проверки:** успешно 5; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-m-tag-unique"></a>

### Метка решения принадлежит только одному требованию

**Объект и операция:** `DecisionTag.IsFree`

| Случай | Tag | Status | TakenBy | Результат |
|---|---|---|---|---|
| tag-free | M12 | "" | [] | да |
| tag-taken | M12 | "" | [R-refund] | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-m-tag-only-on-open"></a>

### Метка решения стоит только на открытом требовании

**Объект и операция:** `DecisionTag.IsOnOpen`

| Случай | Tag | Status | TakenBy | Результат |
|---|---|---|---|---|
| tag-on-open | M12 | OPEN(who pays?) | [] | да |
| tag-on-settled | M12 | SETTLED | [] | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## Attestation

Attestation — свидетельства одного просмотра.

**Поля:** Evidence (`[]string`)

<a id="rule-R-review-mark-carries-evidence"></a>

### Отметка о просмотре несёт хотя бы одно непустое свидетельство

**Объект и операция:** `Attestation.IsGiven`

| Случай | Вход | Результат |
|---|---|---|
| review-evidence | Evidence: [ , re-read with the owner, docs/review.md] | да |
| review-blank-evidence | Evidence: [ ] | нет |
| review-no-evidence | Evidence: [] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## Selection

Selection — какие проверки цель называет своим обеспечением и какие из них не ведут ни к одному тесту.

**Поля:** Enforcers (`[]string`), Unresolved (`[]string`)

<a id="rule-R-land-gate-tier-selector-fails-closed"></a>

### Целевому выбору тестов доверяют, только когда цель называет свои проверки и каждая из них ведёт к тесту

**Объект и операция:** `Selection.IsConfident`

| Случай | Enforcers | Unresolved | Результат |
|---|---|---|---|
| selection-resolved | [TestShip] | [] | да |
| selection-no-enforcers | [] | [] | нет |
| selection-one-unresolved | [TestShip, check_gone] | [check_gone] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## DraftBacklog

DraftBacklog — черновики графа рядом с его утверждёнными требованиями.

**Поля:** Drafts (`int`), Settled (`int`)

<a id="rule-R-draft-backlog-is-overhung"></a>

### Когда хоть что-то утверждено, черновики числом от половины утверждённых требований — навес, который надо разобрать

**Объект и операция:** `DraftBacklog.IsOverhung`

| Случай | Drafts | Settled | Результат |
|---|---|---|---|
| backlog-half | 5 | 10 | да |
| backlog-under-half | 4 | 10 | нет |
| backlog-under-half-of-odd | 2 | 5 | нет |
| backlog-nothing-settled | 3 | 0 | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## CloseableDebt

CloseableDebt — число утверждённых требований, которые тест мог бы доказать сегодня, но ни один не доказывает.

**Поля:** Count (`int`)

<a id="rule-R-closeable-debt-tolerated"></a>

### Сколько недоказанных требований, которые тест мог бы закрыть сегодня, терпят, прежде чем сообщить о долге — 5.

**Объект и операция:** `CloseableDebt.Tolerated`

| Результат |
|---|
| 5 |

**Исполненные проверки:** успешно 1; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-closeable-debt-is-piled-up"></a>

### О долге, который можно закрыть сегодня, сообщается, когда он перерастает терпимый

**Объект и операция:** `CloseableDebt.IsPiledUp`

| Случай | Count | Результат |
|---|---|---|
| debt-past-tolerance | 6 | да |
| debt-tolerated | 5 | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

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

<a id="rule-R-aspiration-is-decayed"></a>

### Стремление, которое слишком долго не подтверждали, выносится читателю: подтвердить или отказаться

**Объект и операция:** `Aspiration.IsDecayed`

| Случай | AgeDays | Результат |
|---|---|---|
| aspiration-old | 15 | да |
| aspiration-recent | 14 | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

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

<a id="rule-R-testimony-keeps-the-words"></a>

### Подтверждение в истории узла хранит то, что сказал человек

**Объект и операция:** `Testimony.KeepsWords`

| Случай | DecidedBy | Words | Stakeholders | Результат |
|---|---|---|---|---|
| testimony-quoted | "" | land it | [] | да |
| testimony-wordless | carol | "" | [] | нет |
| testimony-blank-words | "" |   | [] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

<a id="rule-R-testimony-is-by-stakeholder"></a>

### Человек, которого называет подтверждение в истории узла, — заинтересованная сторона графа

**Объект и операция:** `Testimony.IsByStakeholder`

| Случай | DecidedBy | Words | Stakeholders | Результат |
|---|---|---|---|---|
| testimony-stakeholder | carol | "" | [alice, carol] | да |
| testimony-names-nobody | "" | "" | [alice, carol] | да |
| testimony-stranger | mallory | "" | [alice, carol] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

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

<a id="rule-R-signed-gate-keeps-the-words"></a>

### Пройденный этап хранит слова решения

**Объект и операция:** `Passage.KeepsWords`

| Случай | State | DecidedBy | Words | Evidence | Stakeholders | Результат |
|---|---|---|---|---|---|---|
| passage-with-words | SIGNED | "" | Approved. | [] | [] | да |
| passage-postponed-needs-no-words | DEFERRED | "" | "" | [] | [] | да |
| passage-without-words | SIGNED | "" |   | [] | [] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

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

## Abridged

Abridged — текст и краткое изложение, которое дал автор, если оно есть.

**Поля:** Text (`string`), Summary (`string`)

<a id="rule-R-crystal-carries-short-form"></a>

### Краткая форма текста — его изложение; если его нет — первое предложение, когда ясно, где оно кончается; иначе весь текст

**Объект и операция:** `Abridged.Short`

| Случай | Вход | Результат |
|---|---|---|
| short-summary | Summary: The short version, Text: First sentence. Second sentence. | The short version |
| short-first-sentence | Summary: "", Text: Ship weekly. Verify everything. | Ship weekly. |
| short-decimal | Summary: "", Text: The value is 3.14 exactly | The value is 3.14 exactly |
| short-abbreviation | Summary: "", Text: Compare e.g. The first release. | Compare e.g. The first release. |
| short-listed-abbreviation | Summary: "", Text: See Vol. Two covers it. | See Vol. Two covers it. |
| short-person-title | Summary: "", Text: Ask Mrs. Smith first. | Ask Mrs. Smith first. |
| short-no-capital-follows | Summary: "", Text: Ship weekly. 2 reviewers sign each release. | Ship weekly. 2 reviewers sign each release. |
| short-chinese-sentence | Summary: "", Text: 先发布。再验证。 | 先发布。 |
| short-quote-inside-a-sentence | Summary: "", Text: 他说“好。”然后走了。 | 他说“好。”然后走了。 |
| short-list-number | Summary: "", Text: 1. Open the file. Read it. | 1. Open the file. |
| short-nested-list-number | Summary: "", Text: 1.1. Open the file. Read it. | 1.1. Open the file. |
| short-two-letter-word | Summary: "", Text: We say no. Then we stop. | We say no. Then we stop. |

**Исполненные проверки:** успешно 12; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## Shelf

Shelf — тема требования и темы, которые перечислены в оглавлении его домена.

**Поля:** Topic (`string`), Listed (`[]string`)

<a id="rule-R-shelf-is-in-contents"></a>

### В домене с оглавлением неотклонённое требование читают под темой, которая есть в оглавлении

**Объект и операция:** `Shelf.IsInContents`

| Случай | Topic | Listed | Результат |
|---|---|---|---|
| shelf-listed-topic | fees | [parcels, fees] | да |
| shelf-unlisted-topic | fee | [parcels, fees] | нет |
| shelf-no-topic | "" | [parcels, fees] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.
