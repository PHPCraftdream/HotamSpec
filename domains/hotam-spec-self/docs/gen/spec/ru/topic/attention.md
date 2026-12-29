<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Что требует внимания

[Содержание](../../../SPEC.ru.md)

## Review

Review — что календарь говорит об одном требовании сегодня.

**Поля:** Enforcement (`string`), BlockedOn (`string`), LastReviewedAt (`string`), ReviewAfter (`string`), Today (`string`), SkipsGuarded (`bool`)

<a id="rule-R-review-calendar-skips-guarded"></a>

### Домен, который пропускает охраняемые просмотры, не спрашивает даты у требования, которое доказано или ждёт недостающей возможности

**Объект и операция:** `Review.IsGuarded`

| Случай | Enforcement | BlockedOn | LastReviewedAt | ReviewAfter | Today | SkipsGuarded | Результат |
|---|---|---|---|---|---|---|---|
| calendar-guarded-proven | ENFORCED | "" | "" | "" | 2026-07-12 | да | да |
| calendar-guarded-blocked | "" | a tool nobody built | "" | "" | 2026-07-12 | да | да |
| calendar-guarded-nothing-reopens | PROSE | "" | "" | "" | 2026-07-12 | да | нет |
| calendar-guarded-without-opt-in | ENFORCED | "" | "" | "" | 2026-07-12 | нет | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-review-calendar-skips-guarded`

**Зачем:** When hundreds of review dates fall due at once, re-reading them all turns into ritual, and a date rolled forward unread is a false attestation. A proven requirement is reopened by its failing enforcer and a feature-blocked one by the arrival of its blocker, so the calendar is needed only for judgment no check can watch. It is opt-in because a consumer may put a real external deadline into review_after of a proven requirement and must not lose it; without the declaration every review date counts.

**Код:** [`Review.IsGuarded`](../../../../../../../internal/freshness/review.go) · **Доказано:** [`TestAtomReviewGuarded`](../../../../../../../internal/freshness/atoms_test.go), `TestClassifyGraph_ReviewSkipsGuarded` · **Опирается на:** [`R-requirement-freshness-fields`](requirement.md#rule-R-requirement-freshness-fields)

<a id="rule-R-review-is-never-reviewed"></a>

### Требование без прошлого просмотра и без следующей даты не просматривали никогда

**Объект и операция:** `Review.IsNeverReviewed`

| Случай | Enforcement | BlockedOn | LastReviewedAt | ReviewAfter | Today | SkipsGuarded | Результат |
|---|---|---|---|---|---|---|---|
| calendar-never-reviewed | "" | "" | "" | "" | 2026-07-12 | нет | да |
| calendar-never-has-next-date | "" | "" | "" | 2026-07-12 | 2026-07-12 | нет | нет |
| calendar-never-has-past-review | "" | "" | 2026-01-01 | "" | 2026-07-12 | нет | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-review-is-never-reviewed`

**Зачем:** A requirement with no dates can never become overdue. Without its own state it would look fresh forever.

**Код:** [`Review.IsNeverReviewed`](../../../../../../../internal/freshness/review.go) · **Доказано:** [`TestAtomReviewNeverReviewed`](../../../../../../../internal/freshness/atoms_test.go), `TestClassify_TableDriven`

<a id="rule-R-review-is-overdue"></a>

### Просмотр просрочен со дня после его даты

**Объект и операция:** `Review.IsOverdue`

| Случай | Enforcement | BlockedOn | LastReviewedAt | ReviewAfter | Today | SkipsGuarded | Результат |
|---|---|---|---|---|---|---|---|
| calendar-overdue-day-after | "" | "" | "" | 2026-07-11 | 2026-07-12 | нет | да |
| calendar-overdue-on-date | "" | "" | "" | 2026-07-12 | 2026-07-12 | нет | нет |
| calendar-overdue-no-date | "" | "" | "" | "" | 2026-07-12 | нет | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-review-is-overdue`

**Зачем:** A review date is a promise to look again. Without this a missed date would pass unnoticed; the date itself still counts as on time.

**Код:** [`Review.IsOverdue`](../../../../../../../internal/freshness/review.go) · **Доказано:** [`TestAtomReviewOverdue`](../../../../../../../internal/freshness/atoms_test.go), `TestClassify_TableDriven`, `TestOverdueDays`

<a id="rule-R-review-due-soon-window"></a>

### Просмотр считается скорым, когда до его даты осталось меньше стольких дней — 30.

**Объект и операция:** `Review.DueSoonWindow`

| Результат |
|---|
| 30 |

**Исполненные проверки:** успешно 1; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-review-due-soon-window`

