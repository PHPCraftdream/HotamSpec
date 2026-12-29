<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Axis

## Канон

Controlled vocabulary of tension dimensions.

## Описание

An Axis names the DIMENSION along which two requirements diverge inside a Conflict (latency vs completeness; cost vs flexibility; privacy vs analytics). The axis is not a property of either requirement — it is born only from their meeting and lives on the connector node (§Conflict).

## Обоснование

WHY a controlled vocabulary: conflicts CLUSTER by axis — many C-nodes on one axis are one unresolved ARCHITECTURAL choice, not ten local disputes. Clustering only works if the axis is a normalized, shared slug rather than ad-hoc prose. The vocabulary lives in the graph (not in the engine) because Hotam-Spec is a CONTENT-FREE framework: the framework ships zero axes; each domain owns its own.
