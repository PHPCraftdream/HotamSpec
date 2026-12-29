// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Ticket (durable on-disk work items).
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-open-tickets-visible", ontology.Requirement{
	ID:    "R-open-tickets-visible",
	Topic: "ticket",
	ClaimTexts: ontology.LocalizedText{
		"en": "The what-now harness shall surface a CLI-only band summarising open (non-done) on-disk tickets broken down by status, read from the filesystem and never fed into DiagnoseSignals.",
		"ru": "what-now показывает отдельную полосу (только в CLI) со сводкой открытых тикетов на диске по статусам; она читается из файловой системы и никогда не попадает в DiagnoseSignals.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Without a summary the on-disk queue is invisible until someone remembers to list the tickets (R-agent-never-lost). It reads the filesystem, so it stays out of DiagnoseSignals to keep generated docs byte-stable. Not implemented.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      250,
	BlockedOn:      "blocked on the ticket_* tool family + the what-now open_tickets signal producer, Planned in internal/methodology/planned_tools.go",
})

var _ = Requirements.MustRegister("R-spawn-log-carries-isolation", ontology.Requirement{
	ID:    "R-spawn-log-carries-isolation",
	Topic: "delegation",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every spawn-log entry shall carry isolation (worktree|shared) and mutating (bool) fields, defaulting to shared/false when the caller omits them.",
		"ru": "Каждая запись журнала запусков содержит поля isolation (worktree|shared) и mutating (bool); если вызывающий их не указал, подставляются shared и false.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Recording under which isolation a sub-agent ran leaves a trace of the parallel-mutating-agent hazard. Not implemented: there is no sub-agent spawning machinery or spawn log.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      230,
	BlockedOn:      "blocked on the spawn_agent tool (Planned) + the .runtime/spawn-log.jsonl infrastructure (absent)",
})

