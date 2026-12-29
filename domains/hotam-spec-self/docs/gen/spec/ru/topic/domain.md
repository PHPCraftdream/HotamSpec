<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Домены и проекты

[Содержание](../../../SPEC.ru.md)

## Jurisdiction

Jurisdiction — проверка графа и то, что объявляет домен этого графа.

**Поля:** FrameworkOnly (`bool`), SelfHosting (`bool`)

<a id="rule-R-domain-self-hosting-flag"></a>

### Проверка внутренних механизмов фреймворка работает только на графе, домен которого объявил, что моделирует сам фреймворк

**Объект и операция:** `Jurisdiction.IsInForce`

| Случай | FrameworkOnly | SelfHosting | Результат |
|---|---|---|---|
| jurisdiction-framework | да | да | да |
| jurisdiction-common-check | нет | нет | да |
| jurisdiction-business-domain | да | нет | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-domain-self-hosting-flag`

**Зачем:** Some checks cover the framework's own domain, agent and tool plumbing and make sense only for a domain that models the framework itself. Without the self_hosting flag in manifest.json (default false) they would fire as false violations against business domains.

**Код:** [`Jurisdiction.IsInForce`](../../../../../../../internal/rules/domain.go) · **Доказано:** [`TestJurisdictionIsInForce`](../../../../../../../internal/rules/domain_test.go), `TestFrameworkScopedInvariantsRunOnlyWhenSelfHosting`

## Introduction

Introduction — что домен говорит о себе в манифесте.

**Поля:** Purpose (`string`), Goals (`[]string`), Director (`string`)

<a id="rule-R-domain-manifest-states-purpose"></a>

### Манифест домена говорит, для чего этот домен

**Объект и операция:** `Introduction.HasPurpose`

| Случай | Purpose | Goals | Director | Результат |
|---|---|---|---|---|
| introduction-with-purpose | a lending library | [] | "" | да |
| introduction-no-purpose |   | [] | alice | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-domain-manifest-states-purpose`

**Зачем:** Without a purpose a reader sees only a directory name.

