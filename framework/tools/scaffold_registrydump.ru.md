<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# scaffold_registrydump [РЕАЛИЗОВАНО]

## Статус

Реализовано — это действующая подкоманда CLI `hotam`, выполняющая реальную работу.

## Канон

§Requirement

## Назначение

`hotam scaffold-registrydump [--domain <path>]`

Создаёт \<domain>/spec/registrydump/main.go — минимальную программу Go, импортирующую реестр Requirements корневого пакета spec/ домена и vendored-пакет spec/hotamontology, а затем выводящую json.Marshal(Requirements.All()) в stdout. Требует spec/go.mod и предварительно созданный spec/hotamontology (сначала выполните hotam vendor-ontology); идемпотентна.
