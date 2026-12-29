<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Graph

## Канон

The requirement store (with its conflict bookkeeping) and its traversal helpers.

## Описание

The store is a JSON file, domains/\<name>/graph.json, loaded by internal/loader into an internal/ontology.Graph: lists of Axes, Stakeholders, Assumptions, Requirements and Conflicts that name each other by id. The invariants, the generator and the commands all read this one instance. In a domain with code authority the Requirements are a projection of its Go code, written by sync-domain. CONTENT-FREE FRAMEWORK: the engine ships ZERO business data.

## Обоснование

WHY traversal lives in functions outside the node types: the ontology types stay pure data and the queries stay in one auditable place. WHY a file and not a database: the graph is reviewed, versioned and merged like the code beside it, and graph.lock refuses a hand edit.
