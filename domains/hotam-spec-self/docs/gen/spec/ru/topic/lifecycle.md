<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Жизненные циклы

[Содержание](../../../SPEC.ru.md)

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

`R-statemachine-deterministic`

**Зачем:** A lifecycle with two transitions for the same state and event has no defined next state. The check covers every lifecycle the framework ships; a lifecycle a domain declares for its own entity type is not checked.

**Код:** [`Machine.IsDeterministic`](../../../../../../../internal/rules/machine.go) · **Доказано:** [`TestMachineIsDeterministic`](../../../../../../../internal/rules/machine_test.go), `check_canonical_lifecycles_wellformed`

<a id="rule-R-statemachine-reachable"></a>

### До каждого состояния автомата можно дойти от его начала

**Объект и операция:** `Machine.IsReachable`

| Случай | Start | States | Rests | Moves | Cyclic | Результат |
|---|---|---|---|---|---|---|
| machine-connected | new | [new, paid, shipped] | [shipped] | [new -pay-> paid, paid -ship-> shipped] | нет | да |
| machine-island | new | [new, paid, shipped, returned] | [shipped] | [new -pay-> paid, paid -ship-> shipped] | нет | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-statemachine-reachable`

**Зачем:** An unreachable state is a dead part of the machine. The check covers every lifecycle the framework ships; a lifecycle a domain declares for its own entity type is not checked.

**Код:** [`Machine.IsReachable`](../../../../../../../internal/rules/machine.go) · **Доказано:** [`TestMachineIsReachable`](../../../../../../../internal/rules/machine_test.go), `check_canonical_lifecycles_wellformed`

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

`R-statemachine-terminal-or-cyclic`

**Зачем:** A machine that can neither end nor go round leaves its object stuck halfway. The author declares a machine cyclic; the check takes that word and does not look for the cycle.

**Код:** [`Machine.CanRest`](../../../../../../../internal/rules/machine.go) · **Доказано:** [`TestMachineCanRest`](../../../../../../../internal/rules/machine_test.go), `check_canonical_lifecycles_wellformed`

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

`R-statemachine-guard-on-assumption`

**Зачем:** A guard may name the assumption it rests on (Transition.guard_assumption, optional), and a name that does not resolve is a dangling reference. The check proves only that it resolves: nothing reports a guard whose assumption has died. It covers the lifecycles of entity types, not those of processes.

**Код:** [`GuardPremise.IsOnRecord`](../../../../../../../internal/rules/machine.go) · **Доказано:** [`TestGuardPremiseIsOnRecord`](../../../../../../../internal/rules/machine_test.go), `check_transition_guard_assumption_resolves`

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

`R-lifecycle-validates-goal`

**Зачем:** A goal in an unknown state is neither pursued nor finished, so nobody would be told to work on it.

**Код:** [`GoalStage.IsKnown`](../../../../../../../internal/rules/operator.go) · **Доказано:** [`TestGoalStageIsKnown`](../../../../../../../internal/rules/operator_test.go), `check_goal_lifecycle_in_lifecycle`

## Требования

<a id="rule-R-lifecycle-type-exists"></a>

### `R-lifecycle-type-exists`

Общий модуль жизненных циклов определяет типы State, Transition и Lifecycle.

**Зачем:** Lifecycle is the single shared mechanism that requirement, conflict and other statuses are validated against.

**Код:** [`Lifecycle`](../../../../../../../internal/ontology/lifecycle.go) · **Доказано:** [`TestCanonicalLifecyclesSanity`](../../../../../../../internal/ontology/graph_smoke_test.go), `TestCanonicalLifecyclesSanity`
