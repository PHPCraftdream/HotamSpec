<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Ticket

## Канон

A durable on-disk work item: a header + Markdown body + history, kept by hand under tickets/.

## Описание

A ticket lives at tickets/\<status>/T-\<n>.md with a JSON header, a Markdown body and a History section. It is edited by hand today: no command creates or moves tickets, so whoever changes one adds the History line.

## Обоснование

WHY on-disk tickets (not in-graph state): a ticket is operational scratch tracked in the filesystem, deliberately outside the graph so it cannot pollute the content-free substrate. The History makes the work item's lifecycle auditable without a separate changelog.
