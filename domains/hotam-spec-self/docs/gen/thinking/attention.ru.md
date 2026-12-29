<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Attention

## Канон

What asks for the operator's attention now, as typed signals ranked by priority band; `hotam what-now` prints them.

## Описание

Every signal an agent is obliged to notice — 'here is what needs your attention right now' — is produced by a NAMED source in internal/diagnose and returned as a flat list of typed Signal records, read from the graph alone, so the same graph gives the same list. What depends on today's date (overdue reviews) or on files outside the graph (unread rules) is added only by the live commands, never written into a committed document.

## Обоснование

WHY one list (not a signal per command): scattered signals make every agent remember where to look. With one source `hotam what-now`, `hotam status` and the crystal say the same thing, and a new signal needs one place.
