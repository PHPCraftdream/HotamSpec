<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Требования

[Содержание](../../../SPEC.ru.md)

## Anchor

Anchor — id узла рядом с видом этого узла.

**Поля:** Kind (`string`), ID (`string`)

<a id="rule-R-anchor-everything"></a>

### Id узла начинается с префикса его вида

**Объект и операция:** `Anchor.NamesItsKind`

| Случай | Kind | ID | Результат |
|---|---|---|---|
| anchor-requirement | Requirement | R-ship-fast | да |
| anchor-assumption | Assumption | A-weekly-is-fine | да |
| anchor-conflict | Conflict | C-0e8eb1bb | да |
| anchor-variant | Variant | V-weekly | да |
| anchor-operator | Operator | OP-director | да |
| anchor-process | Process | PR-release | да |
| anchor-goal | Goal | GOAL-no-debt | да |
| anchor-entity | Entity | ENT-release-1 | да |
| anchor-bare | Requirement | ship-fast | нет |
| anchor-of-another-kind | Requirement | A-ship-fast | нет |

**Исполненные проверки:** успешно 10; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-anchor-everything`

**Зачем:** SETTLED: structurally enforced via independent checks in internal/invariants. check_typed_anchors_* (typed_anchors.go) fire when any R-/A-/C-/OP-/GOAL-/PR-/entity id lacks its typed prefix; check_section_anchors_known (self_reference.go) fires when any §-token in framework docstrings is absent from the glossary. An id stays short and stable for life: a rename keeps it through the registry. Together these make the anchor discipline machine-checkable at every invariant run.

**Код:** [`Anchor.NamesItsKind`](../../../../../../../internal/rules/node.go) · **Доказано:** [`TestAnchorNamesItsKind`](../../../../../../../internal/rules/node_test.go), `check_typed_anchors_requirement`, `check_typed_anchors_assumption`, `check_typed_anchors_conflict`, `check_typed_anchors_operator`, `check_typed_anchors_process`, `check_typed_anchors_goal`, `check_typed_anchors_entity`, `check_section_anchors_known`

## RequirementStage

RequirementStage — текст статуса требования.

**Поля:** Status (`string`)

<a id="rule-R-lifecycle-validates-requirement"></a>

### Требование — черновик, утверждено, открыто или отклонено

**Объект и операция:** `RequirementStage.IsKnown`

| Случай | Status | Результат |
|---|---|---|
| requirement-draft | DRAFT | да |
| requirement-settled | SETTLED | да |
| requirement-open | OPEN(who pays?) | да |
| requirement-open-without-question | OPEN | да |
| requirement-rejected | REJECTED | да |
| requirement-unknown-status | DONE | нет |

**Исполненные проверки:** успешно 6; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-lifecycle-validates-requirement`

**Зачем:** The status decides whether a requirement binds anyone. A mistyped one would drop it from the documents and the checks unnoticed.

**Код:** [`RequirementStage.IsKnown`](../../../../../../../internal/rules/requirement.go) · **Доказано:** [`TestRequirementStageIsKnown`](../../../../../../../internal/rules/requirement_test.go), `check_requirement_status_in_lifecycle`

## Question

Question — чего ждёт открытое требование.

**Поля:** Status (`string`)

<a id="rule-R-open-states-question"></a>

### Открытое требование называет вопрос, ответа на который оно ждёт

**Объект и операция:** `Question.IsStated`

| Случай | Status | Результат |
|---|---|---|
| question-stated | OPEN(who pays?) | да |
| question-not-needed | SETTLED | да |
| question-missing | OPEN | нет |
| question-blank | OPEN( ) | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-open-states-question`

**Зачем:** An OPEN with no question is a hole no one can act on. The harness surfaces OPEN items by their question; emptiness defeats the point of marking the requirement open at all.

**Код:** [`Question.IsStated`](../../../../../../../internal/rules/requirement.go) · **Доказано:** [`TestQuestionIsStated`](../../../../../../../internal/rules/requirement_test.go), `check_open_has_question`

## DecisionTag

DecisionTag — номер открытого решения у требования; TakenBy — другие требования с той же меткой.

**Поля:** Tag (`string`), Status (`string`), TakenBy (`[]string`)

<a id="rule-R-m-tag-format-valid"></a>

### Метка решения — это M и за ней положительное число без нулей впереди

**Объект и операция:** `DecisionTag.HasForm`

| Случай | Tag | Status | TakenBy | Результат |
|---|---|---|---|---|
| tag-first | M1 | "" | [] | да |
| tag-two-digits | M12 | "" | [] | да |
| tag-zero | M0 | "" | [] | нет |
| tag-leading-zero | M012 | "" | [] | нет |
| tag-empty | "" | "" | [] | нет |

**Исполненные проверки:** успешно 5; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-m-tag-format-valid`

