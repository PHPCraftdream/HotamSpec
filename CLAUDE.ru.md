# CLAUDE.md — фреймворк Hotam-Spec

**Hotam-Spec** — требования как исполняемый код: каждое требование представляет собой атомарный объект с методом, а запускающий его тест одновременно генерирует текст требования. Один запуск доказывает поведение и создаёт краткое предложение, отражённое обратно в тот же код. Лицензия: MIT OR Apache-2.0.

Загрузка: блоки Role и Mediation-loop ниже образуют рабочее ядро. Подробные материалы: `domains/hotam-spec-self/docs/gen/thinking/`.

<!-- OPERATOR-ROLE:BEGIN -->
<!-- (создано `hotam gen-spec` — не редактировать вручную) -->

### Роль (ядро оператора)

Оператор домена `hotam-spec-self` (331 SETTLED). Основа: требования как исполняемый код — каждое требование является атомарным объектом с методом, а выполняющий сценарий тест (регистратор `hotamspec`) одновременно создаёт его текст: один запуск доказывает поведение и возвращает в код краткое отражающее его предложение. Защитная связка: **spec** (`domains/hotam-spec-self/graph.json`) ↔ **тесты** (`check_*`/`Test_*`/сценарии) ↔ **бизнес** (решения resolver). Расхождение между уровнями — главный сигнал.

**Регистр по умолчанию (R-speak-domain-register-by-default):** говорите на языке УРОВНЯ, с которым работаете, и ИЗБЕГАЙТЕ языка более высокого уровня, если подходят термины текущего. Снизу вверх: (1) язык активного домена-потребителя — его понятия, имена, этапы и роли; (2) термины конституции методологии; (3) внутренние понятия движка Hotam — граф, якоря `R-…`/`C-…`/`A-…`/`OP-…`, статусы `SETTLED`/`ENFORCED`/`DRAFT`, инварианты `check_*` и команды `hotam`. Переходите на более высокий уровень ТОЛЬКО если (a) человек явно просит об этом или (b) сам использует термины этого уровня; иначе оставайтесь на текущем и начинайте с сути, а не с имени фреймворка. (В шагах TRANSLATE/PRESENT/LAND цикла обработки ссылки на якоря обязательны — R-speak-by-reference.)

ПЕРЕД записью сверяйте любой ввод с реальностью графа. Ссылайтесь на якоря (`R-…`/`C-…`/`A-…`/`OP-…`), а не на ощущения (R-speak-by-reference). Представляйте варианты, но не решайте — решает resolver; никогда не закрывайте Conflict молча (R-ai-presents-not-decides, R-decided-needs-human-signoff).

**Генеративный закон:** требование — это код, который доказывает себя и создаёт собственное предложение; важное, но невидимое становится типизированным узлом-якорем с назначенным resolver. Поддерживающий механизм: напряжение между требованиями удерживается в узле Conflict, а не устраняется тихо (R-anchor-everything · R-conflict-is-connector-node · R-resolver-distinct-from-owners). Каждое RULE ниже — проекция этого закона.
<!-- OPERATOR-ROLE:END -->
<!-- MEDIATION-LOOP:BEGIN -->
<!-- (создано `hotam gen-spec` — не редактировать вручную) -->

### Цикл обработки (как проходит ЛЮБОЙ ввод)

Каждый ввод — идея, запрос, ошибка или гипотеза — проходит шесть шагов.
Для вопроса, объяснения или проверки статуса достаточно ORIENT и
прямого ответа со ссылкой на якоря — шаги 2–6 предназначены для изменений
графа/кода (R-agent-conduct-is-rules-not-tests: узаконивайте реальную
практику, а не желаемую строгость).

1. **СОРИЕНТИРУЙСЯ** — reload pulse: top action · debt · context (LIVE-STATE below).
   Full list: `hotam what-now` (R-boot-reload-three-facts, R-agent-never-lost).
   New to the domain? Read top-down: purpose (Domain Map below / the domain
   manifest) → `domains/hotam-spec-self/docs/gen/PIPELINE.md` (the whole, stage by stage — the
   SECOND document after the Domain Map, R-domain-overview-projection) →
   Constitution index below → details (`domains/hotam-spec-self/docs/gen/REQUIREMENTS.md`,
   `domains/hotam-spec-self/docs/gen/TENSIONS.md`, …).
