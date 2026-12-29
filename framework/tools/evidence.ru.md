<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# evidence [РЕАЛИЗОВАНО]

## Статус

Реализовано — это действующая подкоманда CLI `hotam`, выполняющая реальную работу.

## Канон

§Requirement

## Назначение

`hotam evidence [--domain <path>] [--write] [--json]`

Собирает проверки источников и наблюдения каждого теста в свежий отчёт; --write сохраняет docs/gen/EVIDENCE.md, FINDINGS.md и подробные страницы, --json --write ещё и evidence.json; граф не меняется, неудачи тоже сохраняются.
