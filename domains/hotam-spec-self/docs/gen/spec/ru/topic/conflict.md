<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Конфликты

[Содержание](../../../SPEC.ru.md)

## Tension

Tension — то, что знает конфликт и чего не знает ни одно из его требований.

**Поля:** Axis (`string`), Context (`string`), Resolver (`string`)

<a id="rule-R-conflict-names-its-axis"></a>

### Конфликт называет ось, на которой сталкиваются его стороны

**Объект и операция:** `Tension.HasAxis`

| Случай | Axis | Context | Resolver | Результат |
|---|---|---|---|---|
| tension-with-axis | speed-vs-rigor | "" | "" | да |
| tension-blank-axis |   | the first release | "" | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-conflict-names-its-axis`

**Зачем:** The axis is what makes conflicts cluster into architectural choices.

**Код:** [`Tension.HasAxis`](../../../../../../../internal/rules/conflict.go) · **Доказано:** [`TestTensionHasAxis`](../../../../../../../internal/rules/conflict_test.go), `check_conflict_has_axis`

<a id="rule-R-conflict-names-its-context"></a>

### Конфликт описывает обстоятельства, в которых сталкиваются его стороны

**Объект и операция:** `Tension.HasContext`

| Случай | Axis | Context | Resolver | Результат |
|---|---|---|---|---|
| tension-with-context | "" | the first release | "" | да |
| tension-blank-context | speed-vs-rigor |   | "" | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-conflict-names-its-context`

**Зачем:** Without a context the conflict cannot be explained to the person who settles it.

**Код:** [`Tension.HasContext`](../../../../../../../internal/rules/conflict.go) · **Доказано:** [`TestTensionHasContext`](../../../../../../../internal/rules/conflict_test.go), `check_conflict_has_context`

<a id="rule-R-conflict-names-its-resolver"></a>

### Конфликт называет того, кто его решает

**Объект и операция:** `Tension.HasResolver`

| Случай | Axis | Context | Resolver | Результат |
|---|---|---|---|---|
| tension-with-resolver | "" | "" | carol | да |
| tension-no-resolver | speed-vs-rigor | the first release | "" | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-conflict-names-its-resolver`

**Зачем:** A tension nobody holds is never settled.

**Код:** [`Tension.HasResolver`](../../../../../../../internal/rules/conflict.go) · **Доказано:** [`TestTensionHasResolver`](../../../../../../../internal/rules/conflict_test.go), `check_conflict_has_resolver`

## Sides

Sides — требования, между которыми стоит конфликт.

**Поля:** Members (`[]string`)

<a id="rule-R-conflict-min-two-members"></a>

### Конфликт стоит по меньшей мере между двумя разными требованиями

**Объект и операция:** `Sides.AreAtLeastTwo`

| Случай | Members | Результат |
|---|---|---|
| sides-two | [R-ship-fast, R-verify-all] | да |
| sides-same-twice | [R-ship-fast, R-ship-fast] | нет |
| sides-one | [R-ship-fast] | нет |
| sides-none | [] | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-conflict-min-two-members`

**Зачем:** A connector node connects at least two parties. Single-member 'conflicts' are degenerate.

**Код:** [`Sides.AreAtLeastTwo`](../../../../../../../internal/rules/conflict.go) · **Доказано:** [`TestSidesAreAtLeastTwo`](../../../../../../../internal/rules/conflict_test.go), `check_conflict_min_two_members`

## AxisChoice

AxisChoice — ось конфликта и оси, объявленные в его графе.

**Поля:** Axis (`string`), Declared (`[]string`)

<a id="rule-R-axis-controlled-vocab"></a>

### Ось конфликта — одна из осей, объявленных в графе

**Объект и операция:** `AxisChoice.IsDeclared`

| Случай | Axis | Declared | Результат |
|---|---|---|---|
| axis-declared | speed-vs-rigor | [cost-vs-quality, speed-vs-rigor] | да |
| axis-invented | fast-vs-careful | [cost-vs-quality, speed-vs-rigor] | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-axis-controlled-vocab`

**Зачем:** Conflicts CLUSTER by axis — many C-nodes on one axis = one architectural choice. Free-text axes would fragment the cluster and hide the clustering signal.

**Код:** [`AxisChoice.IsDeclared`](../../../../../../../internal/rules/conflict.go) · **Доказано:** [`TestAxisChoiceIsDeclared`](../../../../../../../internal/rules/conflict_test.go), `check_axis_in_registry`

## Identity

Identity — id конфликта рядом с напряжением, которое он обозначает.

**Поля:** ID (`string`), Axis (`string`), Context (`string`)

<a id="rule-R-stable-conflict-identity"></a>

### Id конфликта выводится из его оси и контекста, поэтому переживает смену сторон

**Объект и операция:** `Identity.IsDerived`

| Случай | ID | Axis | Context | Результат |
|---|---|---|---|---|
| identity-derived | C-0e8eb1bb | speed-vs-rigor | first release cadence | да |
| identity-by-hand | C-00000001 | speed-vs-rigor | first release cadence | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-stable-conflict-identity`

