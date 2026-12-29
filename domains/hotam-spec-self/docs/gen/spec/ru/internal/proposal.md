<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# SPEC.md — сгенерированный нормативный текст (Hotam-Spec)

Создано по утверждениям `graph.json` и РЕАЛЬНЫМ, проходящим сейчас запускам `go test` для каждой записи `verified_by`, зафиксированным через сценарный API `hotamspec`: нормативный текст каждого требования не написан вручную — это повествование Given/When/Then/Value, созданное реальным запуском теста. `graph.json` остаётся слоем учёта (id, краткая авторская формулировка, status); этот документ — производная проекция, не наоборот. Сам документ не является gate; свежесть механически проверяет `check_spec_md_current` (W2.3); генератор показывает только результат ТЕКУЩЕГО запуска.

**Требований с `verified_by`: 3; хотя бы одна запись сценария есть у 1; пока без `verified_by`: 0 (нет носителя в коде — честный пробел).**

---

## Требования со сценарием verified_by

## `R-requirement-update-signoff-typed`

**Формулировка:** Правка требования или переписывание допущения, за которыми стоит настоящее решение человека, ОБЯЗАНЫ нести в получившейся записи истории типизированное подтверждение (ontology.Signoff: decided_by, date, verbatim, instrument), где decided_by — объявленная заинтересованная сторона. Свободный текст --decision-ref остаётся только для механических пометок (например, привязки существующего теста к существующему требованию) и никогда не заменяет подтверждение настоящего решения.

**Статус:** ЧЕРНОВИК · **Обеспечение:** ТЕКСТОВО

### `internal/proposal/history_signoff_test.go:TestApply_Requirement_UpdateWithSignoff_LandsIntoHistory`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

### `internal/invariants/history_signoff_checks_test.go:TestHistorySignoffChecks_CleanOnRealGraph`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

## `R-spec-link-embodied-vs-proven`

**Формулировка:** Связь требования с написанным вручную кодом состоит из двух НЕЗАВИСИМЫХ полей, которые никогда не сливаются в одно. implemented_by называет, ГДЕ требование ВОПЛОЩЕНО (ссылка file:symbol с путём в дереве spec/ домена, модель или метод, который осуществляет формулировку), а verified_by — ГДЕ оно ДОКАЗАНО (ссылка file:test с путём, исполняемый тест, который показывает, что формулировка верна). Символ без доказывающего теста и тест без символа, который он проверяет, — неполная связь: для ENFORCED нужны обе половины (см. R-enforced-requires-enforcer-or-authored-link). Но поля отвечают на два РАЗНЫХ вопроса, их никогда не объединяют и не считают синонимами.

**Статус:** УТВЕРЖДЕНО · **Обеспечение:** ОБЕСПЕЧЕНО

### `internal/proposal/proposal_test.go:TestApply_Requirement_ImplementedByAndVerifiedByAreOrthogonal`

_Нет описания сценария: verified_by test passed but recorded no matching atom evidence._

## `R-no-hand-edit-graph`

**Формулировка:** graph.json домена меняют только команды записи движка; изменение в обход них обнаруживается, как только graph.lock или реестр требований на Go перестаёт с ним совпадать.

**Статус:** УТВЕРЖДЕНО · **Обеспечение:** ОБЕСПЕЧЕНО

### `internal/loader/lock_real_domains_test.go:TestNoHandEditGraph_RealDomainLocksPinCurrentGraph`

**graph.json меняется только через proposal.Apply, который пишет граф и замок вместе, а несовпадение с замком находит VerifyLock**

- Дано: у каждого настоящего домена рядом с graph.json лежит закрепляющий его graph.lock (domain_count=2)
- Когда VerifyLock сверяет graph.lock каждого настоящего домена с его graph.json
- Тогда каждый замок закрепляет текущий graph.json: правок в обход apply-proposal и land нет — **выполнено**
- Дано: наименьший верный граф, записанный во временный каталог разрешённым способом, пока без замка
- Когда proposal.Apply проводит в этот граф предложение нового требования
- Тогда VerifyLock подтверждает, что новый graph.lock соответствует новому graph.json — **выполнено**
- Тогда применённое предложение действительно есть в графе на диске — **выполнено**
- Значение (applied_requirement=4 requirements after apply)

## Без сценария (нет verified_by — честный пробел)

Требования без записи `verified_by`: утверждённое требование без носителя в коде — честно обозначенный долг плана (как в разбиении TRACEABILITY.md/COVERAGE.md), а не молчаливо заявленная запись сценария.

_Нет — у каждого требования этого домена есть хотя бы одна запись `verified_by`._
