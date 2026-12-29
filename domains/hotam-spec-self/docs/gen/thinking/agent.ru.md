<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Agent

## Канон

A scoped sub-operator directory (domains/\<domain>/agents/\<name>/) with a scope declaration, CLAUDE.md, tools/, agents/, and docs/ subdirectories.

## Описание

An Agent is a scoped sub-operator: THIS SAME seed, narrowed — same Role text + narrower scope line, same mediation loop, with thinking + constitution filtered by SCOPE prefixes. Every agent directory must contain an 'agents/' subdirectory because every agent is itself a potential director that can spawn sub-agents (the agents/ subdir is the recursion slot).

## Обоснование

WHY a directory (not a config record): an agent is recursive — it can itself spawn sub-agents, so it carries its own tools/, agents/ and docs/. One domain with zero active sub-agents collapses to exactly one CLAUDE.md; sub-agent crystals materialize only at real spawn time. Sub-agents return CONCLUSIONS only — shared objects as explicit border, never raw context.
