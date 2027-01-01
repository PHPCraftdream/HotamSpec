<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# TENSIONS.md — Карта противоречий (Hotam-Spec)

Создано по `graph.json` активного домена (хранилищу требований). Конфликты — вторичная служебная запись вокруг ядра исполняемых требований: **Conflict** — первоклассный узел-связка `R-a -> C <- R-b`, несущий ось напряжения, конфликтующий контекст и общее допущение, не принадлежащие ни одному требованию. Конфликты ОБЪЕДИНЯЮТСЯ по оси: кластер размером больше 1 — один нерешённый архитектурный выбор, а не N отдельных споров.

---

## Кластеры по осям

### Ось `agent-autonomy-vs-human-control` — противоречий: 1, отдельное противоречие

#### `C-186c4347` — agent-autonomy-vs-human-control

- **контекст:** the agent develops requirements, integrates new ones, finds contradictions, proposes resolutions, formalizes back into code, runs tests
- **участники:** `R-agent-never-lost`, `R-ai-presents-not-decides`
- **resolver:** `framework-author`
- **жизненный цикл:** DECIDED(structured proposal protocol — the AI emits ProposedRequirement / ProposedConflict / ProposedResolution as JSON; the human resolver approves; tools/apply_proposal.py mechanically writes the change into spec/content/; see derived R-active-loop-playbooks)
- **решение принял:** `framework-author`
- **общее допущение:** `A-stakeholders-care`
- **производные (связи):** `R-active-loop-playbooks`
- **маркер пересмотра:** REVISIT if domain-users report the playbook overhead negates the harness's directness (the loop becomes slower than free manual editing) — then re-calibrate band-by-band.

### Ось `reviewability-vs-code-authority` — противоречий: 1, отдельное противоречие

#### `C-d20cf537` — reviewability-vs-code-authority

