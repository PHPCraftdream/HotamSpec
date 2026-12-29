<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# SPEC.md — сгенерированный нормативный текст (Hotam-Spec)

Создано по утверждениям `graph.json` и РЕАЛЬНЫМ, проходящим сейчас запускам `go test` для каждой записи `verified_by`, зафиксированным через сценарный API `hotamspec`: нормативный текст каждого требования не написан вручную — это повествование Given/When/Then/Value, созданное реальным запуском теста. `graph.json` остаётся слоем учёта (id, краткая авторская формулировка, status); этот документ — производная проекция, не наоборот. Сам документ не является gate; свежесть механически проверяет `check_spec_md_current` (W2.3); генератор показывает только результат ТЕКУЩЕГО запуска.

**Требований с `verified_by`: 3; хотя бы одна запись сценария есть у 0; пока без `verified_by`: 0 (нет носителя в коде — честный пробел).**

---

## Требования со сценарием verified_by

## `R-recorder-fact-tolerance-and-wrapped-errors`

**Формулировка:** hotamspec.Fact принимает результат с плавающей точкой, который отличается от want не больше чем на объявленный WithTolerance, и записывает ожидаемое значение как "want ± tolerance"; он отвергает эту опцию вместе с WithCase, с Holds, с результатом не с плавающей точкой и с отрицательным или не конечным допуском. Ненулевая ошибка в want совпадает с любой полученной ошибкой, которая её оборачивает (errors.Is); в остальном ошибки сравниваются по типу и сообщению.

**Статус:** УТВЕРЖДЕНО · **Обеспечение:** ОБЕСПЕЧЕНО

### `internal/recorder/canon/display_test.go:TestFact_WithTolerance`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/recorder/canon/display_test.go:TestFact_ErrorMatchesWrappedSentinel`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

## `R-recorder-renders-struct-by-field`

**Формулировка:** Рекордер hotamspec показывает структуру, у которой все поля экспортируемые и нет методов String, Error и Format, по полям в порядке объявления, как {Name:value Other:value}, а её типизированное значение записывает объектом с именами полей, поэтому ввод вроде WithInput(Transfer{From: 1, To: 2}) показывает, что было подано. Структура с неэкспортируемым полем или собственным текстом сохраняет вид из fmt, а типизированное значение ошибки — её сообщение.

**Статус:** УТВЕРЖДЕНО · **Обеспечение:** ОБЕСПЕЧЕНО

### `internal/recorder/canon/display_test.go:TestRenderValue_StructByField`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/recorder/canon/display_test.go:TestTypedValue_StructIsAnObject`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/recorder/canon/display_test.go:TestWithInput_StructShowsWhatWentIn`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/recorder/canon/display_test.go:TestStructEqualityStaysFieldStrict`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/recorder/canon/display_test.go:TestTypedValue_ErrorIsItsMessage`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

## `R-scenario-worded-whole`

**Формулировка:** Если сценарий даёт заголовок или шаг на другом языке, он даёт на этом языке заголовок и все шаги; иначе его тест падает и называет недостающее. Сценарий без таких переводов не получает обязанностей и показывается как написан.

**Статус:** УТВЕРЖДЕНО · **Обеспечение:** ОБЕСПЕЧЕНО

### `internal/recorder/canon/hotamspec_test.go:TestScenario_In_WordsTheWholeStoryOrFails`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/recorder/canon/hotamspec_test.go:TestScenario_In_PartialTranslationIsRecordedAsFailed`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

## Без сценария (нет verified_by — честный пробел)

Требования без записи `verified_by`: утверждённое требование без носителя в коде — честно обозначенный долг плана (как в разбиении TRACEABILITY.md/COVERAGE.md), а не молчаливо заявленная запись сценария.

_Нет — у каждого требования этого домена есть хотя бы одна запись `verified_by`._