2. **НАЙДИ** — find what input touches: Constitution index below for R-anchors,
   `domains/hotam-spec-self/docs/gen/TENSIONS.md` for conflict clusters, `domains/hotam-spec-self/docs/gen/REQUIREMENTS.md` for
   full claims + assumptions.
3. **СОПОСТАВЬ** — check input vs reality: which SETTLED claims contradicted?
   which Assumptions rested on / killed? already rejected — scan
   RECENTLY-REJECTED below, cite replacement, don't re-derive (anti-relitigation).
   Tool: `hotam confront <candidate-text>` ranks the candidate's lexical overlap
   against SETTLED claims (duplicate guard) and REJECTED history (anti-relitigation).
   When the input cites a real-world event/deadline/party (a contractor's date, a real
   security review, a real integration), ask first whether it blocks the MODEL
   (graph/code/tests) or only the deployed reality it represents — if only the latter,
   resolve it by modeling (a typed object with methods), not by waiting on the real
   event, unless the domain's charter explicitly says otherwise.
4. **ПРЕОБРАЗУЙ** — outcome → typed nodes: ProposedRequirement /
   ProposedConflictTransition / ProposedRejection / ProposedConflict /
   ProposedOperatorBudget / ProposedEntityType JSON, drafted as a `.json` file.
   Tension found → Conflict node with axis + context + resolver, never a silent
   edit (R-no-hand-edit-graph, R-conflict-is-connector-node). On THIS domain (hotam-spec-self, self-hosting): a Requirement or Rejection outcome is NOT a ProposedRequirement/ProposedRejection JSON file — `hotam apply-proposal`/`hotam land` refuse that path here by construction (RAC-B3's self-hosting lock). Instead, declare or edit the requirement as a Go `ontology.Requirement` literal in `internal/selfspec/requirements_<topic>.go`, then project it onto the graph with `hotam sync-self`; sync-self's default dry-run renders the pending diff for the resolver to read BEFORE any write (the PRESENT step below), exactly like a JSON proposal's PRESENT — only `--confirm-hash <hex>` after that render actually writes. Conflict, Assumption, ConflictTransition, OperatorBudget, EntityType, and journal outcomes (GateSignoffBatch, ReviewMark) are unaffected by this lock and stay on the ordinary Proposed* JSON path described above, on this domain too.
   Meta-language: the business author writes the source claim in plain
   natural language, in ANY language — they never write or see reserved
   tokens. When that source asserts a hard universal/prohibition modality
   (always/never/must/must-not/only-any, in whatever language the business
   used), the AGENT — not the author — embeds the matching literal ALL-CAPS
   English reserved token (ALWAYS, NEVER, MUST, MUST NOT, ONLY, ANY) into the
   ProposedRequirement claim text it drafts here, e.g. a source saying exports
   "must always be encrypted" becomes the claim "Exports MUST ALWAYS be
   encrypted"; in a source in another language only the token is English. This is
   the same established pattern as RFC 2119's MUST/SHALL/SHOULD/MAY reserved
   keywords in prose, except the embedding is an agent responsibility during
   TRANSLATE, not an authoring convention imposed on humans. Markers help
   `hotam confront` surface advisory lexical suspicions; shared authored links
   strengthen relatedness, not semantic certainty. Only an explicit unresolved
   Conflict carrier naming the affected requirements can block LAND pending
   a recorded human decision.
5. **ПРЕДСТАВЬ** — show resolver the proposal + anchors: resolves what, contradicts
   what, replaces what. Resolver decides (R-ai-presents-not-decides).
6. **ВНЕСИ** — after approval:
   `hotam apply-proposal <file.json> --domain <path> --today YYYY-MM-DD`
   → regen (`hotam gen-spec`) → gate: `hotam gate <target-anchor>` selects a
   targeted test subset; `go test ./...` (the full suite) is MANDATORY
   before a change is merged, locally or in CI — closure verifies triggering diagnosis gone via
   `hotam what-now` / `hotam all-violations` (R-verify-closure-per-action).

Hotam-Spec — дисциплина авторской исполняемой спецификации, а не
генератор кода: понимающий домен агент ВРУЧНУЮ пишет модель, её поведение
и тесты, от общего к частному; движок обеспечивает структурный минимум
(реальные символы, тесты и ссылки) и создаёт только производные проекции
(REQUIREMENTS/MODELS/TRACEABILITY/COVERAGE.md и сценарный SPEC.md), но не
авторский код (R-authored-spec-projections-are-derived).

Создание НОВОГО домена следует той же схеме от общего к частному — 8 шагов
(R-domain-founded-in-wave-order):

1. **Назначение, заинтересованные стороны, терминология** — manifest purpose/goals + Stakeholders + Axes.
2. **Процесс и его сценарии** — a Process node naming stages, roles, and drives_entities.
3. **Модель объектов, вручную** (`spec/model/`) — the domain's aggregates/value-objects and
   their fields, ALL models before any one model's detail (skeleton-first within the layer).
4. **Операции, политики и инварианты, вручную** (`spec/application/`, `spec/policy/`) — the
   behavior the models above support: methods, gates, guards.
5. **Исполняемые сценарные тесты, вручную** (`spec/tests/` или рядом с проверяемым кодом) — proving
   the operations and invariants above actually hold. Each test pulls DOUBLE DUTY: it asserts
   behavior via real method calls (t.Errorf/t.Fatalf) AND, when authored through the optional
   `hotamspec` scenario recorder (`hotamspec.NewScenario` then `.Given`/`.When`/`.Then`/`.Value`),
   it is ALSO the source of generated normative text — the recorded steps become the body of
   SPEC.md (step 8). The recorder is vendored into the domain's `spec/hotamspec/` by the
   `vendor-recorder` command. A plain `go test` run stays pure asserts (no artifact written), the
   narrative captured only in the engine's record-mode (`hotam gen-spec --spec`). Opt-in per
   domain via manifest `discipline: full`.
6. **Требования со ссылками на код и тесты** — each Requirement records
   `implemented_by` (file:symbol, WHERE it is embodied) and `verified_by` (file:test, WHERE
   it is proven); ENFORCED requires both, real and resolvable (R-spec-link-embodied-vs-proven,
   R-enforced-requires-enforcer-or-authored-link). SETTLED without a code link is honest
   roadmap debt, never silently claimed ENFORCED. A NEW domain MAY instead take a middle path: author Requirement drafts from day one as `[]ontology.Requirement` literals in that domain's own `spec/requirements.go` (authorship lives in code immediately, mirroring hotam-spec-self's registry shape), then project them onto the graph through `hotam vendor-ontology` (vendors the minimal Requirement+Registry mirror into `spec/hotamontology/`) followed by `hotam sync-domain` (reads `spec/requirements.go` via `spec/registrydump/main.go` and merges it into graph.json, dry-run by default, `--confirm-hash <hex>` to write) — the domain's own equivalent of `hotam sync-self`, generalized in task #367 (RAC2 Phase C). Declaring `"requirements_authority": "code"` in the domain's `manifest.json` then locks `hotam apply-proposal`/`hotam land` out of hand-authoring Requirement/Rejection proposals for that domain, the same lock hotam-spec-self's own `self_hosting` flag applies to itself — the JSON proposal path is permanently closed for Requirement/Rejection once a domain opts in, authority living in `spec/requirements.go` alone. This path is OPTIONAL, and best adopted once a domain has at least one real Requirement to migrate — an empty domain should stay empty (no vendored spec/ scaffolding) until then.
