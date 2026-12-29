<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# init [РЕАЛИЗОВАНО]

## Статус

Реализовано — это действующая подкоманда CLI `hotam`, выполняющая реальную работу.

## Канон

§Domain

## Назначение

`hotam init <dir> [--name <domain-name>] [--profile consumer|full] [--parent <parent-domain-name>] [--require-provenance] [--today YYYY-MM-DD]`

Создаёт новый домен: пустой graph.json (0 узлов, поэтому all-violations=0), manifest.json, docs/gen/ и README.md со следующими командами. \<dir> может находиться в любом месте диска.
