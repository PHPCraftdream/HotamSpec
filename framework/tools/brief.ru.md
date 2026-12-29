<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# brief [РЕАЛИЗОВАНО]

## Статус

Реализовано — это действующая подкоманда CLI `hotam`, выполняющая реальную работу.

## Канон

§Requirement

## Назначение

`hotam brief <anchor-id> [--domain <path>] [--today YYYY-MM-DD] [--json]`

За один вызов собирает всё необходимое для ориентации по якорю (internal/query.Brief): полную карточку, соседей на один переход и свежесть Requirement, заменяя 3–4 отдельных запроса (req show + req context + req related + due). Поддерживает якоря Requirement, Conflict и Assumption.