**Зачем:** The M-decision registry (DECISIONS.md) is read by tag, so a tag has one form.

**Код:** [`DecisionTag.HasForm`](../../../../../../../internal/rules/requirement.go) · **Доказано:** [`TestDecisionTagHasForm`](../../../../../../../internal/rules/requirement_test.go), `check_m_tag_valid_format`

<a id="rule-R-m-tag-unique"></a>

### Метка решения принадлежит только одному требованию

**Объект и операция:** `DecisionTag.IsFree`

| Случай | Tag | Status | TakenBy | Результат |
|---|---|---|---|---|
| tag-free | M12 | "" | [] | да |
| tag-taken | M12 | "" | [R-refund] | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-m-tag-unique`

**Зачем:** One M-decision maps to exactly one requirement.

**Код:** [`DecisionTag.IsFree`](../../../../../../../internal/rules/requirement.go) · **Доказано:** [`TestDecisionTagIsFree`](../../../../../../../internal/rules/requirement_test.go), `check_m_tag_unique` · **Опирается на:** [`R-m-tag-format-valid`](#rule-R-m-tag-format-valid)

<a id="rule-R-m-tag-only-on-open"></a>

### Метка решения стоит только на открытом требовании

**Объект и операция:** `DecisionTag.IsOnOpen`

| Случай | Tag | Status | TakenBy | Результат |
|---|---|---|---|---|
| tag-on-open | M12 | OPEN(who pays?) | [] | да |
| tag-on-settled | M12 | SETTLED | [] | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-m-tag-only-on-open`

**Зачем:** The M-registry lists only decisions that are still open.

