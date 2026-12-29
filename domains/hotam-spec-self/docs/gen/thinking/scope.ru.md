<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Scope

## Канон

An operator's sub-domain as a PROJECTION (id-set view) over the shared graph, not a copy.

## Описание

A Scope is a VIEW (a filtered set of ids) computed from the single shared graph by prefix match on typed anchors. No node is ever copied into a sub-operator's own storage; two operators' Scopes may name the SAME Requirement/Conflict/Assumption id, and that overlap is not an error — it is rendered visibly rather than hidden by a hard partition.

## Обоснование

WHY prefix-projection over the graph, not a copied sub-graph: a copy forks — the moment two operators each hold their OWN Requirement objects, editing one cannot be guaranteed to reach the other, and the single writer (internal/proposal, applied via `hotam apply-proposal`) is defeated. A Scope computed as id-sets over the one graph can never drift from it: re-run the projection, get the current view, always.