**Зачем:** A review needs notice before its date. The window sets how early the reader is warned.

**Код:** [`Review.DueSoonWindow`](../../../../../../../internal/freshness/review.go) · **Доказано:** [`TestAtomReviewDueSoonWindow`](../../../../../../../internal/freshness/atoms_test.go), `TestClassify_TableDriven`

<a id="rule-R-review-is-due-soon"></a>

### Просмотр считается скорым в день его даты и пока до неё остаётся меньше дней, чем в окне

**Объект и операция:** `Review.IsDueSoon`

| Случай | Enforcement | BlockedOn | LastReviewedAt | ReviewAfter | Today | SkipsGuarded | Результат |
|---|---|---|---|---|---|---|---|
| calendar-due-soon-on-date | "" | "" | "" | 2026-07-12 | 2026-07-12 | нет | да |
| calendar-due-soon-last-day | "" | "" | "" | 2026-08-10 | 2026-07-12 | нет | да |
| calendar-due-soon-first-day-outside | "" | "" | "" | 2026-08-11 | 2026-07-12 | нет | нет |
| calendar-due-soon-already-overdue | "" | "" | "" | 2026-07-11 | 2026-07-12 | нет | нет |
| calendar-due-soon-no-date | "" | "" | "" | "" | 2026-07-12 | нет | нет |

**Исполненные проверки:** успешно 5; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-review-is-due-soon`

**Зачем:** Warning ahead lets a review happen before it is late. Without it a date would show up only after it was missed.

**Код:** [`Review.IsDueSoon`](../../../../../../../internal/freshness/review.go) · **Доказано:** [`TestAtomReviewDueSoon`](../../../../../../../internal/freshness/atoms_test.go), `TestClassify_TableDriven`

## Attestation

Attestation — свидетельства одного просмотра.

**Поля:** Evidence (`[]string`)

<a id="rule-R-review-mark-carries-evidence"></a>

### Отметка о просмотре несёт хотя бы одно непустое свидетельство

**Объект и операция:** `Attestation.IsGiven`

| Случай | Вход | Результат |
|---|---|---|
| review-evidence | Evidence: [ , re-read with the owner, docs/review.md] | да |
| review-blank-evidence | Evidence: [ ] | нет |
| review-no-evidence | Evidence: [] | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-review-mark-carries-evidence`

**Зачем:** Without evidence a review mark is indistinguishable from an administrative date backfill. The gate proves only that a non-blank evidence string exists, not that the review was truthful; substance is judged by the resolver (R-review-mark-requires-substantive-review). It constrains proposals only: existing nodes with empty evidence remain valid.

