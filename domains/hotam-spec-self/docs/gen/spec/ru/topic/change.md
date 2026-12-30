<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Изменение спецификации

[Содержание](../../../SPEC.ru.md)

## Selection

Selection — какие проверки цель называет своим обеспечением и какие из них не ведут ни к одному тесту.

**Поля:** Enforcers (`[]string`), Unresolved (`[]string`)

<a id="rule-R-land-gate-tier-selector-fails-closed"></a>

### Целевому выбору тестов доверяют, только когда цель называет свои проверки и каждая из них ведёт к тесту

**Объект и операция:** `Selection.IsConfident`

| Случай | Enforcers | Unresolved | Результат |
|---|---|---|---|
| selection-resolved | [TestShip] | [] | да |
| selection-no-enforcers | [] | [] | нет |
| selection-one-unresolved | [TestShip, check_gone] | [check_gone] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-land-gate-tier-selector-fails-closed`

**Зачем:** A selector that guesses would silently skip verification, so any uncertainty must fall back to the full suite. This covers only what the selector itself decides: it has no special treatment for rejections or new nodes, so a rejection of an existing target resolves through that target's enforced_by.

**Код:** [`Selection.IsConfident`](../../../../../../../internal/rules/selection.go) · **Доказано:** [`TestSelectionIsConfident`](../../../../../../../internal/rules/selection_test.go), `TestSelectTier1_FailClosed_TargetNotFound`, `TestSelectTier1_FailClosed_EmptyEnforcedBy`, `TestSelectTier1_FailClosed_ConflictTarget`, `TestSelectTier1_FailClosed_PythonTestPathUnresolved`, `TestSelectTier1_FailClosed_BareTestFuncUnresolved`, `TestSelectTier1_FailClosed_PartiallyUnresolved`, `TestSelectTier1_FailClosed_CheckWithNoTestCoverage` · **Опирается на:** [`R-land-gate-tier-selector`](#rule-R-land-gate-tier-selector)

## Требования

<a id="rule-R-land-is-transactional"></a>

### `R-land-is-transactional`

hotam land оставляет graph.json домена и созданные документы согласованными, даже если более поздний шаг (пересоздание документов или проверка нарушений после него) сорвался, когда новый graph.json уже записан: сбой возвращает состояние до land, а не оставляет граф и документы разошедшимися.

**Если при land сорвалось пересоздание документов, граф и документы остаются прежними**

- Дано: небольшой домен, документы которого соответствуют графу
- Дано: верное предложение, которое добавляет одно новое требование
- Дано: обстановка, в которой пересоздание документов обязательно сорвётся
- Когда предложение проводят через land
- Тогда предложение применено, но последующее пересоздание документов срывается — **выполнено**
- Тогда команда сообщает, что всё откатила — **выполнено**
- Тогда граф побайтно такой же, как был — **выполнено**
- Тогда нового требования в графе нет — **выполнено**
- Тогда замок целостности графа тоже восстановлен — **выполнено**
- Тогда документы в точности прежние — **выполнено**
- Когда затем документы пересоздают уже без сбоя
- Тогда список требований такой же, как до неудачного land — **выполнено**

**Зачем:** If apply writes a new graph.json and a later step fails, the new graph sits next to stale docs, the very drift that land exists to prevent. The rollback restores the saved bytes instead of rendering again, so it also works when the code can no longer render the previous state.

**Код:** [`landProposalValue`](../../../../../../../cmd/hotam/land.go), [`writeSnapshot.restore`](../../../../../../../cmd/hotam/write_tx.go) · **Доказано:** [`TestCmdLand_GenSpecFailure_RollsBackGraphJSON`](../../../../../../../cmd/hotam/land_test.go), `TestCmdLand_GenSpecFailure_RollsBackGraphJSON`, `TestRollbackLand_RestoresFilesAndRegeneratesDocs`, `TestCmdLand_SuccessPathDoesNotRollBack` · **Опирается на:** [`R-active-loop-apply-tool`](#rule-R-active-loop-apply-tool)

<a id="rule-R-sync-writes-what-was-shown"></a>

### `R-sync-writes-what-was-shown`

`hotam sync-domain` и `hotam sync-self` переносят требования из кода в граф в два шага: первый показывает изменение и его хэш и ничего не записывает, второй записывает, только если ему дали хэш изменения в его нынешнем виде.

**Обе команды синхронизации сначала показывают изменение и записывают только показанное**

- Дано: домен потребителя и собственный домен движка; в коде каждого есть требование, которого ещё нет в графе
- Когда синхронизацию каждого запускают без подтверждения
- Тогда новое требование показано — **выполнено**
- Тогда граф не тронут — **выполнено**
- Когда после этого код меняется, а подтверждают изменение, показанное раньше
- Тогда запись отвергнута — **выполнено**
- Тогда граф по-прежнему не тронут — **выполнено**
- Когда изменение показывают снова и подтверждают именно его
- Тогда требование есть в графе, с изменённым обоснованием — **выполнено**
- Тогда его история называет команду, которая его создала — **выполнено**
- Когда ничего не меняется, и синхронизацию запускают ещё раз
- Тогда записывать нечего — **выполнено**

**Зачем:** The person who approves a change must have seen that very change: code edited between the look and the approval would otherwise land unseen.

**Код:** [`computeSyncDiffHash`](../../../../../../../cmd/hotam/sync_common.go), [`syncDomain`](../../../../../../../cmd/hotam/sync_domain.go), [`syncSelf`](../../../../../../../cmd/hotam/sync_self.go) · **Доказано:** [`TestSync_WritesOnlyWhatWasShown`](../../../../../../../cmd/hotam/sync_both_ways_test.go) · **Опирается на:** [`R-ai-presents-not-decides`](decision.md#rule-R-ai-presents-not-decides)

<a id="rule-R-t1-selector-as-land-default"></a>

### `R-t1-selector-as-land-default`

hotam land по умолчанию вызывает internal/gate.SelectTier1 для своего якоря и запускает только найденный набор проверок T1, а при любом сомнении в выборе — полный набор (по правилу R-land-gate-tier-selector-fails-closed); он не полагается на одни all-violations. Так каждое применение оплачивает лишь ту проверку, которой требует его собственный enforced_by.

_Ещё не принято: DRAFT._

**Зачем:** Most proposals touch one node whose enforced_by already names its enforcers, so paying for the full suite on each apply is avoidable. Open questions for the resolver: whether the 'full suite' fallback means go test ./... or only all-violations, and whether a per-land go test subprocess is really faster than the current path (needs benchmarking). Not implemented; land runs apply, gen-spec and all-violations without the selector.

**Пока не доказано**

<a id="rule-R-upgrade-keeps-authored-code"></a>

### `R-upgrade-keeps-authored-code`

`hotam upgrade` заменяет в проекте копии файлов движка — рекордер, зеркало онтологии и registrydump с пометкой движка — текущими, в том числе исправленные вручную. Остальные Go-файлы в spec/ он сохраняет, как и registrydump без пометки, который называет. Повторное обновление с тем же движком и кодом ничего не меняет.

**Обновление заменяет в проекте копии файлов движка и не трогает файлы автора**

- Дано: проект, где копии рекордера и онтологии исправлены вручную
- Дано: модель, написанная автором, и registrydump, из которого автор убрал пометку движка
- Дано: второй проект, где изменённый registrydump сохранил пометку
- Когда оба проекта обновляют
- Тогда обе копии стали текущими файлами движка, без исправлений — **выполнено**
- Тогда модель и registrydump остались прежними — **выполнено**
- Тогда сохранённый registrydump назван — **выполнено**
- Тогда registrydump с пометкой стал текущим файлом движка — **выполнено**
- Когда первый проект обновляют ещё раз
- Тогда ничего не меняется — **выполнено**

**Зачем:** A project follows the engine only if upgrading is safe to repeat and never touches the author's own model. The copies are marked do-not-edit and must equal the engine's, so an edit there is not kept; removing the banner from registrydump is how an author takes that file over.

**Код:** [`runUpgradeSteps`](../../../../../../../cmd/hotam/upgrade.go) · **Доказано:** [`TestUpgrade_RefreshesEngineCopiesAndKeepsAuthoredCode`](../../../../../../../cmd/hotam/upgrade_test.go)

<a id="rule-R-write-carries-debt-it-did-not-introduce"></a>

### `R-write-carries-debt-it-did-not-introduce`

hotam land, hotam sync-domain и hotam sync-self откатывают запись только тогда, когда в пересозданном домене появилось нарушение, которого до записи граф не показывал. Прежнее нарушение переносится и перечисляется в выводе. Поэтому запись не обязана сначала закрыть посторонний долг и никогда его не увеличивает.

**Запись не отвергают из-за долга, который уже был в домене**

- Дано: домен с одним открытым нарушением: пункт источника, который пока не раскрывает ни одно правило
- Когда через land проводят предложение, которое с ним не связано
- Тогда прежнее нарушение перечислено как перенесённое — **выполнено**
- Тогда предложение остаётся в графе — **выполнено**

**Зачем:** Refusing any violation after a write rolls back valid work because of unrelated debt, for example linking atoms for some clauses while another clause is still open. So the result is compared with the pre-write baseline by check, node and message: a new breakage under an old key counts as new, a partly repaired list does not. Stale generated files still fail the write.

**Код:** [`splitCarried`](../../../../../../../cmd/hotam/carried_violations.go) · **Доказано:** [`TestSplitCarried`](../../../../../../../cmd/hotam/carried_violations_test.go), [`TestCmdLand_CarriesDebtItDidNotIntroduce`](../../../../../../../cmd/hotam/carried_violations_test.go) · **Опирается на:** [`R-land-is-transactional`](#rule-R-land-is-transactional)

<a id="rule-R-write-needs-a-verdict"></a>

### `R-write-needs-a-verdict`

hotam apply-proposal, hotam land, hotam sync-domain и hotam sync-self сохраняют изменение графа, только если проверки дали заключение и до него, и после. Проверки без заключения никогда не считаются старым долгом.

**Проверки без заключения останавливают запись, прежнее нарушение — нет**

- Дано: проверки, которые не дали заключения о графе: код продолжал меняться или его не удалось прочитать
- Когда запись спрашивает, что граф показывал до неё
- Тогда сравнивать не с чем, и запись отклоняется — **выполнено**
- Когда проверки дают заключение и находят нарушение, которое остаётся и после записи
- Тогда это старый долг, и запись он не останавливает — **выполнено**

**Зачем:** A write is judged by the difference between two lists of violations. Checks that reached no verdict give the same one line before and after, the difference is empty, and an unchecked graph would be written as a sound one. One test that writes into its own module is enough for that.

**Код:** [`NewBaseline`](../../../../../../../internal/invariants/baseline.go) · **Доказано:** [`TestNoVerdictIsNotOldDebt`](../../../../../../../internal/invariants/baseline_test.go), `TestProposalWithoutAVerdictIsNotWritten`, `TestProposalOverUnreadableCodeIsNotWritten`, `TestSyncWithoutAVerdictIsRefused`, `TestSyncWithoutAVerdictAfterwardsIsRolledBack`, `TestLandWithoutAVerdictAfterwardsIsRolledBack` · **Опирается на:** [`R-land-is-transactional`](#rule-R-land-is-transactional)

<a id="rule-R-active-loop-protocol"></a>

### `R-active-loop-protocol`

В `internal/proposal` есть набор структур Proposed* (ProposedRequirement, ProposedConflictTransition, ProposedRejection, ProposedConflict, ProposedAssumptionTransition и другие) — типизированный протокол изменений, которые оператор предлагает, а resolver одобряет. Они разбираются строго: json-теги snake_case, неизвестные поля отвергаются.

**Зачем:** `internal/proposal/types.go` defines the Proposed* structs (12 kinds today: Requirement, ConflictTransition, Rejection, Conflict, OperatorBudget, Axis, Stakeholder, Assumption, AssumptionTransition, ConflictMemberUpdate, EntityType, ReviewMark). Each struct carries its own validate() (validate.go) and mutate() (mutate.go) that apply it to the graph; the original three-kind protocol grew as the graph gained first-class types.

**Доказано:** `TestParseProposal_UnknownFieldRejected`, `TestParseProposal_CamelCaseOldFormatRejected`

<a id="rule-R-active-loop-apply-tool"></a>

### `R-active-loop-apply-tool`

`hotam apply-proposal` применяет одобренное JSON-предложение Proposed* к graph.json домена через internal/proposal.Apply.

**Одобренные предложения попадают в граф через команду, а не вручную**

- Дано: два одобренных предложения, каждое добавляет одно требование
- Когда их вместе применяют к домену
- Тогда оба требования есть в графе — **выполнено**
- Тогда документы не пересозданы: это делает land — **выполнено**

**Зачем:** An approved change reaches the graph only if a tool applies it: graph.json is plain data, so applying a proposal is a mechanical JSON write, never a hand-edit.

**Код:** [`cmdApplyProposal`](../../../../../../../cmd/hotam/apply_proposal.go) · **Доказано:** [`TestCmdApplyProposal_Batch`](../../../../../../../cmd/hotam/batch_test.go), `TestApply_Requirement_UpdateAppendsHistory`, `TestCmdApplyProposal_Batch`

<a id="rule-R-active-loop-playbook-doc"></a>

### `R-active-loop-playbook-doc`

В docs/playbooks/ есть хотя бы одна инструкция для отдельной полосы приоритета, где описана роль агента в этой полосе.

**Зачем:** A written playbook lets any operator work a priority band the same way instead of inventing the steps each time. The first one is docs/playbooks/P4-OPEN-ITEM.md.

**Доказано:** `TestActiveLoopPlaybook_AtLeastOneBandPlaybook`

<a id="rule-R-verify-closure-per-action"></a>

### `R-verify-closure-per-action`

Когда применённое предложение устраняет найденное диагностикой состояние, новая диагностика того же графа больше о нём не сообщает.

**Действие исчезает из списка, когда решение его закрывает**

- Дано: граф с конфликтом, который признан и всё ещё ждёт решения
- Когда спрашивают о следующих действиях
- Тогда среди них есть ждущий конфликт — **выполнено**
- Когда применяют решение, подписанное человеком, и снова спрашивают о действиях
- Тогда этого конфликта среди них больше нет — **выполнено**

**Зачем:** Without per-action closure an apply can land green while the same diagnosis comes back, and the loop spins without advancing. No command compares the diagnosis before and after a write: the operator re-runs `hotam what-now`, and the test proves only that this re-run is meaningful.

**Код:** [`DiagnoseSignals`](../../../../../../../internal/diagnose/signal.go) · **Доказано:** [`TestApply_ThenDiagnose_ClosesTriggeringAction`](../../../../../../../internal/proposal/closure_test.go), `TestApply_ThenDiagnose_ClosesTriggeringAction`

<a id="rule-R-no-hand-edit-graph"></a>

### `R-no-hand-edit-graph`

graph.json домена меняют только команды записи движка; изменение в обход них обнаруживается, как только graph.lock или реестр требований на Go перестаёт с ним совпадать.

**graph.json меняется только через proposal.Apply, который пишет граф и замок вместе, а несовпадение с замком находит VerifyLock**

- Дано: у каждого настоящего домена рядом с graph.json лежит закрепляющий его graph.lock (domain_count=2)
- Когда VerifyLock сверяет graph.lock каждого настоящего домена с его graph.json
- Тогда каждый замок закрепляет текущий graph.json: правок в обход apply-proposal и land нет — **выполнено**
- Дано: наименьший верный граф, записанный во временный каталог разрешённым способом, пока без замка
- Когда proposal.Apply проводит в этот граф предложение нового требования
- Тогда VerifyLock подтверждает, что новый graph.lock соответствует новому graph.json — **выполнено**
- Тогда применённое предложение действительно есть в графе на диске — **выполнено**
- Значение (applied_requirement=4 requirements after apply)

**Зачем:** Graphs change only through `hotam apply-proposal`, `land` and the sync commands; direct edits are forbidden outside bootstrap. The checks cannot see an edit that also rewrites the lock, so the rule itself rests on discipline there.

**Код:** [`Apply`](../../../../../../../internal/proposal/apply.go) · **Доказано:** [`TestNoHandEditGraph_RealDomainLocksPinCurrentGraph`](../../../../../../../internal/loader/lock_real_domains_test.go), `TestNoHandEditGraph_RealDomainLocksPinCurrentGraph`, `check_graph_lock_pins_graph_json`, `check_self_requirements_match_registry`, `check_domain_requirements_match_registry`

<a id="rule-R-proposed-conflict-kind-exists"></a>

### `R-proposed-conflict-kind-exists`

В протоколе предложений есть вид ProposedConflict (kind='Conflict'): через `hotam apply-proposal` он создаёт в графе активного домена новый узел Conflict.

**Зачем:** Without a creation proposal the loop could move conflicts but never materialize one. The id is computed from axis and context, the axis must already exist, at least two members are needed, and the resolver must own none of them.

**Доказано:** `TestApply_Conflict_Create`

<a id="rule-R-presented-pending-decision-type"></a>

### `R-presented-pending-decision-type`

Каждый файл предложения в репозитории лежит в proposals/ или в domains/\<name>/proposals/.

**Зачем:** Resolver verdict 2026-07-02: proposals are tracked in a separate folder. A folder per wave or task, the absence of a pending/applied split and of a graph node for a pending proposal are design choices that the location check does not prove.

**Доказано:** `TestProposalFilesLiveUnderProposals`

<a id="rule-R-land-gate-tier-selector"></a>

### `R-land-gate-tier-selector`

hotam gate (internal/gate.SelectTier1) для заданного якоря выбирает набор T1 — целевые проверки из enforced_by этой цели (объединение найденных имён check_* и Test*) — и не требует для этого полного набора тестов.

**Зачем:** Resolving a target's enforcers lets a change be verified by the tests that guard it rather than the whole suite. This covers only the standalone `hotam gate <anchor>` command: hotam land does not call the selector (see R-t1-selector-as-land-default).

**Доказано:** `TestSelectTier1_CheckNameResolves`, `TestSelectTier1_TestFuncNameResolves`, `TestSelectTier1_MultipleChecksUnion` · **Опирается на:** [`R-verify-closure-per-action`](#rule-R-verify-closure-per-action)

<a id="rule-R-tiered-gate-not-a-commit-gate"></a>

### `R-tiered-gate-not-a-commit-gate`

Полный набор go test ./... остаётся обязательной проверкой перед вливанием изменения, и CI запускает его для pull request; полный локальный прогон не требуется. Уровень T1 с целевыми проверками (hotam gate / internal/gate.SelectTier1) — самостоятельный вспомогательный инструмент выбора и никогда не заменяет полный прогон в CI.

**Зачем:** A targeted pass on one proposal does not prove it did not break something an earlier proposal touched, so the whole suite must pass before merge. When each tier is run is human procedure that no check can verify. One CI run on the pull request is enough because the owner keeps builds and tests off the working machine (decided 2026-12-25).

**Судит человек** · **Опирается на:** [`R-verify-closure-per-action`](#rule-R-verify-closure-per-action)

<a id="rule-R-land-tier-trace"></a>

### `R-land-tier-trace`

Каждое применённое предложение, дошедшее до шага проверки LAND, дописывает в журнал land уровень проверки (T1 — целевая, T2 — полный набор), выбранные тесты (или слово 'full') и итог проверки и закрытия; запись делается ПОСЛЕ проверки, поэтому она говорит о том, что действительно выполнялось.

**Зачем:** Recording the tier after verification answers later what was actually verified, not what was planned. Not implemented: no command writes a land-log.

**Пока не доказано, ждёт:** blocked on the .runtime/land-log.jsonl writer (absent) + the gate_status tool (Planned) · **Опирается на:** [`R-land-gate-tier-selector`](#rule-R-land-gate-tier-selector)

<a id="rule-R-commit-boundary-checkable"></a>

### `R-commit-boundary-checkable`

Команда состояния проверок отвечает по журналу land, прошла ли полная проверка T2 не раньше последней записи, проверенной только по T1: код выхода 0 — граница соблюдена, 1 — не соблюдена, с перечнем целей T1 без полной проверки. Это проверяемая ЧАСТЬ требования R-tiered-gate-not-a-commit-gate: команда не проверяет, что её запустили, не замечает предстоящий коммит и не заменяет дисциплину, которую R-tiered-gate-not-a-commit-gate возлагает на человека.

**Зачем:** No check can force a human to run the full suite before committing, but whether a covering full run was logged can be answered after the fact. It is a separate atom so that R-tiered-gate-not-a-commit-gate is not claimed as machine-verified. Not implemented: the gate-status command and the land-log do not exist.

**Пока не доказано, ждёт:** blocked on the gate_status tool (Planned) + the land-log it reads (absent) · **Опирается на:** [`R-tiered-gate-not-a-commit-gate`](#rule-R-tiered-gate-not-a-commit-gate), [`R-land-tier-trace`](#rule-R-land-tier-trace)

<a id="rule-R-land-tier-trace-skips-dry-run"></a>

### `R-land-tier-trace-skips-dry-run`

Пробный запуск предложения никогда не пишет в журнал land.

**Зачем:** A dry run never reaches verification, so a log entry would falsely claim that a tier ran. Not implemented: no command writes a land-log.

**Пока не доказано, ждёт:** blocked on the .runtime/land-log.jsonl writer (absent) · **Опирается на:** [`R-land-tier-trace`](#rule-R-land-tier-trace)

<a id="rule-R-land-tier-trace-best-effort"></a>

### `R-land-tier-trace-best-effort`

Испорченный или недоступный для записи журнал land никогда не срывает применение, у которого всё остальное успешно: запись делается по возможности и только предупреждает.

**Зачем:** The trace is diagnostic, so a filesystem problem while writing it must never turn a successful apply into a failure. Not implemented: no command writes a land-log.

**Пока не доказано, ждёт:** blocked on the .runtime/land-log.jsonl writer (absent) · **Опирается на:** [`R-land-tier-trace`](#rule-R-land-tier-trace)

<a id="rule-R-proposed-stakeholder-kind-exists"></a>

### `R-proposed-stakeholder-kind-exists`

В протоколе предложений есть вид ProposedStakeholder (Kind="Stakeholder"): он создаёт в графе активного домена новую заинтересованную сторону, добавляя её в g.Stakeholders, и отвергает повторный id.

**Зачем:** A resolver must own no member of a conflict, so a new domain needs at least two stakeholders before any tension can be held; without this proposal a newcomer is stuck, since the graph is writable only through proposals.

**Доказано:** `TestApply_Stakeholder`
