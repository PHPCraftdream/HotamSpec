<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: ai-agent

# REPO-MAP.md — Указатель файлов репозитория (Hotam-Spec)

### Карта репозитория

**Содержимое фреймворка** (`internal/ontology/`)

- `internal/ontology/assumption.go` — утверждение с СОБСТВЕННЫМ жизненным циклом (источник расхождения контекста).
- `internal/ontology/axis.go` — контролируемый словарь измерений противоречий.
- `internal/ontology/conflict.go` — первоклассный узел-связка, удерживаемое свойство дисциплины (не её заголовок; J1, commit b2c58c8).
- `internal/ontology/entity.go` — объявленное доменом бизнес-понятие со своим жизненным циклом.
- `internal/ontology/graph.go` — хранилище требований (с учётом конфликтов) и помощники обхода.
- `internal/ontology/graph_traversal.go` — функции обхода хранилища требований.
- `internal/ontology/lifecycle.go` — обобщённый тип-значение конечного автомата (ключевой компонент фреймворка).
- `internal/ontology/operator.go` — действующая сторона Stakeholder (M20: НОВЫЙ ТИП).
- `internal/ontology/process.go` — подключаемый аспект поведения (M12).
- `internal/ontology/requirement.go` — требование: утверждение, которому система обязана соответствовать; если это атом — метод объекта, чей тест создаёт текст.
- `internal/ontology/signoff.go` — неизменяемая запись происхождения решения человека-resolver.
- `internal/ontology/stakeholder.go` — ответственный за требования и разрешение конфликтов.
- `internal/invariants/` — структурные правила хранилища требований (уровень check_*).
- `internal/diagnose/` — диагностика следующего действия оператора (аналог what_now).
- `internal/proposal/` — структурированные предложения изменений от оператора resolver-у и механический исполнитель apply.
- `internal/loader/` — загружает graph.json домена в Graph в памяти.
- `internal/generator/` — пересоздаёт docs/gen/ по графу (движок gen-spec).
- `internal/gate/` — многоуровневый LAND gate T1: выбирает целевой набор тестов вместо всего набора.
- `internal/paths/` — определение корня проекта для каталога данных consumer.

**Инструменты** (`cmd/hotam/`, запускаются командой `hotam <command>`)

