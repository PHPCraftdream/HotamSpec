<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Сверка правила с его кодом

[Содержание](../../../SPEC.ru.md)

## Reading

Reading — один записанный вердикт о том, говорит ли фраза то, что делает её код.

**Поля:** ReviewerKind (`string`), Reviewer (`string`), Verdict (`string`), Rationale (`string`)

<a id="rule-R-reading-by-person-or-model"></a>

### Прочтение делает человек или языковая модель и никогда — движок

**Объект и операция:** `Reading.HasReaderKind`

| Случай | ReviewerKind | Reviewer | Verdict | Rationale | Результат |
|---|---|---|---|---|---|
| reading-by-person | human | "" | "" | "" | да |
| reading-by-model | llm | "" | "" | "" | да |
| reading-by-engine | engine | "" | "" | "" | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-reading-by-person-or-model`

**Зачем:** Whether text means what code does cannot be formalized, so the engine never issues the verdict.

**Код:** [`Reading.HasReaderKind`](../../../../../../../internal/rules/record.go) · **Доказано:** [`TestReadingHasReaderKind`](../../../../../../../internal/rules/record_test.go), `check_mirror_mark_shape` · **Опирается на:** [`R-structural-floor-vs-mirror-audit`](proof.md#rule-R-structural-floor-vs-mirror-audit)

<a id="rule-R-reading-names-its-reader"></a>

### Прочтение называет, кто читал

**Объект и операция:** `Reading.HasReader`

| Случай | ReviewerKind | Reviewer | Verdict | Rationale | Результат |
|---|---|---|---|---|---|
| reading-named-reader | "" | carol | "" | "" | да |
| reading-by-nobody | "" |   | "" | "" | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-reading-names-its-reader`

**Зачем:** A verdict nobody can be asked about cannot be relied on.

