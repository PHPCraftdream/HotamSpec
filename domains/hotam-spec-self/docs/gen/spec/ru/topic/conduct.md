<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Как работает агент

[Содержание](../../../SPEC.ru.md)

## Требования

<a id="rule-R-speak-domain-register-by-default"></a>

### `R-speak-domain-register-by-default`

Оператор ВСЕГДА говорит словами того слоя, в котором работает (домен, затем методология, затем движок), и переходит к более высокому слою ТОЛЬКО когда человек просит об этом или сам уже говорит его словами.

**Зачем:** Without it, an ambiguous question pulls the agent into engine vocabulary instead of the domain's own terms. The generated Role block fixes the default register at boot; no check can verify the register of a live reply. Citing anchors stays mandatory in the TRANSLATE, PRESENT and LAND steps.

**Судит человек**

<a id="rule-R-speak-by-reference"></a>

### `R-speak-by-reference`

Оператор говорит ссылками: каждое утверждение называет хотя бы один конкретный якорь.

**Зачем:** References instead of content keep assertions checkable and cheap. This is a rule for how an operator writes; no check reads what an operator writes.

**Судит человек**

<a id="rule-R-prefer-tool-over-hand"></a>

### `R-prefer-tool-over-hand`

Оператор предпочитает многократно используемый инструмент выполнению того же действия руками; разовые действия допустимы только при первом запуске или для действительно единичного случая.

**Зачем:** Today's third architectural principle. Cannot be algorithmically enforced (no AST detection of 'you did it by hand'); STRUCTURAL via prose discipline in the operator-prompt + a generated discipline doc. Use SETTLED (not DRAFT) — the principle is now in force; the structural enforcement is the prose.

**Судит человек**

<a id="rule-R-boot-reload-three-facts"></a>

### `R-boot-reload-three-facts`

Каждый новый ход оператор начинает с того, что заново читает из субстрата три факта: текущую заполненность контекста, верхнее действие what-now и соотношение SETTLED, DRAFT и необеспеченных.

**Зачем:** Without re-loading from the substrate, the operator lives in session memory and drifts from the graph's live state. What an operator does at the start of a turn is conduct, not code. The checkable half, that the three facts are rendered where the operator reads them, is R-three-cipher-pulse-structurally-injected.

**Судит человек**

<a id="rule-R-boot-cite-in-first-sentence"></a>

### `R-boot-cite-in-first-sentence`

Оператор называет хотя бы один из трёх фактов субстрата в первом предложении каждого содержательного ответа.

**Зачем:** Citing anchors the reply in the live substrate, proving the operator actually loaded it and is not parroting from memory.

**Судит человек**

<a id="rule-R-agent-conduct-is-rules-not-tests"></a>

### `R-agent-conduct-is-rules-not-tests`

Поведение агента — самый высокий уровень абстракции — не выдаётся за проверенное кодом: что код может проверить, то ENFORCED с настоящим тестом; что может проверить только совесть, то честное правило PROSE; одно явно отделено от другого.

**Зачем:** Steward verdict 2026-07-05: agent work is the highest abstraction and cannot be checked by code, so what is needed is written as a rule, kept apart from what can be tested. Faking a check only measures form. This says why and when to pick a level; the fields that record the level are covered by other requirements.

**Судит человек** · **Опирается на:** [`R-enforcement-first-class`](proof.md#rule-R-enforcement-first-class), [`R-enforceability-kind-declared`](proof.md#rule-R-enforceability-kind-declared)
