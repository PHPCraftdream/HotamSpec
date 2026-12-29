<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Closure

## Канон

Per-action verify: did the proposal remove its diagnosis? Asked by running `hotam what-now` again.

## Описание

After apply-proposal writes + regens + the gate greens, closure asserts the triggering diagnosis was actually removed. The enforcer-name -> go-test node-id resolution is shared (internal/gate) so both the T1 tiered gate and the structural invariant check_enforced_by_resolvable use ONE resolution algorithm.

## Обоснование

WHY per-action closure (R-verify-closure-per-action): landing a proposal that greens the suite but does NOT remove the triggering diagnosis is a false victory — the gate passes yet nothing advanced. Closure makes 'the action actually fixed what it was meant to fix' a structural exit condition, not a hope.
