<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# CLAUDE.md — то, что агент читает первым

[Содержание](../../../SPEC.ru.md)

## Placement

Placement — статус требования и то, описывает ли оно внутренние механизмы фреймворка.

**Поля:** Status (`string`), Plumbing (`bool`)

<a id="rule-R-constitution-separates-plumbing"></a>

### В указатель конституции входят утверждённые требования, кроме внутренних механизмов фреймворка

**Объект и операция:** `Placement.IsIndexed`

| Случай | Status | Plumbing | Результат |
|---|---|---|---|
| index-business | SETTLED | нет | да |
| index-plumbing | SETTLED | да | нет |
| index-draft | DRAFT | нет | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-constitution-separates-plumbing`

**Зачем:** Most settled requirements of hotam-spec-self guarantee the framework's own machinery rather than business claims the operator mediates, so they move to FRAMEWORK-INVARIANTS.md. This is presentation only: no status changes and nothing is dropped from REQUIREMENTS.md.

**Код:** [`Placement.IsIndexed`](../../../../../../../internal/rules/crystal.go) · **Доказано:** [`TestPlacementIsIndexed`](../../../../../../../internal/rules/crystal_test.go), `TestFrameworkPartitionPreservesSettledObligationsAndExcludesDrafts`

<a id="rule-R-placement-is-framework-invariant"></a>

### Утверждённое требование о внутренних механизмах фреймворка перечислено на странице его инвариантов

**Объект и операция:** `Placement.IsFrameworkInvariant`

| Случай | Status | Plumbing | Результат |
|---|---|---|---|
| invariants-plumbing | SETTLED | да | да |
| invariants-business | SETTLED | нет | нет |
| invariants-draft | DRAFT | да | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-placement-is-framework-invariant`

**Зачем:** Guarantees of the framework's own machinery are kept out of the constitution index, so they need their own page. Without it they would drop out of the reader's view.

**Код:** [`Placement.IsFrameworkInvariant`](../../../../../../../internal/rules/crystal.go) · **Доказано:** [`TestPlacementIsFrameworkInvariant`](../../../../../../../internal/rules/crystal_test.go), `TestFrameworkPartitionPreservesSettledObligationsAndExcludesDrafts`

## Abridged

Abridged — текст и краткое изложение, которое дал автор, если оно есть.

**Поля:** Text (`string`), Summary (`string`)

<a id="rule-R-crystal-carries-short-form"></a>

### Краткая форма текста — его изложение; если его нет — первое предложение, когда ясно, где оно кончается; иначе весь текст

**Объект и операция:** `Abridged.Short`

| Случай | Вход | Результат |
|---|---|---|
| short-summary | Summary: The short version, Text: First sentence. Second sentence. | The short version |
| short-first-sentence | Summary: "", Text: Ship weekly. Verify everything. | Ship weekly. |
| short-decimal | Summary: "", Text: The value is 3.14 exactly | The value is 3.14 exactly |
| short-abbreviation | Summary: "", Text: Compare e.g. The first release. | Compare e.g. The first release. |
| short-listed-abbreviation | Summary: "", Text: See Vol. Two covers it. | See Vol. Two covers it. |
| short-person-title | Summary: "", Text: Ask Mrs. Smith first. | Ask Mrs. Smith first. |
| short-no-capital-follows | Summary: "", Text: Ship weekly. 2 reviewers sign each release. | Ship weekly. 2 reviewers sign each release. |
| short-chinese-sentence | Summary: "", Text: 先发布。再验证。 | 先发布。 |
| short-quote-inside-a-sentence | Summary: "", Text: 他说“好。”然后走了。 | 他说“好。”然后走了。 |
| short-list-number | Summary: "", Text: 1. Open the file. Read it. | 1. Open the file. |
| short-nested-list-number | Summary: "", Text: 1.1. Open the file. Read it. | 1.1. Open the file. |
| short-two-letter-word | Summary: "", Text: We say no. Then we stop. | We say no. Then we stop. |

