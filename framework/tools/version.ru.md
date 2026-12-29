<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# version [РЕАЛИЗОВАНО]

## Статус

Реализовано — это действующая подкоманда CLI `hotam`, выполняющая реальную работу.

## Канон

§Operator

## Назначение

`hotam version`

Выводит версию бинарного файла hotam, commit и дату сборки (значения по умолчанию при сборке — "dev"/"unknown"/"unknown", можно задать через -ldflags -X main.version/commit/buildDate).
