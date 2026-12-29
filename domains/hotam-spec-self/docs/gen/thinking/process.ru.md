<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Process

## Канон

The opt-in behavioral aspect (M12): a Lifecycle + ordered Steps + roles_required + drives_entities.

## Описание

A Process is a Lifecycle + ordered Steps + the roles it requires + the entities it drives. It is the richest contradiction surface (M12) because: two processes driving one entity along incompatible state paths is the canonical hidden contradiction; a step requiring a role no actor provides is a structural dead-end; a method postcondition that violates an entity invariant is a real conflict surfaced as a Conflict node on a behavioral axis.

## Обоснование

WHY a behavioral aspect: before §Process the ontology could only express static claims; behavioral contradictions (two processes driving one entity to incompatible states) were invisible. Making Process a first-class aspect with drives_entities (resolving to declared EntityType slugs) and Step.invokes (resolving to a real Lifecycle transition) surfaces those contradictions as addressable Conflicts.
