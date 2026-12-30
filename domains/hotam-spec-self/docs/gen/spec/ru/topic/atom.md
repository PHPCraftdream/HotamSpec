<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Атомы и записанные сценарии

[Содержание](../../../SPEC.ru.md)

## ClaimAuthority

ClaimAuthority — что домен объявляет о том, откуда берутся тексты требований.

**Поля:** Atoms (`bool`), FullDiscipline (`bool`), ScenarioClaims (`bool`)

<a id="rule-R-claim-authority-is-binding"></a>

### Текст требования обязан совпадать с тем, что даёт его доказательство, в домене самоисполняющихся атомов или в домене полной дисциплины, который берёт формулировки из сценариев

**Объект и операция:** `ClaimAuthority.IsBinding`

| Случай | Atoms | FullDiscipline | ScenarioClaims | Результат |
|---|---|---|---|---|
| authority-atoms | да | нет | нет | да |
| authority-scenarios | нет | да | да | да |
| authority-discipline-alone | нет | да | нет | нет |
| authority-without-discipline | нет | нет | да | нет |

**Исполненные проверки:** успешно 4; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-claim-authority-is-binding`

**Зачем:** Where claims come from proofs, a hand-written text must not differ from what the proof records. Full discipline alone is not consent to this, so domains that never asked keep their own wording.

**Код:** [`ClaimAuthority.IsBinding`](../../../../../../../internal/rules/domain.go) · **Доказано:** [`TestClaimAuthorityIsBinding`](../../../../../../../internal/rules/domain_test.go), `check_claim_matches_scenario`

## Body

Body — размер кода атома или его помощника.

**Поля:** Statements (`int`), Depth (`int`)

<a id="rule-R-body-fits-statement-limit"></a>

### Строгая форма ограничивает тело пятью операторами, считая вложенные

**Объект и операция:** `Body.FitsStatements`

| Случай | Statements | Depth | Результат |
|---|---|---|---|
| body-five-statements | 5 | 0 | да |
| body-six-statements | 6 | 0 | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-body-fits-statement-limit`

**Зачем:** A short body can be read whole against its claim.

**Код:** [`Body.FitsStatements`](../../../../../../../internal/rules/domain.go) · **Доказано:** [`TestBodyFitsStatements`](../../../../../../../internal/rules/domain_test.go), `check_atom_shape_strict`

<a id="rule-R-body-fits-branch-depth"></a>

### Строгая форма допускает один уровень ветвления

**Объект и операция:** `Body.FitsDepth`

| Случай | Statements | Depth | Результат |
|---|---|---|---|
| body-one-branch-level | 0 | 1 | да |
| body-nested-branch | 0 | 2 | нет |