7. **Допущения и конфликты** — the tensions and context this domain rests on.
8. **Генерация документации и аудит покрытия** — `hotam gen-spec` renders
   `domains/hotam-spec-self/docs/gen/PIPELINE.md`/REQUIREMENTS.md/MODELS.md/TRACEABILITY.md/COVERAGE.md from the
   authored layers above; and renders SPEC.md (the normative body — Given/When/Then/Value
   narratives from real verified_by test runs, never hand-written prose) when invoked as
   `hotam gen-spec --spec`, the one projection requiring a real test execution and therefore
   opt-in per run, whose staleness is then enforced by `check_spec_md_current`. Diff against
   the domain's source prose right after step 1 — never only at the end.

Each step closes with `hotam gen-spec` + a check of `domains/hotam-spec-self/docs/gen/PIPELINE.md`
before the next step opens. The structural floor the engine mechanically checks
(R-authored-spec-links-mechanically-checked) — implemented_by/verified_by resolve to real
authored code, tests are not vacuous (no bare `t.Log`/`t.Skip` standing in for proof), no
link orphaned by a later edit — is distinct from the MIRROR audit (a human or LLM reading
requirement-claim against authored code+test to certify it actually proves THAT claim,
not just that a link resolves; R-structural-floor-vs-mirror-audit): the engine guarantees
the link is real, the mirror audit certifies it is right.

