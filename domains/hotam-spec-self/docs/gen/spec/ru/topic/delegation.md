<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Агенты и делегирование

[Содержание](../../../SPEC.ru.md)

## Требования

<a id="rule-R-delegation-conclusions-only"></a>

### `R-delegation-conclusions-only`

Когда оператор передаёт поддомен, подоператор возвращает только ВЫВОДЫ, а общие объекты объявляет явной границей; сырые подробности он не возвращает никогда.

**Зачем:** SETTLED (P8): the proposal protocol carries CONCLUSIONS (rationale + derived requirements) not raw context detail — the Proposed* types' narrow, typed API surface IS the contract (internal/proposal/types.go). The parent keeps the conclusion-as-proposal (internal/proposal Apply), not the file-dump of working context. Returning raw detail would re-import the sub-domain's whole context into the parent's budget, defeating the delegation. Implementation: internal/proposal (types.go ProposedRequirement/ProposedConflict/etc. + apply.go Apply/ApplyBatch).

**Судит человек**

<a id="rule-R-subagent-gets-its-claude-md"></a>

### `R-subagent-gets-its-claude-md`

Подоператор, которому передали работу, получает СОБСТВЕННЫЙ кристалл — CLAUDE.md, созданный из его поддомена.

**Зачем:** A delegated sub-operator must boot from its own substrate-derived CLAUDE.md, not from raw context. Not built yet: there are no sub-agents and no per-agent crystal.

**Пока не доказано, ждёт:** blocked on the create_agent tool (Planned) + per-agent crystal rendering in gen-spec

<a id="rule-R-agent-is-a-directory"></a>

### `R-agent-is-a-directory`

Агент домена — это каталог `domains/<name>/agents/<agent>/`.

**Зачем:** An agent is a folder with its own logic, not a shell invocation: the directory holds its sub-agents and bounds its private tools. No check reads agent directories, and no agent exists yet.

**Пока не доказано, ждёт:** blocked on a check of agent directories on disk; it does not exist yet

<a id="rule-R-agent-has-own-tools-dir"></a>

### `R-agent-has-own-tools-dir`

У каждого агента домена есть подкаталог `tools/` с его личными инструментами.

**Зачем:** Private tools scope what an agent can do and are not exposed to other agents. No check reads agent directories, and no agent exists yet.

**Пока не доказано, ждёт:** blocked on a check of agent directories on disk; it does not exist yet

<a id="rule-R-task-spawn-log-runtime"></a>

### `R-task-spawn-log-runtime`

Инструмент spawn_agent при каждом вызове дописывает запись в .runtime/spawn-log.jsonl: родителя, вид потомка, тему задачи и отметку времени.

**Зачем:** Every explicit spawn must leave a durable trace so that isolation discipline (R-parallel-mutating-agents-use-worktree) can be audited. A spawn here means composing a domain sub-operator through spawn_agent, not a host's own agent tool. Not implemented.

**Пока не доказано, ждёт:** blocked on the spawn_agent tool (Planned) + the .runtime/spawn-log.jsonl infrastructure (absent)

<a id="rule-R-private-tools-in-agent-folder"></a>

### `R-private-tools-in-agent-folder`

Инструменты, доступные только одному агенту, лежат в подкаталоге tools/ этого агента (domains/\<domain>/agents/\<name>/tools/).

**Зачем:** The private counterpart of the shared toolset. No agent directory exists yet, and no check reads the file system for this.

**Пока не доказано, ждёт:** blocked on a check of where agent tools live on disk; it does not exist yet

<a id="rule-R-agent-scoped-constitution"></a>

### `R-agent-scoped-constitution`

Для каждого каталога domains/\<name>/agents/\<name>/ `hotam gen-spec` пересоздаёт блок CONSTITUTION в CLAUDE.md этого агента, отобранный по его SCOPE — набору префиксов R-id.

**Зачем:** One global CLAUDE.md would load sub-agents with irrelevant requirements and dilute their focus; a constitution per scope keeps their context bounded. Not built yet: `gen-spec` writes one consolidated crystal.

**Пока не доказано, ждёт:** blocked on the create_agent tool (Planned) + the scoped-rendering path in internal/generator

<a id="rule-R-agent-declares-purpose"></a>

### `R-agent-declares-purpose`

Каждый агент в domains/\<name>/agents/\<name>/ объявляет непустой PURPOSE: одну машиночитаемую строку рядом со SCOPE о том, чем этот агент занимается.

**Зачем:** An agent without a declared purpose is invisible in the operator prompt: the agent map cannot show its responsibility. Agent scaffolding is not built yet, so no agent declares one today.

