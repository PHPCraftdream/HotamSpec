<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# AGENT-CONTEXT.md — краткая сводка сессии агента (hotam-spec-self)

Этот файл — краткая точка входа в сессию агента, размером до 15 КБ. Он содержит снимок состояния, список приоритетных действий и указатель Конституции только с ID/флагами, но НЕ заменяет справочные документы. Полные формулировки, WHY, допущения, конфликты и история отклонений находятся в других docs/gen/*.md; это справочные материалы, загружайте их по запросу, а не при каждом запуске.

### Текущее состояние (создано `hotam gen-spec` — не редактировать вручную)
<!-- hotam-publication-date: 2026-12-29 -->

- **приоритетное действие:** [P1] СТРУКТУРА для `R-missing-translation-message` — [check_atom_shape_strict] internal/localization/atoms.go:MissingTranslation.Message reads as a law, but it is proven only on objects its bare examples built and the text does not show them — make the examples rule cases (hotamspec.WithCase with WithInput), narrate the condition (a scenario with Given), or mark the method //hotam:invariant if it holds for every object
- **долг:** 251/339 SETTLED ENFORCED · 6 DRAFT · 0 OPEN · 0 устранимый долг (ENFORCEABLE, пока PROSE/STRUCTURAL) · 48 ждут отсутствующей возможности
- **граф:** 424 узлов (req+conflict+assumption); бюджет OP-director 150000 символов (CRYSTAL_CHARS) — кристалл 24929 символов (запас 125071)
- **кристалл:** OK — ниже порога предупреждения 130000 символов (лимит хоста 150000)
- контекст: UNMEASURED — измерение рабочего контекста требует взаимодействия с хостом, которого фреймворк не затрагивает (R-work-within-launch-dir); измерение проводится только если локальные данные stdin честно содержат ctx_pct — R-unmeasured-cipher-names-host-boundary

## Приоритетные действия (what-now, первые 10)

- [P1] СТРУКТУРА для `R-missing-translation-message` — [check_atom_shape_strict] internal/localization/atoms.go:MissingTranslation.Message reads as a law, but it is proven only on objects its bare examples built and the text does not show them — make the examples rule cases (hotamspec.WithCase with WithInput), narrate the condition (a scenario with Given), or mark the method //hotam:invariant if it holds for every object
- [P7] РЕКОМЕНДАЦИЯ для `atom-shape-debt` — 5 атомов или помощников помечены //hotam:composite при atom_shape "strict", поэтому сверить их с фразой с одного взгляда нельзя: internal/rules/conflict.go:Identity.Expected: the hash is internal/ontology's, the one every conflict id is made with; internal/rules/machine.go:Machine.Ambiguous: each move is compared with every move before it; internal/rules/machine.go:Machine.reached: the walk over the moves is the rule itself; and 2 more
- [P7] РЕКОМЕНДАЦИЯ для `feature-blocked-roadmap` — 48 требований SETTLED ждут отсутствующей возможности (ENFORCEABLE, но описанного ещё нет — поэтому честно PROSE, frozen by R-speculative-aspects-frozen). Это план, а не забытый долг. See docs/reviews/2026-07-13-c1-roadmap-debt-triage.md.

## Счётчики статусов

SETTLED 339 · DRAFT 6 · REJECTED 54

## Указатель Конституции (только ID и флаг — [E] ENFORCED · [S] STRUCTURAL · [P] PROSE)

**Что такое HotamSpec** — R-constituting-requirements-converge [E] · R-critical-core-methodology [E] · R-critical-core-per-domain [P] · R-crystallize-knowledge-to-code [S] · R-framework-owned-by-no-agent [S] · R-initiator-supplies-domain-content [S] · R-no-observation-type [E] · R-observation-evidence-scope [S] · R-rules-as-data [P] · R-speculative-aspects-frozen [E] · R-two-altitude-ontology [P] · R-uncrystallizable-automated [P] · R-uncrystallizable-is-missing-type [P]

**Требования** — R-anchor-everything [E] · R-atomicity-ratchet-no-growth [P] · R-open-states-question [E] · R-requirement-claim-is-atomic [P] · R-requirement-freshness-fields [E] · R-shelf-is-in-contents [E]

**Допущения** — R-aspiration-decay-days [E] · R-aspiration-is-decayed [E] · R-assumption-implements-state [E] · R-assumption-transition-kind-exists [E] · R-confront-includes-aspirations [P] · R-doubt-threshold [E] · R-machine-check-syntactic [E] · R-stale-substrate [E] · R-uncertain-assumptions-surface [E]

**Конфликты** — R-axis-controlled-vocab [E] · R-axis-gatekeeper-policy [P] · R-conflict-addressing-resolves-variables [E] · R-conflict-held-state [E] · R-conflict-is-connector-node [E] · R-conflict-min-two-members [E] · R-conflict-names-its-axis [E] · R-conflict-names-its-context [E] · R-conflict-names-its-resolver [E] · R-conflict-resolved-in-members-or-mediator [P] · R-latent-connectors-cluster-by-assumption [E] · R-revisit-markers-evaluated [P] · R-stable-conflict-identity [E] · R-tension-audit-shortlist-tool [E] (+2 related: R-tension-audit-presents-only[E], R-tension-audit-staleness-visible[P]) · R-unresolvable-classified-by-human [S]

**Решения и подтверждения** — R-ai-presents-not-decides [S] · R-chosen-way-is-on-record [E] · R-decided-by-verifiable-signature [P] · R-decided-conflict-justifies-itself [E] · R-decided-needs-human-signoff [E] · R-held-carries-variants [E] · R-resolver-distinct-from-owners [E] · R-signed-decision-is-consistent [E] · R-signoff-preserved-in-substrate [E] · R-testimony-is-attributed [E] · R-testimony-is-by-stakeholder [E] · R-testimony-keeps-the-words [E] · R-trust-anchor-delegation-explicit-only [P] · R-trust-anchor-mechanism [E] · R-variant-choice-is-decision [S]

**Операторы и их пределы** — R-backend-scope [P] · R-budget-measure [E] · R-context-bounded-delegation [E] · R-crystallize-before-split [S] · R-overlap-single-presenter [P] · R-scope-is-projection [E] · R-scope-overlap-generated [E] · R-working-vs-substrate-budget [P]

**Как доказывают требование** — R-authored-spec-layer-progression [P] · R-authored-spec-links-mechanically-checked [E] · R-changed-code-is-proven-again [E] · R-checks-answer-for-one-state-of-the-code [E] · R-citation-has-runnable-code [E] · R-enforced-by-resolvable [E] · R-enforced-requires-enforcer-or-authored-link [E] · R-enforcement-first-class [E] · R-enforcement-perimeter-baselines-guarded [P] · R-enforcement-perimeter-visible [P] · R-implementation-is-executed-by-its-test [E] · R-requirement-generation-mechanized-by-registry [E] · R-shared-test-state-has-one-factory [E] · R-spec-link-embodied-vs-proven [E] · R-structural-floor-vs-mirror-audit [E]

**Атомы и записанные сценарии** — R-atom-rule-page-reads-for-analyst [E] · R-atom-shape-strict-own-obligations [E] · R-body-fits-branch-depth [E] · R-body-fits-statement-limit [E] · R-claim-authority-is-binding [E] · R-claim-matches-its-scenario [E] · R-entity-type-realized-by-go-symbol-never-generated [E] · R-gaps-hints-what-examples-leave-out [E] · R-recorder-fact-tolerance-and-wrapped-errors [E] · R-recorder-renders-struct-by-field [E] · R-self-executing-atoms-own-structural-obligations [E] · R-vendored-ontology-matches-engine-canon [E] · R-vendored-recorder-matches-engine-canon [E]

**Сверка правила с его кодом** — R-acceptance-changed-since-is-shown [E] · R-acceptance-recorded-against-the-pair [E] · R-acceptance-standing [E] · R-marked-pair-state [E] · R-mirror-mark-goes-stale [E] · R-mirror-mark-records-what-was-read [E] · R-mirror-owed-readings-listed [E] · R-reading-by-person-or-model [E] · R-reading-gives-its-reason [E] · R-reading-gives-known-verdict [E] · R-reading-names-its-reader [E]

**Более строгие правила, которые домен может принять** — R-cited-model-is-complete [E] · R-claim-authority-is-one-way [E] · R-door-stays-open [E] · R-opt-in-trigger-owns-its-own-obligations [P] · R-public-surface-authority-owns-its-own-obligations [E] · R-scenario-authority-owns-its-own-obligations [E] · R-scenario-spec-obligations-mechanically-enforced [E]

**Источники и покрытие** — R-conformance-audit-own-fields [E] · R-coverage-qualification-gives-its-reason [E] · R-coverage-qualification-is-authored [E] · R-coverage-qualification-names-its-source [E] · R-normative-document-valid [E] · R-source-clause-links-resolve [E] · R-specification-source-bytes-current [E] · R-unreachable-coverage-names-its-profile [E]

**Поэтапные просмотры** — R-acceptance-stage-outside-gate-order [E] · R-deferred-gate-names-a-real-conflict [E] · R-deferred-gate-names-its-reason [E] · R-gate-signoff-single-carrier [E] · R-signed-gate-carries-evidence [E] · R-signed-gate-keeps-the-words [E] · R-signed-gate-names-its-signer [E] · R-signed-gate-signer-is-known [E]

**Изменение спецификации** — R-active-loop-protocol [E] (+2 related: R-active-loop-apply-tool[E], R-active-loop-playbook-doc[E]) · R-land-gate-tier-selector [E] (+6 related: R-commit-boundary-checkable[P], R-land-gate-tier-selector-fails-closed[E], R-land-tier-trace[P], R-land-tier-trace-best-effort[P], R-land-tier-trace-skips-dry-run[P], R-tiered-gate-not-a-commit-gate[S]) · R-land-is-transactional [E] · R-no-hand-edit-graph [E] · R-presented-pending-decision-type [E] · R-proposed-conflict-kind-exists [E] · R-proposed-stakeholder-kind-exists [E] · R-sync-writes-what-was-shown [E] · R-upgrade-keeps-authored-code [E] · R-verify-closure-per-action [E] · R-write-carries-debt-it-did-not-introduce [E] · R-write-needs-a-verdict [E]

**Что требует внимания** — R-agent-never-lost [E] · R-attention-registry [P] (+2 related: R-attention-agent-agnostic-core[P], R-attention-superset-of-diagnose[P]) · R-closeable-debt-is-piled-up [E] · R-closeable-debt-tolerated [E] · R-draft-backlog-is-overhung [E] · R-reflection-predicates-first-class [E] · R-review-calendar-skips-guarded [E] · R-review-due-soon-window [E] · R-review-is-due-soon [E] · R-review-is-never-reviewed [E] · R-review-is-overdue [E] · R-review-mark-carries-evidence [E] · R-review-mark-requires-substantive-review [P] · R-status-single-command-summary [E]

**История и отклонённые идеи** — R-rejected-preserved-not-deleted [E] · R-revision-is-dated [E] · R-revision-is-not-backdated [E] · R-revision-says-what-changed [E]

**Создаваемые документы** — R-authored-spec-projections-are-derived [E] · R-doc-names-reader [P] · R-domain-overview-projection [P] · R-pipeline-stage-names-verbatim [E] · R-shared-projections-mode-independent [E] · R-smoke-test [E] · R-spec-md-current [E]

**CLAUDE.md — то, что агент читает первым** — R-agent-context-md-current [E] · R-claude-md-current [E] · R-crystal-carries-short-form [E] · R-domain-map-shows-pulse [E] · R-live-state-md-current [E] · R-operator-prompt-from-substrate [E] · R-orientation-faq-answerable [E] · R-placement-is-framework-invariant [E] · R-unmeasured-cipher-names-host-boundary [E]

**Языки** — R-catalog-supported [E] · R-catalog-translated [E] · R-language-bundle-complete [E] · R-language-outputs-current [E] · R-missing-translation-message [E] · R-scenario-worded-whole [E]

**Домены и проекты** — R-domain-founded-in-wave-order [P] · R-domain-self-hosting-flag [E] · R-project-root-not-hardcoded [E] · R-self-hosting-takes-the-consumer-path [E] · R-work-within-launch-dir [P]

**Как работает агент** — R-agent-conduct-is-rules-not-tests [P] · R-boot-cite-in-first-sentence [P] · R-boot-reload-three-facts [P] · R-prefer-tool-over-hand [S] · R-speak-by-reference [P] · R-speak-domain-register-by-default [S]

**Агенты и делегирование** — R-delegation-conclusions-only [S] · R-delegation-is-a-file [P] · R-private-tools-in-agent-folder [P] · R-spawn-log-carries-isolation [P] · R-task-spawn-is-a-hand [S] · R-task-spawn-log-runtime [P]

**Тикеты и задачи** — R-open-tickets-visible [P] · R-task-vs-action-distinct-altitudes [S] · R-ticket-carries-history [P] · R-ticket-engine-on-disk [P] · R-ticket-mutation-via-tools-only [S] · R-user-request-decomposed-to-tickets [S]

**Собственный код движка** — R-agent-code-imports-framework [E] · R-committed-code-no-home-writes [E] · R-core-imports-stdlib-or-hotam-spec-only [E] · R-core-periphery-import-ratchet [E] · R-framework-suite-domain-independent [P] · R-framework-suite-tiered [P] · R-run-speed-guarded [P] · R-shared-tools-in-spec-tools [E]

**Сущности, процессы и цели (заморожены)** — R-goal-is-first-class-type [E] · R-goal-type-vs-facet [E]


## Подробности по запросу

- Полная формулировка требования, WHY и допущения: `hotam req show <id> --domain domains/hotam-spec-self`.
- Полный список требований: `domains/hotam-spec-self/docs/gen/REQUIREMENTS.ru.md`.
- Кластеры противоречий: `domains/hotam-spec-self/docs/gen/TENSIONS.ru.md`.
- История отклонений: `domains/hotam-spec-self/docs/gen/HISTORY.ru.md`.
- Подробности пробелов обеспечения: `domains/hotam-spec-self/docs/gen/UNENFORCED.ru.md`.
- Внутренние атомы фреймворка: `domains/hotam-spec-self/docs/gen/FRAMEWORK-INVARIANTS.ru.md`.
- Свежесть ревью (ID и срок просрочки): `hotam due --domain domains/hotam-spec-self`.

## Указатель файлов docs/gen/ (что нужно прочитать?)

ОСНОВНОЕ (названо прямо в загрузочном тексте CLAUDE.md домена — открывать, когда требует задача):
- `domains/hotam-spec-self/docs/gen/AGENT-CONTEXT.ru.md` (этот файл) — краткая загрузочная сводка.
- `domains/hotam-spec-self/docs/gen/REQUIREMENTS.ru.md` — полный список требований (этап LOCATE).
- `domains/hotam-spec-self/docs/gen/TENSIONS.ru.md` — кластеры конфликтов (этап LOCATE).
- `domains/hotam-spec-self/docs/gen/UNENFORCED.ru.md` — подробности пробелов обеспечения за строкой приоритетного действия.
- `domains/hotam-spec-self/docs/gen/FRAMEWORK-INVARIANTS.ru.md` — внутренние атомы фреймворка за указателем Конституции.

СПРАВКА (загружать по запросу для конкретной задачи, не при старте):
- `domains/hotam-spec-self/docs/gen/CONSTITUTION.ru.md`, `domains/hotam-spec-self/docs/gen/REPO-MAP.ru.md` — подробное изложение разделов, кратко описанных выше.
- `framework/GLOSSARY.ru.md` — контролируемая терминология методологии (общая для проекта).
- `domains/hotam-spec-self/docs/gen/atoms-operator.ru.md`, `domains/hotam-spec-self/docs/gen/atoms-substrate.ru.md`, `domains/hotam-spec-self/docs/gen/atoms-discipline.ru.md`, `domains/hotam-spec-self/docs/gen/atoms-check.ru.md` — детали атомов по категориям.
- `domains/hotam-spec-self/docs/gen/live-state.ru.md` — отдельный файл с тем же снимком, что и раздел Live-state выше.
- `domains/hotam-spec-self/docs/gen/OPEN.ru.md` — подробности открытых вопросов за статусом OPEN.
- `docs/gen/thinking/slug.ru.md<slug>.md` — подробное описание каждого раздела §; загружать только когда якорю § нужны полные Canon/Narrative/Why.
- `framework/tools/INDEX.ru.md` — точка входа в каталог инструментов; разделяет реализованные команды и запланированные пункты методологии.
- `framework/tools/tool.ru.md<tool>.md` — описание назначения инструмента; загружать при работе с ним.

АРХИВ (исторический/самодостаточный — читать при изучении прошлых решений, не при загрузке):
- `domains/hotam-spec-self/docs/gen/HISTORY.ru.md` — журнал изменений REJECTED + DECIDED; справочник для предотвращения повторного обсуждения.