**Зачем:** Identity from the tension itself lets the node survive renaming or splitting of its member requirements — only its edges update.

**Код:** [`Identity.IsDerived`](../../../../../../../internal/rules/conflict.go) · **Доказано:** [`TestIdentityIsDerived`](../../../../../../../internal/rules/conflict_test.go), `check_conflict_id_matches_identity`

## Stage

Stage — текст жизненного цикла конфликта.

**Поля:** Conflict (`string`)

<a id="rule-R-lifecycle-validates-conflict"></a>

### Конфликт обнаружен, признан, решён, удерживается открытым или отложен

**Объект и операция:** `Stage.IsConflictStage`

| Случай | Conflict | Результат |
|---|---|---|
| stage-detected | DETECTED | да |
| stage-acknowledged | ACKNOWLEDGED | да |
| stage-decided | DECIDED(ship weekly) | да |
| stage-held | HELD(both sides stand) | да |
| stage-parked | REVISIT_WHEN(a defect ships) | да |
| stage-unknown | CLOSED | нет |

**Исполненные проверки:** успешно 6; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-lifecycle-validates-conflict`

**Зачем:** The next step and every list of conflicts depend on the state. A conflict in an unknown state would fall out of all of them unnoticed.

**Код:** [`Stage.IsConflictStage`](../../../../../../../internal/rules/conflict.go) · **Доказано:** [`TestStageIsConflictStage`](../../../../../../../internal/rules/conflict_test.go), `check_conflict_lifecycle_in_lifecycle`

## Требования

<a id="rule-R-conflict-is-connector-node"></a>

### `R-conflict-is-connector-node`

Противоречие моделируется отдельным узлом Conflict с осью, контекстом и тем, кто его решает (resolver), и никогда — связью «конфликт» между требованиями.

**Зачем:** An edge holds nothing; a node holds knowledge belonging to neither party (the axis, the context, the shared root) -- that is what makes contradictions first-class and clusterable.

**Код:** [`Conflict`](../../../../../../../internal/ontology/conflict.go) · **Доказано:** [`TestConflictPredicates`](../../../../../../../internal/ontology/graph_smoke_test.go), `check_conflict_has_axis`, `check_conflict_has_context`, `check_conflict_has_resolver`, `check_no_dangling_requirement_relations`

<a id="rule-R-axis-gatekeeper-policy"></a>

### `R-axis-gatekeeper-policy`

Проверка на повтор — обязательная часть создания оси: при создании ось сравнивается с имеющимися по сходству, как в confront, и почти совпадающая ось отвергается, если только её не проводят явным обоснованием --force-new.

**Зачем:** Resolver accepted 2026-07-02: the duplicate gatekeeper is born with the axis-creation door, not switched on later, because near-duplicate axes split conflict clusters. The create-axis command is not built yet.

**Пока не доказано, ждёт:** blocked on the create_axis tool (Planned) — the gatekeeper check is part of the creation path

<a id="rule-R-conflict-addressing-resolves-variables"></a>

### `R-conflict-addressing-resolves-variables`

`hotam apply-proposal` находит конфликт, к которому относится предложение, по точной строке id и отвергает неизвестный id, не меняя граф.

**Зачем:** A conflict that cannot be addressed cannot be transitioned, and the standing stalled-conflict action could never be landed; an unknown id must change nothing.

**Доказано:** `TestApply_ConflictTransition_DirectIDResolves_UnknownIDErrors`

<a id="rule-R-latent-connectors-cluster-by-assumption"></a>

### `R-latent-connectors-cluster-by-assumption`

Подозрения на скрытую связь собираются в одну группу на каждый набор общих допущений, а не только перечисляются отдельными парами требований.

**Зачем:** Many pairs sharing one assumption drown a genuinely distinct candidate; one action per shared-assumption cluster makes the review the size of the decision space while every pair stays visible. Raising a threshold would only move the noise.

**Доказано:** `TestLatentConnectorSuspectsAndClusters`

<a id="rule-R-conflict-held-state"></a>

### `R-conflict-held-state`

Conflict.lifecycle допускает состояние HELD(причина), а ConflictTransition в него без decided_by отвергается.

**Зачем:** Resolver verdict 2026-07-02: a contradiction that cannot be resolved by changing its parties becomes a lasting entity. HELD is that quiescent resting point, the same node with a new lifecycle value, and it needs the same human signature as DECIDED so the AI cannot silently call a tension unresolvable.

**Доказано:** `check_conflict_lifecycle_in_lifecycle`, `check_canonical_lifecycles_wellformed`, `TestApply_RefusesWhatTheRulesRefuse`

<a id="rule-R-unresolvable-classified-by-human"></a>

### `R-unresolvable-classified-by-human`

Признать, что конфликт нельзя разрешить правкой его сторон, может только человек; ИИ никогда не выводит этого автоматически.

**Зачем:** No heuristic or detector is proposed: deciding that a tension will not yield to amending its members is the resolver's call. The AI only presents variants afterwards, and the move to HELD needs decided_by so the classification is never silent or AI-authored.

**Судит человек**

<a id="rule-R-tension-audit-shortlist-tool"></a>

### `R-tension-audit-shortlist-tool`

Инструмент выдаёт детерминированный, без участия языковой модели, короткий список пар утверждённых требований, за которыми может скрываться неразрешённое напряжение.

**Зачем:** The framework holds tensions but does not find them by itself; a sweep of the whole settled graph provides that first act of sight. It is deterministic and never gates. Lexical overlap ignores words common across the domain's SETTLED claims to cut noise, so a real tension sharing only such words can be missed; that tradeoff is accepted because the tool's purpose is surfacing new candidates.

**Доказано:** `TestInspect_DeterministicShortlist`

<a id="rule-R-tension-audit-presents-only"></a>

### `R-tension-audit-presents-only`

Составление списка возможных напряжений не меняет граф, который читает; каждая показанная пара — подозрение для просмотра, а не решённый конфликт.

**Зачем:** Seeing a candidate is not deciding it: a tool that wrote Conflict nodes would decide that a tension exists (R-ai-presents-not-decides). The sweep is advisory, never blocks and leaves drafting a ProposedConflict to the resolver.

**Доказано:** `TestInspect_PresentsOnly_NeverMutatesGraph` · **Опирается на:** [`R-tension-audit-shortlist-tool`](#rule-R-tension-audit-shortlist-tool)

<a id="rule-R-tension-audit-staleness-visible"></a>

### `R-tension-audit-staleness-visible`

what-now показывает действие (только в CLI) по счётчику 'generative-audit', когда аудит напряжений ни разу не запускался или число утверждённых требований выросло после последнего записанного прохода больше чем на GENERATIVE_AUDIT_STALE_DELTA.

**Зачем:** The sweep lapses if left to memory as the graph grows. The signal reads the filesystem, so it stays in the CLI and out of diagnose(g), which must remain deterministic for generated docs. Not implemented yet.

**Пока не доказано, ждёт:** blocked on the audit_tensions tool (Planned) + the what-now staleness signal · **Опирается на:** [`R-tension-audit-shortlist-tool`](#rule-R-tension-audit-shortlist-tool)

<a id="rule-R-revisit-markers-evaluated"></a>

### `R-revisit-markers-evaluated`

what-now показывает отдельное действие (только в CLI) для каждого решённого конфликта, revisit_marker которого ни разу не оценивали или оценивали так давно, что с тех пор прибавилось больше допустимого числа утверждённых атомов.

**Зачем:** A revisit marker names the condition for reopening a decision; if nobody looks at it again, the decision silently ossifies although the condition may already hold. Evaluating a marker is an observation; reopening is a separate proposal by the resolver. Not implemented: the marker is stored, but evaluations are not tracked or surfaced.

**Пока не доказано, ждёт:** blocked on the mark_revisit_evaluated tool (Planned) + the what-now signal

<a id="rule-R-conflict-resolved-in-members-or-mediator"></a>

### `R-conflict-resolved-in-members-or-mediator`

Конфликт разрешается только изменениями внутри графа: правкой его противоречащих сторон и/или введением посредника, который снимает напряжение, — и никогда решением, принятым вне графа.

**Зачем:** Otherwise a conflict is "solved in the chat" and left dangling. Resolver verdict 2026-07-05: contradictions are resolved inside the conflicting objects or by creating an additional entity, or both. No check can compare the graph with the world, so this stays discipline; rationale and human signature are checked elsewhere.

**Судит человек**