**Исполненные проверки:** успешно 2; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-body-fits-branch-depth`

**Зачем:** Nested branches hide cases that the claim does not name.

**Код:** [`Body.FitsDepth`](../../../../../../../internal/rules/domain.go) · **Доказано:** [`TestBodyFitsDepth`](../../../../../../../internal/rules/domain_test.go), `check_atom_shape_strict`

## Требования

<a id="rule-R-atom-rule-page-reads-for-analyst"></a>

### `R-atom-rule-page-reads-for-analyst`

Созданная страница правил потребительского домена с самоисполняющимися атомами группирует правила по объекту, которому принадлежит их метод; объекты идут в порядке первого объявленного правила, у каждого показаны комментарий и экспортируемые поля. Каждое правило показано так: его фраза, операция домена, таблица выполненных примеров в порядке вызова (случай, опорные факты, ввод по полям, требуемый результат на языке читателя и, если случай не прошёл, что вернул код), его сценарии без отметок по шагам, число выполненных проверок и ссылка на техническое подтверждение. Id требований, статусы и пути тестов остаются в подтверждении. Спецификация, формулировки которой несут ключи разделов, сохраняет плоскую раскладку в порядке разделов со своими блоками значений, а собственный домен движка сохраняет техническую раскладку.

**Зачем:** A resolver signs a render, which is legitimate only when it speaks the resolver's language: for an analyst, the phrase plus examples from input to result (delegation DG-5). Ids, statuses and test paths stay in the evidence.

**Код:** [`analystGroups`](../../../../../../../internal/gate/spec_analyst.go), [`renderAnalystTable`](../../../../../../../internal/gate/spec_analyst.go), [`renderNormativeRequirementAt`](../../../../../../../internal/gate/spec_normative.go) · **Доказано:** [`TestAnalystPageGroupsRulesByObjectWithExamples`](../../../../../../../internal/gate/spec_analyst_test.go), [`TestAnalystPageKeepsSectionedSpecificationFlat`](../../../../../../../internal/gate/spec_analyst_test.go), [`TestAnalystCellReadsValuesInTheReadersTerms`](../../../../../../../internal/gate/spec_analyst_test.go), [`TestSpecLocalizedAtomSteps`](../../../../../../../internal/gate/spec_localized_atom_test.go) · **Опирается на:** [`R-authored-spec-projections-are-derived`](document.md#rule-R-authored-spec-projections-are-derived), [`R-speak-domain-register-by-default`](conduct.md#rule-R-speak-domain-register-by-default)

<a id="rule-R-atom-shape-strict-own-obligations"></a>

### `R-atom-shape-strict-own-obligations`

Домен, в манифесте которого объявлено atom_shape:"strict", принимает ещё одну структурную обязанность для каждого доказанного атома и каждого достижимого из него помощника: не больше 5 операторов, считая вложенные, и не больше одного уровня ветвления; без циклов, горутин, defer и select; без записи через получатель-указатель; вызовы только к атомам, к помощникам той же формы и к стандартной библиотеке. Атом или помощник с директивой Go //hotam:composite <причина> освобождён, директива не попадает в его фразу, а what-now показывает его как долг формы. check_atom_shape_strict требует этого ТОЛЬКО под собственным переключателем, а check_atom_shape_ratchet делает переключатель односторонним. Обязанность структурная: делает ли код то, что говорит фраза, решает прочтение пары.

**Зачем:** An analyst trusts a generated requirement only if a reader sees at a glance that the method does what its sentence says. Branching rule methods stay allowed elsewhere, so shortness is its own opt-in, with an escape for a deliberately composite atom. A documented method no test records is a helper, checked as part of the atom that calls it.

**Доказано:** `check_atom_shape_strict`, `check_atom_shape_ratchet`, `TestExternal_StrictAtomShape` · **Опирается на:** [`R-self-executing-atoms-own-structural-obligations`](#rule-R-self-executing-atoms-own-structural-obligations), [`R-opt-in-trigger-owns-its-own-obligations`](opt-in.md#rule-R-opt-in-trigger-owns-its-own-obligations)

<a id="rule-R-claim-matches-its-scenario"></a>

### `R-claim-matches-its-scenario`

В домене, который берёт формулировки из доказательств (self_executing_atoms либо discipline "full" вместе с claim_authority "scenario"), формулировка требования с verified_by совпадает с текстом, который записали его пройденные тесты.

**Зачем:** The recorded text is the source of the claim; a claim edited by hand, or a scenario edited without a sync, is drift. Discipline "full" alone is not consent to this.

**Доказано:** `check_claim_matches_scenario` · **Опирается на:** [`R-scenario-spec-obligations-mechanically-enforced`](opt-in.md#rule-R-scenario-spec-obligations-mechanically-enforced)

<a id="rule-R-entity-type-realized-by-go-symbol-never-generated"></a>

### `R-entity-type-realized-by-go-symbol-never-generated`

EntityType может объявить model_symbol с именем типа Go из написанного вручную spec/model/ домена, который его воплощает. Первоисточник — тип Go, а EntityType — лишь ссылка на него в графе. Методология никогда не создаёт структуру Go, методы жизненного цикла или тесты переходов ИЗ EntityType: направление всегда от кода Go к графу, никогда наоборот (docs/AUTHORED-SPEC-CONTRACT.md, "History: leaving gen-code").

**Зачем:** Go code is the source of truth, so an EntityType points at its type, never the reverse (generating Go from spec was rejected). The check proves only that a declared model_symbol resolves; it does not prove the ban on generation.

**Доказано:** `check_entity_type_model_symbol_resolves`

<a id="rule-R-gaps-hints-what-examples-leave-out"></a>

### `R-gaps-hints-what-examples-leave-out`

hotam gaps показывает каждый атом с его методом и записанными примерами и подсказывает, ничего не блокируя, чего примеры не показали; с --model он показывает, какие поля, состояния и операции модели не покрыты ни одним атомом и какие объекты в одном состоянии выписаны в нескольких тестах.

**О состоянии, которого нет в примерах, спрашивают, пока его не покажут**

- Дано: читатель, который бывает открыт, приостановлен или закрыт, и примеры, где приостановленного нет
- Когда перечисляют пробелы модели
- Тогда названо состояние «приостановлен» — **выполнено**
- Когда добавляют пример с приостановленным читателем
- Тогда состояние «приостановлен» больше не названо — **выполнено**

**Зачем:** An analyst accepts requirements generated from atoms, so the agent writing them must see while writing what the examples have not shown. The command only advises: a gap the business has not decided is a question for the analyst, never a violation or a value to invent. A helper line counts as reached if any atom using it reaches it, to avoid false gaps.

**Код:** [`Collect`](../../../../../../../internal/gaps/gaps.go), [`BuildModelMap`](../../../../../../../internal/gaps/modelmap.go) · **Доказано:** [`TestModelMap_AsksForTheStateNoExampleShows`](../../../../../../../internal/gaps/gaps_test.go), [`TestCollect_HintsWhatTheExamplesLeaveOut`](../../../../../../../internal/gaps/gaps_test.go), [`TestCollect_FullExamplesLeaveNoHint`](../../../../../../../internal/gaps/gaps_test.go), [`TestCollect_SelectsByIDAndByChange`](../../../../../../../internal/gaps/gaps_test.go), [`TestBuildModelMap`](../../../../../../../internal/gaps/gaps_test.go), [`TestModelMap_NamesTheStateSeveralTestsWriteOut`](../../../../../../../internal/gaps/shared_states_test.go) · **Опирается на:** [`R-structural-floor-vs-mirror-audit`](proof.md#rule-R-structural-floor-vs-mirror-audit)

<a id="rule-R-recorder-fact-tolerance-and-wrapped-errors"></a>

### `R-recorder-fact-tolerance-and-wrapped-errors`

hotamspec.Fact принимает результат с плавающей точкой, который отличается от want не больше чем на объявленный WithTolerance, и записывает ожидаемое значение как "want ± tolerance"; он отвергает эту опцию вместе с WithCase, с Holds, с результатом не с плавающей точкой и с отрицательным или не конечным допуском. Ненулевая ошибка в want совпадает с любой полученной ошибкой, которая её оборачивает (errors.Is); в остальном ошибки сравниваются по типу и сообщению.

**Зачем:** Amounts computed through floating point could only be proven by an atom that hid its own tolerance, and a sentinel error returned with added context failed against itself (docs/PLAN-analyst-atoms.md, Э7, T-23). A rule case keeps exact typed comparison, so the tolerance is fact-only. Matching a wrapped sentinel only loosens: no green test turns red, which keeps the universality corpus's promise. A nil slice and an empty slice of one type stay equal, since both mean no items.

**Код:** [`WithTolerance`](../../../../../../../internal/recorder/canon/hotamspec.go), [`errorMatches`](../../../../../../../internal/recorder/canon/hotamspec.go) · **Доказано:** [`TestFact_WithTolerance`](../../../../../../../internal/recorder/canon/display_test.go), [`TestFact_ErrorMatchesWrappedSentinel`](../../../../../../../internal/recorder/canon/display_test.go) · **Опирается на:** [`R-vendored-recorder-matches-engine-canon`](#rule-R-vendored-recorder-matches-engine-canon)

<a id="rule-R-recorder-renders-struct-by-field"></a>

### `R-recorder-renders-struct-by-field`

Рекордер hotamspec показывает структуру, у которой все поля экспортируемые и нет методов String, Error и Format, по полям в порядке объявления, как {Name:value Other:value}, а её типизированное значение записывает объектом с именами полей, поэтому ввод вроде WithInput(Transfer{From: 1, To: 2}) показывает, что было подано. Структура с неэкспортируемым полем или собственным текстом сохраняет вид из fmt, а типизированное значение ошибки — её сообщение.

**Зачем:** The analyst reads examples as input and result (docs/PLAN-analyst-atoms.md, Э3, T-17). Before this, a struct input rendered as fmt's {1 2} and its typed value as that same text, so the rule page could not show the input by field, and an error behind a pointer recorded its private fields ({unknown country}) instead of its message. Every field is shown, so field-wise equality is as strict as the old %v text; types still have to match.

**Код:** [`renderValue`](../../../../../../../internal/recorder/canon/hotamspec.go), [`typedValue`](../../../../../../../internal/recorder/canon/hotamspec.go) · **Доказано:** [`TestRenderValue_StructByField`](../../../../../../../internal/recorder/canon/display_test.go), [`TestTypedValue_StructIsAnObject`](../../../../../../../internal/recorder/canon/display_test.go), [`TestWithInput_StructShowsWhatWentIn`](../../../../../../../internal/recorder/canon/display_test.go), [`TestStructEqualityStaysFieldStrict`](../../../../../../../internal/recorder/canon/display_test.go), [`TestTypedValue_ErrorIsItsMessage`](../../../../../../../internal/recorder/canon/display_test.go) · **Опирается на:** [`R-vendored-recorder-matches-engine-canon`](#rule-R-vendored-recorder-matches-engine-canon)

<a id="rule-R-self-executing-atoms-own-structural-obligations"></a>

### `R-self-executing-atoms-own-structural-obligations`

Домен, явно объявивший self_executing_atoms:true, принимает три структурные обязанности. У каждого выполненного метода есть непустая первая фраза комментария, и явный заголовок ей не противоречит. Каждый такой метод не имеет аргументов и возвращает один результат: прежние факты-значения возвращают ровно одно выражение, предикаты Holds возвращают bool и могут ветвиться, явные типизированные методы-правила тоже могут ветвиться. Каждый Fact несёт ровно один связанный метод, не замыкание и не несколько методов сразу. check_fact_method_has_phrase, check_fact_method_atomic и check_one_subject_per_fact требуют этого только под этим отдельным переключателем, а не под уже включёнными discipline, claim-authority, public-surface-authority или scenario-authority. Эти проверки устанавливают соответствие структуры, а не смысловое доказательство формулировки.

**Зачем:** Claims and traceability are derived from executed methods, so phrase, shape and single-subject checks keep that derivation honest. They are not a semantic audit. The duty has its own self_executing_atoms trigger, leaving other domains unchanged.

**Доказано:** `check_fact_method_has_phrase`, `check_fact_method_atomic`, `check_one_subject_per_fact` · **Опирается на:** [`R-opt-in-trigger-owns-its-own-obligations`](opt-in.md#rule-R-opt-in-trigger-owns-its-own-obligations)

<a id="rule-R-vendored-ontology-matches-engine-canon"></a>

### `R-vendored-ontology-matches-engine-canon`

Минимальная копия онтологии в домене, если она есть в \<domainDir>/spec/hotamontology/requirement.go и/или \<domainDir>/spec/hotamontology/registry.go, побайтно (после баннера) совпадает с каноническим пакетом движка internal/ontology/canon. Поэтому каждый домен, который описывает требования в коде Go, опирается на ту же структуру, что объявляет и создаёт сам движок, а не на устаревшую, исправленную на месте или иначе разошедшуюся копию. check_ontology_vendor_current (internal/invariants/ontology_vendor_check.go) проверяет это сравнением sha256 каждого файла с каноном движка, отдельно по файлам, и молчит в домене, где копии ещё нет (нет файла ни по одному из путей).

**Зачем:** A domain's spec/ is a separate module, so the ontology mirror is vendored; a drifted copy would corrupt the projection of the domain's requirements onto its graph. Each file is checked separately, and a domain without the mirror is not affected.

**Доказано:** `check_ontology_vendor_current` · **Опирается на:** [`R-vendored-recorder-matches-engine-canon`](#rule-R-vendored-recorder-matches-engine-canon)

<a id="rule-R-vendored-recorder-matches-engine-canon"></a>

### `R-vendored-recorder-matches-engine-canon`

Копия рекордера сценариев в домене, если она есть в \<domainDir>/spec/hotamspec/hotamspec.go, побайтно (после баннера) совпадает с каноническим исходником движка (internal/recorder/canon). Поэтому каждый домен, который использует сценарии, работает по ТОМУ ЖЕ контракту, что объявляет и создаёт сам движок, а не по устаревшей, исправленной на месте или разошедшейся копии. check_recorder_current (internal/invariants/recorder_check.go) проверяет это сравнением sha256 файла с каноном движка и ничего не требует от домена, где рекордера ещё нет.

**Зачем:** A domain compiles its own vendored copy of the recorder, so without an integrity check it could drift (partial update, local patch, stale vendoring) and produce artifacts under a contract the engine does not document. The check does nothing when there is no vendored file.

**Доказано:** `check_recorder_current` · **Опирается на:** [`R-authored-spec-projections-are-derived`](document.md#rule-R-authored-spec-projections-are-derived)