**Код:** [`DecisionTag.IsOnOpen`](../../../../../../../internal/rules/requirement.go) · **Доказано:** [`TestDecisionTagIsOnOpen`](../../../../../../../internal/rules/requirement_test.go), `check_m_tag_open_only` · **Опирается на:** [`R-m-tag-format-valid`](#rule-R-m-tag-format-valid)

## Shelf

Shelf — тема требования и темы, которые перечислены в оглавлении его домена.

**Поля:** Topic (`string`), Listed (`[]string`)

<a id="rule-R-shelf-is-in-contents"></a>

### В домене с оглавлением неотклонённое требование читают под темой, которая есть в оглавлении

**Объект и операция:** `Shelf.IsInContents`

| Случай | Topic | Listed | Результат |
|---|---|---|---|
| shelf-listed-topic | fees | [parcels, fees] | да |
| shelf-unlisted-topic | fee | [parcels, fees] | нет |
| shelf-no-topic | "" | [parcels, fees] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-shelf-is-in-contents`

**Зачем:** A requirement outside the table of contents is on no topic page, so a reader who follows the contents never meets it. A domain that lists no topics promises nothing.

**Код:** [`Shelf.IsInContents`](../../../../../../../internal/rules/topic.go) · **Доказано:** [`TestShelfIsInContents`](../../../../../../../internal/rules/topic_test.go), `check_requirement_topic_listed`

## Требования

<a id="rule-R-anchor-taxonomy"></a>

### `R-anchor-taxonomy`

Набор префиксов типизированных якорей (R-/C-/A-/OP-/GOAL-/PR-/§) заморожен; Axis.slug остаётся без префикса, потому что ось опознаётся по имени внутри набора осей графа, а не во всём проекте.

**Зачем:** A frozen prefix set lets each node type be checked for its own anchor. Axis slugs stay bare because an axis is matched by exact slug inside its graph, so a prefix would be redundant.

**Доказано:** `check_typed_anchors_requirement`, `check_typed_anchors_assumption`, `check_typed_anchors_conflict`, `check_typed_anchors_operator`, `check_typed_anchors_process`, `check_typed_anchors_goal`, `check_typed_anchors_entity`, `check_section_anchors_known`

<a id="rule-R-requirement-claim-is-atomic"></a>

### `R-requirement-claim-is-atomic`

Каждая формулировка Requirement.claim утверждает ровно одно; соединённые союзом разные предметы делятся на отдельные требования.

**Зачем:** A compound claim hides several obligations behind one status and one enforcer. Whether a claim asserts exactly one concern is a semantic judgment no parser can prove, so it is kept by review; growth of the debt is the subject of R-atomicity-ratchet-no-growth.

**Судит человек**

<a id="rule-R-audit-atomicity-tool"></a>

### `R-audit-atomicity-tool`

Аудит атомарности субстрата (составные требования, составные инварианты check_*, взаимное соответствие требований и проверок, поиск осиротевших) выполняет детерминированный инструмент, а не разовый запуск руками.

**Зачем:** A deterministic tool recomputes the compound sets and the requirement-to-enforcer bijection on every run, so the audit does not silently rot as a one-off human pass would. Its output is advisory, not a blocking invariant. The audit-atomicity command is not implemented yet.

**Пока не доказано, ждёт:** blocked on the audit_atomicity tool (Planned in internal/methodology/planned_tools.go)

<a id="rule-R-dependency-tracked"></a>

### `R-dependency-tracked`

Каждая запись Requirement.relations использует известный вид связи и называет существующее требование.

**Зачем:** Relations are the data that makes dependency-driven delegation possible. The 'replaces' kind is for anti-relitigation and is not part of the dependency network.

**Доказано:** `check_no_dangling_requirement_relations`

<a id="rule-R-dependency-drives-parallel"></a>

### `R-dependency-drives-parallel`

Независимые части сети зависимостей можно передать параллельным подоператорам.

**Зачем:** Independent components can run concurrently without coordination overhead. No check proves this: the only test covers a helper that no command calls.

**Пока не доказано, ждёт:** blocked on a command that plans delegation from ontology.IndependentSubgraphs; nothing calls it yet

<a id="rule-R-dependency-drives-sequential"></a>

### `R-dependency-drives-sequential`

Цепочки зависимостей в сети обрабатываются последовательно.

**Зачем:** Coupled requirements need ordering to avoid stale inputs. No check proves this: the only test covers a helper that no command calls.

**Пока не доказано, ждёт:** blocked on a command that orders work by ontology.DependencyChains; nothing calls it yet

<a id="rule-R-atomicity-ratchet-no-growth"></a>

### `R-atomicity-ratchet-no-growth`

Набор формулировок требований и инвариантов check_*, которые аудит атомарности отметил как составные (COMPOUND), никогда не становится больше замороженной базы.

**Зачем:** Splitting compound claims and checks is human judgment that no check can force wholesale, but whether that debt is growing can be checked mechanically with a ratchet against a frozen baseline. Not implemented yet: the audit-atomicity tool and the baseline do not exist.

**Пока не доказано, ждёт:** blocked on the audit_atomicity tool (Planned) — the ratchet needs the audit baseline the tool produces · **Опирается на:** [`R-requirement-claim-is-atomic`](#rule-R-requirement-claim-is-atomic), [`R-check-method-is-atomic`](proof.md#rule-R-check-method-is-atomic)

<a id="rule-R-requirement-freshness-fields"></a>

### `R-requirement-freshness-fields`

У требования есть необязательные поля свежести (last_reviewed_at, review_after, evidence, source_refs) и ПРОИЗВОДНАЯ история изменений узла, которая только дополняется (history: набор HistoryEntry). Каждую запись HistoryEntry пишет система предложений из разницы полей при каждом изменении уже существующего узла: никогда при первом создании и никогда руками. История СТРУКТУРНО правильна: у каждой записи непустые отметка времени и описание, а отметки не убывают.

**Зачем:** Git blame tracks source lines, not changes of meaning, and runtime files are ephemeral, so each node's change history lives in the committed graph. The check is syntactic only: scoring the substance of a freshness record would be form-metric theatre. Setting last_reviewed_at or review_after through any proposal requires non-empty evidence, so a freshness stamp cannot ride along with an unrelated content edit.

**Код:** [`HistoryEntry`](../../../../../../../internal/ontology/requirement.go) · **Доказано:** [`TestApply_Requirement_UpdateAppendsHistory`](../../../../../../../internal/proposal/proposal_test.go), `check_requirement_history_wellformed`
