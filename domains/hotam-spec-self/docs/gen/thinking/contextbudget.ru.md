<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §ContextBudget

## Канон

Bounds the working store only; the crystallized substrate (graph + generated docs) is FREE.

## Описание

The ContextBudget is the working-store ceiling of an Operator: size(domain) <= budget.limit is a structural check. It bounds only the WORKING store — the in-context cost an operator pays to hold a slice of the graph. The crystallized substrate (graph + invariants + generated docs) is free of context cost because it lives outside the working window, addressable on demand.

## Обоснование

WHY working-vs-substrate (R-working-vs-substrate-budget): the budget must never tax knowledge that has been crystallized into the durable substrate, or the operator is penalized for doing the right thing (crystallize first; if still over budget, spawn a sub-operator). Measuring only the working store keeps the budget an honest signal of live context pressure.