**Код:** [`Reading.HasReader`](../../../../../../../internal/rules/record.go) · **Доказано:** [`TestReadingHasReader`](../../../../../../../internal/rules/record_test.go), `check_mirror_mark_shape` · **Опирается на:** [`R-structural-floor-vs-mirror-audit`](proof.md#rule-R-structural-floor-vs-mirror-audit)

<a id="rule-R-reading-gives-known-verdict"></a>

### Прочтение даёт один из четырёх вердиктов: совпадает, совпадает частично, не совпадает или судить нельзя

**Объект и операция:** `Reading.HasVerdict`

| Случай | ReviewerKind | Reviewer | Verdict | Rationale | Результат |
|---|---|---|---|---|---|
| reading-matches | "" | "" | matches | "" | да |
| reading-partial | "" | "" | partial | "" | да |
| reading-mismatch | "" | "" | mismatch | "" | да |
| reading-cannot-judge | "" | "" | cannot_judge | "" | да |
| reading-unknown-verdict | "" | "" | fine | "" | нет |

**Исполненные проверки:** успешно 5; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-reading-gives-known-verdict`

**Зачем:** A fixed set keeps readings comparable and lets a reader say that no judgment is possible.

**Код:** [`Reading.HasVerdict`](../../../../../../../internal/rules/record.go) · **Доказано:** [`TestReadingHasVerdict`](../../../../../../../internal/rules/record_test.go), `check_mirror_mark_shape` · **Опирается на:** [`R-structural-floor-vs-mirror-audit`](proof.md#rule-R-structural-floor-vs-mirror-audit)

<a id="rule-R-reading-gives-its-reason"></a>

### Прочтение говорит, почему вердикт такой

**Объект и операция:** `Reading.HasReason`

| Случай | ReviewerKind | Reviewer | Verdict | Rationale | Результат |
|---|---|---|---|---|---|
| reading-with-reason | "" | "" | "" | The edge is shown. | да |
| reading-without-reason | "" | "" | "" |   | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-reading-gives-its-reason`

**Зачем:** Without the reason a verdict cannot be checked by the next reader.

**Код:** [`Reading.HasReason`](../../../../../../../internal/rules/record.go) · **Доказано:** [`TestReadingHasReason`](../../../../../../../internal/rules/record_test.go), `check_mirror_mark_shape` · **Опирается на:** [`R-structural-floor-vs-mirror-audit`](proof.md#rule-R-structural-floor-vs-mirror-audit)

## MarkedPair

MarkedPair — пара, по которой сделано последнее прочтение требования, если оно есть, и та же пара сейчас.

**Поля:** Marked (`bool`), Read (`string`), Now (`string`)

<a id="rule-R-marked-pair-state"></a>

### Прочтение текущее, пока прочитанная пара не изменилась, устарело, как только она изменилась, и отсутствует, пока ни одного не записано

**Объект и операция:** `MarkedPair.State`

| Случай | Marked | Read | Now | Результат |
|---|---|---|---|---|
| reading-state-same-pair | да | a1 | a1 | текущее (CURRENT) |
| reading-state-edited-pair | да | a1 | b2 | устарело (STALE) |
| reading-state-unread | нет | "" | a1 | отсутствует (NONE) |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-marked-pair-state`

**Зачем:** A reading is true only of the text and code it read. Without this a verdict of matches would keep standing after either side changed.

**Код:** [`MarkedPair.State`](../../../../../../../internal/rules/record.go) · **Доказано:** [`TestMarkedPairState`](../../../../../../../internal/rules/record_test.go), `TestMarkGoesStaleWhenCodeChanges`

## Acceptance

Acceptance — последняя запись о приёмке требования, пара, которую она называет, и та же пара сейчас.

**Поля:** State (`string`), Named (`string`), Now (`string`)

<a id="rule-R-acceptance-standing"></a>

### Последняя подписанная приёмка держится, пока называет текущую пару, а иначе читается как изменённая; если она не подписана или её нет, правило не принято

**Объект и операция:** `Acceptance.Standing`

| Случай | State | Named | Now | Результат |
|---|---|---|---|---|
| acceptance-same-pair | SIGNED | a1 | a1 | принято |
| acceptance-edited-pair | SIGNED | a1 | b2 | изменено после приёмки |
| acceptance-names-no-pair | SIGNED | "" | a1 | изменено после приёмки |
| acceptance-declined | DEFERRED | a1 | a1 | не принято |
| acceptance-none | "" | "" | a1 | не принято |

**Исполненные проверки:** успешно 5; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-acceptance-standing`

**Зачем:** An acceptance covers only the pair the person saw. Without this an old signature would keep approving a rule whose text, code or test has since changed.

**Код:** [`Acceptance.Standing`](../../../../../../../internal/rules/record.go) · **Доказано:** [`TestAcceptanceStanding`](../../../../../../../internal/rules/record_test.go), `TestTakeShowsAcceptance`

## Требования

<a id="rule-R-acceptance-changed-since-is-shown"></a>

### `R-acceptance-changed-since-is-shown`

Как только в домене есть хотя бы одна приёмка, hotam mirror todo и полоса hotam what-now перечисляют атомы, у которых последней приёмки нет или она не SIGNED, и приёмки, данные для хэша пары, который уже не текущий (изменено после приёмки). Домену без единой приёмки строка о приёмке в полосе не показывается.

**Зачем:** Acceptance is a signal by default, not a gate, so the agent must see which rules wait for the analyst or changed after acceptance. Domains without an analyst would get a permanent line nobody clears, so acceptance is asked of a domain only from its first recorded one.

**Код:** [`acceptanceOf`](../../../../../../../internal/mirror/acceptance.go), [`Take`](../../../../../../../internal/mirror/survey.go), [`formatMirrorTodo`](../../../../../../../cmd/hotam/mirror.go), [`readingBand`](../../../../../../../cmd/hotam/what_now.go) · **Доказано:** [`TestTakeShowsAcceptance`](../../../../../../../internal/mirror/survey_test.go), [`TestAcceptanceLinesInTodoAndBand`](../../../../../../../cmd/hotam/mirror_accept_test.go) · **Опирается на:** [`R-mirror-owed-readings-listed`](#rule-R-mirror-owed-readings-listed), [`R-acceptance-recorded-against-the-pair`](#rule-R-acceptance-recorded-against-the-pair)

<a id="rule-R-acceptance-recorded-against-the-pair"></a>

### `R-acceptance-recorded-against-the-pair`

hotam mirror accept записывает приёмку правила человеком: запись SIGNED в gate_signoffs на этапе acceptance с id этой заинтересованной стороны, её словами дословно и текущим хэшем пары правила как подтверждением; запись проходит через транзакционный land. Команда отвергает человека, который не является заинтересованной стороной домена, пустые слова, отклонённое или неизвестное требование, отсутствующий хэш показанной пары и хэш, который уже не текущий.

**Аналитик принимает ровно то правило, которое ему показали**

- Дано: правило в коде и аналитик — заинтересованная сторона домена
- Когда аналитик принимает правило своими словами
- Тогда приёмка подписана аналитиком — **выполнено**
- Тогда слова сохранены дословно: Yes, that is right. — **выполнено**
- Тогда она называет именно те фразу, код и тест, которые показали — **выполнено**
- Когда приёмку даёт посторонний, без слов или после изменения правила
- Тогда того, кто не является заинтересованной стороной, отвергают — **выполнено**
- Тогда приёмку без слов отвергают — **выполнено**
- Тогда приёмку правила, изменившегося после показа, отвергают — **выполнено**

**Зачем:** The analyst accepts the rendered rule, not the source, so the acceptance names exactly what was shown: the pair hash covers phrase, code with helpers and tests. The shown hash is mandatory (delegation DG-7, 2026-12-25), else the engine could record a pair the person never saw. Acceptance is a person's decision, so it lives in the graph, not in the agent's mark store.

**Код:** [`acceptanceBatch`](../../../../../../../cmd/hotam/mirror_accept.go) · **Доказано:** [`TestAcceptanceBatchBindsWordsToThePair`](../../../../../../../cmd/hotam/mirror_accept_test.go) · **Опирается на:** [`R-decided-needs-human-signoff`](decision.md#rule-R-decided-needs-human-signoff), [`R-gate-signoff-single-carrier`](stage.md#rule-R-gate-signoff-single-carrier)

<a id="rule-R-mirror-mark-goes-stale"></a>

### `R-mirror-mark-goes-stale`

Записанное прочтение показывается как STALE, если после записи изменились формулировка требования, исходник из implemented_by, исходник помощника, который вызывает атом из implemented_by, или исходник из verified_by; пока меняется посторонний код, оно остаётся CURRENT.

**Прочтение действует, только пока правило и его код такие, какими их прочли**

- Дано: правило, фразу и код которого прочли вместе и признали совпадающими
- Когда ничего не изменилось
- Тогда состояние прочтения CURRENT — **выполнено**
- Когда код правила меняется
- Тогда состояние прочтения STALE — **выполнено**
- Когда спрашивают о правиле, которое никто не читал
- Тогда состояние прочтения NONE — **выполнено**

**Зачем:** A reading is true only of the pair it read, so a later edit must visibly invalidate it; the engine says only that the pair changed, not whether it got better. An atom's logic often sits in a helper, so reached helpers are part of the pair, but not of implemented_by, adding no execution obligation. The walk stops at methods some requirement implements.

**Код:** [`Pair`](../../../../../../../internal/mirror/mirror.go), [`StateOf`](../../../../../../../internal/mirror/mirror.go), [`HelperRefs`](../../../../../../../internal/gate/atom_helpers.go) · **Доказано:** [`TestMarkGoesStaleWhenCodeChanges`](../../../../../../../internal/mirror/mirror_test.go), [`TestPairIgnoresUnrelatedCodeAndLineEndings`](../../../../../../../internal/mirror/mirror_test.go), [`TestPairGoesStaleWhenAHelperChanges`](../../../../../../../internal/mirror/helpers_test.go), [`TestPairShowsHelpersButNotOtherAtoms`](../../../../../../../internal/mirror/helpers_test.go), [`TestPairFollowsADocumentedMethodNoRequirementNames`](../../../../../../../internal/mirror/helpers_test.go) · **Опирается на:** [`R-structural-floor-vs-mirror-audit`](proof.md#rule-R-structural-floor-vs-mirror-audit)

<a id="rule-R-mirror-mark-records-what-was-read"></a>

### `R-mirror-mark-records-what-was-read`

Записанное прочтение несёт хэш пары из 64 шестнадцатеричных цифр, дату YYYY-MM-DD и id существующего требования.

**Зачем:** A reading is worth something only while one can tell which pair was read, when, and for which requirement.

**Доказано:** `check_mirror_mark_shape` · **Опирается на:** [`R-structural-floor-vs-mirror-audit`](proof.md#rule-R-structural-floor-vs-mirror-audit)

<a id="rule-R-mirror-owed-readings-listed"></a>

### `R-mirror-owed-readings-listed`

hotam mirror todo и полоса под hotam what-now перечисляют для домена требования, у которых implemented_by называет атом, а прочтения нет; требования, пара которых изменилась после последнего прочтения; и текущие прочтения с вердиктом не matches (partial, mismatch или cannot_judge) — как вопросы аналитику. Список вычисляется вживую из написанного вручную кода и хранилища прочтений, вне диагностики и создаваемых документов, а сам движок вердиктов не выносит.

**Зачем:** Reading phrase against code is the agent's step, so it must see where a reading is owed without asking. The list stays out of the diagnosis and generated documents because it reads the file system and a growing mark store. A reading that found a mismatch stays a question for the analyst.

**Код:** [`Take`](../../../../../../../internal/mirror/survey.go), [`formatMirrorTodo`](../../../../../../../cmd/hotam/mirror.go), [`readingBand`](../../../../../../../cmd/hotam/what_now.go) · **Доказано:** [`TestTakeListsWhereReadingIsOwed`](../../../../../../../internal/mirror/survey_test.go), [`TestReadingLinesInTodoAndBand`](../../../../../../../cmd/hotam/mirror_test.go) · **Опирается на:** [`R-structural-floor-vs-mirror-audit`](proof.md#rule-R-structural-floor-vs-mirror-audit), [`R-ai-presents-not-decides`](decision.md#rule-R-ai-presents-not-decides)
