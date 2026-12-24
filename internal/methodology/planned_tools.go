package methodology

// plannedTools is methodology surface with no Go command: Command is the
// historical tool name, not a runnable invocation. Requirements cite these in
// blocked_on.
var plannedTools = []Tool{
	{
		Command: "attention",
		Canon:   "§Attention",
		Purpose: "Not implemented. Historically: the agent-agnostic CLI over the attention core.",
		Claim:   "the agent-agnostic CLI over the attention core.",
	},
	{
		Command: "attention_hook",
		Canon:   "§Attention",
		Purpose: "Not implemented (the Python hook was removed in f61a574). Historically: the Claude adapter that injects the attention list into context.",
		Claim:   "the Claude adapter: inject the attention list into context.",
	},
	{
		Command:  "audit_atomicity",
		Canon:    "§Invariants",
		Purpose:  "Not implemented. Historically: surfaces Requirements with compound claims and check_* functions with compound conditions, both structural signals for decomposition.",
		Claim:    "surfaces Requirements with compound claims and check_* functions with compound conditions, both structural signals for decomposition.",
		Enforcer: "test_tool_audit_atomicity",
	},
	{
		Command:  "audit_tensions",
		Canon:    "§Loop",
		Purpose:  "Not implemented. Historically: the generative-audit tool, a deterministic, LLM-free shortlist of latent-connector suspects.",
		Claim:    "the generative-audit tool: a deterministic, LLM-free shortlist of",
		Enforcer: "test_tool_audit_tensions",
	},
	{
		Command: "claude_md_diff_watch",
		Canon:   "§Operator",
		Purpose: "Not implemented (the Python hook was removed in f61a574). Historically: auto-injects the diff of CLAUDE.md since the operator's last turn into session context via a UserPromptSubmit hook.",
		Claim:   "auto-injects the diff of CLAUDE.md since the operator's last turn into session context via a UserPromptSubmit hook.",
	},
	{
		Command: "closure",
		Canon:   "§Closure",
		Purpose: "Not implemented. Historically: per-action verify — did the proposal remove its diagnosis?",
		Claim:   "per-action verify: did the proposal remove its diagnosis?",
	},
	{
		Command:  "context",
		Canon:    "§Context",
		Purpose:  "Not implemented. Historically: the operator's working-context measurement (reader + CLI dispatcher).",
		Claim:    "the operator's working-context measurement (reader + CLI dispatcher).",
		Enforcer: "test_tool_context",
	},
	{
		Command: "context_producer",
		Canon:   "§Context",
		Purpose: "Not implemented (the Python hook was removed in f61a574). Historically: the producer half of the context cipher, writing a runtime context snapshot.",
		Claim:   "the producer half of the context cipher, writing a runtime context.json snapshot.",
	},
	{
		Command:  "create_agent",
		Canon:    "§Agent",
		Purpose:  "Not implemented. Historically: scaffolds domains/<domain>/agents/<name>/ as a self-contained sub-operator directory with its own CLAUDE.md, scope, tools/, agents/, and README.md.",
		Claim:    "scaffolds domains/<name>/agents/<name>/ as a self-contained sub-operator directory with its own CLAUDE.md, scope definition, tools/, agents/, and README.md.",
		Enforcer: "test_tool_create_agent",
	},
	{
		Command:  "create_axis",
		Canon:    "§Axis",
		Purpose:  "Not implemented. Historically: scaffolds a new Axis into the active domain's controlled-vocabulary.",
		Claim:    "scaffolds a new Axis into the active domain's controlled-vocabulary",
		Enforcer: "test_tool_create_axis",
	},
	{
		Command:  "create_domain",
		Canon:    "§Domain",
		Purpose:  "Not implemented. Historically: scaffolds domains/<name>/ as a self-contained business domain with a manifest, graph.json, tools/, agents/director/, docs/gen/, and CLAUDE.md.",
		Claim:    "scaffolds domains/<name>/ as a self-contained business domain with manifest.json, graph.json, tools/, agents/director/, docs/gen/, and CLAUDE.md.",
		Enforcer: "test_tool_create_domain",
	},
	{
		Command:  "create_entity_type",
		Canon:    "§Entity",
		Purpose:  "Not implemented. Historically: scaffolds an EntityType declaration into the active domain's graph via apply-proposal.",
		Claim:    "scaffolds an EntityType declaration into the active domain's graph via apply_proposal.",
		Enforcer: "test_tool_create_entity_type",
	},
	{
		Command: "emit_cipher",
		Canon:   "§Operator",
		Purpose: "Not implemented (the Python hook was removed in f61a574). Historically: emits the three-cipher pulse (top action / debt / context) directly from the active domain's graph.",
		Claim:   "emits the three-cipher pulse (top action / debt / context) directly from the active domain's graph.",
	},
	{
		Command:  "gate_status",
		Canon:    "§Closure",
		Purpose:  "Not implemented. Historically: reads the runtime land-log and answers the commit-boundary question.",
		Claim:    "read the runtime land-log.jsonl and answer the commit-boundary question.",
		Enforcer: "test_tool_gate_status",
	},
	{
		Command:  "invoke_agent",
		Canon:    "§Agent",
		Purpose:  "Not implemented. Historically: invokes a sub-agent by loading its CLAUDE.md as the operator-prompt and printing it to stdout.",
		Claim:    "invokes a sub-agent by loading its CLAUDE.md as the operator-prompt and printing it to stdout.",
		Enforcer: "test_tool_invoke_agent",
	},
	{
		Command:  "mark_revisit_evaluated",
		Canon:    "§Conflict",
		Purpose:  "Not implemented. Historically: records that a DECIDED conflict's revisit_marker was evaluated.",
		Claim:    "record that a DECIDED conflict's revisit_marker was evaluated.",
		Enforcer: "test_tool_mark_revisit_evaluated",
	},
	{
		Command:  "review",
		Canon:    "§Closure",
		Purpose:  "Not implemented. Historically: single CLI entry point over the low-traffic review tools.",
		Claim:    "single CLI entry point over the low-traffic review tools.",
		Enforcer: "test_tool_review",
	},
	{
		Command:  "setup_context_hook",
		Canon:    "§Context",
		Purpose:  "Not implemented. Historically: installs/removes the project-local hook that feeds the context producer.",
		Claim:    "installs/removes the project-local hook that feeds the context producer.",
		Enforcer: "test_tool_setup_context_hook",
	},
	{
		Command:  "setup_hooks",
		Canon:    "§Operator",
		Purpose:  "Not implemented. Historically: generates the committable, portable project sensorium.",
		Claim:    "generate the committable, portable project sensorium.",
		Enforcer: "test_tool_setup_hooks",
	},
	{
		Command:  "spawn_agent",
		Canon:    "§Agent",
		Purpose:  "Not implemented. Historically: composes a sub-agent's task prompt by prepending the agent's CLAUDE.md crystal, so the subagent boots from substrate (not from raw text).",
		Claim:    "composes a sub-agent's task prompt by prepending the agent's CLAUDE.md crystal, so the subagent boots from substrate (not from raw text).",
		Enforcer: "test_tool_spawn_agent",
	},
	{
		Command:  "spawn_log_isolation_status",
		Canon:    "§Agent",
		Purpose:  "Not implemented. Historically: reads the runtime spawn-log and flags mutating agents recorded without worktree isolation.",
		Claim:    "reads the runtime spawn-log.jsonl and flags mutating agents recorded without worktree isolation.",
		Enforcer: "test_tool_spawn_log_isolation_status",
	},
	{
		Command:  "ticket_comment",
		Canon:    "§Ticket",
		Purpose:  "Not implemented. Historically: appends a stamped comment to a ticket (and a History 'commented' entry).",
		Claim:    "append a stamped comment to a ticket (and a History \"commented\" entry).",
		Enforcer: "test_tool_ticket_comment",
	},
	{
		Command:  "ticket_create",
		Canon:    "§Ticket",
		Purpose:  "Not implemented. Historically: creates a new on-disk ticket (auto-id, initial status, first History entry).",
		Claim:    "create a new on-disk ticket (auto-id, initial status, first History entry).",
		Enforcer: "test_tool_ticket_create",
	},
	{
		Command:  "ticket_edit",
		Canon:    "§Ticket",
		Purpose:  "Not implemented. Historically: edits a ticket's title/body, snapshotting the prior text into History.",
		Claim:    "edit a ticket's title/body, snapshotting the prior text into History.",
		Enforcer: "test_tool_ticket_edit",
	},
	{
		Command: "ticket_list",
		Canon:   "§Ticket",
		Purpose: "Not implemented. Historically: lists tickets, optionally filtered by status or assignee (read-only).",
		Claim:   "list tickets, optionally filtered by status or assignee (read-only).",
	},
	{
		Command:  "ticket_move",
		Canon:    "§Ticket",
		Purpose:  "Not implemented. Historically: moves a ticket to a new status (relocates the file + records the transition in History).",
		Claim:    "move a ticket to a new status (relocates the file + records the transition in History).",
		Enforcer: "test_tool_ticket_move",
	},
	{
		Command: "ticket_show",
		Canon:   "§Ticket",
		Purpose: "Not implemented. Historically: prints one ticket's header, body, comments and full History (read-only).",
		Claim:   "print one ticket's header, body, comments and full History (read-only).",
	},
}

// registerPlanned appends plannedTools after the real commands.
func registerPlanned() {
	for _, t := range plannedTools {
		t.Status = Planned
		Tools.MustRegister(t.Command, t)
	}
}
