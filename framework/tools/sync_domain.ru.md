<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# sync_domain [РЕАЛИЗОВАНО]

## Статус

Реализовано — это действующая подкоманда CLI `hotam`, выполняющая реальную работу.

## Канон

§Requirement

## Назначение

`hotam sync-domain [--domain <path>] [--today YYYY-MM-DD] [--confirm-hash <hex>] [--reason "..."] [--ack-conflict <C-id>] [--decision-ref "..."] [--json]`

Записывает в graph.json требования, которые домен хранит в коде: атомы (документированные методы, выполненные их тестами hotamspec) и записи spec/requirements.go. По умолчанию пробный запуск: печатает разницу и diff-hash; --confirm-hash записывает её, обновляет документы и проверяет граф.