var _ = Requirements.MustRegister("R-task-spawn-is-a-hand", ontology.Requirement{
	ID:    "R-task-spawn-is-a-hand",
	Topic: "delegation",
	ClaimTexts: ontology.LocalizedText{
		"en": "A task-agent invocation (a sh/Agent-tool call) is a hand -- a one-shot delegated act, not a standing sub-operator.",
		"ru": "Запуск агента под задачу (вызов sh или инструмента Agent) — это «рука»: разовое переданное действие, а не постоянный подоператор.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "A hand runs one task and reports back, unlike a delegated sub-operator that owns a persistent sub-domain (R-context-bounded-delegation). No check can verify that a call was conceptually a hand.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-task-spawn-is-ephemeral"}},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-02",
	SourceRefs:     []string{},
	DeclOrder:      220,
})

var _ = Requirements.MustRegister("R-task-spawn-is-ephemeral", ontology.Requirement{
	ID:             "R-task-spawn-is-ephemeral",
	Claim:          "A task-agent invocation (a sh/Agent-tool call) is a hand: it returns conclusions and does not persist between invocations.",
	Owner:          "ai-agent",
	Status:         "REJECTED",
	Why:            "REJECTED -- REPLACES split into R-task-spawn-is-a-hand + R-task-spawn-no-cross-invocation-persistence (Wave 2 burn-down, decided by ai-agent 2026-07-02) per atomicity discipline (R-requirement-claim-is-atomic). audit_atomicity.py flagged this claim COMPOUND ('and' connects clause with verb, 'and does'): (1) a task-agent invocation IS a hand (a classification claim), and (2) it returns conclusions and does not persist between invocations (a behavioral claim). Splitting separates the naming/classification half from the persistence-behavior half so each can be honestly graded on its own enforceability -- the classification is discipline/naming, the non-persistence half is closer to (but not fully) checkable via the spawn-log's structure. — (was: The user's distinction today: hands vs agents. BUILD-TRIGGER: D3's spawn-log writer exists — the log is the structural recording of this ephemeral act.)",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      91,
})

var _ = Requirements.MustRegister("R-task-spawn-log-runtime", ontology.Requirement{
	ID:    "R-task-spawn-log-runtime",
	Topic: "delegation",
	ClaimTexts: ontology.LocalizedText{
		"en": "The spawn_agent tool shall append a spawn-log entry to .runtime/spawn-log.jsonl -- with parent, child kind, task subject, and stamp -- on every invocation.",
		"ru": "Инструмент spawn_agent при каждом вызове дописывает запись в .runtime/spawn-log.jsonl: родителя, вид потомка, тему задачи и отметку времени.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "Every explicit spawn must leave a durable trace so that isolation discipline (R-parallel-mutating-agents-use-worktree) can be audited. A spawn here means composing a domain sub-operator through spawn_agent, not a host's own agent tool. Not implemented.",
	Assumptions:    []string{"A-finite-context-operators"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      93,
	BlockedOn:      "blocked on the spawn_agent tool (Planned) + the .runtime/spawn-log.jsonl infrastructure (absent)",
})

var _ = Requirements.MustRegister("R-task-vs-action-distinct-altitudes", ontology.Requirement{
	ID:    "R-task-vs-action-distinct-altitudes",
	Topic: "ticket",
	ClaimTexts: ontology.LocalizedText{
		"en": "The methodology's Task node type (a modeled work item) and the harness's Action (a fix-the-graph instruction) shall remain distinct types at distinct altitudes — never merged.",
		"ru": "Тип узла Task в методологии (моделируемая единица работы) и Action в среде запуска (указание исправить граф) — разные типы на разных высотах; их никогда не сливают.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A modeled work item and a harness instruction to fix the graph live at different altitudes; merging them would mix the domain's behavior with the tool's diagnostics. The separation holds by omission: there is no Task type.",
	Assumptions:    []string{"A-bootstrap-self-applies"},
	Relations:      []ontology.Relation{},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/diagnose/finding.go", "internal/ontology/process.go"},
	DeclOrder:      28,
})

var _ = Requirements.MustRegister("R-ticket-carries-history", ontology.Requirement{
	ID:    "R-ticket-carries-history",
	Topic: "ticket",
	ClaimTexts: ontology.LocalizedText{
		"en": "Every ticket shall carry an append-only ## History section in which each mutation (create, status move, comment, text change) records one machine-recognisable entry, with a text change snapshotting the prior text.",
		"ru": "В каждом тикете есть раздел ## History, который только дополняется: каждое изменение (создание, смена статуса, комментарий, правка текста) оставляет одну машиночитаемую запись, а правка текста сохраняет прежний текст.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A ticket's status and text changes must stay auditable across mutations, including what the text said before. Not implemented: there is no ticket engine.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      248,
	BlockedOn:      "blocked on the ticket_* tool family (the History appender is part of the engine), Planned in internal/methodology/planned_tools.go",
})

var _ = Requirements.MustRegister("R-ticket-engine-on-disk", ontology.Requirement{
	ID:    "R-ticket-engine-on-disk",
	Topic: "ticket",
	ClaimTexts: ontology.LocalizedText{
		"en": "Work items shall be tracked as durable on-disk tickets under tickets/<status>/T-<n>.md, each a JSON-frontmatter header plus a Markdown body, created and moved between status folders by the ticket_* tools.",
		"ru": "Единицы работы ведутся долговечными тикетами на диске, tickets/<status>/T-<n>.md: заголовок в JSON и тело в Markdown; создают их и переносят между каталогами статусов инструменты ticket_*.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A queue kept in chat evaporates between sessions; a committed file whose status is its folder makes a status change a visible move in git. Not implemented.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      247,
	BlockedOn:      "blocked on the ticket_* tool family (create/edit/move/comment/list/show), Planned in internal/methodology/planned_tools.go",
})

var _ = Requirements.MustRegister("R-ticket-mutation-via-tools-only", ontology.Requirement{
	ID:    "R-ticket-mutation-via-tools-only",
	Topic: "ticket",
	ClaimTexts: ontology.LocalizedText{
		"en": "A ticket's frontmatter header and History shall be changed only through the ticket_* tools, never by hand-editing the file.",
		"ru": "Заголовок и History тикета меняют только инструменты ticket_* и никогда — правка файла руками.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The encapsulation the resolver demanded: creation, status movement and auto-history must be owned by the tools so the History trail is never skipped. This is INHERENTLY_PROSE discipline, not closeable debt: a filesystem can always be hand-edited and no test can prove authorship of a line. Its enforceable teeth live in R-ticket-carries-history (each mutation demonstrably appends History); this atom names the discipline that keeps hands off the header.",
	Assumptions:    []string{"A-text-grounded-in-models"},
	Relations:      []ontology.Relation{},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "2026-07-03",
	SourceRefs:     []string{},
	DeclOrder:      249,
})

var _ = Requirements.MustRegister("R-user-request-decomposed-to-tickets", ontology.Requirement{
	ID:    "R-user-request-decomposed-to-tickets",
	Topic: "ticket",
	ClaimTexts: ontology.LocalizedText{
		"en": "The operator shall, immediately on receiving a user request, decompose it into tickets in the dialogue and ask the addressee -- session tasks or the ticket engine -- before beginning any work.",
		"ru": "Получив просьбу пользователя, оператор сразу, до начала работы, раскладывает её в диалоге на тикеты и спрашивает, куда их записать: в задачи сеанса или в систему тикетов.",
	},
	Owner:          "ai-agent",
	Status:         "SETTLED",
	Why:            "Decomposing before work makes each unit explicit and routable, so a multi-part request is not collapsed into one action, and the resolver chooses the routing (resolver verdict 2026-07-03). It happens in dialogue, so no check can verify it.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{},
	Enforcement:    "STRUCTURAL",
	EnforcedBy:     []string{},
	MTag:           "",
	Enforceability: "INHERENTLY_PROSE",
	Summary:        "",
	CreatedAt:      "2026-07-03",
	SettledAt:      "2026-07-03",
	SourceRefs:     []string{},
	DeclOrder:      246,
})
