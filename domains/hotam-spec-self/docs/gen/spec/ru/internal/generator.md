<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# SPEC.md — сгенерированный нормативный текст (Hotam-Spec)

Создано по утверждениям `graph.json` и РЕАЛЬНЫМ, проходящим сейчас запускам `go test` для каждой записи `verified_by`, зафиксированным через сценарный API `hotamspec`: нормативный текст каждого требования не написан вручную — это повествование Given/When/Then/Value, созданное реальным запуском теста. `graph.json` остаётся слоем учёта (id, краткая авторская формулировка, status); этот документ — производная проекция, не наоборот. Сам документ не является gate; свежесть механически проверяет `check_spec_md_current` (W2.3); генератор показывает только результат ТЕКУЩЕГО запуска.

**Требований с `verified_by`: 2; хотя бы одна запись сценария есть у 0; пока без `verified_by`: 0 (нет носителя в коде — честный пробел).**

---

## Требования со сценарием verified_by

## `R-authored-spec-projections-are-derived`

**Формулировка:** TRACEABILITY.md, MODELS.md и COVERAGE.md движок собирает из графа и кода.

**Статус:** УТВЕРЖДЕНО · **Обеспечение:** ОБЕСПЕЧЕНО

### `internal/generator/constitution_entities_framework_repomap_test.go:TestBuildTraceability_ByteIdenticalToFixture`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/generator/constitution_entities_framework_repomap_test.go:TestBuildModels_ByteIdenticalToFixture`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/generator/scenario_traceability_test.go:TestBuildCoverage_ModeIndependent_VerifiedByGoTestExecutionDoesNotChangeOutput`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

## `R-pipeline-live-state-from-typed-carriers`

**Формулировка:** Текущее состояние в PIPELINE.md (до какого этапа дошли требования домена, сколько из них SIGNED или DEFERRED на каждом объявленном этапе, сколько конфликтов DECIDED, HELD или UNRESOLVED) создаётся из типизированных полей ПРИ КАЖДОМ запуске `hotam gen-spec`: из Requirement.gate_signoffs и состояния жизненного цикла конфликтов, прочитанных вживую через GateSignoffTally, GateFrontier и ConflictLifecycleTally из internal/graphfacts, — и НИКОГДА не хранится снимком на дату в тексте `why` процесса или шага. Текст `why` хранит только ДОЛГОВЕЧНОЕ обоснование: зачем этап, почему такой порядок, чем важен процесс. Живой подсчёт или датированный статус в таком тексте неизбежно устаревает: проекцию `hotam gen-spec` пересоздаёт, а прозу — никто.

**Статус:** ЧЕРНОВИК · **Обеспечение:** ТЕКСТОВО

### `internal/generator/pipeline_livestate_test.go:TestBuildPipeline_LiveStateRendersDedupedGateTallyAndConflictLifecycle`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/invariants/authored_prose_snapshot_test.go:TestCheckAuthoredProseSnapshot_FiresOnGlobexShapedSentence`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

## Без сценария (нет verified_by — честный пробел)

Требования без записи `verified_by`: утверждённое требование без носителя в коде — честно обозначенный долг плана (как в разбиении TRACEABILITY.md/COVERAGE.md), а не молчаливо заявленная запись сценария.

_Нет — у каждого требования этого домена есть хотя бы одна запись `verified_by`._