**Пока не доказано, ждёт:** blocked on the create_agent tool (Planned) — no non-director agent exists to carry a PURPOSE

<a id="rule-R-agent-is-recursive-director"></a>

### `R-agent-is-recursive-director`

Каждый агент в `domains/<name>/agents/<a>/` — директор своей области SCOPE и содержит собственный подкаталог `agents/`; рекурсия заканчивается пустым каталогом `agents/`.

**Зачем:** Nested directories encode the delegation hierarchy: each agent spawns sub-agents under itself without touching siblings or parents, and a leaf has an empty `agents/` folder rather than a missing one. No check reads agent directories, and no agent exists yet.

**Пока не доказано, ждёт:** blocked on a check of agent directories on disk; it does not exist yet

<a id="rule-R-agent-references-shared-docs"></a>

### `R-agent-references-shared-docs`

CLAUDE.md каждого агента содержит блок SHARED-DOCS с относительными путями к общим документам о мышлении (ко всем) и об инструментах (по его SCOPE), не повторяя их содержания.

**Зачем:** Copying shared framework content into each agent crystal guarantees drift; a reference block keeps the crystal thin, and filtering by scope lists only the tool docs the agent uses. Per-agent crystals are not built yet.

**Пока не доказано, ждёт:** blocked on the create_agent tool (Planned) + the agent-crystal rendering path

<a id="rule-R-agent-has-docs-dir"></a>

### `R-agent-has-docs-dir`

У каждого агента в domains/\<name>/agents/\<a>/, в том числе у вложенных подагентов, есть подкаталог docs/ для его личных заметок, отдельно от созданного содержания.

**Зачем:** Private reasoning (checkpoints, open questions, resolver notes) must not mix with generated content or the parent crystal, and needs a stable place that survives regeneration. No check reads agent directories, and no agent exists yet.

**Пока не доказано, ждёт:** blocked on a check of agent directories on disk; it does not exist yet

<a id="rule-R-parallel-mutating-agents-use-worktree"></a>

### `R-parallel-mutating-agents-use-worktree`

Параллельные агенты, которые меняют отслеживаемые файлы репозитория, работают в отдельных git worktree, если только не доказано, что их файлы не пересекаются и на время их работы не намечена операция git, переписывающая историю.

**Зачем:** Two parallel agents shared one working tree and a history rewrite wiped one's uncommitted work. Isolate mutating agents, or guarantee no history rewrite while their work is uncommitted. No tooling enforces this.

**Судит человек**

<a id="rule-R-sub-agent-crystal-triad"></a>

### `R-sub-agent-crystal-triad`

CLAUDE.md каждого подагента состоит из трёх частей: отобранное по области мышление методологии, ссылка на родительского агента и собственное бизнес-содержание домена, тоже отобранное по области (CONSTITUTION).

**Зачем:** A sub-agent needs the base methodology to reason like any operator, a link to its parent to know where to escalate, and its own scoped business to stay inside its delegation. The per-agent generator is not built; this is the contract it must meet. While there is only one agent, the content stays merged in the root CLAUDE.md.

**Пока не доказано, ждёт:** blocked on the create_agent tool (Planned) — the triad is only renderable once a real sub-agent exists

<a id="rule-R-task-spawn-is-a-hand"></a>

### `R-task-spawn-is-a-hand`

Запуск агента под задачу (вызов sh или инструмента Agent) — это «рука»: разовое переданное действие, а не постоянный подоператор.

**Зачем:** A hand runs one task and reports back, unlike a delegated sub-operator that owns a persistent sub-domain (R-context-bounded-delegation). No check can verify that a call was conceptually a hand.

**Судит человек**

<a id="rule-R-spawn-log-carries-isolation"></a>

### `R-spawn-log-carries-isolation`

Каждая запись журнала запусков содержит поля isolation (worktree\|shared) и mutating (bool); если вызывающий их не указал, подставляются shared и false.

**Зачем:** Recording under which isolation a sub-agent ran leaves a trace of the parallel-mutating-agent hazard. Not implemented: there is no sub-agent spawning machinery or spawn log.

**Пока не доказано, ждёт:** blocked on the spawn_agent tool (Planned) + the .runtime/spawn-log.jsonl infrastructure (absent)

<a id="rule-R-delegation-is-a-file"></a>

### `R-delegation-is-a-file`

Каждая передача задачи агенту записывается файлом под контролем версий в delegations/ (DG-\<n>.md), поэтому историю всех передач хранит git.

**Зачем:** Resolver verdict 2026-07-05: committed files are the audit trail, so no Delegation graph node is needed. No command creates or closes these files; they are written by hand, and whether every delegation got one is not visible to a check.

**Судит человек**
