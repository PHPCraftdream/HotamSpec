<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Conflict

## Канон

The first-class connector NODE between requirements, carrying axis+context+resolver.

## Описание

A Conflict is NOT an edge between requirements. It is a mediator node through which two otherwise-unconnectable requirements first come to lie in one structure (R-87 -> C-12 <- R-203). The node carries knowledge belonging to NEITHER member: axis (the tension dimension), context (the colliding scenario), and shared_assumption (the assumption they interpret differently — often the real root).

## Обоснование

WHY a node, not an edge: an edge conflicts_with holds nothing — remove it and the requirements fall back into isolation. The node holds the axis, context and shared assumption, which exist nowhere else. Conflicts CLUSTER by axis, SPAWN requirements (the parent of a derived requirement), and INHERIT drift (if shared_assumption dies, the whole cluster revives at once).
