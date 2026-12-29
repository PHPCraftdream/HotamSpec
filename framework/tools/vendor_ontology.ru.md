<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# vendor_ontology [РЕАЛИЗОВАНО]

## Статус

Реализовано — это действующая подкоманда CLI `hotam`, выполняющая реальную работу.

## Канон

§Requirement

## Назначение

`hotam vendor-ontology [--domain <path>]`

Копирует минимальное каноническое зеркало Requirement + Registry[T] (internal/ontology/canon) в \<domain>/spec/hotamontology/{requirement,registry}.go с маркером «не редактировать». Требует существующий \<domain>/spec/go.mod (Go-модуль домена для authored spec/); идемпотентна, всегда записывает текущую каноническую версию.
