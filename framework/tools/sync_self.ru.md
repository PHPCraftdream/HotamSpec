<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# sync_self [РЕАЛИЗОВАНО]

## Статус

Реализовано — это действующая подкоманда CLI `hotam`, выполняющая реальную работу.

## Канон

§Requirement

## Назначение

`hotam sync-self [--domain <path>] [--today YYYY-MM-DD] [--confirm-hash <hex>] [--reason "..."] [--ack-conflict <C-id>] [--decision-ref "..."] [--json]`

Проецирует собственный реестр требований Go-движка в graph.json домена self-hosting только этого репозитория. По умолчанию dry-run формирует отчёт ADDED/CHANGED, показывает проверки confront/pre-post-violation/append-only и печатает diff-hash; --confirm-hash повторно проверяет текущее состояние диска и при успешных проверках записывает graph.json, пересоздаёт документы и запускает all-violations (откат при ошибке после записи).