**Код:** [`Introduction.HasPurpose`](../../../../../../../internal/rules/record.go) · **Доказано:** [`TestIntroductionHasPurpose`](../../../../../../../internal/rules/record_test.go), `check_domain_manifest_description_nonempty` · **Опирается на:** [`R-domain-has-manifest`](#rule-R-domain-has-manifest)

<a id="rule-R-domain-manifest-states-a-goal"></a>

### Манифест домена называет хотя бы одну цель

**Объект и операция:** `Introduction.HasGoal`

| Случай | Purpose | Goals | Director | Результат |
|---|---|---|---|---|
| introduction-with-goal | "" | [no book is lost] | "" | да |
| introduction-blank-goal | "" | [ ] | "" | нет |
| introduction-no-goal | a lending library | [] | "" | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-domain-manifest-states-a-goal`

**Зачем:** A domain without declared goals has no visible intent.

**Код:** [`Introduction.HasGoal`](../../../../../../../internal/rules/record.go) · **Доказано:** [`TestIntroductionHasGoal`](../../../../../../../internal/rules/record_test.go), `check_domain_manifest_goals_nonempty` · **Опирается на:** [`R-domain-has-manifest`](#rule-R-domain-has-manifest)

<a id="rule-R-domain-manifest-names-its-director"></a>

### Манифест домена называет, кто им руководит

**Объект и операция:** `Introduction.HasDirector`

| Случай | Purpose | Goals | Director | Результат |
|---|---|---|---|---|
| introduction-with-director | "" | [] | alice | да |
| introduction-no-director | a lending library | [] |   | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-domain-manifest-names-its-director`

**Зачем:** Without a director nobody answers for the domain.

**Код:** [`Introduction.HasDirector`](../../../../../../../internal/rules/record.go) · **Доказано:** [`TestIntroductionHasDirector`](../../../../../../../internal/rules/record_test.go), `check_domain_manifest_director_nonempty` · **Опирается на:** [`R-domain-has-manifest`](#rule-R-domain-has-manifest)

## Требования

<a id="rule-R-domain-founded-in-wave-order"></a>

### `R-domain-founded-in-wave-order`

Новый домен закладывают от общего к частному, в таком порядке: назначение и термины, процессы, объектная модель, операции и политики, тесты, требования, допущения и конфликты, создаваемые документы. Каждый шаг завершается `hotam gen-spec`, и только потом открывается следующий.

**Зачем:** Without a fixed order, artifacts and rules get built before the skeleton (purpose, processes) that anchors them, and then the graph and generated docs cannot answer basic questions about the domain. General comes before specific; models, operations and tests are authored by hand in spec/ before the Requirements that link to them. The generated overview (PIPELINE.md) is checked at each step, and the domain's original prose is compared against the graph right after the first step, not only at the end. No tool enforces the order: whoever founds a domain follows it by hand.

**Пока не доказано, ждёт:** feature:domain-founding-wave-sequencer · **Опирается на:** [`R-domain-overview-projection`](document.md#rule-R-domain-overview-projection)

<a id="rule-R-self-hosting-takes-the-consumer-path"></a>

### `R-self-hosting-takes-the-consumer-path`

Собственный домен движка идёт тем же путём, что и домен потребителя: одна и та же модель даёт обоим одинаковые требования, страницы правил на каждом языке и ошибки, а каждое место движка, где со своим доменом поступают иначе, перечислено с причиной.

**Зачем:** A privilege of the engine's own domain hides from its authors what a consumer meets. gen-spec used to add new atoms by itself here and refuse them to a consumer, and gaps did not show unsynced atoms here.

**Доказано:** `TestSelfHostingGivesWhatAConsumerGets`, `TestSelfHostingGoesThroughTheSameCommands`, `TestSelfHostingBranchesHaveAReason`, `TestSelfHostingUnsyncedAtom`

<a id="rule-R-empty-content-wellformed"></a>

### `R-empty-content-wellformed`

Только что склонированный фреймворк с пустым графом проходит все структурные инварианты: пустой граф построен правильно.

**Зачем:** If an empty graph counted as malformed, the framework would punish adopters for having nothing to model yet.

**Доказано:** `TestEmptyContentWellFormed`

<a id="rule-R-domain-is-a-directory"></a>

### `R-domain-is-a-directory`

Бизнес-домен — это каталог `domains/<name>/`.

**Зачем:** It separates the shared framework code from per-business content, so a new business can be added without touching the framework. No check verifies the directory on disk today.

**Пока не доказано, ждёт:** blocked on a check of the domain directory on disk; it does not exist yet

<a id="rule-R-domain-has-manifest"></a>

### `R-domain-has-manifest`

В каждом каталоге домена репозитория фреймворка, где есть graph.json, есть и manifest.json, который загружается.

**Зачем:** The manifest is the identity of a domain for the DOMAIN-MAP block and for operators; what it must state is told by the rules that refine this one.

**Доказано:** `check_domain_manifest_exists_and_importable`, `check_project_parent_declared`

<a id="rule-R-domain-declares-director"></a>

### `R-domain-declares-director`

Когда в домене больше одного агента, DIRECTOR из его манифеста указывает на существующий каталог агента `domains/<name>/agents/<DIRECTOR>/`.

**Зачем:** A domain without a reachable director has no operator that can be loaded (R-agent-never-lost). No check verifies this today.

**Пока не доказано, ждёт:** blocked on agent scaffolding (create_agent, Planned): no domain has a second agent yet

<a id="rule-R-domain-owns-graph-py"></a>

### `R-domain-owns-graph-py`

У каждого `domains/<name>/` своё хранилище графа (`graph.json`) с требованиями, конфликтами и допущениями; загружает и записывает его общий загрузчик.

**Зачем:** It isolates each domain's requirement graph from the others: a requirement is either local or a shared framework node, and cross-domain references are forbidden. The '-graph-py' suffix in the ID is historical; the store is graph.json. No check verifies the file on disk today.

**Пока не доказано, ждёт:** blocked on a check of the domain directory on disk; it does not exist yet

<a id="rule-R-domain-owns-docs-gen"></a>

### `R-domain-owns-docs-gen`

В `domains/<name>/docs/gen/` нет ни одного файла, который генератор не пишет для графа этого домена.

**Зачем:** Generated docs are the human-readable shadow of the graph (R-deterministic-generation). Keeping them inside the domain directory ensures each operator's boot reads only its own documents, not a mixed-domain dump.

**Доказано:** `TestDomainOwnsDocsGen_NoForeignOrOrphanFiles`

<a id="rule-R-domain-owns-tools-and-agents"></a>

### `R-domain-owns-tools-and-agents`

В `domains/<name>/` каталоги `tools/` (личные инструменты) и `agents/` (подоператоры) появляются, только когда действительно создан инструмент или подагент, а не заготавливаются заранее; домен без них правильно не имеет ни того, ни другого каталога.

**Зачем:** Private tools and sub-operators must not pollute the shared framework body, but empty scaffolded directories describe nothing, so their absence is the correct state. The check fires only on an agents/ directory without a real sub-agent (a subdirectory with its own CLAUDE.md) or a tools/ directory without a real file (dotfiles do not count).

**Доказано:** `check_domain_dirs_lazy_materialized`

<a id="rule-R-director-agent-required-per-domain"></a>

### `R-director-agent-required-per-domain`

Когда в домене больше одного агента, в нём есть агент `director` в `domains/<name>/agents/director/` — оператор, с которого начинают.

**Зачем:** The director is the domain's acting facet (R-operator-acting-facet): it holds the crystal (CLAUDE.md), runs the boot sequence and is the single entry point for an orchestrator. Without it the domain has no defined operator. No check verifies this today.

**Пока не доказано, ждёт:** blocked on agent scaffolding (create_agent, Planned): no domain has a second agent yet

<a id="rule-R-domain-has-docs-dir"></a>

### `R-domain-has-docs-dir`

В каждом закоммиченном домене этого репозитория есть каталог docs/.

**Зачем:** The docs/ wrapper separates generated output (docs/gen/) from hand-written domain material, such as notes and decision records, without a second top-level directory.

**Доказано:** `TestDomainHasDocsDir_RealDomains`

<a id="rule-R-work-within-launch-dir"></a>

### `R-work-within-launch-dir`

Работающий оператор, который действует командами оболочки или вызовами инструментов, меняет файлы только внутри каталога, из которого запущен, и никогда не трогает среду запуска и общие настройки, если пользователь явно не попросил об ином. Живое поведение нельзя проверить статически (никакой тест закоммиченного кода не видит команд во время работы), поэтому это честная PROSE.

**Зачем:** Resolver verdict 2026-07-05: work strictly in the launch folder until the user asks otherwise; the host is not ours to patch, and its updates overwrite patches anyway. Runtime shell-outs are invisible to committed tests; the code half is checked by R-committed-code-no-home-writes.

**Судит человек**

<a id="rule-R-project-root-not-hardcoded"></a>

### `R-project-root-not-hardcoded`

paths.ProjectRoot() находит корень проекта потребителя в постоянном порядке: HOTAM_SPEC_PROJECT_ROOT, затем родитель HOTAM_SPEC_DOMAINS_ROOT, затем метки, найденные вверх от рабочего каталога. Для каталога без меток вне копии фреймворка корня нет.

**Зачем:** An installed binary must not guess the consumer's files from its own source location. The one runtime.Caller fallback serves only a working directory inside the framework checkout.

**Доказано:** `TestProjectRoot_R1_EnvProjectRootSet`, `TestProjectRoot_R2_EnvDomainsRootParent`, `TestProjectRoot_R3_MarkerInParentDir`, `TestProjectRoot_R4_MarkerFileInCWD`, `TestProjectRoot_Priority_R1BeatsR3`, `TestProjectRoot_Priority_R2BeatsR3`, `TestProjectRoot_Priority_NativeMarkerBeatsPyproject`, `TestProjectRoot_NoMarkersOutsideRepoResolvesFalse`
