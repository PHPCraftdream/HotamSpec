<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Assumption

## Канон

A claim with its OWN lifecycle (the root of context drift).

## Описание

An Assumption is a statement the requirements rest on but that the world can falsify independently ('there is a single customer per account'). It is the mechanism behind the third invisibility — context drift: a requirement was meaningful under assumption X, X is long false, nobody revisited it. That is only catchable because the assumption carries its own status.

## Обоснование

WHY assumptions are first-class (not prose inside a requirement): conflicts and requirements INHERIT drift. When an Assumption flips to DEAD, every Conflict and Requirement resting on it must light up at once — one trigger re-opens a whole semantic cluster. A shared assumption interpreted two different ways is also frequently the REAL root of a Conflict (Conflict.shared_assumption).
