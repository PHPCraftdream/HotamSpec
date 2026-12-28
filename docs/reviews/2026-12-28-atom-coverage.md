# Какие требования фреймворка стали атомами, а какие нет и почему

Дата: 2026-12-28
Состояние на утро 2026-12-28. После него составные атомы разделены, а около сорока текстов сужены до доказанного; сегодняшние числа и
способ доказательства каждого требования показывает `domains/hotam-spec-self/docs/gen/COVERAGE.md`.
Основание: аудит владельца, пункт 6.4: перевести все подходящие требования самого фреймворка на самоисполняемые атомы, не ради формальных 100%.

## 1. Итог

| | До аудита | Сейчас |
|---|---:|---:|
| Принятых требований | 290 | 308 |
| Самоисполняемых атомов | 8 (2,8%) | 73 (23,7%) |
| Доказанных механически | 200 | 218 |
| Без механического доказательства | 90 | 90 |

Подходящим считалось правило, которое один маленький объект решает о себе сам, рабочий код уже принимает это решение, а атом доказывает всё, что обещает требование. Если требование обещало больше, его ID атому не отдавали.

## 2. Пункты аудита

1. **6.1, 6.2** (фреймворк описан своими средствами и теми же механизмами, что у потребителей): подтверждены, доработок не требовали.
2. **6.3** (только 2,8% требований — атомы): теперь 23,7%.
3. **Раздел 5** (текст написан вручную, проверяющий код отдельно): у атомов текст берётся из комментария метода, а метод вызывает рабочая проверка.
4. **6.4** (все подходящие): рассмотрены все доказанные требования. Осталась только замороженная часть, раздел 3, последняя группа.

## 3. Доказанные требования, которые не атомы

Всего 145.

### 3.1. Файлы на диске и их байты: 18

Правило сравнивает файлы с их пересозданием или проверяет их расположение. Объекта, который отвечает сам за себя, здесь нет.

`R-agent-context-md-current`, `R-claude-md-current`, `R-deterministic-generation`, `R-domain-has-docs-dir`, `R-domain-owns-docs-gen`, `R-domain-owns-tools-and-agents`, `R-drift-structurally-impossible`, `R-glossary-drift-stable`, `R-language-outputs-current`, `R-live-state-md-current`, `R-no-hand-edit-graph`, `R-requirement-generation-mechanized-by-registry`, `R-shared-projections-mode-independent`, `R-source-clause-links-resolve`, `R-spec-md-current`, `R-specification-source-bytes-current`, `R-vendored-ontology-matches-engine-canon`, `R-vendored-recorder-matches-engine-canon`.

### 3.2. Состав и вид документов: 33

Правило говорит, что должно быть в готовом документе. Доказывает это только построенный документ. Самостоятельные решения внутри уже вынесены в атомы: краткая форма текста, место требования в указателе, что попадает в историю.

`R-atom-rule-page-reads-for-analyst`, `R-authored-spec-projections-are-derived`, `R-claude-md-consolidates-when-single-agent`, `R-claude-md-live-state-generated`, `R-claude-md-template-driven`, `R-constitution-is-index`, `R-critical-core-methodology`, `R-crystal-carries-mediation-loop`, `R-crystal-carries-recursion-seed`, `R-crystal-carries-role-seed`, `R-docs-generated-from-requirements`, `R-domain-map-generated`, `R-domain-map-shows-pulse`, `R-framework-shared-docs-generated`, `R-glossary-generated`, `R-glossary-sync-fails-dead`, `R-glossary-sync-fails-unused`, `R-language-bundle-complete`, `R-normative-document-valid`, `R-operator-crystal-embeds-thinking-distilled`, `R-operator-crystal-embeds-tools-distilled`, `R-operator-prompt-from-substrate`, `R-orientation-faq-answerable`, `R-recorder-fact-tolerance-and-wrapped-errors`, `R-recorder-renders-struct-by-field`, `R-root-claude-md-is-sentinel-only`, `R-shared-thinking-doc-from-canon-sections`, `R-shared-tool-doc-from-docstring-and-help`, `R-smoke-test`, `R-three-cipher-pulse-structurally-injected`, `R-tool-is-its-own-requirement`, `R-tools-registry-generated`, `R-unmeasured-cipher-names-host-boundary`.

### 3.3. Поведение команды целиком: 27

Запись, откат, поиск по графу, вывод команды. Самостоятельные решения внутри вынесены: состояние прочтения, состояние приёмки, пороги диагностики, доверие к выбору тестов.

