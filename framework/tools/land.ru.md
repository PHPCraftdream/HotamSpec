<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# land [РЕАЛИЗОВАНО]

## Статус

Реализовано — это действующая подкоманда CLI `hotam`, выполняющая реальную работу.

## Канон

§Closure

## Назначение

`hotam land <proposal.json> [--batch <dir>] [--domain <path>] --today YYYY-MM-DD [--claude-md <path>] [--ack-conflict <C-id>] [--decision-ref "..."] [--json]`

Единая точка CLI для apply-proposal -> gen-spec -> all-violations (internal/proposal + internal/generator + internal/invariants).
