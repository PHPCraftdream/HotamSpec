<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# scaffold_registrydump [РЕАЛИЗОВАНО]

## Статус

Реализовано — это действующая подкоманда CLI `hotam`, выполняющая реальную работу.

## Канон

§Requirement

## Назначение

`hotam scaffold-registrydump [--domain <path>]`

Создаёт \<domain>/spec/registrydump/main.go — минимальную программу Go, которая импортирует реестр Requirements корневого пакета spec/ домена и выводит JSON в stdout: {"requirements": [...], "stakeholders": [...]}, если этот пакет объявляет и Stakeholders (init-project его создаёт), иначе массив Requirements.All(). Требует spec/go.mod и предварительно созданный spec/hotamontology (сначала выполните hotam vendor-ontology). Запустите снова, когда добавите или уберёте Stakeholders; main.go без заголовка генератора остаётся как есть.