`R-acceptance-changed-since-is-shown`, `R-acceptance-recorded-against-the-pair`, `R-active-loop-apply-tool`, `R-active-loop-protocol`, `R-agent-never-lost`, `R-assumption-transition-kind-exists`, `R-conflict-addressing-resolves-variables`, `R-context-bounded-delegation`, `R-empty-content-calm-banner`, `R-empty-content-gen-notice`, `R-empty-content-wellformed`, `R-gaps-hints-what-examples-leave-out`, `R-land-gate-tier-selector`, `R-land-is-transactional`, `R-latent-connectors-cluster-by-assumption`, `R-mirror-mark-goes-stale`, `R-mirror-owed-readings-listed`, `R-project-root-not-hardcoded`, `R-proposed-conflict-kind-exists`, `R-proposed-stakeholder-kind-exists`, `R-reflection-predicates-first-class`, `R-rejected-preserved-not-deleted`, `R-status-single-command-summary`, `R-tension-audit-presents-only`, `R-tension-audit-shortlist-tool`, `R-verify-closure-per-action`, `R-write-carries-debt-it-did-not-introduce`.

### 3.4. Устройство исходного кода: 17

Импорты, существование типа или поля, запрет данных бизнеса в коде. Проверяется чтением кода.

`R-active-loop-playbook-doc`, `R-agent-code-imports-framework`, `R-anchor-taxonomy`, `R-committed-code-no-home-writes`, `R-content-free-no-business-data`, `R-content-free-no-examples`, `R-content-free-no-seed-graph`, `R-core-imports-stdlib-or-hotam-spec-only`, `R-core-periphery-import-ratchet`, `R-enforcement-first-class`, `R-lifecycle-type-exists`, `R-no-observation-type`, `R-operator-is-frozen-dataclass`, `R-operator-type-vs-facet`, `R-project-name-hotam-spec`, `R-shared-tools-in-spec-tools`, `R-spec-link-embodied-vs-proven`.

### 3.5. Связь требования с кодом и тестом: 17

Правило запускает тест, измеряет покрытие или разбирает исходники. Вынесены предел строгой формы, право сценария на текст требования и запрет ссылаться только на типы.

`R-atom-shape-strict-own-obligations`, `R-authored-spec-links-mechanically-checked`, `R-bijection-r-to-enforcer`, `R-cited-model-is-complete`, `R-claim-matches-its-scenario`, `R-conformance-audit-own-fields`, `R-dependency-tracked`, `R-enforced-by-resolvable`, `R-enforced-names-enforcer`, `R-implementation-is-executed-by-its-test`, `R-opt-in-trigger-owns-its-own-obligations`, `R-public-surface-authority-owns-its-own-obligations`, `R-requirement-enforced`, `R-scenario-authority-owns-its-own-obligations`, `R-scenario-spec-obligations-mechanically-enforced`, `R-self-executing-atoms-own-structural-obligations`, `R-structural-floor-vs-mirror-audit`.

### 3.6. Требование шире своих атомов: 6

Части уже атомы (стороны конфликта, подпись, предел оператора, запись истории), но требование обещает ещё и поле или узел в графе, а атом этого не доказывает.

`R-budget-measure`, `R-conflict-held-state`, `R-conflict-is-connector-node`, `R-operator-has-context-budget`, `R-requirement-freshness-fields`, `R-signoff-preserved-in-substrate`.

### 3.7. Замороженная часть: сущности, процессы, цели, области: 27

Около половины этих правил по форме годится для атомов. Их код заморожен R-speculative-aspects-frozen, пока часть не понадобится настоящему домену. Разморозка — решение владельца.

`R-entity-checks-by-iteration`, `R-entity-field-kind-known`, `R-entity-instance-id-prefix`, `R-entity-instance-refs-resolve`, `R-entity-instance-required-fields`, `R-entity-instance-state-in-lifecycle`, `R-entity-is-declarative`, `R-entity-reuses-lifecycle`, `R-entity-state-conflict-surfaced`, `R-entity-type-lifecycle-wellformed`, `R-entity-type-realized-by-go-symbol-never-generated`, `R-entity-typed-anchors`, `R-goal-is-first-class-type`, `R-goal-owner-is-operator`, `R-goal-target-kind-known`, `R-goal-type-vs-facet`, `R-process-drives-existing-entities`, `R-process-goal-owner-is-operator-aspect`, `R-process-lifecycle-wellformed-aspect`, `R-process-opt-in`, `R-process-roles-declared-aspect`, `R-process-typed-anchors-extended`, `R-process-types-exist`, `R-scope-is-projection`, `R-scope-overlap-generated`, `R-speculative-aspects-frozen`, `R-step-invokes-known-transition`.

## 4. Требования без механического доказательства: 90

1. **50** ждут возможности, которой ещё нет: доказывать пока нечего.
2. **38** говорят о поведении людей и агентов; решить это может только человек.
3. Два долга закрыты: `R-presented-pending-decision-type` доказывается тестом о месте файлов предложений (текст сужен до этого), `R-authored-spec-layer-progression` признано правилом поведения (`INHERENTLY_PROSE`): по готовому коду порядок работы не виден.

## 5. Что ещё нашёл перевод

1. `R-statemachine-deterministic` и `R-statemachine-reachable` числились доказанными, хотя их никто не проверял. Теперь проверяются.
2. Оператор мог подчиняться сам себе, а пробелы считались доказательством. Исправлено.
3. Тексты `R-constitution-is-index`, `R-claim-matches-its-scenario` и `R-enforced-names-enforcer` расходились с кодом. Исправлены.
