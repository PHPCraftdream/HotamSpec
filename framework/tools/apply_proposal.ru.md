<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# apply_proposal [РЕАЛИЗОВАНО]

## Статус

Реализовано — это действующая подкоманда CLI `hotam`, выполняющая реальную работу.

## Канон

§Proposal

## Назначение

`hotam apply-proposal <proposal.json> [--batch <dir>] [--domain <path>] --today YYYY-MM-DD [--ack-conflict <C-id>] [--decision-ref "..."]`

Механически применяет одобренные resolver-ом JSON-предложения (internal/proposal) к graph.json домена.