- `hotam gen-spec` — regenerates docs/gen/ from the executable model (methodology + graph), making drift structurally impossible.
- `hotam what-now` — derives the prioritized next correct action from any graph state, making being-lost structurally impossible.
- `hotam apply-proposal` — mechanical writer for resolver-approved JSON proposals.
- `hotam gate` — T1 tiered LAND gate: select a targeted enforcer subset instead of the full suite.
- `hotam all-violations` — prints all invariant violations for a domain graph, exiting 1 if any are found.
- `hotam req` — compact agentic read interface over the domain graph, answering 'what is R-x' / 'what touches R-x' without loading the full graph.json or a generated doc.
- `hotam brief` — single-call orientation aggregator for any anchor: the full card + one-hop neighborhood + freshness (for Requirements), replacing the separate req show + req context + req related + due round-trips.
- `hotam due` — advisory report of OVERDUE and NEVER-REVIEWED SETTLED requirements; never gates, exit code always 0.
- `hotam status` — single-shot compact summary combining what-now's top action + debt, due's freshness counts, and all-violations' violation count, so an agent doesn't need to run all three separately.
- `hotam inspect` — advisory listing of semantic conflict candidates with evidence: shared-assumption clusters, entity-state suspects, lexical claim overlap, axis co-reference.
- `hotam confront` — the CONFRONT step's tool: ranks a candidate claim's lexical overlap against SETTLED reality and REJECTED history before anything is written.
- `hotam land` — applies a proposal, regenerates the documents and checks the graph again in one step.
- `hotam init` — scaffolds a new domain with an empty graph.json (0 nodes, so all-violations=0), manifest.json, docs/gen/, and a README.md.
- `hotam init-project` — bootstraps an external business project's full Hotam-Spec layout in one call: scaffolds a base domain, writes the project-root marker, and renders the root crystal + all docs/gen/* via gen-spec.
- `hotam use` — sets the active-domain preference for the current project by recording it in the project-root marker, so a bare `hotam <command>` targets the chosen domain.
- `hotam propose` — drafts valid proposal JSON from flags and runs an automatic confront check before writing, collapsing the draft→confront→write→(land) workflow into one invocation.
- `hotam version` — prints the hotam binary's version, commit, and build date.
- `hotam sync-self` — mirrors the engine's own Go requirements registry onto its self-hosting domain graph, gated by a confirm-hash dry-run/confirm handshake plus confront/violation/append-only gates.
- `hotam vendor-ontology` — vendors the engine's canonical minimal Requirement+Registry mirror into a consumer domain's own spec/ Go module, the infrastructure prerequisite for a domain to author its own Go requirements registry.
- `hotam scaffold-registrydump` — scaffolds the domain-side registrydump program that bridges a consumer domain's spec/ Go module boundary for hotam sync-domain to read.
- `hotam sync-domain` — writes the requirements a domain keeps in Go code (atoms and spec/requirements.go) onto its graph.json: a dry run first, then --confirm-hash, behind the same gates as hotam sync-self.
- `hotam evidence` — collects fresh source-to-method-to-test evidence and preserves observed discrepancies alongside passing proof without changing the source graph.
- `hotam findings` — lets a human inspect observed findings and record explicit review notes separately without inferring semantic blame or changing proof payloads.
- `hotam mirror` — records readings and acceptances of a requirement's phrase against its code and test; the engine never issues the verdict.
- `hotam gaps` — shows, per atom, what the recorded examples leave out; advisory, never gates.
- `hotam upgrade` — brings a domain up to the current engine: re-vendors engine copies, regenerates docs, prints violations.
- `hotam vendor-recorder` — vendors the engine's canonical scenario recorder into a consumer domain's own spec/ Go module.

Зарегистрированы в методологии, но ещё не реализованы как подкоманды `hotam`: attention, attention_hook, audit_atomicity, audit_tensions, claude_md_diff_watch, closure, context, context_producer, create_agent, create_axis, create_domain, create_entity_type, emit_cipher, gate_status, invoke_agent, mark_revisit_evaluated, review, setup_context_hook, setup_hooks, spawn_agent, spawn_log_isolation_status, ticket_comment, ticket_create, ticket_edit, ticket_list, ticket_move, ticket_show.

**Содержимое домена** (`domains/hotam-spec-self/`)

- `domains/hotam-spec-self/graph.json` — Моделирование самого Hotam-Spec — метадомен (собственный проект фреймворка).
- `domains/hotam-spec-self/manifest.json` — манифест домена «hotam-spec-self».

**Сгенерированные документы** (`domains/hotam-spec-self/docs/gen/`)

