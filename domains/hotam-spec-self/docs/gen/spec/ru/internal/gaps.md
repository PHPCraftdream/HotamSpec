<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# SPEC.md — сгенерированный нормативный текст (Hotam-Spec)

Создано по утверждениям `graph.json` и РЕАЛЬНЫМ, проходящим сейчас запускам `go test` для каждой записи `verified_by`, зафиксированным через сценарный API `hotamspec`: нормативный текст каждого требования не написан вручную — это повествование Given/When/Then/Value, созданное реальным запуском теста. `graph.json` остаётся слоем учёта (id, краткая авторская формулировка, status); этот документ — производная проекция, не наоборот. Сам документ не является gate; свежесть механически проверяет `check_spec_md_current` (W2.3); генератор показывает только результат ТЕКУЩЕГО запуска.

**Требований с `verified_by`: 1; хотя бы одна запись сценария есть у 1; пока без `verified_by`: 0 (нет носителя в коде — честный пробел).**

---

## Требования со сценарием verified_by

## `R-gaps-hints-what-examples-leave-out`

**Формулировка:** hotam gaps показывает каждый атом с его методом и записанными примерами и подсказывает, ничего не блокируя, чего примеры не показали; с --model он показывает, какие поля, состояния и операции модели не покрыты ни одним атомом и какие объекты в одном состоянии выписаны в нескольких тестах.

**Статус:** УТВЕРЖДЕНО · **Обеспечение:** ОБЕСПЕЧЕНО

### `internal/gaps/gaps_test.go:TestModelMap_AsksForTheStateNoExampleShows`

**О состоянии, которого нет в примерах, спрашивают, пока его не покажут**

- Дано: читатель, который бывает открыт, приостановлен или закрыт, и примеры, где приостановленного нет
- Когда перечисляют пробелы модели
- Тогда названо состояние «приостановлен» — **выполнено**
- Когда добавляют пример с приостановленным читателем
- Тогда состояние «приостановлен» больше не названо — **выполнено**

### `internal/gaps/gaps_test.go:TestCollect_HintsWhatTheExamplesLeaveOut`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/gaps/gaps_test.go:TestCollect_FullExamplesLeaveNoHint`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/gaps/gaps_test.go:TestCollect_SelectsByIDAndByChange`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/gaps/gaps_test.go:TestBuildModelMap`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/gaps/shared_states_test.go:TestModelMap_NamesTheStateSeveralTestsWriteOut`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

## Без сценария (нет verified_by — честный пробел)

Требования без записи `verified_by`: утверждённое требование без носителя в коде — честно обозначенный долг плана (как в разбиении TRACEABILITY.md/COVERAGE.md), а не молчаливо заявленная запись сценария.

_Нет — у каждого требования этого домена есть хотя бы одна запись `verified_by`._