- **контекст:** Before RAC-B (task #346), a resolver on hotam-spec-self reviewed a Requirement/Rejection change by reading the ProposedRequirement/ProposedRejection JSON artifact itself before signing off -- the artifact under review and the artifact that gets written to graph.json were the SAME file. RAC-B3 (task #350) now refuses that path for Requirement/Rejection on this self-hosting domain: the authored change lives as a Go `ontology.Requirement` literal in internal/selfspec/requirements_\<topic>.go, and the resolver's PRESENT-step artifact is `hotam sync-self`'s dry-run render (a rendered SyncReport diff) rather than the literal Go source or the eventual graph.json bytes. Trust shifts from 'I approve the exact artifact I am looking at' to 'I approve a RENDER that I trust BY CONSTRUCTION, because internal/selfspec's byte-identity/append-only guarantees are proven by tests (embed_test.go, merge_test.go, sync_test.go), not because I re-derived them myself this time.' For a programmer-resolver this is a small, well-understood step -- reading a Go diff via `hotam sync-self --dry-run`'s field-level FieldDiff render is ordinary code review, and the byte-identity proof is independently mechanically checked (check_self_requirements_match_registry). The open question is architectural, not urgent: if this same pattern (author-in-code, resolver-signs-a-rendered-projection-not-the-source) is ever extended from this framework-internal self-hosting domain to a CONSUMER domain whose resolver is NOT a programmer (e.g. gpsm-pm, who reads REQUIREMENTS.md/TENSIONS.md prose, not Go source) -- would that resolver be able to meaningfully evaluate a Go-literal diff or a sync-render at all, or does the pattern silently assume programmer-literacy that does not generalize? This tension is recorded here, unresolved, BEFORE any consumer domain proposes adopting the sync-self pattern, so the question is not lost or discovered only after the fact.
- **участники:** `R-ai-presents-not-decides`, `R-requirement-update-signoff-typed`
- **resolver:** `framework-reviewer`
- **жизненный цикл:** DECIDED(the resolver signs a render, not the source, on any domain, provided the render is in the resolver's language: the FieldDiff render for a programmer resolver; a business-language render of phrase plus input-to-result examples, with acceptance bound to the reviewed pair, for an analyst resolver - built in T-18 and T-21)
- **решение принял:** `framework-reviewer` (2026-12-15, DEL)
- **дословно:** реши все вопросы сам в лучшем виде. Выбери мудрые решения. И приступай к реализации
- **общее допущение:** `A-stakeholders-care`
- **маркер пересмотра:** REVISIT if the business-language render fails to show a requirement change faithfully in the analyst pilot (T-9)

### Ось `framework-purity-vs-helpfulness` — противоречий: 1, отдельное противоречие

#### `C-c3911f28` — framework-purity-vs-helpfulness

- **контекст:** the methodology's own design needs to be modeled to demonstrate the framework end-to-end
- **участники:** `R-content-free-framework`, `R-empty-content-is-legitimate`
- **resolver:** `framework-reviewer`
- **жизненный цикл:** DECIDED(the meta-domain lives in spec/content/graph.py exactly as any user's domain would; the framework code stays empty of business data; the worked-example fixture stays under spec/tests/fixtures/. The framework's own design is content for the methodology's reference domain.)
- **решение принял:** `framework-reviewer`
- **общее допущение:** `A-content-free-honest`
- **маркер пересмотра:** REVISIT if a fresh framework clone needs the meta-domain to self-bootstrap (cf. M8 content-layout evolution).

### Ось `core-vs-aspect` — противоречий: 2, АРХИТЕКТУРНЫЙ ВЫБОР (кластер)

#### `C-8600b1b8` — core-vs-aspect

- **контекст:** extending the framework to surface behavioral contradictions (dead states, two processes one entity)
- **участники:** `R-content-free-framework`, `R-agent-never-lost`
- **resolver:** `domain-user`
- **жизненный цикл:** DECIDED(The framework ships content-free and the agent still never gets lost: the initiator supplies the agent its domain content at boot, and the agent crystallizes that content into the domain code-spec. Агент должен получать от инициатора контент о своей области и должен его кристаллизовать в код-спеке. Decided by domain-user, 2026-07-02.)
- **решение принял:** `domain-user`
- **общее допущение:** `A-text-grounded-in-models`
- **маркер пересмотра:** REVISIT when a fifth opt-in aspect is proposed OR the first inter-aspect conflict is observed — at that point the core-vs-aspect boundary must be formally re-decided. Boundary re-affirmed at three aspects (2026-07-03): no inter-aspect conflict observed; alarm re-armed. shared_assumption re-pointed from the now-DEAD A-prose-suffices onto its live replacement A-text-grounded-in-models (V2).

#### `C-be22cdd1` — core-vs-aspect

- **контекст:** R-speculative-aspects-frozen freezes the Entity aspect (no inward development until a real business domain demonstrates concrete need), while R-entity-derived-requirement's own enforcement expects EntityType declarations to keep projecting into the domain's CLAUDE.md CONSTITUTION block -- new domain content under the Entity aspect is exactly the kind of inward development the freeze forbids, yet the aspect's enforceability claim presumes it stays live enough to receive new EntityType projections as domains populate it.
- **участники:** `R-speculative-aspects-frozen`, `R-entity-derived-requirement`
- **resolver:** `framework-reviewer`
- **жизненный цикл:** DECIDED(chosen variant V-unfreeze-entity-projection per explicit campaign delegation 2026-07-02 ("все вопросы решай в сторону совершенства"))
- **решение принял:** `domain-user` (2026-07-02, DEL-1)
- **выбранный вариант:** `V-unfreeze-entity-projection`
- **варианты** (resolver выбирает один):
  - `V-unfreeze-entity-projection`
    - поведение: Unfreeze the Entity->CLAUDE.md CONSTITUTION projection specifically (not the whole Entity aspect): allow new EntityType declarations to keep generating R-entity-\<slug> constitution rows and enforced_by coverage, while the REST of the Entity aspect (create_entity_type.py inward edits, entity.py machinery growth) stays frozen under R-speculative-aspects-frozen's baseline hash guard.
    - следствия: R-speculative-aspects-frozen is narrowed from 'the Entity aspect' to 'the Entity aspect's machinery, excluding the CLAUDE.md projection path' -- a scope amendment to the freeze's own claim, landed as its own atomized requirement change (not a hand-edit) once the resolver signs. R-entity-derived-requirement keeps its ENFORCED claim exactly as written with no honesty gap.
    - затраты: The freeze's hash-baseline test (test_frozen_aspects_snapshot.py) currently covers src/hotam_spec/entity.py wholesale; carving out the projection path requires either a narrower baseline or a second frozen-surface declaration, adding one more piece of frozen-aspect bookkeeping. Slightly weakens the freeze's simplicity (one clean boundary becomes two).
  - `V-keep-freeze-defer-enforce`
    - поведение: Keep R-speculative-aspects-frozen exactly as-is (the whole Entity aspect frozen, zero inward development) and demote R-entity-derived-requirement's enforcement from its current STRUCTURAL/claimed-guarantee posture to an explicitly conditional claim: 'this SHALL hold once the Entity aspect unfreezes; until then it is dormant-by-construction (0 entity_types in the graph makes the claim vacuously true, not falsely enforced).'
    - следствия: R-entity-derived-requirement's why= is amended to state its own dormancy explicitly (mirrors how R-entity-is-declarative and the other frozen-aspect atoms already read after being relocated into docs/gen/FRAMEWORK-INVARIANTS.md under R-constitution-separates-plumbing). No code changes; a prose-honesty amendment only.
    - затраты: The domain stays unable to actually USE the Entity aspect until a real business domain triggers the unfreeze (Phase 5) -- burn-down of this particular architectural choice is deferred indefinitely rather than resolved now. The tension itself does not go away, it is just named honestly and left HELD/parked rather than acted on.

### Ось `apparatus-weight-vs-coverage` — противоречий: 1, отдельное противоречие

#### `C-06e2d84e` — apparatus-weight-vs-coverage

- **контекст:** crystallizing the full accumulated design into the methodology vs keeping the framework minimal
- **участники:** `R-crystallize-knowledge-to-code`, `R-content-free-framework`
- **resolver:** `framework-reviewer`
- **жизненный цикл:** DECIDED(crystallize the design as DRAFT/OPEN requirements — recorded but UNBUILT; the status itself marks them proposed-not-built, so coverage rises without adding apparatus weight to src/hotam_spec. The substrate grows; the framework code stays minimal.)
- **решение принял:** `framework-reviewer`
- **общее допущение:** `A-content-free-honest`
- **маркер пересмотра:** REVISIT if the DRAFT backlog grows faster than it is built — then prune or promote.

### Ось `horizontal-vs-vertical-relief` — противоречий: 1, отдельное противоречие

#### `C-d210d6d0` — horizontal-vs-vertical-relief

- **контекст:** an operator approaching its context budget must choose how to relieve pressure
- **участники:** `R-context-bounded-delegation`, `R-crystallize-knowledge-to-code`
- **resolver:** `domain-user`
- **жизненный цикл:** DECIDED(crystallize-before-split — the operator crystallizes first and re-measures (see R-crystallize-before-split); delegation/splitting is the vertical lever of last resort, used only when knowledge is irreducible and the operator is still over budget.)
- **решение принял:** `domain-user`
- **общее допущение:** `A-finite-context-operators`
- **производные (связи):** `R-crystallize-before-split`

### Ось `sequential-vs-parallel` — противоречий: 1, отдельное противоречие

#### `C-d4f3eadf` — sequential-vs-parallel

- **контекст:** splitting an over-budget operator domain for parallel sub-operators when some sub-parts are coupled by dependencies
- **участники:** `R-context-bounded-delegation`, `R-dependency-graph-parallelism`
- **resolver:** `framework-reviewer`
- **жизненный цикл:** DECIDED(the dependency graph decides — parallelize independent components, sequence coupled chains; cut the domain along lines of independence, never arbitrarily.)
- **решение принял:** `framework-reviewer`
- **общее допущение:** `A-finite-context-operators`

### Ось `offload-vs-carry` — противоречий: 1, отдельное противоречие

#### `C-7f86e41d` — offload-vs-carry

- **контекст:** every newly SETTLED atom adds resident weight to the operator crystal: R-operator-prompt-from-substrate + R-constitution-is-index project ALL SETTLED requirements into root CLAUDE.md (~64k chars at 198 atoms), while R-budget-measure caps that same crystal at 130000 warn / 150000 hard (CRYSTAL_CHARS) -- crystallization pressure and the residency cap collide monotonically as the graph grows, with no eviction mechanic beyond tiered distillation
- **участники:** `R-operator-prompt-from-substrate`, `R-budget-measure`
- **resolver:** `framework-reviewer`
- **жизненный цикл:** DECIDED(DECIDED by tree-of-links law: the root instruction holds only links; when a level is full, links descend to second-level docs and deeper -- growth is unbounded because eviction is structural. Resolver verdict 2026-07-03 (V4), verbatim: «у нас есть файлы, на которые только ссылкается коренвая инстуркуция. Если корневая инсррукуция полна ссылками до предела, то нужно писать ссылки в доках второго уровня и тд». The crystallization-pressure vs residency-cap collision (R-operator-prompt-from-substrate vs R-budget-measure) is resolved not by evicting knowledge but by making the resident crystal a tree of links: the root CLAUDE.md carries references, and when it saturates, references cascade into second-level docs (and deeper), so total addressable substrate grows without bound while the RESIDENT char-count stays under the cap. Decided by domain-user, 2026-07-03.)
- **решение принял:** `domain-user`
- **общее допущение:** `A-finite-context-operators`

## Карта Hotam-Spec (Mermaid)

```mermaid
graph TD
    R_agent_never_lost["R-agent-never-lost"]
    R_ai_presents_not_decides["R-ai-presents-not-decides"]
    R_active_loop_playbooks["R-active-loop-playbooks"]
    R_requirement_update_signoff_typed["R-requirement-update-signoff-typed"]
    R_content_free_framework["R-content-free-framework"]
    R_empty_content_is_legitimate["R-empty-content-is-legitimate"]
    R_crystallize_knowledge_to_code["R-crystallize-knowledge-to-code"]
    R_context_bounded_delegation["R-context-bounded-delegation"]
    R_crystallize_before_split["R-crystallize-before-split"]
    R_dependency_graph_parallelism["R-dependency-graph-parallelism"]
    R_speculative_aspects_frozen["R-speculative-aspects-frozen"]
    R_entity_derived_requirement["R-entity-derived-requirement"]
    R_operator_prompt_from_substrate["R-operator-prompt-from-substrate"]
    R_budget_measure["R-budget-measure"]
    C_186c4347{"C-186c4347\nagent-autonomy-vs-human-control"}
    R_agent_never_lost --> C_186c4347
    R_ai_presents_not_decides --> C_186c4347
    C_186c4347 -.spawns.-> R_active_loop_playbooks
    C_d20cf537{"C-d20cf537\nreviewability-vs-code-authority"}
    R_ai_presents_not_decides --> C_d20cf537
    R_requirement_update_signoff_typed --> C_d20cf537
    C_c3911f28{"C-c3911f28\nframework-purity-vs-helpfulness"}
    R_content_free_framework --> C_c3911f28
    R_empty_content_is_legitimate --> C_c3911f28
    C_8600b1b8{"C-8600b1b8\ncore-vs-aspect"}
    R_content_free_framework --> C_8600b1b8
    R_agent_never_lost --> C_8600b1b8
    C_06e2d84e{"C-06e2d84e\napparatus-weight-vs-coverage"}
    R_crystallize_knowledge_to_code --> C_06e2d84e
    R_content_free_framework --> C_06e2d84e
    C_d210d6d0{"C-d210d6d0\nhorizontal-vs-vertical-relief"}
    R_context_bounded_delegation --> C_d210d6d0
    R_crystallize_knowledge_to_code --> C_d210d6d0
    C_d210d6d0 -.spawns.-> R_crystallize_before_split
    C_d4f3eadf{"C-d4f3eadf\nsequential-vs-parallel"}
    R_context_bounded_delegation --> C_d4f3eadf
    R_dependency_graph_parallelism --> C_d4f3eadf
    C_be22cdd1{"C-be22cdd1\ncore-vs-aspect"}
    R_speculative_aspects_frozen --> C_be22cdd1
    R_entity_derived_requirement --> C_be22cdd1
    C_7f86e41d{"C-7f86e41d\noffload-vs-carry"}
    R_operator_prompt_from_substrate --> C_7f86e41d
    R_budget_measure --> C_7f86e41d
```

## Контролируемый словарь осей (этот домен)

| slug оси | описание |
|---|---|
| `agent-autonomy-vs-human-control` | How far the AI agent acts vs how strictly it presents/asks. Autonomy makes the loop fast; human control keeps invisibility from being AI-created. |
| `reviewability-vs-code-authority` | What form the resolver's signoff attaches to: the raw artifact under review (a JSON proposal file, byte-for-byte) vs a rendered projection trusted by construction (a Go-diff + dry-run render backed by mechanically proven byte-identity/append-only guarantees). Direct-artifact review needs no extra trust; rendered-projection review is faster and matches authorship-in-code but requires the resolver to trust the rendering mechanism, not just their own eyes. |
| `framework-purity-vs-helpfulness` | Content-free shipping (zero business data in src/hotam_spec) vs out-of-the-box utility for a fresh adopter. Purity is honest; helpfulness lowers adoption cost. |
| `core-vs-aspect` | What stays in the minimal framework core vs what becomes an opt-in pluggable aspect. Core costs every domain; aspects cost only those who load them. |
| `apparatus-weight-vs-coverage` | Heavy formal machinery (Z3 / Quint / mutation testing) catches more contradictions but slows the loop. Calibration rule: weight of apparatus ∝ cost of an unnoticed conflict. |
| `formalization-vs-prose` | Machine-checkable predicate (deterministic, narrow) vs EARS / free-prose claim (broad, ambiguous). Most claims are prose; the critical core is formalized. |
| `single-altitude-vs-multi-altitude` | Conflating the methodology's own concepts with the modeled domain's (Task-vs-Action; Conflict-as-methodology-node vs Conflict-as-business-event). Two altitudes must stay separable. |
| `offload-vs-carry` | Crystallize knowledge into the free substrate (graph + invariants + generated docs) vs hold it in expensive working context. Substrate knowledge is enforced/regenerable/addressable, so it does not count against an operator's context budget. |
| `horizontal-vs-vertical-relief` | Relieve operator context pressure by delegating/splitting the domain (horizontal) vs by crystallizing knowledge into the substrate (vertical). Splitting is for irreducible size; crystallizing is for un-offloaded knowledge. |
| `sequential-vs-parallel` | Coupled work (dependency edges between requirements/operators/entities) must be processed sequentially; independent sub-graphs can be delegated to parallel sub-operators. The dependency-graph topology — not a guess — decides which, and domains are split along lines of independence. |

## Подозрения на скрытые связи (эвристика для проверки ИИ)

Возможно, для пары требований нужен узел-связка, но он отсутствует. Это эвристическая заготовка отложенного детектора — подозрение для проверки, а не автоматически созданный конфликт.

_Подозрений нет._