- `domains/hotam-spec-self/docs/gen/CONSTITUTION.ru.md` — Последовательность запуска оператора
- `domains/hotam-spec-self/docs/gen/COVERAGE.ru.md` — Покрытие дисциплины authored-spec
- `domains/hotam-spec-self/docs/gen/FRAMEWORK-INVARIANTS.ru.md` — Указатель внутреннего устройства фреймворка
- `domains/hotam-spec-self/docs/gen/HISTORY.ru.md` — История решений методологии
- `domains/hotam-spec-self/docs/gen/MODELS.ru.md` — Обзор авторской модели объектов
- `domains/hotam-spec-self/docs/gen/OPEN.ru.md` — Реестр открытых вопросов
- `domains/hotam-spec-self/docs/gen/PIPELINE.ru.md` — Обзор домена: устройство по этапам
- `domains/hotam-spec-self/docs/gen/REPO-MAP.ru.md` — Указатель файлов репозитория
- `domains/hotam-spec-self/docs/gen/REQUIREMENTS.ru.md` — Реестр требований и методология
- `domains/hotam-spec-self/docs/gen/SPEC.ru.md` — содержание
- `domains/hotam-spec-self/docs/gen/TENSIONS.ru.md` — Карта противоречий
- `domains/hotam-spec-self/docs/gen/TRACEABILITY.ru.md` — требование -> implemented_by -> verified_by
- `domains/hotam-spec-self/docs/gen/UNENFORCED.ru.md` — Показатель долга обеспечения
- `domains/hotam-spec-self/docs/gen/atoms-check.ru.md` — Атомы проверок и обеспечения
- `domains/hotam-spec-self/docs/gen/atoms-discipline.ru.md` — Атомы дисциплины
- `domains/hotam-spec-self/docs/gen/atoms-operator.ru.md` — Атомы оператора
- `domains/hotam-spec-self/docs/gen/atoms-substrate.ru.md` — Атомы субстрата
- `domains/hotam-spec-self/docs/gen/spec/ru/cmd/hotam.md` — сгенерированный нормативный текст
- `domains/hotam-spec-self/docs/gen/spec/ru/internal/diagnose.md` — сгенерированный нормативный текст
- `domains/hotam-spec-self/docs/gen/spec/ru/internal/freshness.md` — Спецификация предметной области
- `domains/hotam-spec-self/docs/gen/spec/ru/internal/gaps.md` — сгенерированный нормативный текст
- `domains/hotam-spec-self/docs/gen/spec/ru/internal/gate.md` — сгенерированный нормативный текст
- `domains/hotam-spec-self/docs/gen/spec/ru/internal/generator.md` — сгенерированный нормативный текст
- `domains/hotam-spec-self/docs/gen/spec/ru/internal/graphfacts.md` — сгенерированный нормативный текст
- `domains/hotam-spec-self/docs/gen/spec/ru/internal/invariants.md` — сгенерированный нормативный текст
- `domains/hotam-spec-self/docs/gen/spec/ru/internal/localization.md` — Спецификация предметной области
- `domains/hotam-spec-self/docs/gen/spec/ru/internal/mirror.md` — сгенерированный нормативный текст
- `domains/hotam-spec-self/docs/gen/spec/ru/internal/ontology.md` — сгенерированный нормативный текст
- `domains/hotam-spec-self/docs/gen/spec/ru/internal/proposal.md` — сгенерированный нормативный текст
- `domains/hotam-spec-self/docs/gen/spec/ru/internal/recorder/canon.md` — сгенерированный нормативный текст
- `domains/hotam-spec-self/docs/gen/spec/ru/internal/rules.md` — Спецификация предметной области
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/assumption.md` — Допущения
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/atom.md` — Атомы и записанные сценарии
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/attention.md` — Что требует внимания
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/change.md` — Изменение спецификации
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/code.md` — Собственный код движка
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/conduct.md` — Как работает агент
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/conflict.md` — Конфликты
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/crystal.md` — то, что агент читает первым
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/decision.md` — Решения и подтверждения
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/delegation.md` — Агенты и делегирование
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/document.md` — Создаваемые документы
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/domain.md` — Домены и проекты
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/entity.md` — Сущности, процессы и цели
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/history.md` — История и отклонённые идеи
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/language.md` — Языки
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/lifecycle.md` — Жизненные циклы
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/operator.md` — Операторы и их пределы
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/opt-in.md` — Более строгие правила, которые домен может принять
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/principles.md` — Что такое HotamSpec
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/proof.md` — Как доказывают требование
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/reading.md` — Сверка правила с его кодом
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/requirement.md` — Требования
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/source.md` — Источники и покрытие
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/stage.md` — Поэтапные просмотры
- `domains/hotam-spec-self/docs/gen/spec/ru/topic/ticket.md` — Тикеты и задачи
- `domains/hotam-spec-self/docs/gen/DECISIONS.md` — _(не создано: реестр M пуст)_
- `domains/hotam-spec-self/docs/gen/ENTITIES.md` — _(не создано: entity_types не объявлены)_

**Справочник фреймворка (общий для проекта)** (`framework/`)

- `framework/GLOSSARY.ru.md` — Контролируемая терминология методологии
