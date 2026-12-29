<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Stakeholder

## Канон

Who owns requirements and resolvers conflicts.

## Описание

A Stakeholder is the human (or role) accountable for a piece of the requirement graph. Two distinct accountabilities exist and MUST stay separate: OWNER of a Requirement (defends that requirement's claim) and RESOLVER of a Conflict (holds the tension between requirements; by construction the resolver is NOT the owner of any member requirement, because a conflict lives BETWEEN stakeholders).

## Обоснование

WHY a first-class node (not a free-text 'owner: Finance'): accountability is the external anchor of the whole internal loop. Every OPEN question, every undecided conflict, every dead-assumption fallout resolves to a named stakeholder the harness can point at. Without a stable id there is nobody to escalate to and the loop floats free of reality.
