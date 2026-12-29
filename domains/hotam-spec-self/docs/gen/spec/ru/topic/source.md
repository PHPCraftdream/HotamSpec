<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Источники и покрытие

[Содержание](../../../SPEC.ru.md)

## Qualification

Qualification — что автор говорит о требовании, которое не просто проверено.

**Поля:** Status (`string`), Rationale (`string`), Profile (`string`), Sources (`int`)

<a id="rule-R-coverage-qualification-is-authored"></a>

### Автор может назвать требование только неподдерживаемым, недостижимым или непроверенным

**Объект и операция:** `Qualification.IsAuthored`

| Случай | Status | Rationale | Profile | Sources | Результат |
|---|---|---|---|---|---|
| qualified-unsupported | unsupported_recommendation | "" | "" | 0 | да |
| qualified-unreachable | unreachable | "" | "" | 0 | да |
| qualified-unverified | unverified | "" | "" | 0 | да |
| qualified-as-verified | verified | trust me | "" | 0 | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-coverage-qualification-is-authored`

**Зачем:** A declared limitation differs from an observed test verdict and must not hide an actual discrepancy.

**Код:** [`Qualification.IsAuthored`](../../../../../../../internal/rules/record.go) · **Доказано:** [`TestQualificationIsAuthored`](../../../../../../../internal/rules/record_test.go), `check_coverage_declarations_justified`

<a id="rule-R-coverage-qualification-gives-its-reason"></a>

### Оговорка о покрытии называет свою причину

**Объект и операция:** `Qualification.HasRationale`

| Случай | Status | Rationale | Profile | Sources | Результат |
|---|---|---|---|---|---|
| qualified-with-reason | unverified | no device to test on | "" | 0 | да |
| qualified-without-reason | unverified |   | "" | 0 | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-coverage-qualification-gives-its-reason`

**Зачем:** A limitation without a reason cannot be reviewed.

**Код:** [`Qualification.HasRationale`](../../../../../../../internal/rules/record.go) · **Доказано:** [`TestQualificationHasRationale`](../../../../../../../internal/rules/record_test.go), `check_coverage_declarations_justified` · **Опирается на:** [`R-coverage-qualification-is-authored`](#rule-R-coverage-qualification-is-authored)

<a id="rule-R-unreachable-coverage-names-its-profile"></a>

### Требование, названное недостижимым, называет профиль, в котором до него не дойти

**Объект и операция:** `Qualification.NamesProfile`

| Случай | Status | Rationale | Profile | Sources | Результат |
|---|---|---|---|---|---|
| qualified-with-profile | unreachable | "" | wasm32 | 0 | да |
| qualified-needs-no-profile | unverified | "" | "" | 0 | да |
| qualified-without-profile | unreachable | "" |   | 0 | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-unreachable-coverage-names-its-profile`

**Зачем:** Unreachable holds only for a particular environment.

**Код:** [`Qualification.NamesProfile`](../../../../../../../internal/rules/record.go) · **Доказано:** [`TestQualificationNamesProfile`](../../../../../../../internal/rules/record_test.go), `check_coverage_declarations_justified` · **Опирается на:** [`R-coverage-qualification-is-authored`](#rule-R-coverage-qualification-is-authored)

<a id="rule-R-coverage-qualification-names-its-source"></a>

### Требование, названное неподдерживаемым или недостижимым, называет хотя бы один источник

**Объект и операция:** `Qualification.NamesSource`

| Случай | Status | Rationale | Profile | Sources | Результат |
|---|---|---|---|---|---|
| qualified-with-source | unsupported_recommendation | "" | "" | 1 | да |
| qualified-needs-no-source | unverified | "" | "" | 0 | да |
| qualified-verified-needs-no-source | verified | "" | "" | 0 | да |
| qualified-without-source | unsupported_recommendation | "" | "" | 0 | нет |
| qualified-unreachable-without-source | unreachable | "" | "" | 0 | нет |

**Исполненные проверки:** успешно 5; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-coverage-qualification-names-its-source`

**Зачем:** The limitation must lead back to the clause it limits.

**Код:** [`Qualification.NamesSource`](../../../../../../../internal/rules/record.go) · **Доказано:** [`TestQualificationNamesSource`](../../../../../../../internal/rules/record_test.go), `check_coverage_declarations_justified` · **Опирается на:** [`R-coverage-qualification-is-authored`](#rule-R-coverage-qualification-is-authored)

## Требования

<a id="rule-R-conformance-audit-own-fields"></a>

### `R-conformance-audit-own-fields`

Аудит соответствия запускают только его собственные объявленные rule_cases, clauses, profiles, compositions или поля требования atom_kind, cases, clause_links, strength, applicability и precedence. Он проверяет и показывает объявленные структурные свидетельства соответствия и не заявляет о смысловой полноте, о соответствии всему корпусу или о том, что виновата реализация.

**Зачем:** Clause inventories, rule cases, profiles and composition provenance introduce distinct obligations; an existing language, discipline, or self-executing opt-in is not consent to those obligations.

**Код:** [`checkConformanceAudit`](../../../../../../../internal/invariants/conformance_audit.go) · **Доказано:** `check_conformance_audit` · **Опирается на:** [`R-opt-in-trigger-owns-its-own-obligations`](opt-in.md#rule-R-opt-in-trigger-owns-its-own-obligations)

<a id="rule-R-normative-document-valid"></a>

### `R-normative-document-valid`

В домене, который объявил conformance.document_sections, каждый раздел, блок, ссылка на текст, пункт и выбранный пример находятся однозначно и полностью переведены до публикации документа; это механически проверяет check_normative_document_valid.

**Зачем:** The check guards structure only (stable identities, bindings, translations, no inferred case scope); whether a block's text matches its code stays a mirror audit.

**Доказано:** `check_normative_document_valid` · **Опирается на:** [`R-structural-floor-vs-mirror-audit`](proof.md#rule-R-structural-floor-vs-mirror-audit)

<a id="rule-R-source-clause-links-resolve"></a>

### `R-source-clause-links-resolve`

Явно написанная запись source_links ведёт к объявленному источнику и существующему заголовку или диапазону строк. Верная связь «источник — метод — тест» устанавливает прослеживаемость, а не автоматическую смысловую полноту.

**Зачем:** SourceLinks provide the typed seam from a source clause to its executable carrier and recorded observations. Legacy free-text SourceRefs retain their existing meaning.

**Доказано:** `check_source_links_resolve`

<a id="rule-R-specification-source-bytes-current"></a>

### `R-specification-source-bytes-current`

У явно объявленного источника спецификации есть идентификатор, путь, объявленная версия и SHA-256, и его текущие байты сверяются с этой суммой. О пропавшем, неверном или изменившемся источнике сообщается как о структурном сбое; это не смысловое доказательство и не выдуманная версия.

**Зачем:** Source drift must remain visible when executable requirements cite a frozen external specification. The new duty activates through specification_sources, not a pre-existing discipline flag.

**Доказано:** `check_specification_sources_current`
