<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Invariants

## Канон

Structural rules over the requirement store (the check_* layer): requirements and any held conflicts stay well-formed.

## Описание

These are the spec-stack layer-2 invariants: the SHAPE the graph must always hold, regardless of how many requirements contradict each other. A green run does NOT mean 'no contradictions'; contradictions are expected and welcome. Green means the contradictions are WELL-FORMED: every conflict has an axis, a context and a resolver; no edge dangles; every open hole states its question; every decision justifies itself. A conflict that is invisible (resolverless, axis-less) is the one thing forbidden.

## Обоснование

WHY return violations, not bool: the predecessor project's check_* return bool because there the goal is a single pass/fail gate. Here the SAME functions feed the 'what now' diagnosis, which needs the offending id and a human imperative — so the richer return type (Violation) is load-bearing, and holds() recovers the boolean when a test just wants pass/fail.