**Исполненные проверки:** успешно 12; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-crystal-carries-short-form`

**Зачем:** Resolver verdict 2026-07-05: what gets truncated must instead have a short version. A mid-word cut looks like knowledge but is an illusion. This governs crystal rendering, not CLI previews. The end is plain when a capital letter or a new line follows it, or when the mark is a full-width one; it is not after a known abbreviation, a word of one or two letters or a number that opens the text.

**Код:** [`Abridged.Short`](../../../../../../../internal/rules/text.go) · **Доказано:** [`TestAbridgedShort`](../../../../../../../internal/rules/text_test.go), `TestShortForm_SummaryPriority`, `TestFirstWholeSentence_SentenceBoundary`, `TestShortForm_NoMidWordEllipsis`, `TestSummaryForTarget`, `TestDomainPulse_SummaryPreferredWhenTargetResolves`, `TestDomainPulse_LongMessageUsesFirstSentence`

## Требования

<a id="rule-R-agent-context-md-current"></a>

### `R-agent-context-md-current`

Закоммиченный docs/gen/AGENT-CONTEXT.md домена, раз созданный, побайтно совпадает со свежим результатом hotam gen-spec для текущего графа. В него входит ТОТ ЖЕ снимок нарушений публикации, который gen-spec подставляет в файл (сводка состояния и верхние действия), и никогда не полный набор AllViolations до записи: его сигналы о файлах на диске та же публикация делает неверными. Это проверяет check_agent_context_md_current; домен, где файла никогда не было, ничего не обязан.

**Зачем:** Without a freshness check `all-violations` could return 0 while the committed file lists violations. It must embed the publication snapshot, because signals computed before publishing are made false by the same run, and an unrelated transient disk projection must not fire the check.

**Доказано:** `check_agent_context_md_current`

<a id="rule-R-claude-md-current"></a>

### `R-claude-md-current`

Закоммиченный корневой или местный CLAUDE.md домена, если проект принял кристалл, держит созданную часть (всё до строки-маркера постоянных заметок включительно) побайтно равной свежему результату hotam gen-spec для текущего графа; это проверяет check_domain_claude_md_current. Написанное оператором ниже маркера проверка не трогает.

**Зачем:** The crystal is what every session reads first, so a stale one misleads silently. Operator notes below the marker line are deliberately ignored.

**Доказано:** `check_domain_claude_md_current`

<a id="rule-R-live-state-md-current"></a>

### `R-live-state-md-current`

Закоммиченный docs/gen/live-state.md домена, если он вообще создаётся, побайтно совпадает со свежим результатом hotam gen-spec для текущего графа. В него входит ТОТ ЖЕ снимок нарушений публикации, который gen-spec подставляет в файл, а дата берётся та, что стоит в самом файле (`- **generated:** <дата>`), поэтому неизменённый файл не устаревает в полночь. Это проверяет check_live_state_md_current; домен, где файл не создаётся (пустой граф или явно объявленные языки), ничего не обязан.

**Зачем:** The committed file could be overwritten with garbage and no check noticed. The render depends on today's date, so the file stamps its generation date and is compared as of that date.

**Доказано:** `check_live_state_md_current`

<a id="rule-R-orientation-faq-answerable"></a>

### `R-orientation-faq-answerable`

На каждый вопрос для новичка, который домен объявил в orientation_faq, ответ есть в его созданном кристалле или в одной ссылке от него, а ответ с объявленной проверкой assert верен для текущего графа. Домен без вопросов ничего не обещает.

**Зачем:** Fast orientation must be a mechanical guarantee: declared onboarding answers must not silently disappear when a crystal is rewritten or a doc moved. Keywords and links prove only that text is present, not that it is still true, so an answer may add an assert over the live graph. Without a declared list there is no promise.

**Доказано:** `check_orientation_faq_answered`

<a id="rule-R-claude-md-live-state-generated"></a>

### `R-claude-md-live-state-generated`

Живые числа в CLAUDE.md (верхнее действие, долг, размер графа, запас кристалла, контекст) создаёт gen-spec в блоке между маркерами; их никогда не пишут руками.

**Зачем:** Commit 36ceabd hand-wrote 'Today: 15 unenforced' into CLAUDE.md — the auto-loaded file — and it drifted to 16 within one phase. The U5 lesson (single source + generated mirror) applied to the operator's own crystal. gen_spec is the 'hook that updates it with the logic run'.

**Доказано:** `TestBuildLiveState_RendersOnFixture`

<a id="rule-R-claude-md-tree-of-crystals"></a>

### `R-claude-md-tree-of-crystals`

Когда размер корневого CLAUDE.md по мере CRYSTAL_CHARS подходит к объявленному пределу оператора, оператор переносит разделы во вложенные кристаллы <подкаталог>/CLAUDE.md, а в корне оставляет заголовок и указание, когда читать: получается дерево кристаллов, по одному на поддомен.

_Ещё не принято: DRAFT._

**Зачем:** The delegation hierarchy is naturally a tree of crystals, loaded by directory. The splitting mechanism is premature until resident size approaches the host cap, by the same CRYSTAL_CHARS measure the operator already checks.

**Пока не доказано**

<a id="rule-R-operator-prompt-from-substrate"></a>

### `R-operator-prompt-from-substrate`

В CLAUDE.md, инструкции оператора, есть созданный блок CONSTITUTION: он перечисляет утверждённые требования, не повторяя их формулировок.

**Зачем:** The operator prompt is generated from the graph, not hand-maintained, so what the operator reads cannot drift from the substrate. The crystal carries only a per-category summary to save context; the full roster stays on disk.

**Доказано:** `TestRenderClaudeMDFromTemplate_SingleDomainConsolidatesToOneCrystal`, `TestConstitutionIsAnIndexNotACatalog`

<a id="rule-R-crystal-is-claude-md"></a>

### `R-crystal-is-claude-md`

Кристаллизованный субстрат каждого оператора — его собственный файл CLAUDE.md.

**Зачем:** The harness auto-loads CLAUDE.md, which makes it the natural crystal location. This is a naming decision that a test could only restate.

**Судит человек**

<a id="rule-R-crystal-reload-by-reference"></a>

### `R-crystal-reload-by-reference`

Оператор перечитывает свой кристалл (CLAUDE.md) по ссылке, а не носит его содержимое в рабочем контексте.

**Зачем:** Re-carrying wastes context budget; reloading by reference is the offload instrument. RECLASSIFIED 2026-07-13: enforceability ENFORCEABLE -> INHERENTLY_PROSE (agent consultation, fm) -- this describes runtime behavior of a live agent's own working-context management, which is unobservable to this repository's test suite by construction: no test process can inspect what a session's context window is carrying versus re-fetching.

**Судит человек**

<a id="rule-R-crystal-tree-hierarchy"></a>

### `R-crystal-tree-hierarchy`

Иерархия делегирования — дерево кристаллов CLAUDE.md, по одному на оператора, и каждый ограничен бюджетом контекста своего оператора.

**Зачем:** The tree structure mirrors the delegation hierarchy and is natively supported by Claude Code nested CLAUDE.md loading.

**Пока не доказано, ждёт:** blocked on the create_agent/spawn_agent/invoke_agent tools (Planned) — no second operator exists to form a tree

<a id="rule-R-agent-map-generated"></a>

### `R-agent-map-generated`

Когда появляются каталоги агентов, блок AGENT-MAP в CLAUDE.md перечисляет каждого агента (domains/\<name>/agents/\<agent>/): его PURPOSE, префиксы SCOPE, число утверждённых атомов в его области, число личных и общих инструментов и путь к кристаллу.

**Зачем:** The operator needs an automatic map of delegated authority, and hand-kept agent registries drift. Today the block is a fixed empty-state placeholder: no code or test reads `domains/<name>/agents/`, and no agent exists yet.

**Пока не доказано, ждёт:** blocked on agent scaffolding (create_agent, Planned); the block is a fixed empty-state text and lists no agents

<a id="rule-R-domain-map-generated"></a>

### `R-domain-map-generated`

В корневом `CLAUDE.md` есть блок DOMAIN-MAP: он перечисляет каждый `domains/<name>/` с id, описанием, целями, директором, путём и тремя числами: принятых требований, обеспеченных и самоисполняемых атомов.

**Зачем:** The operator must be able to discover every domain without reading each graph, and generation keeps the block from drifting from the directory layout. The counts are apart because one number called atoms used to stand for all accepted requirements and overstated how much of a specification executes itself.

**Доказано:** `TestRenderDomainMapBlock_KnownDomainCarriesAllSixFields`

<a id="rule-R-root-claude-md-is-sentinel-only"></a>

### `R-root-claude-md-is-sentinel-only`

Корневой CLAUDE.md и его двойники AGENTS.md и GEMINI.md создаёт gen-spec из шаблона, в теле которого только краткая шапка фреймворка и созданные блоки между маркерами, без написанного руками текста между ними.

**Зачем:** Hand-written prose drifts; the root is a thin shell that gen-spec rewrites wholesale from the template and the graph, so hand edits between sentinels do not survive.

**Доказано:** `TestRenderClaudeMDFromTemplate_NoProseBetweenSentinels`

<a id="rule-R-three-cipher-pulse-structurally-injected"></a>

### `R-three-cipher-pulse-structurally-injected`

Сводка из трёх показателей (верхнее действие, долг, контекст) есть в созданном блоке LIVE-STATE.

**Зачем:** A pulse that is always present keeps the operator from forgetting to orient. It is only rendered in LIVE-STATE: there is no automatic per-turn hook, so the operator reads it by hand.

**Доказано:** `TestBuildLiveState_ThreeCipherPulsePresent`

<a id="rule-R-claude-md-consolidates-when-single-agent"></a>

### `R-claude-md-consolidates-when-single-agent`

Пока в репозитории один домен и нет подагентов, корневой CLAUDE.md содержит все блоки инструкции оператора.

**Зачем:** Splitting the operator prompt before a second concurrent operator needs its own crystal is premature: scaffold files nobody reads would have to be kept in sync.

**Доказано:** `TestRenderClaudeMDFromTemplate_SingleDomainConsolidatesToOneCrystal`

<a id="rule-R-claude-md-template-driven"></a>

### `R-claude-md-template-driven`

CLAUDE.md создаётся подстановкой готового содержания вместо <!-- mind --> и <!-- business --> в CLAUDE.md.template.txt; остальной текст шаблона сохраняется дословно.

**Зачем:** Editing many marker pairs inside an existing file risked clobbering hand-written notes. Substituting only two placeholders keeps every other line, including human notes, through each regeneration, with the same anti-drift guarantee for the generated parts.

**Доказано:** `TestRenderClaudeMDFromTemplate_SubstitutesPlaceholdersPreservesRest`

<a id="rule-R-operator-crystal-embeds-thinking-distilled"></a>

### `R-operator-crystal-embeds-thinking-distilled`

При полном профиле генерации (собственные домены движка; облегчённый профиль потребителя блок мышления пропускает) CLAUDE.md оператора содержит по одному предложению-правилу на каждую тему мышления (из Section.Canon, через shortForm) и ссылку на domains/\<domain>/docs/gen/thinking/\<slug>.md, а не многострочную выжимку правила и обоснования.

**Зачем:** Embedding multi-paragraph rule-and-why text for every topic costs too much resident context. One rule sentence from Section.Canon, the same registry the full thinking docs are generated from, keeps a single source and leaves the detail on disk.

**Доказано:** `TestRenderEmbeddedThinkingBlock_DistillsCanonPerSection`, `TestRenderEmbeddedThinkingBlock_NoMidWordTruncation`, `TestRenderEmbeddedThinkingBlock_CrystalWithinBudget`

<a id="rule-R-operator-crystal-embeds-tools-distilled"></a>

### `R-operator-crystal-embeds-tools-distilled`

При полном профиле генерации (собственные домены движка; облегчённый профиль потребителя блок инструментов пропускает и framework/tools/ не пишет) CLAUDE.md оператора содержит блок EMBEDDED-TOOLS: в нём число инструментов со статусами Implemented и Planned из реестра methodology.Tool и отсылка к `hotam -h`, `hotam status --json`, `hotam req`, `hotam brief` и framework/tools/INDEX.md за подробностями. Это краткий указатель, а не пересказ каждого инструмента.

**Зачем:** The per-tool list repeats what hotam -h, hotam req and hotam brief give on demand, so the resident crystal keeps only the counts (the size of the tool surface) and pointers. The block is still rendered from the registry, never maintained by hand.

**Доказано:** `TestRenderEmbeddedToolsBlock_PointerOneLiner`

<a id="rule-R-crystal-carries-role-seed"></a>

### `R-crystal-carries-role-seed`

При полном профиле генерации блок OPERATOR-ROLE кристалла называет область оператора, его роль хранителя согласованности между спецификацией, тестами и намерением бизнеса и порождающий закон методологии.

**Зачем:** The operator's identity (requirements as executable code, guarded for consistency of spec, tests and business intent) must be the first resident content. It is generated, so the root stays free of hand-written prose and the same seed can narrow to a sub-operator.

**Доказано:** `TestRenderOperatorRoleBlock_CarriesScopeGuardianLaw` · **Опирается на:** [`R-crystal-is-claude-md`](#rule-R-crystal-is-claude-md)

<a id="rule-R-crystal-carries-mediation-loop"></a>

### `R-crystal-carries-mediation-loop`

При полном профиле генерации блок MEDIATION-LOOP кристалла называет шесть шагов обработки ввода (ORIENT, LOCATE, CONFRONT, TRANSLATE, PRESENT, LAND) и упоминает только зарегистрированные команды hotam.

**Зачем:** The loop is the operator's procedure for any input and binds its role to real commands, so it stays executable rather than aspirational; a pass that writes nothing is a valid conclusion.

**Доказано:** `TestRenderMediationLoopBlock_NamesSixStepsAndRealTools` · **Опирается на:** [`R-agent-never-lost`](attention.md#rule-R-agent-never-lost), [`R-ai-presents-not-decides`](decision.md#rule-R-ai-presents-not-decides)

<a id="rule-R-crystal-carries-recursion-seed"></a>

### `R-crystal-carries-recursion-seed`

При полном профиле генерации (собственные домены движка; облегчённый профиль потребителя этот блок пропускает) корневой CLAUDE.md содержит созданный блок OPERATOR-RECURSION, где описано, как порождать подоператора: то же семя, суженное до части области.

**Зачем:** Recursion is a capability of the sole operator, not a set of files: while there is one domain and no active sub-agent, agent crystals must not exist, so the crystal describes how to spawn, with a narrower scope and a conclusions-only return. The spawn commands are not built yet.

**Доказано:** `TestRenderOperatorRecursionBlock_SameSeedNarrowed` · **Опирается на:** [`R-context-bounded-delegation`](operator.md#rule-R-context-bounded-delegation), [`R-sub-agent-crystal-triad`](delegation.md#rule-R-sub-agent-crystal-triad)

<a id="rule-R-constitution-is-index"></a>

### `R-constitution-is-index`

Конституция — указатель, а не каталог: формулировок требований она не повторяет, docs/gen/AGENT-CONTEXT.md перечисляет вошедшие в неё утверждённые требования по id, а полные формулировки остаются в docs/gen/REQUIREMENTS.md.

**Зачем:** The crystal is a seed plus indexes: full claims already live in REQUIREMENTS.md and enforcement detail in UNENFORCED.md, and repeating them doubled the block. Every settled anchor stays resident for the CONFRONT scan, without truncated claim text.

**Доказано:** `TestConstitutionIsAnIndexNotACatalog`

<a id="rule-R-domain-map-shows-pulse"></a>

### `R-domain-map-shows-pulse`

Блок DOMAIN-MAP корневого CLAUDE.md для каждого домена содержит строку об открытых действиях: сколько их и какое верхнее.

**Зачем:** A summary that diagnoses only the pinned domain hides open conflicts in the other domains, so 'every contradiction is visible' would be false for the repository as a whole. Generating the line keeps it in step with real graph state.

**Доказано:** `TestRenderDomainMapBlock_EntryCarriesOpenActionsPulse`

<a id="rule-R-unmeasured-cipher-names-host-boundary"></a>

### `R-unmeasured-cipher-names-host-boundary`

Пока показатель контекста не измерен (UNMEASURED), созданный блок LIVE-STATE честно объясняет, что для измерения рабочего контекста нужно содействие среды запуска, которую фреймворк не трогает, и не называет команды, которую следовало бы вызвать.

**Зачем:** Measuring working context needs cooperation from the host's statusline or global configuration, which the framework will not touch (resolver verdict 2026-07-05). Naming a command that does not exist would be dishonest, so the line states the boundary. It measures only if the local stdin payload honestly carries ctx_pct.

**Доказано:** `TestBuildLiveState_ContextLineNamesHostBoundaryNoCommand`
