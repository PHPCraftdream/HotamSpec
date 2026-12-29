<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Тикеты и задачи

[Содержание](../../../SPEC.ru.md)

## Требования

<a id="rule-R-task-vs-action-distinct-altitudes"></a>

### `R-task-vs-action-distinct-altitudes`

Тип узла Task в методологии (моделируемая единица работы) и Action в среде запуска (указание исправить граф) — разные типы на разных высотах; их никогда не сливают.

**Зачем:** A modeled work item and a harness instruction to fix the graph live at different altitudes; merging them would mix the domain's behavior with the tool's diagnostics. The separation holds by omission: there is no Task type.

**Судит человек**

<a id="rule-R-user-request-decomposed-to-tickets"></a>

### `R-user-request-decomposed-to-tickets`

Получив просьбу пользователя, оператор сразу, до начала работы, раскладывает её в диалоге на тикеты и спрашивает, куда их записать: в задачи сеанса или в систему тикетов.

**Зачем:** Decomposing before work makes each unit explicit and routable, so a multi-part request is not collapsed into one action, and the resolver chooses the routing (resolver verdict 2026-07-03). It happens in dialogue, so no check can verify it.

**Судит человек**

<a id="rule-R-ticket-engine-on-disk"></a>

### `R-ticket-engine-on-disk`

Единицы работы ведутся долговечными тикетами на диске, tickets/\<status>/T-\<n>.md: заголовок в JSON и тело в Markdown; создают их и переносят между каталогами статусов инструменты ticket_*.

**Зачем:** A queue kept in chat evaporates between sessions; a committed file whose status is its folder makes a status change a visible move in git. Not implemented.

**Пока не доказано, ждёт:** blocked on the ticket_* tool family (create/edit/move/comment/list/show), Planned in internal/methodology/planned_tools.go

<a id="rule-R-ticket-carries-history"></a>

### `R-ticket-carries-history`

В каждом тикете есть раздел ## History, который только дополняется: каждое изменение (создание, смена статуса, комментарий, правка текста) оставляет одну машиночитаемую запись, а правка текста сохраняет прежний текст.

**Зачем:** A ticket's status and text changes must stay auditable across mutations, including what the text said before. Not implemented: there is no ticket engine.

**Пока не доказано, ждёт:** blocked on the ticket_* tool family (the History appender is part of the engine), Planned in internal/methodology/planned_tools.go

<a id="rule-R-ticket-mutation-via-tools-only"></a>

### `R-ticket-mutation-via-tools-only`

Заголовок и History тикета меняют только инструменты ticket_* и никогда — правка файла руками.

**Зачем:** The encapsulation the resolver demanded: creation, status movement and auto-history must be owned by the tools so the History trail is never skipped. This is INHERENTLY_PROSE discipline, not closeable debt: a filesystem can always be hand-edited and no test can prove authorship of a line. Its enforceable teeth live in R-ticket-carries-history (each mutation demonstrably appends History); this atom names the discipline that keeps hands off the header.

**Судит человек**

<a id="rule-R-open-tickets-visible"></a>

### `R-open-tickets-visible`

what-now показывает отдельную полосу (только в CLI) со сводкой открытых тикетов на диске по статусам; она читается из файловой системы и никогда не попадает в DiagnoseSignals.

**Зачем:** Without a summary the on-disk queue is invisible until someone remembers to list the tickets (R-agent-never-lost). It reads the filesystem, so it stays out of DiagnoseSignals to keep generated docs byte-stable. Not implemented.

**Пока не доказано, ждёт:** blocked on the ticket_* tool family + the what-now open_tickets signal producer, Planned in internal/methodology/planned_tools.go