**Код:** [`Attestation.IsGiven`](../../../../../../../internal/rules/requirement.go) · **Доказано:** [`TestAttestationIsGiven`](../../../../../../../internal/rules/requirement_test.go), `TestApply_ReviewMark_WithoutEvidenceFails`, `TestApply_ReviewMark_WhitespaceEvidenceFails` · **Опирается на:** [`R-review-mark-requires-substantive-review`](#rule-R-review-mark-requires-substantive-review)

## DraftBacklog

DraftBacklog — черновики графа рядом с его утверждёнными требованиями.

**Поля:** Drafts (`int`), Settled (`int`)

<a id="rule-R-draft-backlog-is-overhung"></a>

### Когда хоть что-то утверждено, черновики числом от половины утверждённых требований — навес, который надо разобрать

**Объект и операция:** `DraftBacklog.IsOverhung`

| Случай | Drafts | Settled | Результат |
|---|---|---|---|
| backlog-half | 5 | 10 | да |
| backlog-under-half | 4 | 10 | нет |
| backlog-under-half-of-odd | 2 | 5 | нет |
| backlog-nothing-settled | 3 | 0 | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-draft-backlog-is-overhung`

**Зачем:** Drafts piling up mean decisions are not being taken. Without the signal they would accumulate unnoticed beside the settled requirements.

**Код:** [`DraftBacklog.IsOverhung`](../../../../../../../internal/rules/signal.go) · **Доказано:** [`TestDraftBacklogIsOverhung`](../../../../../../../internal/rules/signal_test.go), `TestReflectDraftOverhang_Fires`, `TestReflectDraftOverhang_HalfBoundary`

## CloseableDebt

CloseableDebt — число утверждённых требований, которые тест мог бы доказать сегодня, но ни один не доказывает.

**Поля:** Count (`int`)

<a id="rule-R-closeable-debt-tolerated"></a>

### Сколько недоказанных требований, которые тест мог бы закрыть сегодня, терпят, прежде чем сообщить о долге — 5.

**Объект и операция:** `CloseableDebt.Tolerated`

| Результат |
|---|
| 5 |

**Исполненные проверки:** успешно 1; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-closeable-debt-tolerated`

**Зачем:** The limit separates a few unproven requirements from a pile. Without it the debt would either always be raised or never.

**Код:** [`CloseableDebt.Tolerated`](../../../../../../../internal/rules/signal.go) · **Доказано:** [`TestCloseableDebtTolerated`](../../../../../../../internal/rules/signal_test.go), `TestReflectUnenforcedSettled_CloseableNowCounts`

<a id="rule-R-closeable-debt-is-piled-up"></a>

### О долге, который можно закрыть сегодня, сообщается, когда он перерастает терпимый

**Объект и операция:** `CloseableDebt.IsPiledUp`

| Случай | Count | Результат |
|---|---|---|
| debt-past-tolerance | 6 | да |
| debt-tolerated | 5 | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-closeable-debt-is-piled-up`

**Зачем:** Settled requirements that a test could prove today and none does should not grow unnoticed. A small number is tolerated so the reader is not interrupted for every one.

**Код:** [`CloseableDebt.IsPiledUp`](../../../../../../../internal/rules/signal.go) · **Доказано:** [`TestCloseableDebtIsPiledUp`](../../../../../../../internal/rules/signal_test.go), `TestReflectUnenforcedSettled_CloseableNowCounts`

## Требования

<a id="rule-R-agent-never-lost"></a>

### `R-agent-never-lost`

`hotam what-now` всегда отвечает следующим действием или спокойным «граф чист», когда делать нечего.

**На вопрос «что делать дальше» всегда есть ответ**

- Когда его задают домену, в котором ничего нет
- Тогда ответ none — graph clean — **выполнено**
- Когда его задают домену, где конфликт ждёт решения
- Тогда ответ называет действие — **выполнено**

**Зачем:** The centerpiece: being lost should be as impossible as drift. `hotam what-now` derives the next action from the graph, so an agent does not have to guess; the tests show it on the self domain and on an empty graph, not on every possible state.

**Код:** [`TopAction`](../../../../../../../internal/diagnose/signal.go) · **Доказано:** [`TestWhatNow_AnswersWithOrWithoutWork`](../../../../../../../internal/proposal/closure_test.go), `TestTopAction_RealGraph`, `TestEmptyContentCalmBanner`

<a id="rule-R-review-mark-requires-substantive-review"></a>

### `R-review-mark-requires-substantive-review`

last_reviewed_at утверждённого требования обновляется только после того, как его claim, why, evidence и source_refs действительно прочитаны и сверены с текущим кодом и графом. Массовая простановка дат без такой сверки — не просмотр и last_reviewed_at не меняет.

**Зачем:** A date set without reading the content makes hotam due report stale requirements as fresh, which defeats the purpose of a freshness field. No check can verify that text was actually read and understood, so the resolver upholds this by reviewing what the evidence says.

**Судит человек**

<a id="rule-R-status-single-command-summary"></a>

### `R-status-single-command-summary`

`hotam status` одной сводкой сообщает то же верхнее действие, долг, свежесть, число нарушений и узлов, что вычисляют what-now, due и all-violations; с --json — плоскими полями с явными именами.

**Зачем:** Running `what-now`, `due` and `all-violations` separately costs three graph loads and a manual merge. `status` composes the same functions, so it introduces no second definition of debt, overdue or violation. It is advisory and always exits 0; `all-violations` stays the gate.

**Код:** [`buildStatusReport`](../../../../../../../cmd/hotam/status.go) · **Доказано:** [`TestBuildStatusReport_MatchesWhatNowDueAllViolations`](../../../../../../../cmd/hotam/status_test.go), [`TestStatusReport_JSONRoundTrips`](../../../../../../../cmd/hotam/status_test.go) · **Опирается на:** [`R-three-cipher-pulse-structurally-injected`](crystal.md#rule-R-three-cipher-pulse-structurally-injected)

<a id="rule-R-empty-content-calm-banner"></a>

### `R-empty-content-calm-banner`

Пока в активном домене нет содержания (граф пуст), `hotam what-now` показывает спокойное «содержания пока нет», а не ошибку.

**Зачем:** An error on missing content scares off new adopters who have not filled in their domain yet. This holds for an empty graph.json; a missing graph.json still makes what-now return a read error, which is a known gap.

**Доказано:** `TestEmptyContentCalmBanner`

<a id="rule-R-reflection-predicates-first-class"></a>

### `R-reflection-predicates-first-class`

Условия самодиагностики оператора — именованные функции-предикаты, которые смотрят только на граф; diagnose.AllFindings собирает их в одном постоянном порядке.

**Зачем:** The substrate owns the diagnosis vocabulary and the tool only renders it, the same pattern as invariants; a fixed order keeps output stable. That no command inlines a predicate of its own is left to review.

**Доказано:** `TestAllFindings_OrderFollowsRegistry` · **Опирается на:** [`R-agent-never-lost`](#rule-R-agent-never-lost)

<a id="rule-R-attention-registry"></a>

### `R-attention-registry`

Есть реестр источников внимания, не зависящий от платформы агента: его collect() запускает каждый зарегистрированный источник и возвращает типизированные записи AttentionSignal, а диагностика по графу одинакова от запуска к запуску.

**Зачем:** Resolver verdict 2026-07-03: "pay attention here" signals were scattered, with no single agent-agnostic place any agent could call. The graph diagnosis must be deterministic because it feeds the byte-stable substrate. The registry is not built yet.

**Пока не доказано, ждёт:** blocked on the internal/attention package (absent) + the attention tool (Planned in internal/methodology/planned_tools.go)

<a id="rule-R-attention-agent-agnostic-core"></a>

### `R-attention-agent-agnostic-core`

Ядро внимания не называет ни одной платформы агентов (Claude, Anthropic, hook, имя модели), поэтому адаптер платформы — лишь один из потребителей и никогда не владелец.

**Зачем:** Resolver verdict 2026-07-03: the solution must be universal for any agent, with the Claude-specific part as an API at the seam, so a platform adapter is a thin wrapper outside the core. The attention layer is not built yet.

**Пока не доказано, ждёт:** blocked on the internal/attention package (absent on disk) · **Опирается на:** [`R-backend-scope`](operator.md#rule-R-backend-scope)

<a id="rule-R-attention-superset-of-diagnose"></a>

### `R-attention-superset-of-diagnose`

Живой список внимания collect(g) включает всё, что даёт детерминированная диагностика графа diagnose(g), и равен ей ровно тогда, когда не подключено ни одного источника, читающего файлы во время работы.

**Зачем:** Generated files must stay byte-stable, so they use only the graph diagnosis; a live agent also wants file-system signals (pending proposals, open tickets, stale audit), which are non-deterministic. Injecting them at run time gives both. The attention layer is not built yet.

**Пока не доказано, ждёт:** blocked on the internal/attention package (absent) — the superset relationship is only testable once both sides exist · **Опирается на:** [`R-attention-registry`](#rule-R-attention-registry)
