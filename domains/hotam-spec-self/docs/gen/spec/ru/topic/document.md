<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Создаваемые документы

[Содержание](../../../SPEC.ru.md)

## Требования

<a id="rule-R-authored-prose-no-live-tallies"></a>

### `R-authored-prose-no-live-tallies`

Обоснование (why) процесса или шага, цели и устав в манифесте НЕ содержат статусов на дату и живых подсчётов по этапам: таким фактам место в создаваемых документах.

_Ещё не принято: DRAFT._

**Зачем:** A count or dated status frozen into prose goes stale while nothing regenerates it, and the reader takes it for current. The check is advisory, not blocking. Requirement claims and conflict contexts are left out on purpose: they state counts as part of their norm, so false alarms would be likely.

**Код:** [`checkAuthoredProseSnapshot`](../../../../../../../internal/invariants/authored_prose_snapshot.go) · **Пока не доказано** · **Опирается на:** [`R-domain-overview-projection`](#rule-R-domain-overview-projection)

<a id="rule-R-authored-spec-projections-are-derived"></a>

### `R-authored-spec-projections-are-derived`

TRACEABILITY.md, MODELS.md и COVERAGE.md движок собирает из графа и кода.

**Зачем:** The boundary between authored and generated is by directory. Without it an agent might hand-edit derived documents the way spec/ is edited, inverting the design.

**Код:** [`BuildTraceability`](../../../../../../../internal/generator/traceability.go), [`BuildModels`](../../../../../../../internal/generator/models.go), [`BuildCoverage`](../../../../../../../internal/generator/coverage.go) · **Доказано:** [`TestBuildTraceability_ByteIdenticalToFixture`](../../../../../../../internal/generator/constitution_entities_framework_repomap_test.go), [`TestBuildModels_ByteIdenticalToFixture`](../../../../../../../internal/generator/constitution_entities_framework_repomap_test.go), [`TestBuildCoverage_ModeIndependent_VerifiedByGoTestExecutionDoesNotChangeOutput`](../../../../../../../internal/generator/scenario_traceability_test.go) · **Опирается на:** [`R-domain-overview-projection`](#rule-R-domain-overview-projection), [`R-authored-spec-layer-progression`](proof.md#rule-R-authored-spec-layer-progression)

<a id="rule-R-domain-overview-projection"></a>

### `R-domain-overview-projection`

Каждый этап и каждое понятие исходного текста домена видны в его созданном обзоре PIPELINE.md.

**Зачем:** Generating a document does not prove completeness: it has to be compared with the original prose. The generator exists, and the verbatim stage names are proven by R-pipeline-stage-names-verbatim; no check reads the source prose.

**Пока не доказано, ждёт:** blocked on a check that compares PIPELINE.md with the domain's source prose; it does not exist yet

<a id="rule-R-pipeline-live-state-from-typed-carriers"></a>

### `R-pipeline-live-state-from-typed-carriers`

Текущее состояние в PIPELINE.md (до какого этапа дошли требования домена, сколько из них SIGNED или DEFERRED на каждом объявленном этапе, сколько конфликтов DECIDED, HELD или UNRESOLVED) создаётся из типизированных полей ПРИ КАЖДОМ запуске `hotam gen-spec`: из Requirement.gate_signoffs и состояния жизненного цикла конфликтов, прочитанных вживую через GateSignoffTally, GateFrontier и ConflictLifecycleTally из internal/graphfacts, — и НИКОГДА не хранится снимком на дату в тексте `why` процесса или шага. Текст `why` хранит только ДОЛГОВЕЧНОЕ обоснование: зачем этап, почему такой порядок, чем важен процесс. Живой подсчёт или датированный статус в таком тексте неизбежно устаревает: проекцию `hotam gen-spec` пересоздаёт, а прозу — никто.

_Ещё не принято: DRAFT._

**Зачем:** A status tally or dated claim frozen into authored why-text goes stale, because nothing regenerates prose, and it then contradicts the live graph. Authored why holds only durable rationale. The related lint on Process and Step why-texts is advisory: it never blocks and does not look at Requirement.Why.

**Код:** [`renderPipelineLiveState`](../../../../../../../internal/generator/pipeline.go), [`checkAuthoredProseSnapshot`](../../../../../../../internal/invariants/authored_prose_snapshot.go) · **Пока не доказано** · **Опирается на:** [`R-domain-overview-projection`](#rule-R-domain-overview-projection)

<a id="rule-R-shared-projections-mode-independent"></a>

### `R-shared-projections-mode-independent`

TRACEABILITY.md, COVERAGE.md и REPO-MAP.md получаются побайтно одинаковыми, запущен ли `hotam gen-spec` с `--spec` или без него.

**Зачем:** A projection that changes with an unrelated flag would look stale or drift depending on how `gen-spec` was last run.

**Доказано:** `TestGenSpec_SharedProjectionsModeIndependent` · **Опирается на:** [`R-authored-spec-projections-are-derived`](#rule-R-authored-spec-projections-are-derived), [`R-drift-structurally-impossible`](#rule-R-drift-structurally-impossible)

<a id="rule-R-spec-md-current"></a>

### `R-spec-md-current`

Закоммиченный docs/gen/SPEC.md побайтно совпадает со свежим результатом `hotam gen-spec --spec`.

**Зачем:** SPEC.md is what an analyst reads as the truth, so a stale one misleads silently. A domain without the file promises nothing.

**Доказано:** `check_spec_md_current` · **Опирается на:** [`R-scenario-spec-obligations-mechanically-enforced`](opt-in.md#rule-R-scenario-spec-obligations-mechanically-enforced)

<a id="rule-R-drift-structurally-impossible"></a>

### `R-drift-structurally-impossible`

Созданные docs/gen/*.md побайтно равны тому, что получится из текущего графа заново.

**О документе, исправленном руками или устаревшем, сообщается, пока его не создадут заново**

- Дано: небольшой домен с одним утверждённым требованием и только что созданными документами
- Когда документы сравнивают с графом
- Тогда ни о чём не сообщается — **выполнено**
- Когда человек дописывает строку в список требований руками
- Тогда о списке требований сообщается, что он не текущий — **выполнено**
- Когда документы создают заново
- Тогда ни о чём не сообщается — **выполнено**
- Тогда написанной руками строки больше нет — **выполнено**
- Когда в граф приходит второе требование, а документы не создают
- Тогда сообщается об устаревшем списке требований — **выполнено**
- Когда документы создают заново
- Тогда ни о чём не сообщается — **выполнено**

**Зачем:** The generated layer cannot be hand-edited without regeneration catching the drift. Identity holds for the same graph and the same date: today's date is an explicit input (`--today`), not read from the clock inside the generators.

**Код:** [`checkGenDocsCurrent`](../../../../../../../cmd/hotam/gen_docs_current_wiring.go) · **Доказано:** [`TestGenDocsCurrent_HandEditAndStaleDocumentAreReported`](../../../../../../../cmd/hotam/gen_docs_current_test.go), `TestGenerator_DoubleRegenerateIsIdentical`, `check_gen_docs_current`

<a id="rule-R-deterministic-generation"></a>

### `R-deterministic-generation`

Генератор на Go (internal/generator, команда `hotam gen-spec`) выдаёт побайтно устойчивый результат в utf-8 с переводами строк LF, без отметок времени и случайности: два запуска на неизменном графе дают одинаковые байты.

**Два создания документов на неизменном графе дают одинаковые байты**

- Дано: небольшой домен с одним утверждённым требованием
- Когда создают его документы
- Тогда документы появляются — **выполнено**
- Тогда каждый документ — текст в UTF-8 с концами строк Unix — **выполнено**
- Когда их создают снова, ничего не изменив
- Тогда ни один файл домена не добавлен, не удалён и не изменён — **выполнено**

**Зачем:** Determinism is what makes the anti-drift meta-test possible. Without it, regeneration would never equal the committed file. ENFORCED by TestGenerator_DoubleRegenerateIsIdentical (internal/generator/determinism_test.go), which rebuilds every generated doc (Requirements, Tensions, Open, Unenforced, Glossary, History, Decisions, Constitution, Entities, RepoMap, FrameworkInvariants, LiveState, Atoms*) twice and asserts byte-equality. The Go generators use sorted iteration (internal/loader/sort.go sortedCopy) and no time/random sources, so the output is a pure function of the graph.

**Код:** [`genSpecStaged`](../../../../../../../cmd/hotam/gen_spec.go) · **Доказано:** [`TestGenSpec_SecondRunChangesNothing`](../../../../../../../cmd/hotam/gen_spec_test.go), `TestGenerator_DoubleRegenerateIsIdentical`

<a id="rule-R-smoke-test"></a>

### `R-smoke-test`

В наборе тестов есть быстрый сквозной сигнал, что фреймворк исправен на настоящем графе домена: загрузить граф, прогнать каждый шаблон генератора и пересоздать документы без паники и пустого вывода.

**Зачем:** After a change an agent needs one signal that the framework did not fall over on real data, without knowing the test layout. Several tests across packages carry it together; no single invariant gates it.

**Доказано:** `TestSmoke_EveryBuildTemplateOnRealDomainNoPanicNoEmpty`

<a id="rule-R-docs-generated-from-requirements"></a>

### `R-docs-generated-from-requirements`

Тематические файлы (atoms-operator.md, atoms-substrate.md, atoms-discipline.md, atoms-check.md) генератор создаёт из утверждённых требований, сгруппированных по теме, и пишет в docs/gen/ активного домена.

**Зачем:** Topic-grouped narrative docs let a reader learn a domain subject by subject, and generating them from SETTLED requirements keeps them from drifting away from the graph.

**Доказано:** `TestBuildAtoms_GroupsSettledByTopicAndRendersNonEmpty`

<a id="rule-R-tools-registry-generated"></a>

### `R-tools-registry-generated`

Список доступных инструментов создаётся из единого реестра methodology.Tools (internal/methodology) и никогда не ведётся руками в тексте: у каждого инструмента есть раздел Canon, назначение и статус Implemented или Planned, и блок EMBEDDED-TOOLS в CLAUDE.md создаётся из этого реестра.

**Зачем:** A hand-maintained tool list drifts from the real tool set. With one registry as the source, a tool missing from the registry is missing from the reference, which makes the gap visible.

**Доказано:** `TestRenderEmbeddedToolsBlock_IsPureRegistryProjection`

<a id="rule-R-empty-content-gen-notice"></a>

### `R-empty-content-gen-notice`

Если у домена с профилем потребителя ещё нет graph.json, `hotam gen-spec` завершается успешно и не пишет ни одного файла в docs/gen/ и в общий каталог framework/.

**Домен, в котором ещё нет содержания, не получает ни созданных документов, ни ошибки**

- Дано: каталог домена, где вообще нет графа
- Дано: только что созданный домен с пустым графом
- Когда документы создают для домена без графа
- Тогда создание завершается успешно — **выполнено**
- Тогда общие документы проекта не появляются — **выполнено**
- Тогда у домена не появляется ни одного документа — **выполнено**
- Значение (files reported as written=0)
- Когда документы создают для домена с пустым графом
- Тогда создание тоже завершается успешно — **выполнено**
- Тогда его каталог документов остаётся пустым — **выполнено**
- Значение (files reported as written=0)

**Зачем:** Failing on missing content would block new adopters, and placeholder files for an unmodeled domain are output nobody asked for. A malformed graph.json still fails. The full profile still writes files that do not depend on domain content.

**Код:** [`genSpecStaged`](../../../../../../../cmd/hotam/gen_spec.go) · **Доказано:** [`TestGenSpec_MissingGraphWritesNothing`](../../../../../../../cmd/hotam/gen_spec_test.go), `TestGenSpec_MissingGraphWritesNothing`

<a id="rule-R-glossary-generated"></a>

### `R-glossary-generated`

Контролируемый словарь терминов методологии создаётся как общий для проекта файл framework/GLOSSARY.md.

**Зачем:** Without a generated glossary, terminology drift is invisible.

**Доказано:** `TestBuildGlossary_ByteIdenticalToFixture`

<a id="rule-R-glossary-sync-fails-dead"></a>

### `R-glossary-sync-fails-dead`

Тест согласованности словаря падает, когда определённый в словаре термин нигде во фреймворке не используется.

**Зачем:** Dead terms accumulate noise and mislead operators.

**Доказано:** `TestAuditGlossarySync_FlagsDeadTerms`, `TestGlossarySync_RealRepository`

<a id="rule-R-glossary-sync-fails-unused"></a>

### `R-glossary-sync-fails-unused`

Тест согласованности словаря падает, когда использованного во фреймворке якоря раздела нет в словаре.

**Зачем:** An undefined section anchor is an unresolved reference that breaks speak-by-reference.

**Доказано:** `TestAuditGlossarySync_FlagsUndefinedRefs`, `TestGlossarySync_RealRepository`

<a id="rule-R-glossary-drift-stable"></a>

### `R-glossary-drift-stable`

Закоммиченный framework/GLOSSARY.md побайтно равен тому, что получится из текущего словаря заново.

**Зачем:** The glossary needs the same anti-drift discipline as other generated text (R-drift-structurally-impossible). check_gen_docs_current compares the committed page itself.

**Доказано:** `TestBuildGlossary_ByteIdenticalToFixture`, `check_gen_docs_current`

<a id="rule-R-tool-is-its-own-requirement"></a>

### `R-tool-is-its-own-requirement`

Каждый инструмент реестра methodology.Tools отображается производным требованием R-tool-\<command>, которое несёт собственный текст этого инструмента.

**Зачем:** The registry entry is the declaration of the tool, so no second hand-kept list can drift from it, and removing the tool removes the requirement. Tool.Enforcer is documentary only and does not resolve to Go tests.

**Доказано:** `TestScanToolRequirements_ProjectsEveryEntryToRequirement`

<a id="rule-R-framework-shared-docs-generated"></a>

### `R-framework-shared-docs-generated`

Фреймворк создаёт thinking/*.md и tools/*.md из реестра разделов методологии и реестра инструментов.

**Зачем:** Shared docs are the single reference for framework thinking and tools; generating them from the registries keeps them from drifting from the code.

**Доказано:** `TestBuildThinkingDocsCountMatchesSections`, `TestBuildThinkingDocsSemanticCompleteness`, `TestBuildToolDocsSemanticCompleteness`

<a id="rule-R-shared-tool-doc-from-docstring-and-help"></a>

### `R-shared-tool-doc-from-docstring-and-help`

Каждый framework/tools/\<command>.md целиком определяется записью этого инструмента в реестре methodology.Tool (Command, Canon, Purpose, Status) и создаётся полностью, без написанного руками содержания.

**Зачем:** A tool doc that diverges from the tool's real declaration misleads operators, which is worse than no doc. Regenerating each file wholesale from its registry entry leaves no hand-written part that could diverge.

**Доказано:** `TestBuildToolDocsSemanticCompleteness`

<a id="rule-R-shared-thinking-doc-from-canon-sections"></a>

### `R-shared-thinking-doc-from-canon-sections`

Каждый docs/gen/thinking/\<topic-slug>.md создаётся из своей записи methodology.Sections (Canon, Narrative, Why) и никогда не пишется руками.

**Зачем:** The section registry (internal/methodology/sections_data.go) is the one source for each thinking topic, and every invariant points into it by type, so the page cannot drift from what the checks cite (R-drift-structurally-impossible).

**Доказано:** `TestBuildThinkingDocsSemanticCompleteness`

<a id="rule-R-entities-md-generated"></a>

### `R-entities-md-generated`

domains/\<name>/docs/gen/ENTITIES.md создаёт gen-spec из графа домена: в нём каждый EntityType с диаграммой жизненного цикла Mermaid, полями, относящимися к нему проверками check_entity_* и экземплярами.

**Зачем:** ENTITIES.md is the domain's registry of entity types; generating it deterministically from the graph keeps it from drifting. Byte-identical regeneration tests exist, but no check reads ENTITIES.md from disk to confirm it lists every type.

**Пока не доказано, ждёт:** blocked on a check that reads the generated ENTITIES.md from disk; it does not exist yet

<a id="rule-R-doc-names-reader"></a>

### `R-doc-names-reader`

Каждый созданный документ называет в шапке своего читателя — id существующей заинтересованной стороны.

**Зачем:** A generated doc with no named reader has nobody accountable for reading it, so drift between the doc and what its audience needs goes unnoticed. All domains share one hardcoded role-to-stakeholder binding (there is no per-domain manifest field), and no check verifies that the named reader is a declared Stakeholder.

**Пока не доказано, ждёт:** blocked on declared document-reader bindings and a check of them; neither exists yet · **Опирается на:** [`R-anchor-everything`](requirement.md#rule-R-anchor-everything), [`R-drift-structurally-impossible`](#rule-R-drift-structurally-impossible)

<a id="rule-R-pipeline-stage-names-verbatim"></a>

### `R-pipeline-stage-names-verbatim`

`hotam gen-spec` показывает каждый шаг процесса в PIPELINE.md под тем именем, которое дал автор, а идентификатор из кода — только пометкой рядом.

**Зачем:** The overview must speak the domain's language, not the code's.

**Доказано:** `TestBuildPipeline_ByteIdenticalToFixture` · **Опирается на:** [`R-domain-overview-projection`](#rule-R-domain-overview-projection)
