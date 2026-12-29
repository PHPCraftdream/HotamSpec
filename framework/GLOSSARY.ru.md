<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# GLOSSARY.md — Контролируемая терминология методологии (Hotam-Spec)

Сгенерированное отражение канонической терминологии методологии — контролируемого словаря, который должны согласованно использовать docstring и документы. Расхождение терминов делает требования невидимыми (R-glossary-sync-test).

Источник: `internal/generator/glossary_terms_data.go`. Бизнес-термины домена
(R-ids, slug осей, заинтересованные стороны) находятся в `domains/<name>/graph.json` и перечислены в REQUIREMENTS.md / TENSIONS.md — здесь они не дублируются.

---

## Разделы (якоря §)
| slug | определение |
|---|---|
| `§Requirement` | The requirement — a claim the system shall satisfy, written as code; at its best an atom: an object's method whose test generates the text. |
| `§Conflict` | The first-class connector NODE between requirements, carrying axis+context+resolver. |
| `§Assumption` | A belief with its own lifecycle (HOLDS/UNCERTAIN/DEAD). |
| `§Axis` | A controlled-vocabulary entry naming a tension dimension. |
| `§Stakeholder` | Accountability facet: who owns a requirement or resolvers a conflict. |
| `§Invariants` | Structural rules over the requirement store (check_* functions). |
| `§Graph` | The requirement store: graph.json, its loader and traversal. |
| `§Lifecycle` | The generic state-machine value-type — keystone for Requirement.status / Conflict.lifecycle / future Operator/Process lifecycles. |
| `§Operator` | The acting facet of a Stakeholder — owns a sub-domain, carries a context budget, and runs the closed loop. |
| `§ContextBudget` | The working-store ceiling of an Operator; the substrate is free. |
| `§Loop` | The closed loop: State→Diagnosis→Next-action→Action→regenerate→State. |
| `§Glossary` | The methodology's controlled vocabulary (this module). |
| `§Scope` | An operator's sub-domain as a PROJECTION (id-set view) over the shared graph, not a copy; overlaps with another operator's projection are computed and rendered, never hidden. |
| `§Ticket` | A durable on-disk work item (tickets/\<status>/T-\<n>.md): a header + Markdown body + history, kept by hand. |
| `§Proposal` | Structured operator-→-resolver change proposals: the closed loop's ACT half. |
| `§Closure` | Per-action verify: after a proposal lands, `hotam what-now` no longer shows the diagnosis that triggered it. |
| `§Tick` | One advisory pass of the loop: load the graph, diagnose, show the resolver what needs attention. Run by hand as `hotam what-now`. |
| `§Conscience` | The question an operator asks of every own edit: does it introduce a contradiction? Answered by `hotam all-violations`. |
| `§Constitution` | The operator's boot sequence — the generated reconstitution from the substrate's SETTLED laws. |
| `§Reflection` | The operator self-diagnosis band (P0) — diagnoses the operator's OWN readiness: DRAFT-overhang, UNENFORCED-SETTLED debt, over-budget operators, dead-assumption-on-enforcer, derived-but-unbuilt. |
| `§Process` | The opt-in behavioral aspect (M12): a Lifecycle + ordered Steps + roles_required + drives_entities — the richest contradiction surface. |
| `§Goal` | A first-class target-state type (M19): distinct from a static Requirement because it carries a MOVING TARGET that yields a Gap driving a Process. |
| `§Context` | The operator's working-context fullness — MEASURED from a runtime stamp when the host gives one, else reported UNMEASURED, never guessed (R-measure-context-size). |
| `§Atoms` | The atomized methodology docs generated as docs/gen/atoms-*.md from SETTLED requirements grouped by topic. |
| `§Agent` | A scoped sub-operator directory (domains/\<domain>/agents/\<name>/) with a scope definition, CLAUDE.md, tools/, agents/, and docs/ subdirectories. |
| `§Domain` | A self-contained business domain directory (domains/\<name>/) with a manifest, graph.json, docs/gen/ and its authored spec/; tools/ and agents/ appear only when used. |
| `§Entity` | Domain-declared business concept with its own lifecycle (M12 opt-in aspect): EntityType + EntityField + EntityInstance; check_entity_* covers every declared type by iteration. |
| `§Signoff` | The frozen provenance payload (decided_by + date + verbatim + instrument + chosen_variant) attached to a node a human resolver decided on; not a node type, a payload like Variant. |
| `§Attention` | What asks for the operator's attention now, as typed signals ranked by priority band; `hotam what-now` prints them. |
| `§Generator` | The projection of the executable model into generated documents (gen-spec), which are never hand-edited. |
| `§Harness` | The diagnosis layer (what-now) that derives the prioritized next action from any graph state. |

