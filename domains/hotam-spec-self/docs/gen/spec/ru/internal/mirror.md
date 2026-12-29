<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# SPEC.md — сгенерированный нормативный текст (Hotam-Spec)

Создано по утверждениям `graph.json` и РЕАЛЬНЫМ, проходящим сейчас запускам `go test` для каждой записи `verified_by`, зафиксированным через сценарный API `hotamspec`: нормативный текст каждого требования не написан вручную — это повествование Given/When/Then/Value, созданное реальным запуском теста. `graph.json` остаётся слоем учёта (id, краткая авторская формулировка, status); этот документ — производная проекция, не наоборот. Сам документ не является gate; свежесть механически проверяет `check_spec_md_current` (W2.3); генератор показывает только результат ТЕКУЩЕГО запуска.

**Требований с `verified_by`: 3; хотя бы одна запись сценария есть у 1; пока без `verified_by`: 0 (нет носителя в коде — честный пробел).**

---

## Требования со сценарием verified_by

## `R-acceptance-changed-since-is-shown`

**Формулировка:** Как только в домене есть хотя бы одна приёмка, hotam mirror todo и полоса hotam what-now перечисляют атомы, у которых последней приёмки нет или она не SIGNED, и приёмки, данные для хэша пары, который уже не текущий (изменено после приёмки). Домену без единой приёмки строка о приёмке в полосе не показывается.

**Статус:** УТВЕРЖДЕНО · **Обеспечение:** ОБЕСПЕЧЕНО

### `internal/mirror/survey_test.go:TestTakeShowsAcceptance`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `cmd/hotam/mirror_accept_test.go:TestAcceptanceLinesInTodoAndBand`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

## `R-mirror-mark-goes-stale`

**Формулировка:** Записанное прочтение показывается как STALE, если после записи изменились формулировка требования, исходник из implemented_by, исходник помощника, который вызывает атом из implemented_by, или исходник из verified_by; пока меняется посторонний код, оно остаётся CURRENT.

**Статус:** УТВЕРЖДЕНО · **Обеспечение:** ОБЕСПЕЧЕНО

### `internal/mirror/mirror_test.go:TestMarkGoesStaleWhenCodeChanges`

**Прочтение действует, только пока правило и его код такие, какими их прочли**

- Дано: правило, фразу и код которого прочли вместе и признали совпадающими
- Когда ничего не изменилось
- Тогда состояние прочтения CURRENT — **выполнено**
- Когда код правила меняется
- Тогда состояние прочтения STALE — **выполнено**
- Когда спрашивают о правиле, которое никто не читал
- Тогда состояние прочтения NONE — **выполнено**

### `internal/mirror/mirror_test.go:TestPairIgnoresUnrelatedCodeAndLineEndings`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/mirror/helpers_test.go:TestPairGoesStaleWhenAHelperChanges`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/mirror/helpers_test.go:TestPairShowsHelpersButNotOtherAtoms`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/mirror/helpers_test.go:TestPairFollowsADocumentedMethodNoRequirementNames`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

## `R-mirror-owed-readings-listed`

**Формулировка:** hotam mirror todo и полоса под hotam what-now перечисляют для домена требования, у которых implemented_by называет атом, а прочтения нет; требования, пара которых изменилась после последнего прочтения; и текущие прочтения с вердиктом не matches (partial, mismatch или cannot_judge) — как вопросы аналитику. Список вычисляется вживую из написанного вручную кода и хранилища прочтений, вне диагностики и создаваемых документов, а сам движок вердиктов не выносит.

**Статус:** УТВЕРЖДЕНО · **Обеспечение:** ОБЕСПЕЧЕНО

### `internal/mirror/survey_test.go:TestTakeListsWhereReadingIsOwed`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `cmd/hotam/mirror_test.go:TestReadingLinesInTodoAndBand`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

## Без сценария (нет verified_by — честный пробел)

Требования без записи `verified_by`: утверждённое требование без носителя в коде — честно обозначенный долг плана (как в разбиении TRACEABILITY.md/COVERAGE.md), а не молчаливо заявленная запись сценария.

_Нет — у каждого требования этого домена есть хотя бы одна запись `verified_by`._
