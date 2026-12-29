<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Operator

## Канон

The acting facet of a Stakeholder (M20: NEW TYPE).

## Описание

An Operator is the acting facet of a Stakeholder (§Stakeholder). Where a Stakeholder answers 'who is accountable', an Operator answers 'who can act, within what context, over which slice of the graph'. The two facets MUST stay separate. Every Operator carries a typed anchor starting with 'OP-', references a Stakeholder.id, has a lifecycle matched by OperatorLifecycle, carries a ContextBudget bounding its WORKING store, and optionally has a parent Operator (the delegation hierarchy).

## Обоснование

WHY a new type (M20 = new type, not a Stakeholder facet): separating them (Operator is a NEW TYPE referencing Stakeholder) preserves the resolver-distinct boundary at the methodology altitude. A Stakeholder is an accountability node; the acting/context/domain facet lives on Operator. Conflating them would merge accountability with action and re-introduce the invisibility the boundary forbids.
