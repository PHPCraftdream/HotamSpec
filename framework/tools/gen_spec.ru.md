<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# gen_spec [РЕАЛИЗОВАНО]

## Статус

Реализовано — это действующая подкоманда CLI `hotam`, выполняющая реальную работу.

## Канон

§Generator

## Назначение

`hotam gen-spec [--domain <path>] [--spec] [--claude-md <path>] [--profile consumer|full] [--today YYYY-MM-DD]`

Пересоздаёт docs/gen/*.md домена по исполняемой модели (internal/generator + internal/ontology), структурно исключая расхождения.