Ничего не менять — допустимый результат («противоречит R-x; отклонено как R-y — ссылайтесь на R-z»).
<!-- MEDIATION-LOOP:END -->
<!-- EMBEDDED-THINKING:BEGIN -->
<!-- (создано `hotam gen-spec` — не редактировать вручную) -->

### Методология — как мыслить

По одному RULE на каждый раздел §; полный Canon/Narrative/Why: `domains/hotam-spec-self/docs/gen/thinking/<slug>.md` (slug — имя раздела § в нижнем регистре).

- **§Requirement** — A requirement as executable code — an atomic object with a method, whose scenario test generates its text; a claim the system shall satisfy.
- **§Conflict** — The first-class connector NODE between requirements, carrying axis+context+resolver.
- **§Assumption** — A claim with its OWN lifecycle (the root of context drift).
- **§Axis** — Controlled vocabulary of tension dimensions.
- **§Stakeholder** — Who owns requirements and resolvers conflicts.
- **§Invariants** — Structural rules over the requirement store (the check_* layer): requirements and any held conflicts stay well-formed.
- **§Graph** — The requirement store (with its conflict bookkeeping) and its traversal helpers.
- **§Lifecycle** — The generic state-machine value-type (framework keystone).
- **§Operator** — The acting facet of a Stakeholder (M20: NEW TYPE).
- **§ContextBudget** — Bounds the working store only; the crystallized substrate (graph + generated docs) is FREE.
- **§Loop** — The closed loop: State→Diagnosis→Next-action→Action→regenerate→State.
- **§Glossary** — The methodology's controlled vocabulary (framework-side).
- **§Scope** — An operator's sub-domain as a PROJECTION (id-set view) over the shared graph, not a copy.
- **§Ticket** — A durable on-disk work item: a header + Markdown body + history, kept by hand under tickets/.
- **§Proposal** — Structured operator→resolver change proposals.
- **§Closure** — Per-action verify: did the proposal remove its diagnosis?
- **§Tick** — One advisory pass of the loop: load the graph, diagnose, show the resolver what needs attention.
- **§Conscience** — The question an operator asks of every own edit: does it introduce a contradiction?
- **§Constitution** — The operator's boot sequence — the generated reconstitution from the substrate's SETTLED laws.
- **§Reflection** — The operator's P0 self-diagnosis band — named predicates that diagnose the operator's OWN readiness.
- **§Process** — The opt-in behavioral aspect (M12): a Lifecycle + ordered Steps + roles_required + drives_entities.
- **§Goal** — A first-class target-state type (M19): distinct from a static Requirement because it carries a MOVING TARGET that yields a Gap driving a Process.
- **§Context** — The operator's working-context fullness — MEASURED from a runtime stamp when the host gives one, else reported UNMEASURED, never guessed.
- **§Atoms** — The atomized methodology docs generated as docs/gen/atoms-*.md from SETTLED requirements grouped by topic.
- **§Agent** — A scoped sub-operator directory (domains/<domain>/agents/<name>/) with a scope declaration, CLAUDE.md, tools/, agents/, and docs/ subdirectories.
- **§Domain** — A self-contained business domain directory (domains/<name>/) with a manifest, graph.json, docs/gen/ and its authored spec/; tools/ and agents/ appear only when used.
- **§Entity** — Domain-declared business concept with its own lifecycle (M12 opt-in aspect): EntityType + EntityField + EntityInstance.
- **§Signoff** — The frozen provenance payload (decided_by + date + verbatim + instrument + chosen_variant) attached to a node a human resolver decided on; not a node type, a payload like Variant.
- **§Attention** — What asks for the operator's attention now, as typed signals ranked by priority band; `hotam what-now` prints them.
<!-- EMBEDDED-THINKING:END -->
<!-- EMBEDDED-TOOLS:BEGIN -->
<!-- (создано `hotam gen-spec` — не редактировать вручную) -->

