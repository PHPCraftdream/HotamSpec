<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# init_project [РЕАЛИЗОВАНО]

## Статус

Реализовано — это действующая подкоманда CLI `hotam`, выполняющая реальную работу.

## Канон

§Domain

## Назначение

`hotam init-project <dir> [--domain <name>] [--owner <stakeholder-id>] [--discipline full|""] [--require-provenance] [--today YYYY-MM-DD]`

Одним вызовом создаёт полный каркас Hotam-Spec для внешнего бизнес-проекта: создаёт базовый домен в \<dir>/domains/\<name> (по умолчанию main) командой init, записывает маркер проекта (.hotam-spec-project) и генерирует корневой кристалл (CLAUDE.md/AGENTS.md/GEMINI.md) и все docs/gen/* командой gen-spec. Отказывает до любой записи, если уже есть маркер проекта, рукописный CLAUDE.md, AGENTS.md или GEMINI.md либо файл каркаса, который пришлось бы перезаписать.