## Состояния жизненного цикла
| slug | определение |
|---|---|
| `DETECTED` | A conflict has been surfaced but no resolver action yet. |
| `ACKNOWLEDGED` | Resolver accepts the conflict is real and owns it. |
| `DECIDED` | Resolved with recorded rationale and/or a derived requirement. |
| `REVISIT_WHEN` | Parked with an explicit revisit condition (anti-relitigation). |
| `HELD` | Kept open on purpose with at least two recorded variants, until a human chooses one. |

## Статусы
| slug | определение |
|---|---|
| `DRAFT` | Proposed, not yet accepted into the canon. |
| `SETTLED` | Accepted and currently held. |
| `OPEN` | Accepted-with-a-hole; carries a non-empty question. |
| `REJECTED` | Withdrawn; kept for history (anti-relitigation). |
| `HOLDS` | Assumption currently believed true. |
| `UNCERTAIN` | Assumption whose truth is unconfirmed. |
| `DEAD` | Assumption known false — dependents are surfaced as DRIFT_FALLOUT. |
| `IMPLEMENTS` | Assumption that is an aim being worked toward, not a fact. |
| `PROSE` | Enforcement level: recorded only, unenforced (soft context-debt). |
| `STRUCTURAL` | Enforcement level: visible/addressable but no predicate fires. |
| `ENFORCED` | Enforcement level: a check_* invariant or test fires on violation. |

## Роли
| slug | определение |
|---|---|
| `resolver` | Holds a conflict; by construction NOT the owner of any of its members. |
| `owner` | Stakeholder who defends a requirement or an assumption. |
| `operator` | An acting agent that owns a bounded sub-domain of the graph. |

## Понятия
| slug | определение |
|---|---|
| `latent connector` | A requirement pair that SHOULD have a Conflict node but doesn't — a heuristic suspicion. |
| `DRIFT_FALLOUT` | A DEAD assumption with live dependents — they must be revisited. |
| `crystallize` | Move knowledge from working context into the durable substrate (graph + invariants + docs). |
| `anchor` | A stable, short, typed identifier (R-/C-/A-/§) the operator references rather than re-carries. |
| `substrate` | The durable, enforced/regenerable/addressable store — free of context cost. |
| `burn-down` | Paying off debt: a requirement that can be enforced today gets the code and test that prove it. |
| `playbook` | A band-specific procedure the AI operator follows to convert a what-now action into a structured proposal for resolver approval. |
| `apply_proposal` | The mechanical writer (`hotam apply-proposal`) that lands a resolver-approved proposal into the domain's graph.json; the AI never edits the graph by hand. |
| `critical core` | The set of invariants whose violation would silently break the hard boundary or anti-drift — the conscience's narrow scope (M7). |
| `Step` | One step in a Process — a verb requiring a declared role (requires_role must be in Process.roles_required). |
| `Gap` | The distance between a Goal's target_state and the current state — drives Process execution and is the measurable work remaining. |
| `target_state` | The desired-state predicate carried by a Goal (kind in TARGET_KINDS: GRAPH_PROPERTY \| BUSINESS_STATE \| ENTITY_STATE). |
| `three-cipher pulse` | The operator's per-turn vital-signs: context % + top what-now action + unenforced-SETTLED+DRAFT debt count. |
| `boot ritual` | The start of every turn: top action, debt and context, read from the generated crystal or `hotam status`. |
| `atom` | A requirement that is a documented method run by its test: the phrase and the executed value make its text (hotamspec.Fact, hotamspec.Holds). |
| `rule case` | One example of a rule atom (hotamspec.WithCase): its input and the required result. |
| `mirror pair` | The phrase of a requirement beside its code and test, read together by a person or a model (hotam mirror); the reading goes stale when any of them changes. |
| `acceptance` | The analyst's recorded yes to a rule as shown, with their words, bound to the mirror pair. |
| `code authority` | Requirements come from Go code through sync-domain; JSON proposals for them are refused. |