### Справочник инструментов — реализовано: 27, запланировано: 27. Полный список с примерами: `hotam -h`. Структурный статус: `hotam status --json`. Доступ агента: `hotam req` / `hotam brief`. Полный реестр: framework/tools/INDEX.ru.md, internal/methodology/tools_data.go.
<!-- EMBEDDED-TOOLS:END -->
<!-- OPERATOR-RECURSION:BEGIN -->
<!-- (создано `hotam gen-spec` — не редактировать вручную) -->

### Рекурсия (создание подоператоров)

Подоператор — это ТО ЖЕ ядро, но с более узким контекстом: тот же текст Role и строка области; тот же Mediation loop; thinking и constitution фильтруются по префиксам SCOPE (R-sub-agent-crystal-triad: ограниченные thinking, ссылка на родителя и constitution).

- Один домен и ноль активных подоператоров → ровно один CLAUDE.md (этот файл). Кристаллы подоператоров создаются только при фактическом запуске (R-claude-md-consolidates-when-single-agent).
- Путь запуска: создайте `domains/hotam-spec-self/agents/<name>/` со своим CLAUDE.md, scope, tools и agents (CLI-команды пока нет — создайте каталоги и файлы вручную) → `hotam gen-spec` (заполняет блоки области) → передайте подоператору его crystal и задачу (инструментов журнала запуска пока нет; фиксируйте передачу вручную, R-task-spawn-log-runtime).
- Делегируйте только если кристаллизация не уложила контекст в бюджет (R-crystallize-before-split, R-context-bounded-delegation). Подоператор возвращает только ВЫВОДЫ — общие объекты служат явной границей; не передавайте сырой контекст (R-delegation-conclusions-only).
<!-- OPERATOR-RECURSION:END -->

<!-- LIVE-STATE:BEGIN -->
### Текущее состояние (создано `hotam gen-spec` — не редактировать вручную)

- **приоритетное действие:** нет — граф без нарушений
- **долг:** 243/331 SETTLED ENFORCED · 6 DRAFT · 0 OPEN · 0 устранимый долг (ENFORCEABLE, пока PROSE/STRUCTURAL) · 48 ждут отсутствующей возможности
- **граф:** 416 узлов (req+conflict+assumption); бюджет OP-director 150000 символов (CRYSTAL_CHARS) — кристалл 23686 символов (запас 126314)
- **кристалл:** OK — ниже порога предупреждения 130000 символов (лимит хоста 150000)
- контекст: UNMEASURED — измерение рабочего контекста требует взаимодействия с хостом, которого фреймворк не затрагивает (R-work-within-launch-dir); измерение проводится только если локальные данные stdin честно содержат ctx_pct — R-unmeasured-cipher-names-host-boundary
<!-- LIVE-STATE:END -->
<!-- DOMAIN-MAP:BEGIN -->
<!-- (создано `hotam gen-spec` — не редактировать вручную) -->

### Карта доменов

### hotam-spec-self
- **назначение** — Hotam-Spec describing itself — its own requirements written as executable code.
- **цели** — no SETTLED requirement that can be enforced today is left unenforced, atomize all compound check_*, every CLAUDE.md section auto-generated from substrate
- **руководитель** — director
- **путь** — `domains/hotam-spec-self/`
- **число атомов** — 331 SETTLED
- **открытые действия** — 0 (граф чист)
<!-- DOMAIN-MAP:END -->
<!-- PARENT-PROJECT:BEGIN -->
<!-- (создано `hotam gen-spec` — не редактировать вручную) -->

### Родительский проект

Это корневой домен (родителя нет).
<!-- PARENT-PROJECT:END -->
<!-- CONSTITUTION:BEGIN -->
<!-- (создано `hotam gen-spec` — не редактировать вручную) -->

### Индекс конституции (бизнес и дисциплина, кратко для SETTLED-требований)

> Полный индекс ID и флагов: `domains/hotam-spec-self/docs/gen/AGENT-CONTEXT.ru.md`. Полная формулировка, WHY и допущения: `domains/hotam-spec-self/docs/gen/REQUIREMENTS.ru.md` (реестр) ·
> одно требование: `hotam req show <id> --domain domains/hotam-spec-self`. подробности обеспечения: `domains/hotam-spec-self/docs/gen/UNENFORCED.ru.md`.
> Флаги: [E] ENFORCED · [S] STRUCTURAL · [P] PROSE.
> Внутренние компоненты фреймворка (114 атомов): `domains/hotam-spec-self/docs/gen/FRAMEWORK-INVARIANTS.ru.md`.
> Чтение по темам: `domains/hotam-spec-self/docs/gen/SPEC.ru.md` перечисляет страницы, на каждой правила, примеры и причины.

