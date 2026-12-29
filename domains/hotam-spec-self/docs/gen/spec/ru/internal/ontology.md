<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# SPEC.md — сгенерированный нормативный текст (Hotam-Spec)

Создано по утверждениям `graph.json` и РЕАЛЬНЫМ, проходящим сейчас запускам `go test` для каждой записи `verified_by`, зафиксированным через сценарный API `hotamspec`: нормативный текст каждого требования не написан вручную — это повествование Given/When/Then/Value, созданное реальным запуском теста. `graph.json` остаётся слоем учёта (id, краткая авторская формулировка, status); этот документ — производная проекция, не наоборот. Сам документ не является gate; свежесть механически проверяет `check_spec_md_current` (W2.3); генератор показывает только результат ТЕКУЩЕГО запуска.

**Требований с `verified_by`: 3; хотя бы одна запись сценария есть у 0; пока без `verified_by`: 0 (нет носителя в коде — честный пробел).**

---

## Требования со сценарием verified_by

## `R-conflict-is-connector-node`

**Формулировка:** Противоречие моделируется отдельным узлом Conflict с осью, контекстом и тем, кто его решает (resolver), и никогда — связью «конфликт» между требованиями.

**Статус:** УТВЕРЖДЕНО · **Обеспечение:** ОБЕСПЕЧЕНО

### `internal/ontology/graph_smoke_test.go:TestConflictPredicates`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

## `R-lifecycle-type-exists`

**Формулировка:** Общий модуль жизненных циклов определяет типы State, Transition и Lifecycle.

**Статус:** УТВЕРЖДЕНО · **Обеспечение:** ОБЕСПЕЧЕНО

### `internal/ontology/graph_smoke_test.go:TestCanonicalLifecyclesSanity`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

## `R-requirement-freshness-fields`

**Формулировка:** У требования есть необязательные поля свежести (last_reviewed_at, review_after, evidence, source_refs) и ПРОИЗВОДНАЯ история изменений узла, которая только дополняется (history: набор HistoryEntry). Каждую запись HistoryEntry пишет система предложений из разницы полей при каждом изменении уже существующего узла: никогда при первом создании и никогда руками. История СТРУКТУРНО правильна: у каждой записи непустые отметка времени и описание, а отметки не убывают.

**Статус:** УТВЕРЖДЕНО · **Обеспечение:** ОБЕСПЕЧЕНО

### `internal/proposal/proposal_test.go:TestApply_Requirement_UpdateAppendsHistory`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

## Без сценария (нет verified_by — честный пробел)

Требования без записи `verified_by`: утверждённое требование без носителя в коде — честно обозначенный долг плана (как в разбиении TRACEABILITY.md/COVERAGE.md), а не молчаливо заявленная запись сценария.

_Нет — у каждого требования этого домена есть хотя бы одна запись `verified_by`._
