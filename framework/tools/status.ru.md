<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# status [РЕАЛИЗОВАНО]

## Статус

Реализовано — это действующая подкоманда CLI `hotam`, выполняющая реальную работу.

## Канон

§Operator

## Назначение

`hotam status [--domain <path>] [--today YYYY-MM-DD] [--json]`

Краткая сводка одним вызовом: главное действие и долг из what-now (internal/diagnose), счётчики свежести из due (internal/freshness) и число нарушений из all-violations (internal/invariants). Не блокирует работу; код выхода всегда 0.
