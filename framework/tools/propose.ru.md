<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# propose [РЕАЛИЗОВАНО]

## Статус

Реализовано — это действующая подкоманда CLI `hotam`, выполняющая реальную работу.

## Канон

§Proposal

## Назначение

`hotam propose <requirement|rejection|stakeholder|axis|assumption|conflict> [flags] [--domain <path>] [--today YYYY-MM-DD] [--out <path>] [--land] [--claude-md <path>] [--json]`

Создаёт корректный JSON-проект из flags (схема задаётся инструментом, а не памятью агента), перед записью автоматически выполняет confront и при необходимости запускает --land (apply+regen+reverify) в том же вызове. Для сложных типов (ConflictTransition, EntityType, …) сохраняется путь ручного JSON (hotam land \<file.json>).