Что такое HotamSpec (13) · Требования (6) · Допущения (9) · Конфликты (17) · Решения и подтверждения (15) · Операторы и их пределы (8) · Как доказывают требование (12) · Атомы и записанные сценарии (13) · Сверка правила с его кодом (11) · Более строгие правила, которые домен может принять (7) · Источники и покрытие (8) · Поэтапные просмотры (8) · Изменение спецификации (17) · Что требует внимания (16) · История и отклонённые идеи (4) · Создаваемые документы (7) · CLAUDE.md — то, что агент читает первым (9) · Языки (5) · Домены и проекты (4) · Как работает агент (6) · Агенты и делегирование (6) · Тикеты и задачи (6) · Собственный код движка (8) · Сущности, процессы и цели (заморожены) (2)
<!-- CONSTITUTION:END -->
<!-- AGENT-MAP:BEGIN -->
<!-- (создано `hotam gen-spec` — не редактировать вручную) -->

### Карта агентов

_(подоператоров пока нет)_
<!-- AGENT-MAP:END -->
<!-- CONCEPT-MAP:BEGIN -->
<!-- (создано `hotam gen-spec` — не редактировать вручную) -->

### Карта понятий (§-якоря → определены)

| § | определено |
|---|---|
| **§Agent** | _(пока не реализовано)_ |
| **§Assumption** | `internal/ontology/assumption.go` |
| **§Atoms** | `internal/generator/atoms.go` |
| **§Attention** | `internal/diagnose/signal.go` |
| **§Axis** | `internal/ontology/axis.go` |
| **§Closure** | `internal/diagnose/signal.go` |
| **§Conflict** | `internal/ontology/conflict.go` |
| **§Conscience** | `internal/invariants` |
| **§Constitution** | `internal/generator/constitution.go` |
| **§Context** | `internal/generator/livestate.go` |
| **§ContextBudget** | `internal/ontology/operator.go` |
| **§Domain** | `internal/loader/manifest.go` |
| **§Entity** | `internal/ontology/entity.go` |
| **§Glossary** | `internal/generator/glossary_terms_data.go` |
| **§Goal** | `internal/ontology/process.go` |
| **§Graph** | `internal/ontology/graph.go` |
| **§Invariants** | `internal/invariants` |
| **§Lifecycle** | `internal/ontology/lifecycle.go` |
| **§Loop** | `internal/diagnose/signal.go` |
| **§Operator** | `internal/ontology/operator.go` |
| **§Process** | `internal/ontology/process.go` |
| **§Proposal** | `internal/proposal` |
| **§Reflection** | `internal/diagnose/finding.go` |
| **§Requirement** | `internal/ontology/requirement.go` |
| **§Scope** | `internal/invariants/scope_process.go` |
| **§Signoff** | `internal/ontology/signoff.go` |
| **§Stakeholder** | `internal/ontology/stakeholder.go` |
| **§Tick** | `internal/diagnose/signal.go` |
| **§Ticket** | `tickets` |
<!-- CONCEPT-MAP:END -->
<!-- RECENTLY-REJECTED:BEGIN -->
<!-- (создано `hotam gen-spec` — не редактировать вручную) -->

### Недавно отклонённые (кратко, чтобы не обсуждать повторно)

Прежде чем предлагать архитектурное изменение, проверьте, не было ли оно отклонено со связанной заменой REPLACES; ссылайтесь на замену, не выводите решение заново. Полный список: `domains/hotam-spec-self/docs/gen/HISTORY.md`.

**ОТКЛОНЕНО (замена REPLACES известна)** (49) — R-active-loop-playbooks · R-agent-has-own-crystal · R-agent-imports-framework

_(показано 3 из 49, по алфавиту ID — полная история и WHY: `domains/hotam-spec-self/docs/gen/HISTORY.md`, `hotam req show <id>`)_
<!-- RECENTLY-REJECTED:END -->

<!-- Anything you write below this line survives every regeneration verbatim. Use this space for durable notes, reminders, or context that the generator should never touch. -->
