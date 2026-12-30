<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# REQUIREMENTS.md — Реестр требований и методология (Hotam-Spec)

Создано по исполняемой модели: описание методологии берётся из собственного реестра фреймворка (RULE + `Canon:§` + WHY), а список ниже — из `domains/<name>/graph.json`. Источник истины — код и граф; текст генерируется и не может расходиться с моделью.

---

## Реестр требований

| id | статус | владелец | допущения | формулировка |
|---|---|---|---|---|
| `R-acceptance-changed-since-is-shown` | УТВЕРЖДЕНО | `framework-author` | — | Как только в домене есть хотя бы одна приёмка, hotam mirror todo и полоса hotam what-now перечисляют атомы, у которых последней приёмки нет или она не SIGNED, и приёмки, данные для хэша пары, который уже не текущий (изменено после приёмки). Домену без единой приёмки строка о приёмке в полосе не показывается. |
| `R-acceptance-recorded-against-the-pair` | УТВЕРЖДЕНО | `framework-author` | — | hotam mirror accept записывает приёмку правила человеком: запись SIGNED в gate_signoffs на этапе acceptance с id этой заинтересованной стороны, её словами дословно и текущим хэшем пары правила как подтверждением; запись проходит через транзакционный land. Команда отвергает человека, который не является заинтересованной стороной домена, пустые слова, отклонённое или неизвестное требование, отсутствующий хэш показанной пары и хэш, который уже не текущий. |
| `R-agent-context-md-current` | УТВЕРЖДЕНО | `framework-author` | — | Закоммиченный docs/gen/AGENT-CONTEXT.md домена, раз созданный, побайтно совпадает со свежим результатом hotam gen-spec для текущего графа. В него входит ТОТ ЖЕ снимок нарушений публикации, который gen-spec подставляет в файл (сводка состояния и верхние действия), и никогда не полный набор AllViolations до записи: его сигналы о файлах на диске та же публикация делает неверными. Это проверяет check_agent_context_md_current; домен, где файла никогда не было, ничего не обязан. |
| `R-agent-never-lost` | УТВЕРЖДЕНО | `ai-agent` | A-stakeholders-care | `hotam what-now` всегда отвечает следующим действием или спокойным «граф чист», когда делать нечего. |
| `R-atom-rule-page-reads-for-analyst` | УТВЕРЖДЕНО | `framework-author` | — | Созданная страница правил потребительского домена с самоисполняющимися атомами группирует правила по объекту, которому принадлежит их метод; объекты идут в порядке первого объявленного правила, у каждого показаны комментарий и экспортируемые поля. Каждое правило показано так: его фраза, операция домена, таблица выполненных примеров в порядке вызова (случай, опорные факты, ввод по полям, требуемый результат на языке читателя и, если случай не прошёл, что вернул код), его сценарии без отметок по шагам, число выполненных проверок и ссылка на техническое подтверждение. Id требований, статусы и пути тестов остаются в подтверждении. Спецификация, формулировки которой несут ключи разделов, сохраняет плоскую раскладку в порядке разделов со своими блоками значений, а собственный домен движка сохраняет техническую раскладку. |
| `R-atom-shape-strict-own-obligations` | УТВЕРЖДЕНО | `framework-author` | — | Домен, в манифесте которого объявлено atom_shape:"strict", принимает ещё одну структурную обязанность для каждого доказанного атома и каждого достижимого из него помощника: не больше 5 операторов, считая вложенные, и не больше одного уровня ветвления; без циклов, горутин, defer и select; без записи через получатель-указатель; вызовы только к атомам, к помощникам той же формы и к стандартной библиотеке. Атом или помощник с директивой Go //hotam:composite <причина> освобождён, директива не попадает в его фразу, а what-now показывает его как долг формы. check_atom_shape_strict требует этого ТОЛЬКО под собственным переключателем, а check_atom_shape_ratchet делает переключатель односторонним. Обязанность структурная: делает ли код то, что говорит фраза, решает прочтение пары. |
| `R-authored-prose-no-live-tallies` | ЧЕРНОВИК | `framework-author` | — | Обоснование (why) процесса или шага, цели и устав в манифесте НЕ содержат статусов на дату и живых подсчётов по этапам: таким фактам место в создаваемых документах. |
| `R-authored-spec-layer-progression` | УТВЕРЖДЕНО | `framework-author` | — | Написанное вручную покрытие spec/ домена растёт слоями, от общего к частному, — тот же порядок «сначала скелет», который R-domain-founded-in-wave-order задаёт для закладки графа: (1) МОДЕЛИ — сначала весь скелет объектной модели домена, каждый агрегат, сущность и объект-значение, прежде чем прорабатывать любой из них; (2) ПОЛЯ — затем поля каждой модели; (3) МЕТОДЫ — затем операции и ВСЕ взаимодействия между моделями (поведение, инварианты, пути ошибок), а не методы одной модели; (4) ТЕСТЫ — затем исполняемые тесты, которые доказывают требования на этом коде. Агент, который пишет spec/, НЕ ведёт одно требование от модели до теста, прежде чем взяться за следующее: он завершает слой по ВСЕМУ домену и только потом переходит к следующему. |
| `R-authored-spec-links-mechanically-checked` | УТВЕРЖДЕНО | `framework-author` | — | Каждая запись implemented_by и verified_by (ссылки с путём file:symbol и file:test в написанное вручную дерево spec/ домена) проверяется механически. Названный символ или тест существует. Тест в verified_by не пуст: в нём есть настоящее утверждение или проверяющее ветвление, а не один t.Log, и нет безусловного t.Skip на верхнем уровне. Одну и ту же запись verified_by не указывают два и более требования, которые не все связаны между собой через Relations. Найденный, непустой и непропущенный тест действительно ПРОХОДИТ при сборке и запуске через `go test`, а не просто похож на доказательство. |
| `R-authored-spec-projections-are-derived` | УТВЕРЖДЕНО | `framework-author` | — | TRACEABILITY.md, MODELS.md и COVERAGE.md движок собирает из графа и кода. |
| `R-body-fits-strict-size` | ОТКЛОНЕНО | `framework-author` | — | The strict shape holds a body to five statements, nested ones counted, and to one level of branching. |
| `R-changed-code-is-proven-again` | УТВЕРЖДЕНО | `framework-author` | — | Успех теста действителен только для того кода и тех данных, на которых его увидели: если в модуле меняется авторский файл, будь то код или данные теста, связанные с требованиями тесты запускаются заново. |
| `R-checks-answer-for-one-state-of-the-code` | УТВЕРЖДЕНО | `framework-author` | — | Проверки одного запуска отвечают за одно состояние кода: если код меняется во время проверок и не перестаёт меняться, запуск сообщает об этом вместо результата. |
| `R-cited-model-is-complete` | УТВЕРЖДЕНО | `framework-author` | — | В домене с discipline "full" у каждого экспортируемого метода модели, который утверждённое требование называет в implemented_by, есть тест со сценарием. |
| `R-claim-matches-its-scenario` | УТВЕРЖДЕНО | `framework-author` | — | В домене, который берёт формулировки из доказательств (self_executing_atoms либо discipline "full" вместе с claim_authority "scenario"), формулировка требования с verified_by совпадает с текстом, который записали его пройденные тесты. |
| `R-claude-md-current` | УТВЕРЖДЕНО | `framework-author` | — | Закоммиченный корневой или местный CLAUDE.md домена, если проект принял кристалл, держит созданную часть (всё до строки-маркера постоянных заметок включительно) побайтно равной свежему результату hotam gen-spec для текущего графа; это проверяет check_domain_claude_md_current. Написанное оператором ниже маркера проверка не трогает. |
| `R-committed-code-no-home-writes` | УТВЕРЖДЕНО | `framework-author` | — | В закоммиченном исходном коде фреймворка (internal/*, cmd/hotam/*) домашний каталог машины никогда не встречается вместе с вызовом записи в файловую систему. |
| `R-conformance-audit-own-fields` | УТВЕРЖДЕНО | `framework-author` | — | Аудит соответствия запускают только его собственные объявленные rule_cases, clauses, profiles, compositions или поля требования atom_kind, cases, clause_links, strength, applicability и precedence. Он проверяет и показывает объявленные структурные свидетельства соответствия и не заявляет о смысловой полноте, о соответствии всему корпусу или о том, что виновата реализация. |
| `R-domain-founded-in-wave-order` | УТВЕРЖДЕНО | `framework-author` | — | Новый домен закладывают от общего к частному, в таком порядке: назначение и термины, процессы, объектная модель, операции и политики, тесты, требования, допущения и конфликты, создаваемые документы. Каждый шаг завершается `hotam gen-spec`, и только потом открывается следующий. |
| `R-domain-overview-projection` | УТВЕРЖДЕНО | `framework-author` | — | Каждый этап и каждое понятие исходного текста домена видны в его созданном обзоре PIPELINE.md. |
| `R-entity-type-realized-by-go-symbol-never-generated` | УТВЕРЖДЕНО | `framework-author` | — | EntityType может объявить model_symbol с именем типа Go из написанного вручную spec/model/ домена, который его воплощает. Первоисточник — тип Go, а EntityType — лишь ссылка на него в графе. Методология никогда не создаёт структуру Go, методы жизненного цикла или тесты переходов ИЗ EntityType: направление всегда от кода Go к графу, никогда наоборот (docs/AUTHORED-SPEC-CONTRACT.md, "History: leaving gen-code"). |
| `R-gaps-hints-what-examples-leave-out` | УТВЕРЖДЕНО | `framework-author` | — | hotam gaps показывает каждый атом с его методом и записанными примерами и подсказывает, ничего не блокируя, чего примеры не показали; с --model он показывает, какие поля, состояния и операции модели не покрыты ни одним атомом и какие объекты в одном состоянии выписаны в нескольких тестах. |
| `R-gate-cohort-explicit-denominator` | ЧЕРНОВИК | `framework-author` | — | Когда домен объявил gate_cohort, проверка gate_signoff_count считает требование этой группы, которое на этапе ни разу не оценивали, непройденным и отказывается складывать подтверждения разных прогонов, если не назван прогон. |
| `R-generations-inherit-doc-test-code` | ОТКЛОНЕНО | `framework-author` | — | Every artifact the methodology generates MUST recursively inherit the doc-test-code form: EVERY EntityType MUST yield a Go struct, its lifecycle methods, and transition tests; EVERY SETTLED requirement MUST yield a named Go test case (a real assertion when formalizable, an honest skip carrying the rule text otherwise). |
| `R-implementation-is-executed-by-its-test` | УТВЕРЖДЕНО | `framework-author` | — | Каждую функцию или метод, которые требование называет в implemented_by, выполняет хотя бы один из его тестов в verified_by. |
| `R-land-is-transactional` | УТВЕРЖДЕНО | `framework-author` | — | hotam land оставляет graph.json домена и созданные документы согласованными, даже если более поздний шаг (пересоздание документов или проверка нарушений после него) сорвался, когда новый graph.json уже записан: сбой возвращает состояние до land, а не оставляет граф и документы разошедшимися. |
| `R-language-bundle-complete` | УТВЕРЖДЕНО | `framework-author` | — | В домене, который объявил больше одного языка, у каждого атома ровно одна непустая исходная фраза на каждом объявленном языке; о неправильных, повторных, неизвестных и пропущенных языковых блоках сообщается. Это структурная полнота перевода, а не равенство смысла. |
| `R-language-outputs-current` | УТВЕРЖДЕНО | `framework-author` | — | Когда домен явно объявляет список языков, ожидаемый комплект на всех языках свеж целиком: каждый выпускаемый документ, оглавление и страницы SPEC и кристалл запуска. Основной язык сохраняет имена файлов одноязычного домена. |
| `R-live-state-md-current` | УТВЕРЖДЕНО | `framework-author` | — | Закоммиченный docs/gen/live-state.md домена, если он вообще создаётся, побайтно совпадает со свежим результатом hotam gen-spec для текущего графа. В него входит ТОТ ЖЕ снимок нарушений публикации, который gen-spec подставляет в файл, а дата берётся та, что стоит в самом файле (`- **generated:** <дата>`), поэтому неизменённый файл не устаревает в полночь. Это проверяет check_live_state_md_current; домен, где файл не создаётся (пустой граф или явно объявленные языки), ничего не обязан. |
| `R-mirror-mark-goes-stale` | УТВЕРЖДЕНО | `framework-author` | — | Записанное прочтение показывается как STALE, если после записи изменились формулировка требования, исходник из implemented_by, исходник помощника, который вызывает атом из implemented_by, или исходник из verified_by; пока меняется посторонний код, оно остаётся CURRENT. |
| `R-mirror-mark-records-what-was-read` | УТВЕРЖДЕНО | `framework-author` | — | Записанное прочтение несёт хэш пары из 64 шестнадцатеричных цифр, дату YYYY-MM-DD и id существующего требования. |
| `R-mirror-mark-shape` | ОТКЛОНЕНО | `framework-author` | — | A reading names the person or model that read, one of the known verdicts and why it follows. |
| `R-mirror-owed-readings-listed` | УТВЕРЖДЕНО | `framework-author` | — | hotam mirror todo и полоса под hotam what-now перечисляют для домена требования, у которых implemented_by называет атом, а прочтения нет; требования, пара которых изменилась после последнего прочтения; и текущие прочтения с вердиктом не matches (partial, mismatch или cannot_judge) — как вопросы аналитику. Список вычисляется вживую из написанного вручную кода и хранилища прочтений, вне диагностики и создаваемых документов, а сам движок вердиктов не выносит. |
| `R-normative-document-valid` | УТВЕРЖДЕНО | `framework-author` | — | В домене, который объявил conformance.document_sections, каждый раздел, блок, ссылка на текст, пункт и выбранный пример находятся однозначно и полностью переведены до публикации документа; это механически проверяет check_normative_document_valid. |
| `R-opt-in-trigger-owns-its-own-obligations` | УТВЕРЖДЕНО | `framework-author` | — | Переключатель манифеста охватывает только те обязанности, которые он называл, когда домен его включил. Новый класс обязанностей ТРЕБУЕТ собственного переключателя и НЕ действует только потому, что включён более старый. Исправление в рамках уже принятых обязанностей нового переключателя не требует. |
| `R-orientation-faq-answerable` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | На каждый вопрос для новичка, который домен объявил в orientation_faq, ответ есть в его созданном кристалле или в одной ссылке от него, а ответ с объявленной проверкой assert верен для текущего графа. Домен без вопросов ничего не обещает. |
| `R-pipeline-live-state-from-typed-carriers` | ЧЕРНОВИК | `framework-author` | — | Текущее состояние в PIPELINE.md (до какого этапа дошли требования домена, сколько из них SIGNED или DEFERRED на каждом объявленном этапе, сколько конфликтов DECIDED, HELD или UNRESOLVED) создаётся из типизированных полей ПРИ КАЖДОМ запуске `hotam gen-spec`: из Requirement.gate_signoffs и состояния жизненного цикла конфликтов, прочитанных вживую через GateSignoffTally, GateFrontier и ConflictLifecycleTally из internal/graphfacts, — и НИКОГДА не хранится снимком на дату в тексте `why` процесса или шага. Текст `why` хранит только ДОЛГОВЕЧНОЕ обоснование: зачем этап, почему такой порядок, чем важен процесс. Живой подсчёт или датированный статус в таком тексте неизбежно устаревает: проекцию `hotam gen-spec` пересоздаёт, а прозу — никто. |
| `R-public-surface-authority-owns-its-own-obligations` | УТВЕРЖДЕНО | `framework-author` | — | Обязанность check_public_surface_linked_or_marked (каждый ЭКСПОРТИРУЕМЫЙ написанный вручную символ — метод, метод интерфейса, функция или конструктор верхнего уровня — ЛИБО назван в implemented_by утверждённого требования И полностью показан сценарием, ЛИБО несёт в комментарии явную пометку INFRASTRUCTURE:/IGNORED: с причиной) включается собственным переключателем public_surface_authority:"linked" (loader.PublicSurfaceAuthorityLinked), полностью НЕЗАВИСИМЫМ от discipline:"full". Она НЕ начинает действовать только потому, что домен уже включил discipline:"full" ради четырёх прежних обязанностей по спецификации из сценариев, и discipline:"full" для неё тоже НЕ нужен. |
| `R-recorder-fact-tolerance-and-wrapped-errors` | УТВЕРЖДЕНО | `framework-author` | — | hotamspec.Fact принимает результат с плавающей точкой, который отличается от want не больше чем на объявленный WithTolerance, и записывает ожидаемое значение как "want ± tolerance"; он отвергает эту опцию вместе с WithCase, с Holds, с результатом не с плавающей точкой и с отрицательным или не конечным допуском. Ненулевая ошибка в want совпадает с любой полученной ошибкой, которая её оборачивает (errors.Is); в остальном ошибки сравниваются по типу и сообщению. |
| `R-recorder-renders-struct-by-field` | УТВЕРЖДЕНО | `framework-author` | — | Рекордер hotamspec показывает структуру, у которой все поля экспортируемые и нет методов String, Error и Format, по полям в порядке объявления, как {Name:value Other:value}, а её типизированное значение записывает объектом с именами полей, поэтому ввод вроде WithInput(Transfer{From: 1, To: 2}) показывает, что было подано. Структура с неэкспортируемым полем или собственным текстом сохраняет вид из fmt, а типизированное значение ошибки — её сообщение. |
| `R-requirement-generation-mechanized-by-registry` | УТВЕРЖДЕНО | `framework-author` | — | Каждое утверждённое требование собственного домена движка написано именованным объявлением Go в internal/selfspec, а не только узлом JSON в графе; `hotam sync-self` механически проверяет, что оно побайтно совпадает с узлом графа. |
| `R-requirement-update-signoff-typed` | ЧЕРНОВИК | `framework-author` | — | Правка требования или переписывание допущения, за которыми стоит настоящее решение человека, ОБЯЗАНЫ нести в получившейся записи истории типизированное подтверждение (ontology.Signoff: decided_by, date, verbatim, instrument), где decided_by — объявленная заинтересованная сторона. Свободный текст --decision-ref остаётся только для механических пометок (например, привязки существующего теста к существующему требованию) и никогда не заменяет подтверждение настоящего решения. |
| `R-review-mark-requires-substantive-review` | УТВЕРЖДЕНО | `framework-author` | — | last_reviewed_at утверждённого требования обновляется только после того, как его claim, why, evidence и source_refs действительно прочитаны и сверены с текущим кодом и графом. Массовая простановка дат без такой сверки — не просмотр и last_reviewed_at не меняет. |
| `R-revision-is-well-formed` | ОТКЛОНЕНО | `framework-author` | — | An entry of a requirement's history is dated, says what changed and is not older than the entries before it. |
| `R-scenario-authority-owns-its-own-obligations` | УТВЕРЖДЕНО | `framework-author` | — | Обязанность check_scenario_quality включается собственным переключателем scenario_authority:"quality" (loader.ScenarioAuthorityQuality). Она такова: у утверждённого требования со сценарием хотя бы одна запись verified_by дала пройденный артефакт с непустым заголовком, с req_id, точно равным id этого требования, хотя бы с одним шагом Then и, если в сценарии есть шаг When, со строгим порядком Given, When, Then. Переключатель полностью НЕЗАВИСИМ от discipline:"full", claim_authority:"scenario" и public_surface_authority:"linked": обязанность НЕ начинает действовать только потому, что домен уже включил ЛЮБОЙ из этих трёх прежних, и ни один из них для неё НЕ нужен. |
| `R-scenario-spec-obligations-mechanically-enforced` | УТВЕРЖДЕНО | `framework-author` | — | В домене с discipline "full" каждое утверждённое требование подкреплено настоящей проверкой, настоящим тестом или рассказанным сценарием; исключения — требование INHERENTLY_PROSE и требование, которое называет в blocked_on, чего оно ждёт. |
| `R-scenario-worded-whole` | УТВЕРЖДЕНО | `framework-author` | — | Если сценарий даёт заголовок или шаг на другом языке, он даёт на этом языке заголовок и все шаги; иначе его тест падает и называет недостающее. Сценарий без таких переводов не получает обязанностей и показывается как написан. |
| `R-self-executing-atoms-own-structural-obligations` | УТВЕРЖДЕНО | `framework-author` | — | Домен, явно объявивший self_executing_atoms:true, принимает три структурные обязанности. У каждого выполненного метода есть непустая первая фраза комментария, и явный заголовок ей не противоречит. Каждый такой метод не имеет аргументов и возвращает один результат: прежние факты-значения возвращают ровно одно выражение, предикаты Holds возвращают bool и могут ветвиться, явные типизированные методы-правила тоже могут ветвиться. Каждый Fact несёт ровно один связанный метод, не замыкание и не несколько методов сразу. check_fact_method_has_phrase, check_fact_method_atomic и check_one_subject_per_fact требуют этого только под этим отдельным переключателем, а не под уже включёнными discipline, claim-authority, public-surface-authority или scenario-authority. Эти проверки устанавливают соответствие структуры, а не смысловое доказательство формулировки. |
| `R-self-hosting-takes-the-consumer-path` | УТВЕРЖДЕНО | `framework-author` | — | Собственный домен движка идёт тем же путём, что и домен потребителя: одна и та же модель даёт обоим одинаковые требования, страницы правил на каждом языке и ошибки, а каждое место движка, где со своим доменом поступают иначе, перечислено с причиной. |
| `R-shared-projections-mode-independent` | УТВЕРЖДЕНО | `framework-author` | — | TRACEABILITY.md, COVERAGE.md и REPO-MAP.md получаются побайтно одинаковыми, запущен ли `hotam gen-spec` с `--spec` или без него. |
| `R-shared-test-state-has-one-factory` | УТВЕРЖДЕНО | `framework-author` | — | Объект в состоянии, которое нужно нескольким тестам атомов движка, создаёт одна функция, названная по этому состоянию, и при каждом вызове создаёт его заново. Рабочий пример поведения показывает то же самое. |
| `R-source-clause-links-resolve` | УТВЕРЖДЕНО | `framework-author` | — | Явно написанная запись source_links ведёт к объявленному источнику и существующему заголовку или диапазону строк. Верная связь «источник — метод — тест» устанавливает прослеживаемость, а не автоматическую смысловую полноту. |
| `R-speak-domain-register-by-default` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | Оператор ВСЕГДА говорит словами того слоя, в котором работает (домен, затем методология, затем движок), и переходит к более высокому слою ТОЛЬКО когда человек просит об этом или сам уже говорит его словами. |
| `R-spec-link-embodied-vs-proven` | УТВЕРЖДЕНО | `framework-author` | — | Связь требования с написанным вручную кодом состоит из двух НЕЗАВИСИМЫХ полей, которые никогда не сливаются в одно. implemented_by называет, ГДЕ требование ВОПЛОЩЕНО (ссылка file:symbol с путём в дереве spec/ домена, модель или метод, который осуществляет формулировку), а verified_by — ГДЕ оно ДОКАЗАНО (ссылка file:test с путём, исполняемый тест, который показывает, что формулировка верна). Символ без доказывающего теста и тест без символа, который он проверяет, — неполная связь: для ENFORCED нужны обе половины (см. R-enforced-requires-enforcer-or-authored-link). Но поля отвечают на два РАЗНЫХ вопроса, их никогда не объединяют и не считают синонимами. |
| `R-spec-md-current` | УТВЕРЖДЕНО | `framework-author` | — | Закоммиченный docs/gen/SPEC.md побайтно совпадает со свежим результатом `hotam gen-spec --spec`. |
| `R-specification-source-bytes-current` | УТВЕРЖДЕНО | `framework-author` | — | У явно объявленного источника спецификации есть идентификатор, путь, объявленная версия и SHA-256, и его текущие байты сверяются с этой суммой. О пропавшем, неверном или изменившемся источнике сообщается как о структурном сбое; это не смысловое доказательство и не выдуманная версия. |
| `R-status-single-command-summary` | УТВЕРЖДЕНО | `framework-author` | — | `hotam status` одной сводкой сообщает то же верхнее действие, долг, свежесть, число нарушений и узлов, что вычисляют what-now, due и all-violations; с --json — плоскими полями с явными именами. |
| `R-structural-floor-vs-mirror-audit` | УТВЕРЖДЕНО | `framework-author` | — | Движок удостоверяет только, что названные символ и тест существуют, выполняются и не пусты. Что тест доказывает именно сказанное в формулировке, удостоверяет читатель, и эвристика по ключевым словам НИКОГДА его не заменяет. |
| `R-sync-writes-what-was-shown` | УТВЕРЖДЕНО | `framework-author` | — | `hotam sync-domain` и `hotam sync-self` переносят требования из кода в граф в два шага: первый показывает изменение и его хэш и ничего не записывает, второй записывает, только если ему дали хэш изменения в его нынешнем виде. |
| `R-t1-selector-as-land-default` | ЧЕРНОВИК | `framework-author` | — | hotam land по умолчанию вызывает internal/gate.SelectTier1 для своего якоря и запускает только найденный набор проверок T1, а при любом сомнении в выборе — полный набор (по правилу R-land-gate-tier-selector-fails-closed); он не полагается на одни all-violations. Так каждое применение оплачивает лишь ту проверку, которой требует его собственный enforced_by. |
| `R-upgrade-keeps-authored-code` | УТВЕРЖДЕНО | `framework-author` | — | `hotam upgrade` заменяет в проекте копии файлов движка — рекордер, зеркало онтологии и registrydump с пометкой движка — текущими, в том числе исправленные вручную. Остальные Go-файлы в spec/ он сохраняет, как и registrydump без пометки, который называет. Повторное обновление с тем же движком и кодом ничего не меняет. |
| `R-vendored-ontology-matches-engine-canon` | УТВЕРЖДЕНО | `framework-author` | — | Минимальная копия онтологии в домене, если она есть в \<domainDir>/spec/hotamontology/requirement.go и/или \<domainDir>/spec/hotamontology/registry.go, побайтно (после баннера) совпадает с каноническим пакетом движка internal/ontology/canon. Поэтому каждый домен, который описывает требования в коде Go, опирается на ту же структуру, что объявляет и создаёт сам движок, а не на устаревшую, исправленную на месте или иначе разошедшуюся копию. check_ontology_vendor_current (internal/invariants/ontology_vendor_check.go) проверяет это сравнением sha256 каждого файла с каноном движка, отдельно по файлам, и молчит в домене, где копии ещё нет (нет файла ни по одному из путей). |
| `R-vendored-recorder-matches-engine-canon` | УТВЕРЖДЕНО | `framework-author` | — | Копия рекордера сценариев в домене, если она есть в \<domainDir>/spec/hotamspec/hotamspec.go, побайтно (после баннера) совпадает с каноническим исходником движка (internal/recorder/canon). Поэтому каждый домен, который использует сценарии, работает по ТОМУ ЖЕ контракту, что объявляет и создаёт сам движок, а не по устаревшей, исправленной на месте или разошедшейся копии. check_recorder_current (internal/invariants/recorder_check.go) проверяет это сравнением sha256 файла с каноном движка и ничего не требует от домена, где рекордера ещё нет. |
| `R-write-carries-debt-it-did-not-introduce` | УТВЕРЖДЕНО | `framework-author` | — | hotam land, hotam sync-domain и hotam sync-self откатывают запись только тогда, когда в пересозданном домене появилось нарушение, которого до записи граф не показывал. Прежнее нарушение переносится и перечисляется в выводе. Поэтому запись не обязана сначала закрыть посторонний долг и никогда его не увеличивает. |
| `R-write-needs-a-verdict` | УТВЕРЖДЕНО | `framework-author` | — | hotam apply-proposal, hotam land, hotam sync-domain и hotam sync-self сохраняют изменение графа, только если проверки дали заключение и до него, и после. Проверки без заключения никогда не считаются старым долгом. |
| `R-drift-structurally-impossible` | УТВЕРЖДЕНО | `framework-author` | A-python-stack | Созданные docs/gen/*.md побайтно равны тому, что получится из текущего графа заново. |
| `R-review-calendar-skips-guarded` | УТВЕРЖДЕНО | `framework-author` | — | Домен, который пропускает охраняемые просмотры, не спрашивает даты у требования, которое доказано или ждёт недостающей возможности. |
| `R-conflict-is-connector-node` | УТВЕРЖДЕНО | `framework-author` | A-conflict-is-a-node-not-an-edge | Противоречие моделируется отдельным узлом Conflict с осью, контекстом и тем, кто его решает (resolver), и никогда — связью «конфликт» между требованиями. |
| `R-review-is-never-reviewed` | УТВЕРЖДЕНО | `framework-author` | — | Требование без прошлого просмотра и без следующей даты не просматривали никогда. |
| `R-content-free-framework` | ОТКЛОНЕНО | `framework-author` | A-content-free-honest | spec/src/hotam_spec/ shall contain ZERO business content — no example requirements, no example axes, no seed graph. |
| `R-review-is-overdue` | УТВЕРЖДЕНО | `framework-author` | — | Просмотр просрочен со дня после его даты. |
| `R-deterministic-generation` | УТВЕРЖДЕНО | `framework-author` | A-python-stack | Генератор на Go (internal/generator, команда `hotam gen-spec`) выдаёт побайтно устойчивый результат в utf-8 с переводами строк LF, без отметок времени и случайности: два запуска на неизменном графе дают одинаковые байты. |
| `R-review-due-soon-window` | УТВЕРЖДЕНО | `framework-author` | — | Просмотр считается скорым, когда до его даты осталось меньше стольких дней — 30. |
| `R-ai-presents-not-decides` | УТВЕРЖДЕНО | `ai-agent` | A-stakeholders-care | ИИ-агент НИКОГДА не закрывает конфликт молча: он представляет варианты с обоснованием и оставляет каждое решение человеку (resolver). |
| `R-review-is-due-soon` | УТВЕРЖДЕНО | `framework-author` | — | Просмотр считается скорым в день его даты и пока до неё остаётся меньше дней, чем в окне. |
| `R-catalog-supported` | УТВЕРЖДЕНО | `framework-author` | — | Служебный текст есть на английском, в том числе когда язык не назван, и на каждом языке с каталогом. |
| `R-catalog-translated` | УТВЕРЖДЕНО | `framework-author` | — | Служебный текст можно написать на английском, языке его источника, и на языке, где есть его авторский перевод. |
| `R-empty-content-is-legitimate` | ОТКЛОНЕНО | `domain-user` | A-content-free-honest | A freshly-cloned framework with no spec/content/graph.py shall be structurally well-formed; what_now renders a calm 'no content yet' banner and gen_spec emits the same notice. |
| `R-missing-translation-message` | УТВЕРЖДЕНО | `framework-author` | — | Ошибка о недостающем переводе называет язык и шаблон — missing authored translation for locale "de" and template "## Status". |
| `R-doubt-threshold` | УТВЕРЖДЕНО | `framework-author` | — | Сколько требований должно держаться на неопределённом допущении, прежде чем о нём спросят решающего — 5. |
| `R-rejected-preserved-not-deleted` | УТВЕРЖДЕНО | `framework-author` | A-stakeholders-care | Отклонённые требования помечаются REJECTED и остаются в графе как история; их никогда не удаляют. |
| `R-uncertain-assumptions-surface` | УТВЕРЖДЕНО | `framework-author` | — | Неопределённое допущение, на котором держится достаточно требований, выносится решающему. |
| `R-stale-substrate` | УТВЕРЖДЕНО | `framework-author` | A-compaction-loses-working | Обеспеченное требование, которое держится на опровергнутом допущении, устарело: его проверка может охранять неверное правило. |
| `R-conflict-names-its-axis` | УТВЕРЖДЕНО | `framework-author` | A-stakeholders-care | Конфликт называет ось, на которой сталкиваются его стороны. |
| `R-two-altitude-ontology` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | В методологии ОДНА онтология на двух высотах: оператор для методологии — то же, что действующее лицо для бизнеса (плоскость методологии — это плоскость бизнеса, применённая к самой себе). |
| `R-boot-from-substrate` | ОТКЛОНЕНО | `ai-agent` | A-compaction-loses-working, A-bootstrap-self-applies | The operator shall begin every new turn by re-loading three facts from the substrate — current context %, the top what_now action, and the SETTLED-DRAFT-UNENFORCED ratio — and cite at least one of them in the first sentence of any substantive reply. |
| `R-conflict-names-its-context` | УТВЕРЖДЕНО | `framework-author` | A-stakeholders-care | Конфликт описывает обстоятельства, в которых сталкиваются его стороны. |
| `R-conflict-names-its-resolver` | УТВЕРЖДЕНО | `framework-author` | A-stakeholders-care | Конфликт называет того, кто его решает. |
| `R-conflict-min-two-members` | УТВЕРЖДЕНО | `framework-author` | A-stakeholders-care | Конфликт стоит по меньшей мере между двумя разными требованиями. |
| `R-critical-core-scope` | ОТКЛОНЕНО | `domain-user` | A-text-grounded-in-models | The set of requirement domains warranting the deferred formal layers (Z3 conflict-detector, Quint temporal, mutation testing) shall be declared. |
| `R-axis-controlled-vocab` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | Ось конфликта — одна из осей, объявленных в графе. |
| `R-axis-gatekeeper-policy` | УТВЕРЖДЕНО | `ai-agent` | — | Проверка на повтор — обязательная часть создания оси: при создании ось сравнивается с имеющимися по сходству, как в confront, и почти совпадающая ось отвергается, если только её не проводят явным обоснованием --force-new. |
| `R-content-layout-evolution` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies, A-graph-fits-memory | Содержание доменов лежит в отдельных каталогах, domains/\<name>/graph.json, и объединение нескольких доменов построено на этой раскладке domains/. |
| `R-stable-conflict-identity` | УТВЕРЖДЕНО | `framework-author` | — | Id конфликта выводится из его оси и контекста, поэтому переживает смену сторон. |
| `R-active-loop-playbooks` | ОТКЛОНЕНО | `ai-agent` | A-stakeholders-care, A-text-grounded-in-models | Each what_now priority band shall have a documented agent PLAYBOOK plus a tools/apply_proposal.py that mechanically applies a resolver-approved JSON proposal to spec/content/. |
| `R-resolver-distinct-from-owners` | УТВЕРЖДЕНО | `framework-author` | A-stakeholders-care | Конфликт решает человек, который не владеет ни одним из его требований. |
| `R-active-loop-protocol` | УТВЕРЖДЕНО | `ai-agent` | A-stakeholders-care, A-text-grounded-in-models | В `internal/proposal` есть набор структур Proposed* (ProposedRequirement, ProposedConflictTransition, ProposedRejection, ProposedConflict, ProposedAssumptionTransition и другие) — типизированный протокол изменений, которые оператор предлагает, а resolver одобряет. Они разбираются строго: json-теги snake_case, неизвестные поля отвергаются. |
| `R-operator-not-self-approve` | УТВЕРЖДЕНО | `framework-author` | A-stakeholders-care | Оператор не решает конфликт, в котором требованием владеет сторона, за которую он действует. |
| `R-active-loop-apply-tool` | УТВЕРЖДЕНО | `ai-agent` | — | `hotam apply-proposal` применяет одобренное JSON-предложение Proposed* к graph.json домена через internal/proposal.Apply. |
| `R-decided-conflict-justifies-itself` | УТВЕРЖДЕНО | `framework-author` | A-stakeholders-care | Решённый конфликт записывает причину в скобках или называет требование, к которому он привёл. |
| `R-active-loop-playbook-doc` | УТВЕРЖДЕНО | `ai-agent` | — | В docs/playbooks/ есть хотя бы одна инструкция для отдельной полосы приоритета, где описана роль агента в этой полосе. |
| `R-decided-needs-human-signoff` | УТВЕРЖДЕНО | `framework-reviewer` | A-stakeholders-care | Решённый, отложенный или удерживаемый открытым конфликт называет человека, который это сделал. |
| `R-trust-anchor-mechanism` | УТВЕРЖДЕНО | `framework-author` | A-stakeholders-care, A-bootstrap-self-applies | Человек, который решил, отложил или держит открытым конфликт, — заинтересованная сторона графа. |
| `R-glossary-sync-test` | ОТКЛОНЕНО | `framework-author` | A-text-grounded-in-models, A-python-stack | A controlled vocabulary of methodology terms shall be generated under docs/gen/GLOSSARY.md, with a sync test that fails on undefined or unused terms. |
| `R-held-carries-variants` | УТВЕРЖДЕНО | `framework-reviewer` | A-bootstrap-self-applies | У конфликта, который держат открытым, есть хотя бы два выхода с разными id, из которых можно выбрать. |
| `R-history-from-rejected-markers` | ОТКЛОНЕНО | `ai-agent` | A-text-grounded-in-models | docs/gen/HISTORY.md shall be generated from REJECTED markers in requirement WHY blocks and from DECIDED/REVISIT_WHEN lifecycle states on Conflicts. |
| `R-lifecycle-validates-conflict` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | Конфликт обнаружен, признан, решён, удерживается открытым или отложен. |
| `R-constitution-separates-plumbing` | УТВЕРЖДЕНО | `framework-author` | — | В указатель конституции входят утверждённые требования, кроме внутренних механизмов фреймворка. |
| `R-smoke-test` | УТВЕРЖДЕНО | `framework-author` | A-python-stack | В наборе тестов есть быстрый сквозной сигнал, что фреймворк исправен на настоящем графе домена: загрузить граф, прогнать каждый шаблон генератора и пересоздать документы без паники и пустого вывода. |
| `R-lifecycle-abstraction` | ОТКЛОНЕНО | `framework-author` | A-bootstrap-self-applies | A generic hotam_spec.lifecycle (State / Transition / Lifecycle) shall be introduced; Requirement.status and Conflict.lifecycle shall validate against framework-supplied Lifecycle constants. |
| `R-placement-is-framework-invariant` | УТВЕРЖДЕНО | `framework-author` | — | Утверждённое требование о внутренних механизмах фреймворка перечислено на странице его инвариантов. |
| `R-process-aspect-first` | ОТКЛОНЕНО | `framework-author` | A-text-grounded-in-models, A-bootstrap-self-applies | hotam_spec.process shall be the FIRST opt-in behavioral aspect — Lifecycle + Steps + roles_required + drives_entities — added after the keystone Lifecycle abstraction lands. |
| `R-recently-rejected-surfaced` | УТВЕРЖДЕНО | `framework-author` | — | Отклонённое требование с записанной заменой годится для короткого списка недавно отклонённых. |
| `R-history-generated-from-rejected` | УТВЕРЖДЕНО | `ai-agent` | A-text-grounded-in-models | История хранит каждое отклонённое требование. |
| `R-task-vs-action-distinct-altitudes` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | Тип узла Task в методологии (моделируемая единица работы) и Action в среде запуска (указание исправить граф) — разные типы на разных высотах; их никогда не сливают. |
| `R-history-generated-from-decided` | УТВЕРЖДЕНО | `ai-agent` | A-text-grounded-in-models | История перечисляет каждый конфликт, который сейчас решён или отложен. |
| `R-operator-acting-facet` | ОТКЛОНЕНО | `framework-author` | A-finite-context-operators | An Operator shall be a Stakeholder's ACTING facet: it owns a bounded DomainScope, carries a ContextBudget and capabilities, and may have a parent Operator. |
| `R-domain-self-hosting-flag` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | Проверка внутренних механизмов фреймворка работает только на графе, домен которого объявил, что моделирует сам фреймворк. |
| `R-operator-is-frozen-dataclass` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Id каждого оператора несёт типизированный якорь 'OP-'. |
| `R-claim-authority-is-binding` | УТВЕРЖДЕНО | `framework-author` | — | Текст требования обязан совпадать с тем, что даёт его доказательство, в домене самоисполняющихся атомов или в домене полной дисциплины, который берёт формулировки из сценариев. |
| `R-body-fits-statement-limit` | УТВЕРЖДЕНО | `framework-author` | — | Строгая форма ограничивает тело пятью операторами, считая вложенные. |
| `R-operator-has-context-budget` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | У оператора есть ContextBudget: предел, где 0 означает «без предела», и мера; оператор сверх положительного предела — нарушение. |
| `R-body-fits-branch-depth` | УТВЕРЖДЕНО | `framework-author` | — | Строгая форма допускает один уровень ветвления. |
| `R-citation-has-runnable-code` | УТВЕРЖДЕНО | `framework-author` | — | Утверждённое требование домена с полной дисциплиной не называет своей реализацией одни голые типы. |
| `R-door-stays-open` | УТВЕРЖДЕНО | `framework-author` | — | Переключатель, с которым домен однажды видели, остаётся объявленным в его манифесте. |
| `R-delegation-conclusions-only` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Когда оператор передаёт поддомен, подоператор возвращает только ВЫВОДЫ, а общие объекты объявляет явной границей; сырые подробности он не возвращает никогда. |
| `R-revision-is-dated` | УТВЕРЖДЕНО | `framework-author` | — | Запись истории требования несёт свою дату. |
| `R-goal-as-target-state` | ОТКЛОНЕНО | `domain-user` | A-bootstrap-self-applies | A Goal shall be a desired target-state predicate; the Gap = (Goal - current state) is the work that drives a Process. |
| `R-revision-says-what-changed` | УТВЕРЖДЕНО | `framework-author` | — | Запись истории требования говорит, что изменилось. |
| `R-goal-is-first-class-type` | УТВЕРЖДЕНО | `domain-user` | A-bootstrap-self-applies | Goal — самостоятельная структура, а не сторона Requirement, с типизированным якорем 'GOAL-'. |
| `R-revision-is-not-backdated` | УТВЕРЖДЕНО | `framework-author` | — | Датированная запись истории требования не старше предыдущих дат. |
| `R-goal-target-kind-known` | УТВЕРЖДЕНО | `domain-user` | A-bootstrap-self-applies | Goal.target_state.kind — один из объявленных TARGET_KINDS. |
| `R-statemachine-deterministic` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | В одном состоянии событие ведёт в одно место: у двух переходов с одним событием условия разные и есть у обоих. |
| `R-goal-owner-is-operator` | УТВЕРЖДЕНО | `domain-user` | A-bootstrap-self-applies | Goal.owner ссылается на существующий Operator.id. |
| `R-statemachine-reachable` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | До каждого состояния автомата можно дойти от его начала. |
| `R-context-bounded-delegation` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Оператору, который превысил бюджет, предлагается сначала кристаллизовать знание, а если этого мало — передать ограниченный поддомен подоператору (горизонтальный рычаг). |
| `R-statemachine-terminal-or-cyclic` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | Автомат объявлен циклическим или может дойти до состояния, в котором разрешено остановиться. |
| `R-dependency-graph-parallelism` | ОТКЛОНЕНО | `framework-author` | A-finite-context-operators | The system shall track the dependency network between requirements/operators/entities (building on Requirement.relations depends_on/supports/refines) so that independent sub-graphs may be delegated to PARALLEL sub-operators while dependency chains are processed SEQUENTIALLY. |
| `R-statemachine-guard-on-assumption` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | Допущение, на котором, по словам перехода, держится его условие, объявлено в графе. |
| `R-anchor-everything` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | Id узла начинается с префикса его вида. |
| `R-operator-crystal-is-claude-md` | ОТКЛОНЕНО | `ai-agent` | A-compaction-loses-working, A-bootstrap-self-applies | Each operator's crystallized substrate shall be its own CLAUDE.md — an anchored map of its bounded sub-domain that it reloads BY REFERENCE rather than re-carrying; the director-operator's CLAUDE.md holds the overall graph and references each sub-operator's CLAUDE.md. |
| `R-assumption-implements-state` | УТВЕРЖДЕНО | `framework-author` | — | Допущение подтверждено, неопределённо, опровергнуто или служит целью, к которой идут. |
| `R-statemachine-wellformedness` | ОТКЛОНЕНО | `framework-author` | A-bootstrap-self-applies | Every modeled state machine shall be reachable, deterministic, and terminal (or explicitly cyclic); a transition guard may rest on an Assumption (the behavioral drift seam). |
| `R-machine-check-syntactic` | УТВЕРЖДЕНО | `framework-author` | — | Машинной проверки у допущения либо нет, либо она не пуста; движок её не запускает. |
| `R-lifecycle-validates-operator` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | Оператор действует, перегружен, передал работу или завершил её. |
| `R-operator-references-stakeholder` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Оператор действует за заинтересованную сторону графа. |
| `R-operator-may-have-parent` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Оператор — корневой или отвечает другому оператору графа. |
| `R-context-budget-rule` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | То, что оператор держит в контексте, не превышает его предела; предел 0 или меньше означает, что предела нет. |
| `R-crystallize-knowledge-to-code` | УТВЕРЖДЕНО | `ai-agent` | A-compaction-loses-working | Оператор постоянно кристаллизует рабочее знание в код требований (субстрат): это его способ разгрузки, потому что кристаллизованное знание не занимает контекст. |
| `R-lifecycle-validates-goal` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | Цель действует, достигнута или оставлена. |
| `R-verify-closure-per-action` | УТВЕРЖДЕНО | `ai-agent` | A-finite-context-operators | Когда применённое предложение устраняет найденное диагностикой состояние, новая диагностика того же графа больше о нём не сообщает. |
| `R-reading-by-person-or-model` | УТВЕРЖДЕНО | `framework-author` | — | Прочтение делает человек или языковая модель и никогда — движок. |
| `R-reading-names-its-reader` | УТВЕРЖДЕНО | `framework-author` | — | Прочтение называет, кто читал. |
| `R-speak-by-reference` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | Оператор говорит ссылками: каждое утверждение называет хотя бы один конкретный якорь. |
| `R-crystallize-before-split` | УТВЕРЖДЕНО | `ai-agent` | A-finite-context-operators | При перегрузке оператор сначала кристаллизует, затем измеряет заново и передаёт часть работы, только если бюджет всё ещё превышен. |
| `R-reading-gives-known-verdict` | УТВЕРЖДЕНО | `framework-author` | — | Прочтение даёт один из четырёх вердиктов: совпадает, совпадает частично, не совпадает или судить нельзя. |
| `R-reading-gives-its-reason` | УТВЕРЖДЕНО | `framework-author` | — | Прочтение говорит, почему вердикт такой. |
| `R-working-vs-substrate-budget` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Бюджет контекста ограничивает только РАБОЧИЙ запас ещё не кристаллизованных знаний; кристаллизованный субстрат свободен и не ограничен. |
| `R-coverage-qualification-is-authored` | УТВЕРЖДЕНО | `framework-author` | — | Автор может назвать требование только неподдерживаемым, недостижимым или непроверенным. |
| `R-enforcement-gradient` | ОТКЛОНЕНО | `framework-author` | A-most-knowledge-crystallizable | A requirement shall carry an enforcement level PROSE \| STRUCTURAL \| ENFORCED, and ENFORCED requirements shall name their enforcing invariant/test. |
| `R-coverage-qualification-gives-its-reason` | УТВЕРЖДЕНО | `framework-author` | — | Оговорка о покрытии называет свою причину. |
| `R-requirement-enforced` | УТВЕРЖДЕНО | `framework-reviewer` | A-most-knowledge-crystallizable | Об утверждённом требовании, которое не называет обеспечения и при этом не является по природе прозой и ничего не ждёт, сообщается как о необеспеченном долге. |
| `R-uncrystallizable-is-missing-type` | УТВЕРЖДЕНО | `framework-reviewer` | A-most-knowledge-crystallizable | Знание, которое оператор не может выразить ни одним существующим узлом, ЗАПИСЫВАЕТСЯ как кандидат в недостающие типы онтологии и ждёт рассмотрения решающим (resolver); само по себе оно ни к чему не приводит. |
| `R-unreachable-coverage-names-its-profile` | УТВЕРЖДЕНО | `framework-author` | — | Требование, названное недостижимым, называет профиль, в котором до него не дойти. |
| `R-coverage-qualification-names-its-source` | УТВЕРЖДЕНО | `framework-author` | — | Требование, названное неподдерживаемым или недостижимым, называет хотя бы один источник. |
| `R-budget-measure` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Бюджет контекста с мерой CRYSTAL_CHARS сравнивается с размером созданного кристалла домена в символах. |
| `R-domain-manifest-states-purpose` | УТВЕРЖДЕНО | `framework-author` | — | Манифест домена говорит, для чего этот домен. |
| `R-domain-manifest-states-a-goal` | УТВЕРЖДЕНО | `framework-author` | — | Манифест домена называет хотя бы одну цель. |
| `R-partition-vs-border` | ОТКЛОНЕНО | `framework-author` | A-finite-context-operators | Operator sub-domains shall relate to the parent graph by a single declared discipline (strict partition or declared-border overlap). |
| `R-domain-manifest-names-its-director` | УТВЕРЖДЕНО | `framework-author` | — | Манифест домена называет, кто им руководит. |
| `R-goal-type-vs-facet` | УТВЕРЖДЕНО | `domain-user` | A-bootstrap-self-applies | Goal — самостоятельная структура, а не сторона Requirement, с типизированным якорем 'GOAL-' и собственным GoalLifecycle. |
| `R-marked-pair-state` | УТВЕРЖДЕНО | `framework-author` | — | Прочтение текущее, пока прочитанная пара не изменилась, устарело, как только она изменилась, и отсутствует, пока ни одного не записано. |
| `R-operator-type-vs-facet` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | Оператор — самостоятельный узел графа, а не сторона Stakeholder: с id 'OP-', бюджетом контекста и необязательным родительским оператором. |
| `R-acceptance-standing` | УТВЕРЖДЕНО | `framework-author` | — | Последняя подписанная приёмка держится, пока называет текущую пару, а иначе читается как изменённая; если она не подписана или её нет, правило не принято. |
| `R-observation-evidence-scope` | УТВЕРЖДЕНО | `framework-reviewer` | A-most-knowledge-crystallizable | Познание оператора (наблюдения, убеждения, рассуждения) живёт в рабочем диалоге и кристаллизуется в субстрат только по просьбе. |
| `R-lifecycle-validates-requirement` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | Требование — черновик, утверждено, открыто или отклонено. |
| `R-rules-as-data` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | Однородные семейства инвариантов (одинаковые структурные проверки для каждого узла: висячие ссылки, типизированные якоря, принадлежность состояния жизненному циклу) КЛАССИФИЦИРУЮТСЯ как табличные данные отдельно от несводимо особых инвариантов (вывод идентичности, взаимные соответствия между узлами, согласованность описания и тела, арифметика бюджета). Вывод тел функций check_* из такой таблицы явно отложен. |
| `R-enforcement-first-class` | УТВЕРЖДЕНО | `framework-author` | A-most-knowledge-crystallizable | Уровень обеспечения (PROSE / STRUCTURAL / ENFORCED) — самостоятельное поле Requirement, а якоря в enforced_by называют инвариант check_* или функцию Test*, которые гарантируют формулировку. |
| `R-open-states-question` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | Открытое требование называет вопрос, ответа на который оно ждёт. |
| `R-anchor-taxonomy` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | Набор префиксов типизированных якорей (R-/C-/A-/OP-/GOAL-/PR-/§) заморожен; Axis.slug остаётся без префикса, потому что ось опознаётся по имени внутри набора осей графа, а не во всём проекте. |
| `R-enforcement-levels-declared` | УТВЕРЖДЕНО | `framework-author` | A-most-knowledge-crystallizable | Требование говорит, чем оно держится: проверкой, структурой или только текстом. |
| `R-enforceability-kind-declared` | УТВЕРЖДЕНО | `framework-author` | — | Требование говорит, может ли его доказать проверка или судить о нём может только человек. |
| `R-uncrystallizable-automated` | УТВЕРЖДЕНО | `framework-reviewer` | A-most-knowledge-crystallizable | Распознать, что «знание, которое не удаётся кристаллизовать, — это недостающий тип», может только человек: оператор записывает кандидата в граф требованием OPEN (или DRAFT), а resolver решает, добавлять ли тип в онтологию. |
| `R-claude-md-live-state-generated` | УТВЕРЖДЕНО | `framework-author` | — | Живые числа в CLAUDE.md (верхнее действие, долг, размер графа, запас кристалла, контекст) создаёт gen-spec в блоке между маркерами; их никогда не пишут руками. |
| `R-enforced-requires-enforcer-or-authored-link` | УТВЕРЖДЕНО | `framework-author` | — | Обеспеченное требование называет действующую проверку либо и код, который его воплощает, и тест, который его доказывает. |
| `R-m-tag-format-valid` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | Метка решения — это M и за ней положительное число без нулей впереди. |
| `R-measure-context-size` | ОТКЛОНЕНО | `ai-agent` | A-finite-context-operators | The operator's working-context fullness shall be MEASURED from a runtime stamp, not estimated, so the three-cipher pulse cites a real number. |
| `R-m-tag-unique` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | Метка решения принадлежит только одному требованию. |
| `R-operator-backend-protocol` | ОТКЛОНЕНО | `framework-author` | A-finite-context-operators | The framework's tools shall talk to the acting agent through a single OperatorBackend protocol (get_context_state / request_resolver_approval / delegate), so the methodology does not hard-depend on which coding-agent or model drives it. |
| `R-claude-md-budget-phi-cap` | ОТКЛОНЕНО | `framework-author` | A-finite-context-operators | CLAUDE.md (the director's crystal) shall not exceed 1_000_000 / φ ≈ 618033 tokens; on approach, the operator crystallizes/splits rather than letting the crystal swell. |
| `R-m-tag-only-on-open` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | Метка решения стоит только на открытом требовании. |
| `R-claude-md-tree-of-crystals` | ЧЕРНОВИК | `framework-author` | A-finite-context-operators, A-bootstrap-self-applies | Когда размер корневого CLAUDE.md по мере CRYSTAL_CHARS подходит к объявленному пределу оператора, оператор переносит разделы во вложенные кристаллы <подкаталог>/CLAUDE.md, а в корне оставляет заголовок и указание, когда читать: получается дерево кристаллов, по одному на поддомен. |
| `R-review-mark-carries-evidence` | УТВЕРЖДЕНО | `framework-author` | — | Отметка о просмотре несёт хотя бы одно непустое свидетельство. |
| `R-land-gate-tier-selector-fails-closed` | УТВЕРЖДЕНО | `framework-author` | — | Целевому выбору тестов доверяют, только когда цель называет свои проверки и каждая из них ведёт к тесту. |
| `R-subagent-gets-its-claude-md` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Подоператор, которому передали работу, получает СОБСТВЕННЫЙ кристалл — CLAUDE.md, созданный из его поддомена. |
| `R-backend-scope` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Фреймворк не называет целевых сред: ядро (граф, JSON-предложения, CLI, тесты Go) нейтрально к ним по построению, а подстройка оболочки — забота агента, который фреймворк принимает. |
| `R-draft-backlog-is-overhung` | УТВЕРЖДЕНО | `framework-author` | — | Когда хоть что-то утверждено, черновики числом от половины утверждённых требований — навес, который надо разобрать. |
| `R-closeable-debt-tolerated` | УТВЕРЖДЕНО | `framework-author` | — | Сколько недоказанных требований, которые тест мог бы закрыть сегодня, терпят, прежде чем сообщить о долге — 5. |
| `R-prefer-tool-over-hand` | УТВЕРЖДЕНО | `ai-agent` | A-stakeholders-care | Оператор предпочитает многократно используемый инструмент выполнению того же действия руками; разовые действия допустимы только при первом запуске или для действительно единичного случая. |
| `R-closeable-debt-is-piled-up` | УТВЕРЖДЕНО | `framework-author` | — | О долге, который можно закрыть сегодня, сообщается, когда он перерастает терпимый. |
| `R-shared-tools-in-spec-tools` | УТВЕРЖДЕНО | `framework-author` | A-python-stack | Каждый инструмент реестра methodology.Tools со статусом Implemented — подкоманда в таблице команд cmd/hotam/main.go с уникальным именем. |
| `R-aspiration-decay-days` | УТВЕРЖДЕНО | `framework-author` | — | Сколько дней стремление может стоять без нового подтверждения — 14. |
| `R-docs-generated-from-requirements` | УТВЕРЖДЕНО | `framework-author` | — | Тематические файлы (atoms-operator.md, atoms-substrate.md, atoms-discipline.md, atoms-check.md) генератор создаёт из утверждённых требований, сгруппированных по теме, и пишет в docs/gen/ активного домена. |
| `R-aspiration-is-decayed` | УТВЕРЖДЕНО | `framework-author` | — | Стремление, которое слишком долго не подтверждали, выносится читателю: подтвердить или отказаться. |
| `R-conflict-structurally-visible` | ОТКЛОНЕНО | `framework-author` | A-stakeholders-care | A conflict names its axis, the context where its sides collide and its resolver. |
| `R-chosen-way-is-on-record` | УТВЕРЖДЕНО | `framework-author` | — | Вариант, выбранный в подтверждении, — один из вариантов его конфликта. |
| `R-signed-decision-is-consistent` | УТВЕРЖДЕНО | `framework-author` | — | Подтверждение решённого, отложенного или удерживаемого конфликта называет того же человека, что и сам конфликт. |
| `R-testimony-is-attributed` | УТВЕРЖДЕНО | `framework-author` | — | Подтверждение в истории узла называет, кто решил. |
| `R-operator-prompt-from-substrate` | УТВЕРЖДЕНО | `ai-agent` | A-compaction-loses-working, A-bootstrap-self-applies | В CLAUDE.md, инструкции оператора, есть созданный блок CONSTITUTION: он перечисляет утверждённые требования, не повторяя их формулировок. |
| `R-testimony-keeps-the-words` | УТВЕРЖДЕНО | `framework-author` | — | Подтверждение в истории узла хранит то, что сказал человек. |
| `R-testimony-is-by-stakeholder` | УТВЕРЖДЕНО | `framework-author` | — | Человек, которого называет подтверждение в истории узла, — заинтересованная сторона графа. |
| `R-constituting-requirements-converge` | УТВЕРЖДЕНО | `framework-reviewer` | A-bootstrap-self-applies | Ни один конфликт, который только обнаружен или признан, не стоит между двумя утверждёнными требованиями фреймворка. |
| `R-requirement-claim-is-atomic` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | Каждая формулировка Requirement.claim утверждает ровно одно; соединённые союзом разные предметы делятся на отдельные требования. |
| `R-check-method-is-atomic` | УТВЕРЖДЕНО | `framework-reviewer` | A-text-grounded-in-models | Каждый инвариант `check_*` обеспечивает ровно одно правило; проверка нескольких правил делится на отдельные функции `check_*`. |
| `R-deferred-gate-names-its-reason` | УТВЕРЖДЕНО | `framework-author` | — | Отложенный этап называет свою причину. |
| `R-bijection-r-to-enforcer-draft` | ОТКЛОНЕНО | `framework-reviewer` | A-text-grounded-in-models | Each ENFORCED Requirement shall name exactly one enforcer in its `enforced_by` after atomization is complete. |
| `R-deferred-gate-names-a-real-conflict` | УТВЕРЖДЕНО | `framework-author` | — | Каждый конфликт, названный в причине отложенного этапа, существует. |
| `R-agent-is-a-directory` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Агент домена — это каталог `domains/<name>/agents/<agent>/`. |
| `R-signed-gate-names-its-signer` | УТВЕРЖДЕНО | `framework-author` | — | Пройденный этап называет, кто дал решение. |
| `R-agent-has-own-crystal` | ОТКЛОНЕНО | `ai-agent` | A-finite-context-operators, A-compaction-loses-working | Each domain-agent shall carry its own `CLAUDE.md` file as its operator-prompt crystal. |
| `R-signed-gate-keeps-the-words` | УТВЕРЖДЕНО | `framework-author` | — | Пройденный этап хранит слова решения. |
| `R-agent-has-own-tools-dir` | УТВЕРЖДЕНО | `ai-agent` | A-finite-context-operators | У каждого агента домена есть подкаталог `tools/` с его личными инструментами. |
| `R-signed-gate-carries-evidence` | УТВЕРЖДЕНО | `framework-author` | — | Пройденный этап несёт хотя бы одно непустое свидетельство. |
| `R-agent-imports-framework` | ОТКЛОНЕНО | `framework-author` | A-content-free-honest | An agent's code shall import the framework body (`hotam_spec.*`) as shared infrastructure; the framework body is owned by no single agent. |
| `R-signed-gate-signer-is-known` | УТВЕРЖДЕНО | `framework-author` | — | Человек, который пропустил требование через этап, — заинтересованная сторона графа. |
| `R-gate-signoff-single-carrier` | УТВЕРЖДЕНО | `framework-author` | — | Если этап подписан в прогоне, все более ранние этапы подписаны в том же прогоне. |
| `R-task-spawn-is-ephemeral` | ОТКЛОНЕНО | `ai-agent` | A-finite-context-operators | A task-agent invocation (a sh/Agent-tool call) is a hand: it returns conclusions and does not persist between invocations. |
| `R-acceptance-stage-outside-gate-order` | УТВЕРЖДЕНО | `framework-author` | — | Подписанный этап из объявленного порядка проверяется в свою очередь; приёмка может стоять вне порядка, любой другой пропущенный в нём этап считается необъявленным. |
| `R-domain-delegation-persists` | ОТКЛОНЕНО | `framework-author` | A-finite-context-operators | A domain-delegation shall persist as a directory + a substrate node (`Delegation`). |
| `R-crystal-carries-short-form` | УТВЕРЖДЕНО | `framework-author` | — | Краткая форма текста — его изложение; если его нет — первое предложение, когда ясно, где оно кончается; иначе весь текст. |
| `R-task-spawn-log-runtime` | УТВЕРЖДЕНО | `ai-agent` | A-finite-context-operators | Инструмент spawn_agent при каждом вызове дописывает запись в .runtime/spawn-log.jsonl: родителя, вид потомка, тему задачи и отметку времени. |
| `R-shelf-is-in-contents` | УТВЕРЖДЕНО | `framework-author` | — | В домене с оглавлением неотклонённое требование читают под темой, которая есть в оглавлении. |
| `R-tools-registry-generated` | УТВЕРЖДЕНО | `framework-author` | — | Список доступных инструментов создаётся из единого реестра methodology.Tools (internal/methodology) и никогда не ведётся руками в тексте: у каждого инструмента есть раздел Canon, назначение и статус Implemented или Planned, и блок EMBEDDED-TOOLS в CLAUDE.md создаётся из этого реестра. |
| `R-private-tools-in-agent-folder` | УТВЕРЖДЕНО | `framework-author` | — | Инструменты, доступные только одному агенту, лежат в подкаталоге tools/ этого агента (domains/\<domain>/agents/\<name>/tools/). |
| `R-tree-of-crystals-cognitive-trigger` | ОТКЛОНЕНО | `framework-author` | A-finite-context-operators | Tree-of-crystals delegation shall fire when a sub-domain's detail granularity exceeds the director's altitude, independently of the φ-cap size trigger. |
| `R-domain-delegation-as-node` | ОТКЛОНЕНО | `framework-author` | A-finite-context-operators | A domain-delegation shall be recorded as a `Delegation` substrate node with fields parent_op, child_op, scope, border, returns_contract, crystal_path. |
| `R-setup-claude-generates-settings` | ОТКЛОНЕНО | `framework-author` | A-python-stack | The file `.claude/settings.json` shall be generated by `spec/tools/setup_claude.py` deterministically; hand-edits are forbidden by a meta-test. |
| `R-audit-atomicity-tool` | УТВЕРЖДЕНО | `framework-author` | — | Аудит атомарности субстрата (составные требования, составные инварианты check_*, взаимное соответствие требований и проверок, поиск осиротевших) выполняет детерминированный инструмент, а не разовый запуск руками. |
| `R-context-hook-piggybacks-cah-stamp` | ОТКЛОНЕНО | `framework-author` | A-finite-context-operators | The project-local hook (context_producer.py, wired via PostToolUse + Stop in .claude/settings.local.json) shall read a context-cache.json written by the global statusline script and write spec/.runtime/context.json. |
| `R-seed-in-src` | ОТКЛОНЕНО | `framework-author` | — | The framework shall ship with a seed graph baked into spec/src/hotam_spec/graph.py so the demo runs without setup. |
| `R-rdf-store` | ОТКЛОНЕНО | `framework-author` | — | The tension graph shall be persisted in an RDF triplestore with SHACL shapes and SPARQL traversal. |
| `R-axes-as-module-constant` | ОТКЛОНЕНО | `framework-author` | — | The controlled vocabulary of axes shall live as a module-level REGISTRY in hotam_spec.axis. |
| `R-content-free-no-business-data` | УТВЕРЖДЕНО | `framework-author` | A-python-stack | Фреймворк не поставляет бизнес-данных: вне кода приёма содержания ни одна строка его исходников на Go (internal/*, cmd/hotam/*) не называет ось или заинтересованную сторону какого-либо домена. |
| `R-content-free-no-examples` | УТВЕРЖДЕНО | `framework-author` | — | В исходных модулях фреймворка нет показательного содержания графа; разобранные примеры живут в graph.json доменов и принадлежат пользователю. |
| `R-content-free-no-seed-graph` | УТВЕРЖДЕНО | `framework-author` | — | Во фреймворк не встроен начальный граф: LoadGraph (internal/loader) находит граф пользователя по соглашению, в domains/\<name>/graph.json. |
| `R-empty-content-wellformed` | УТВЕРЖДЕНО | `framework-author` | A-python-stack | Только что склонированный фреймворк с пустым графом проходит все структурные инварианты: пустой граф построен правильно. |
| `R-empty-content-calm-banner` | УТВЕРЖДЕНО | `framework-author` | — | Пока в активном домене нет содержания (граф пуст), `hotam what-now` показывает спокойное «содержания пока нет», а не ошибку. |
| `R-empty-content-gen-notice` | УТВЕРЖДЕНО | `framework-author` | — | Если у домена с профилем потребителя ещё нет graph.json, `hotam gen-spec` завершается успешно и не пишет ни одного файла в docs/gen/ и в общий каталог framework/. |
| `R-boot-reload-three-facts` | УТВЕРЖДЕНО | `ai-agent` | A-compaction-loses-working, A-bootstrap-self-applies | Каждый новый ход оператор начинает с того, что заново читает из субстрата три факта: текущую заполненность контекста, верхнее действие what-now и соотношение SETTLED, DRAFT и необеспеченных. |
| `R-boot-cite-in-first-sentence` | УТВЕРЖДЕНО | `ai-agent` | A-compaction-loses-working, A-bootstrap-self-applies | Оператор называет хотя бы один из трёх фактов субстрата в первом предложении каждого содержательного ответа. |
| `R-glossary-generated` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | Контролируемый словарь терминов методологии создаётся как общий для проекта файл framework/GLOSSARY.md. |
| `R-glossary-sync-fails-dead` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | Тест согласованности словаря падает, когда определённый в словаре термин нигде во фреймворке не используется. |
| `R-glossary-sync-fails-unused` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | Тест согласованности словаря падает, когда использованного во фреймворке якоря раздела нет в словаре. |
| `R-glossary-drift-stable` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | Закоммиченный framework/GLOSSARY.md побайтно равен тому, что получится из текущего словаря заново. |
| `R-lifecycle-type-exists` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | Общий модуль жизненных циклов определяет типы State, Transition и Lifecycle. |
| `R-process-types-exist` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models, A-bootstrap-self-applies | В internal/ontology/process.go определены структуры Process, Step, Goal и TargetState и канонические жизненные циклы ProcessLifecycle и GoalLifecycle. |
| `R-process-opt-in` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models, A-bootstrap-self-applies | Процессы необязательны: граф, который не объявил ни одного Process, не имеет ни одного. |
| `R-process-lifecycle-wellformed-aspect` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models, A-bootstrap-self-applies | У каждого узла Process правильно построенный жизненный цикл; это проверяет check_process_lifecycle_wellformed. |
| `R-process-roles-declared-aspect` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models, A-bootstrap-self-applies | Каждая роль, названная в шаге процесса, объявлена в roles_required этого процесса. |
| `R-process-goal-owner-is-operator-aspect` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models, A-bootstrap-self-applies | Каждый Goal.owner ссылается на существующий Operator.id; это проверяет check_goal_owner_is_operator. |
| `R-process-typed-anchors-extended` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models, A-bootstrap-self-applies | check_typed_anchors проверяет префиксы PR- и GOAL- у узлов Process и Goal. |
| `R-entity-type-lifecycle-wellformed` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models, A-bootstrap-self-applies | EntityType.lifecycle каждого типа — правильно построенный Lifecycle; это проверяет check_entity_type_lifecycle_wellformed. |
| `R-entity-instance-state-in-lifecycle` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models, A-bootstrap-self-applies | EntityInstance.state всегда допустимое состояние жизненного цикла EntityType.lifecycle своего типа. |
| `R-entity-instance-required-fields` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models, A-bootstrap-self-applies | У каждого EntityInstance заданы значения всех полей EntityField с required=True. |
| `R-entity-instance-id-prefix` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models, A-bootstrap-self-applies | EntityInstance.id всегда начинается с 'ENT-\<entity_type>-' (правило типизированных якорей). |
| `R-entity-instance-refs-resolve` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models, A-bootstrap-self-applies | Каждое поле-ссылка EntityInstance ведёт на существующий узел графа, как велит его ref_target. |
| `R-entity-field-kind-known` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models, A-bootstrap-self-applies | EntityField.kind всегда один из ENTITY_FIELD_KINDS (string \| number \| enum \| reference \| state). |
| `R-entity-typed-anchors` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models, A-bootstrap-self-applies | check_typed_anchors проверяет префикс ENT- у узлов EntityInstance. |
| `R-process-drives-existing-entities` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models, A-bootstrap-self-applies | Каждое имя сущности в Process.drives_entities соответствует EntityType, объявленному в g.entity_types. |
| `R-step-invokes-known-transition` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models, A-bootstrap-self-applies | Непустой Step.transition всегда называет событие перехода, объявленное в EntityType.lifecycle ведомого типа. |
| `R-dependency-tracked` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Каждая запись Requirement.relations использует известный вид связи и называет существующее требование. |
| `R-dependency-drives-parallel` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Независимые части сети зависимостей можно передать параллельным подоператорам. |
| `R-dependency-drives-sequential` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Цепочки зависимостей в сети обрабатываются последовательно. |
| `R-crystal-is-claude-md` | УТВЕРЖДЕНО | `ai-agent` | A-compaction-loses-working, A-bootstrap-self-applies | Кристаллизованный субстрат каждого оператора — его собственный файл CLAUDE.md. |
| `R-crystal-reload-by-reference` | УТВЕРЖДЕНО | `ai-agent` | A-compaction-loses-working, A-bootstrap-self-applies | Оператор перечитывает свой кристалл (CLAUDE.md) по ссылке, а не носит его содержимое в рабочем контексте. |
| `R-crystal-tree-hierarchy` | УТВЕРЖДЕНО | `ai-agent` | A-compaction-loses-working, A-bootstrap-self-applies | Иерархия делегирования — дерево кристаллов CLAUDE.md, по одному на оператора, и каждый ограничен бюджетом контекста своего оператора. |
| `R-enforced-names-enforcer` | УТВЕРЖДЕНО | `framework-author` | A-most-knowledge-crystallizable | Требование ENFORCED называет, что его обеспечивает: проверку или тест в enforced_by либо код в implemented_by вместе с его тестом в verified_by. |
| `R-critical-core-methodology` | УТВЕРЖДЕНО | `domain-user` | A-text-grounded-in-models | Критическое ядро самой методологии — шесть инвариантов, названных в criticalCoreNames (internal/generator/constitution.go). |
| `R-critical-core-per-domain` | УТВЕРЖДЕНО | `domain-user` | A-text-grounded-in-models | Критическое ядро бизнес-домена (деньги, доступ, SLA) настраивается отдельно в каждом домене и фреймворком не навязывается. |
| `R-bijection-r-to-enforcer` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | Имена check_* у требований SETTLED ENFORCED и реестр инвариантов совпадают в обе стороны: каждое имя зарегистрировано, и каждая зарегистрированная проверка, кроме заглушек и делегирующих, названа. |
| `R-tool-is-its-own-requirement` | УТВЕРЖДЕНО | `framework-author` | — | Каждый инструмент реестра methodology.Tools отображается производным требованием R-tool-\<command>, которое несёт собственный текст этого инструмента. |
| `R-agent-scoped-constitution` | УТВЕРЖДЕНО | `framework-author` | — | Для каждого каталога domains/\<name>/agents/\<name>/ `hotam gen-spec` пересоздаёт блок CONSTITUTION в CLAUDE.md этого агента, отобранный по его SCOPE — набору префиксов R-id. |
| `R-repo-map-generated` | ОТКЛОНЕНО | `framework-author` | A-python-stack | CLAUDE.md shall contain a REPO-MAP block listing every spec/src/hotam_spec/*.py, spec/tools/*.py, docs/gen/*.md, and spec/content/*.py with a one-line role from its module docstring or front matter. |
| `R-agent-declares-purpose` | УТВЕРЖДЕНО | `framework-author` | — | Каждый агент в domains/\<name>/agents/\<name>/ объявляет непустой PURPOSE: одну машиночитаемую строку рядом со SCOPE о том, чем этот агент занимается. |
| `R-agent-map-generated` | УТВЕРЖДЕНО | `framework-author` | — | Когда появляются каталоги агентов, блок AGENT-MAP в CLAUDE.md перечисляет каждого агента (domains/\<name>/agents/\<agent>/): его PURPOSE, префиксы SCOPE, число утверждённых атомов в его области, число личных и общих инструментов и путь к кристаллу. |
| `R-domain-is-a-directory` | УТВЕРЖДЕНО | `framework-author` | — | Бизнес-домен — это каталог `domains/<name>/`. |
| `R-domain-has-manifest` | УТВЕРЖДЕНО | `framework-author` | — | В каждом каталоге домена репозитория фреймворка, где есть graph.json, есть и manifest.json, который загружается. |
| `R-domain-declares-director` | УТВЕРЖДЕНО | `framework-author` | — | Когда в домене больше одного агента, DIRECTOR из его манифеста указывает на существующий каталог агента `domains/<name>/agents/<DIRECTOR>/`. |
| `R-domain-owns-graph-py` | УТВЕРЖДЕНО | `framework-author` | — | У каждого `domains/<name>/` своё хранилище графа (`graph.json`) с требованиями, конфликтами и допущениями; загружает и записывает его общий загрузчик. |
| `R-domain-owns-docs-gen` | УТВЕРЖДЕНО | `framework-author` | — | В `domains/<name>/docs/gen/` нет ни одного файла, который генератор не пишет для графа этого домена. |
| `R-domain-owns-tools-and-agents` | УТВЕРЖДЕНО | `framework-author` | — | В `domains/<name>/` каталоги `tools/` (личные инструменты) и `agents/` (подоператоры) появляются, только когда действительно создан инструмент или подагент, а не заготавливаются заранее; домен без них правильно не имеет ни того, ни другого каталога. |
| `R-domain-owns-claude-md` | ОТКЛОНЕНО | `framework-author` | A-python-stack | Each `domains/<name>/CLAUDE.md` is the domain-scoped operator-prompt, generated by `gen_spec.py`. |
| `R-framework-claude-md-is-domain-free` | ОТКЛОНЕНО | `framework-author` | A-python-stack | The root `CLAUDE.md` shall contain only framework-level content, referencing domains exclusively through the DOMAIN-MAP block. |
| `R-domain-map-generated` | УТВЕРЖДЕНО | `framework-author` | — | В корневом `CLAUDE.md` есть блок DOMAIN-MAP: он перечисляет каждый `domains/<name>/` с id, описанием, целями, директором, путём и тремя числами: принятых требований, обеспеченных и самоисполняемых атомов. |
| `R-director-agent-required-per-domain` | УТВЕРЖДЕНО | `framework-author` | — | Когда в домене больше одного агента, в нём есть агент `director` в `domains/<name>/agents/director/` — оператор, с которого начинают. |
| `R-agent-is-recursive-director` | УТВЕРЖДЕНО | `framework-author` | — | Каждый агент в `domains/<name>/agents/<a>/` — директор своей области SCOPE и содержит собственный подкаталог `agents/`; рекурсия заканчивается пустым каталогом `agents/`. |
| `R-framework-shared-docs-generated` | УТВЕРЖДЕНО | `framework-author` | — | Фреймворк создаёт thinking/*.md и tools/*.md из реестра разделов методологии и реестра инструментов. |
| `R-shared-tool-doc-from-docstring-and-help` | УТВЕРЖДЕНО | `framework-author` | — | Каждый framework/tools/\<command>.md целиком определяется записью этого инструмента в реестре methodology.Tool (Command, Canon, Purpose, Status) и создаётся полностью, без написанного руками содержания. |
| `R-shared-thinking-doc-from-canon-sections` | УТВЕРЖДЕНО | `framework-author` | — | Каждый docs/gen/thinking/\<topic-slug>.md создаётся из своей записи methodology.Sections (Canon, Narrative, Why) и никогда не пишется руками. |
| `R-agent-references-shared-docs` | УТВЕРЖДЕНО | `framework-author` | — | CLAUDE.md каждого агента содержит блок SHARED-DOCS с относительными путями к общим документам о мышлении (ко всем) и об инструментах (по его SCOPE), не повторяя их содержания. |
| `R-agent-has-docs-dir` | УТВЕРЖДЕНО | `framework-author` | — | У каждого агента в domains/\<name>/agents/\<a>/, в том числе у вложенных подагентов, есть подкаталог docs/ для его личных заметок, отдельно от созданного содержания. |
| `R-domain-has-docs-dir` | УТВЕРЖДЕНО | `framework-author` | — | В каждом закоммиченном домене этого репозитория есть каталог docs/. |
| `R-no-hand-edit-graph` | УТВЕРЖДЕНО | `framework-author` | — | graph.json домена меняют только команды записи движка; изменение в обход них обнаруживается, как только graph.lock или реестр требований на Go перестаёт с ним совпадать. |
| `R-method-matches-docstring` | ОТКЛОНЕНО | `framework-author` | A-python-stack | Each check_* function registered in the invariant registry shall carry a Claim/Rule/Why text that shares non-trivial lexical overlap with its Violation messages. |
| `R-root-claude-md-is-sentinel-only` | УТВЕРЖДЕНО | `framework-author` | — | Корневой CLAUDE.md и его двойники AGENTS.md и GEMINI.md создаёт gen-spec из шаблона, в теле которого только краткая шапка фреймворка и созданные блоки между маркерами, без написанного руками текста между ними. |
| `R-entities-md-generated` | УТВЕРЖДЕНО | `framework-author` | — | domains/\<name>/docs/gen/ENTITIES.md создаёт gen-spec из графа домена: в нём каждый EntityType с диаграммой жизненного цикла Mermaid, полями, относящимися к нему проверками check_entity_* и экземплярами. |
| `R-entity-derived-requirement` | УТВЕРЖДЕНО | `framework-author` | — | Каждый EntityType графа домена отображается в FRAMEWORK-INVARIANTS.md домена как R-entity-\<slug>, а его enforced_by перечисляет охватывающие его проверки check_entity_*. |
| `R-entity-is-declarative` | УТВЕРЖДЕНО | `framework-author` | — | Фреймворк не поставляет встроенных значений EntityType: каждый тип сущности объявляет домен в своём графе. |
| `R-entity-reuses-lifecycle` | УТВЕРЖДЕНО | `framework-author` | — | EntityType.Lifecycle каждого типа — это значение Lifecycle (опорный тип §Lifecycle); параллельного механизма состояний нет. |
| `R-entity-checks-by-iteration` | УТВЕРЖДЕНО | `framework-author` | — | Семейство инвариантов check_entity_* охватывает каждый объявленный EntityType, перебирая g.EntityTypes, и для нового типа не требует нового кода check_*. |
| `R-entity-state-conflict-surfaced` | УТВЕРЖДЕНО | `framework-author` | — | Когда два процесса ведут один EntityType в несовместимые конечные или спокойные состояния, это всплывает действием P5 LATENT_CONNECTOR через entity_state_conflict_suspects(). |
| `R-root-claude-md-contains-domain-crystal` | ОТКЛОНЕНО | `framework-author` | A-python-stack | Root CLAUDE.md shall embed the full content of the active domain's CLAUDE.md inside a DOMAIN-CRYSTAL sentinel block generated by gen_spec.py. |
| `R-operator-prompt-loaded-at-session-start` | ОТКЛОНЕНО | `framework-author` | — | A SessionStart hook shall run `hotam gen-spec` before the operator's first turn of any session, ensuring root CLAUDE.md is current substrate-derived state. |
| `R-three-cipher-pulse-structurally-injected` | УТВЕРЖДЕНО | `framework-author` | — | Сводка из трёх показателей (верхнее действие, долг, контекст) есть в созданном блоке LIVE-STATE. |
| `R-post-compact-regen-from-substrate` | ОТКЛОНЕНО | `framework-author` | — | A PostCompact hook shall run `hotam gen-spec` after every auto-compact so the post-compact prompt reload reads fresh substrate-derived CLAUDE.md, not the stale pre-compact version. |
| `R-project-name-hotam-spec` | УТВЕРЖДЕНО | `framework-author` | A-python-stack | Проект называется Hotam-Spec: путь модуля Go намеренно github.com/PHPCraftdream/HotamSpec, каталог собственного домена — domains/hotam-spec-self, а CLI — cmd/hotam. |
| `R-parallel-mutating-agents-use-worktree` | УТВЕРЖДЕНО | `framework-author` | — | Параллельные агенты, которые меняют отслеживаемые файлы репозитория, работают в отдельных git worktree, если только не доказано, что их файлы не пересекаются и на время их работы не намечена операция git, переписывающая историю. |
| `R-claude-md-consolidates-when-single-agent` | УТВЕРЖДЕНО | `framework-author` | — | Пока в репозитории один домен и нет подагентов, корневой CLAUDE.md содержит все блоки инструкции оператора. |
| `R-operator-crystal-embeds-thinking` | ОТКЛОНЕНО | `framework-author` | A-python-stack | The operator's CLAUDE.md shall embed the full content of its scope-relevant thinking documentation inline, not as markdown links, so the operator holds the methodology itself rather than a table of contents. |
| `R-operator-crystal-embeds-tools` | ОТКЛОНЕНО | `framework-author` | A-python-stack | The operator's CLAUDE.md shall embed the full content of its scope-relevant tool documentation inline, not as markdown links. |
| `R-sub-agent-crystal-triad` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | CLAUDE.md каждого подагента состоит из трёх частей: отобранное по области мышление методологии, ссылка на родительского агента и собственное бизнес-содержание домена, тоже отобранное по области (CONSTITUTION). |
| `R-claude-md-template-driven` | УТВЕРЖДЕНО | `framework-author` | — | CLAUDE.md создаётся подстановкой готового содержания вместо <!-- mind --> и <!-- business --> в CLAUDE.md.template.txt; остальной текст шаблона сохраняется дословно. |
| `R-operator-crystal-embeds-thinking-distilled` | УТВЕРЖДЕНО | `framework-author` | — | При полном профиле генерации (собственные домены движка; облегчённый профиль потребителя блок мышления пропускает) CLAUDE.md оператора содержит по одному предложению-правилу на каждую тему мышления (из Section.Canon, через shortForm) и ссылку на domains/\<domain>/docs/gen/thinking/\<slug>.md, а не многострочную выжимку правила и обоснования. |
| `R-operator-crystal-embeds-tools-distilled` | УТВЕРЖДЕНО | `framework-author` | — | При полном профиле генерации (собственные домены движка; облегчённый профиль потребителя блок инструментов пропускает и framework/tools/ не пишет) CLAUDE.md оператора содержит блок EMBEDDED-TOOLS: в нём число инструментов со статусами Implemented и Planned из реестра methodology.Tool и отсылка к `hotam -h`, `hotam status --json`, `hotam req`, `hotam brief` и framework/tools/INDEX.md за подробностями. Это краткий указатель, а не пересказ каждого инструмента. |
| `R-crystal-carries-role-seed` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | При полном профиле генерации блок OPERATOR-ROLE кристалла называет область оператора, его роль хранителя согласованности между спецификацией, тестами и намерением бизнеса и порождающий закон методологии. |
| `R-crystal-carries-mediation-loop` | УТВЕРЖДЕНО | `framework-author` | A-bootstrap-self-applies | При полном профиле генерации блок MEDIATION-LOOP кристалла называет шесть шагов обработки ввода (ORIENT, LOCATE, CONFRONT, TRANSLATE, PRESENT, LAND) и упоминает только зарегистрированные команды hotam. |
| `R-crystal-carries-recursion-seed` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | При полном профиле генерации (собственные домены движка; облегчённый профиль потребителя этот блок пропускает) корневой CLAUDE.md содержит созданный блок OPERATOR-RECURSION, где описано, как порождать подоператора: то же семя, суженное до части области. |
| `R-constitution-is-index` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators, A-compaction-loses-working | Конституция — указатель, а не каталог: формулировок требований она не повторяет, docs/gen/AGENT-CONTEXT.md перечисляет вошедшие в неё утверждённые требования по id, а полные формулировки остаются в docs/gen/REQUIREMENTS.md. |
| `R-speculative-aspects-frozen` | УТВЕРЖДЕНО | `framework-author` | — | Сущности, объединение нескольких доменов и рекурсия подагентов не развиваются, пока заморожены; размораживает их только настоящий бизнес-домен, который показал конкретную нужду. |
| `R-reflection-predicates-first-class` | УТВЕРЖДЕНО | `framework-author` | — | Условия самодиагностики оператора — именованные функции-предикаты, которые смотрят только на граф; diagnose.AllFindings собирает их в одном постоянном порядке. |
| `R-conflict-addressing-resolves-variables` | УТВЕРЖДЕНО | `framework-author` | — | `hotam apply-proposal` находит конфликт, к которому относится предложение, по точной строке id и отвергает неизвестный id, не меняя граф. |
| `R-proposed-conflict-kind-exists` | УТВЕРЖДЕНО | `framework-author` | — | В протоколе предложений есть вид ProposedConflict (kind='Conflict'): через `hotam apply-proposal` он создаёт в графе активного домена новый узел Conflict. |
| `R-latent-connectors-cluster-by-assumption` | УТВЕРЖДЕНО | `framework-author` | — | Подозрения на скрытую связь собираются в одну группу на каждый набор общих допущений, а не только перечисляются отдельными парами требований. |
| `R-presented-pending-decision-type` | УТВЕРЖДЕНО | `framework-reviewer` | — | Каждый файл предложения в репозитории лежит в proposals/ или в domains/\<name>/proposals/. |
| `R-land-gate-tier-selector` | УТВЕРЖДЕНО | `framework-author` | — | hotam gate (internal/gate.SelectTier1) для заданного якоря выбирает набор T1 — целевые проверки из enforced_by этой цели (объединение найденных имён check_* и Test*) — и не требует для этого полного набора тестов. |
| `R-tiered-gate-not-a-commit-gate` | УТВЕРЖДЕНО | `framework-author` | A-python-stack | Полный набор go test ./... остаётся обязательной проверкой перед вливанием изменения, и CI запускает его для pull request; полный локальный прогон не требуется. Уровень T1 с целевыми проверками (hotam gate / internal/gate.SelectTier1) — самостоятельный вспомогательный инструмент выбора и никогда не заменяет полный прогон в CI. |
| `R-doc-names-reader` | УТВЕРЖДЕНО | `framework-author` | — | Каждый созданный документ называет в шапке своего читателя — id существующей заинтересованной стороны. |
| `R-initiator-supplies-domain-content` | УТВЕРЖДЕНО | `domain-user` | A-text-grounded-in-models | Агент получает содержание домена от своего инициатора при запуске и кристаллизует его в спецификацию-код домена (graph.json). |
| `R-enforced-by-resolvable` | УТВЕРЖДЕНО | `framework-author` | — | Каждая запись enforced_by требования SETTLED ENFORCED ведёт к зарегистрированному инварианту check_* или к функции Test* верхнего уровня в internal/ или cmd/. |
| `R-land-tier-trace` | УТВЕРЖДЕНО | `framework-author` | — | Каждое применённое предложение, дошедшее до шага проверки LAND, дописывает в журнал land уровень проверки (T1 — целевая, T2 — полный набор), выбранные тесты (или слово 'full') и итог проверки и закрытия; запись делается ПОСЛЕ проверки, поэтому она говорит о том, что действительно выполнялось. |
| `R-commit-boundary-checkable` | УТВЕРЖДЕНО | `framework-author` | — | Команда состояния проверок отвечает по журналу land, прошла ли полная проверка T2 не раньше последней записи, проверенной только по T1: код выхода 0 — граница соблюдена, 1 — не соблюдена, с перечнем целей T1 без полной проверки. Это проверяемая ЧАСТЬ требования R-tiered-gate-not-a-commit-gate: команда не проверяет, что её запустили, не замечает предстоящий коммит и не заменяет дисциплину, которую R-tiered-gate-not-a-commit-gate возлагает на человека. |
| `R-unmeasured-cipher-names-user-action` | ОТКЛОНЕНО | `ai-agent` | A-finite-context-operators | While the context cipher is UNMEASURED, the generated LIVE-STATE shall name the exact user-run command that activates measurement. |
| `R-trust-anchor-delegation-explicit-only` | УТВЕРЖДЕНО | `framework-author` | A-stakeholders-care, A-bootstrap-self-applies | Передать агенту обязанность личной подписи можно ТОЛЬКО ЯВНО — для отдельного случая или заранее для объявленной серии; она никогда не подразумевается и не действует постоянно по умолчанию. |
| `R-unresolvable-conflict-carries-variants` | ОТКЛОНЕНО | `framework-reviewer` | — | A Conflict unresolvable by amending its member requirements shall carry at least two elaborated behavior variants; the operator presents the variants, the resolver chooses. |
| `R-no-observation-type` | УТВЕРЖДЕНО | `framework-reviewer` | A-most-knowledge-crystallizable | В онтологии (internal/ontology) нет структур Observation и Evidence: единственный узел, который несёт убеждение, — Assumption. |
| `R-core-imports-stdlib-or-hotam-spec-only` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Каждый импорт в основных пакетах Go (internal/*, cmd/hotam/*) ведёт в стандартную библиотеку Go или в сам модуль hotam: сторонних зависимостей нет. |
| `R-agent-code-imports-framework` | УТВЕРЖДЕНО | `framework-author` | A-agent-code-imports-framework-directionally | Тело фреймворка (пакеты Go `internal/*` и `cmd/hotam`) никогда не импортирует из личных каталогов agents/ или tools/ агента или домена; код агента может импортировать фреймворк как общую инфраструктуру. |
| `R-task-spawn-is-a-hand` | УТВЕРЖДЕНО | `ai-agent` | A-finite-context-operators | Запуск агента под задачу (вызов sh или инструмента Agent) — это «рука»: разовое переданное действие, а не постоянный подоператор. |
| `R-atomicity-ratchet-no-growth` | УТВЕРЖДЕНО | `framework-reviewer` | A-text-grounded-in-models | Набор формулировок требований и инвариантов check_*, которые аудит атомарности отметил как составные (COMPOUND), никогда не становится больше замороженной базы. |
| `R-framework-owned-by-no-agent` | УТВЕРЖДЕНО | `framework-author` | A-framework-shared-infra-no-owner | Телом фреймворка (деревом пакетов `internal/`) не владеет ни один агент: это общая инфраструктура, которую может импортировать код любого агента. |
| `R-conflict-held-state` | УТВЕРЖДЕНО | `framework-reviewer` | A-bootstrap-self-applies | Conflict.lifecycle допускает состояние HELD(причина), а ConflictTransition в него без decided_by отвергается. |
| `R-variant-choice-is-decision` | УТВЕРЖДЕНО | `framework-reviewer` | A-stakeholders-care | Производное требование создаётся из удерживаемого конфликта (HELD) только после того, как ConflictTransition решающего назовёт выбранный вариант и переведёт конфликт из HELD в DECIDED. |
| `R-unresolvable-classified-by-human` | УТВЕРЖДЕНО | `framework-reviewer` | A-stakeholders-care | Признать, что конфликт нельзя разрешить правкой его сторон, может только человек; ИИ никогда не выводит этого автоматически. |
| `R-scope-is-projection` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Поддомен оператора — вычисляемая ПРОЕКЦИЯ (набор id, отобранный по префиксу из общего графа) и никогда не копия узлов. |
| `R-scope-overlap-generated` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Когда области двух операторов содержат один узел, пересечение вычисляется, а не скрывается и не сливается молча; показ этого пересечения в кристалле каждого оператора отложен, пока не появится настоящий второй оператор. |
| `R-overlap-single-presenter` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Для каждого узла, на который претендуют области двух и более операторов, однозначно определяется ровно один представляющий. |
| `R-spawn-log-carries-isolation` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Каждая запись журнала запусков содержит поля isolation (worktree\|shared) и mutating (bool); если вызывающий их не указал, подставляются shared и false. |
| `R-boot-cite-measured` | ОТКЛОНЕНО | `ai-agent` | A-finite-context-operators | A Stop hook shall lexically check whether the first sentence of the operator's last reply in the transcript contains a typed anchor (R-/C-/A-/OP-/GOAL-/section-sign), logging the result to spec/.runtime/boot-cite-log.jsonl, checked as a form-level (not substance-level) signal. |
| `R-land-tier-trace-skips-dry-run` | УТВЕРЖДЕНО | `framework-author` | — | Пробный запуск предложения никогда не пишет в журнал land. |
| `R-land-tier-trace-best-effort` | УТВЕРЖДЕНО | `framework-author` | — | Испорченный или недоступный для записи журнал land никогда не срывает применение, у которого всё остальное успешно: запись делается по возможности и только предупреждает. |
| `R-domain-map-shows-pulse` | УТВЕРЖДЕНО | `framework-author` | — | Блок DOMAIN-MAP корневого CLAUDE.md для каждого домена содержит строку об открытых действиях: сколько их и какое верхнее. |
| `R-tension-audit-shortlist-tool` | УТВЕРЖДЕНО | `framework-author` | — | Инструмент выдаёт детерминированный, без участия языковой модели, короткий список пар утверждённых требований, за которыми может скрываться неразрешённое напряжение. |
| `R-tension-audit-presents-only` | УТВЕРЖДЕНО | `framework-author` | — | Составление списка возможных напряжений не меняет граф, который читает; каждая показанная пара — подозрение для просмотра, а не решённый конфликт. |
| `R-tension-audit-staleness-visible` | УТВЕРЖДЕНО | `framework-author` | — | what-now показывает действие (только в CLI) по счётчику 'generative-audit', когда аудит напряжений ни разу не запускался или число утверждённых требований выросло после последнего записанного прохода больше чем на GENERATIVE_AUDIT_STALE_DELTA. |
| `R-revisit-markers-evaluated` | УТВЕРЖДЕНО | `framework-author` | — | what-now показывает отдельное действие (только в CLI) для каждого решённого конфликта, revisit_marker которого ни разу не оценивали или оценивали так давно, что с тех пор прибавилось больше допустимого числа утверждённых атомов. |
| `R-assumption-transition-kind-exists` | УТВЕРЖДЕНО | `framework-author` | — | В протоколе предложений есть вид ProposedAssumptionTransition (kind='AssumptionTransition'): через `hotam apply-proposal` он меняет статус существующего допущения (HOLDS/UNCERTAIN/DEAD/IMPLEMENTS) на месте, дописывает причину к его тексту и никогда не удаляет узел. |
| `R-proposed-stakeholder-kind-exists` | УТВЕРЖДЕНО | `framework-author` | — | В протоколе предложений есть вид ProposedStakeholder (Kind="Stakeholder"): он создаёт в графе активного домена новую заинтересованную сторону, добавляя её в g.Stakeholders, и отвергает повторный id. |
| `R-sensorium-committed` | ОТКЛОНЕНО | `framework-author` | — | The universal sensorium hooks (SessionStart/PostCompact gen_spec, UserPromptSubmit emit_cipher+claude_md_diff_watch+attention_hook, PreToolUse graph-guard, Stop context_producer) shall live in a committed project settings.json generated by a setup tool with commands portable via $CLAUDE_PROJECT_DIR, never only in the personal git-ignored settings.local.json. |
| `R-user-request-decomposed-to-tickets` | УТВЕРЖДЕНО | `ai-agent` | — | Получив просьбу пользователя, оператор сразу, до начала работы, раскладывает её в диалоге на тикеты и спрашивает, куда их записать: в задачи сеанса или в систему тикетов. |
| `R-ticket-engine-on-disk` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | Единицы работы ведутся долговечными тикетами на диске, tickets/\<status>/T-\<n>.md: заголовок в JSON и тело в Markdown; создают их и переносят между каталогами статусов инструменты ticket_*. |
| `R-ticket-carries-history` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | В каждом тикете есть раздел ## History, который только дополняется: каждое изменение (создание, смена статуса, комментарий, правка текста) оставляет одну машиночитаемую запись, а правка текста сохраняет прежний текст. |
| `R-ticket-mutation-via-tools-only` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | Заголовок и History тикета меняют только инструменты ticket_* и никогда — правка файла руками. |
| `R-open-tickets-visible` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | what-now показывает отдельную полосу (только в CLI) со сводкой открытых тикетов на диске по статусам; она читается из файловой системы и никогда не попадает в DiagnoseSignals. |
| `R-attention-registry` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | Есть реестр источников внимания, не зависящий от платформы агента: его collect() запускает каждый зарегистрированный источник и возвращает типизированные записи AttentionSignal, а диагностика по графу одинакова от запуска к запуску. |
| `R-attention-agent-agnostic-core` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | Ядро внимания не называет ни одной платформы агентов (Claude, Anthropic, hook, имя модели), поэтому адаптер платформы — лишь один из потребителей и никогда не владелец. |
| `R-attention-superset-of-diagnose` | УТВЕРЖДЕНО | `framework-author` | A-text-grounded-in-models | Живой список внимания collect(g) включает всё, что даёт детерминированная диагностика графа diagnose(g), и равен ей ровно тогда, когда не подключено ни одного источника, читающего файлы во время работы. |
| `R-attention-claude-adapter` | ОТКЛОНЕНО | `framework-author` | A-text-grounded-in-models | The committed sensorium generator shall wire the Claude attention adapter onto UserPromptSubmit, and that adapter shall delegate to the attention core rather than re-implement sensing. |
| `R-framework-suite-tiered` | УТВЕРЖДЕНО | `framework-author` | — | Каждый тест относится ровно к одному из двух уровней ответственности: «фреймворк» (механика internal/) или «домен» (конкретное содержание собственного домена). Поэтому уровень фреймворка можно выбрать отдельно, и он самодостаточен. |
| `R-framework-suite-domain-independent` | УТВЕРЖДЕНО | `framework-author` | — | Тесты фреймворка проходят при ЛЮБОМ активном домене и без него: они не зависят от того, какой бизнес-домен выбран. |
| `R-work-within-launch-dir` | УТВЕРЖДЕНО | `framework-author` | — | Работающий оператор, который действует командами оболочки или вызовами инструментов, меняет файлы только внутри каталога, из которого запущен, и никогда не трогает среду запуска и общие настройки, если пользователь явно не попросил об ином. Живое поведение нельзя проверить статически (никакой тест закоммиченного кода не видит команд во время работы), поэтому это честная PROSE. |
| `R-unmeasured-cipher-names-host-boundary` | УТВЕРЖДЕНО | `ai-agent` | A-finite-context-operators | Пока показатель контекста не измерен (UNMEASURED), созданный блок LIVE-STATE честно объясняет, что для измерения рабочего контекста нужно содействие среды запуска, которую фреймворк не трогает, и не называет команды, которую следовало бы вызвать. |
| `R-conflict-resolved-in-members-or-mediator` | УТВЕРЖДЕНО | `framework-author` | — | Конфликт разрешается только изменениями внутри графа: правкой его противоречащих сторон и/или введением посредника, который снимает напряжение, — и никогда решением, принятым вне графа. |
| `R-enforcement-perimeter-baselines-guarded` | УТВЕРЖДЕНО | `framework-author` | — | Сторож в среде запуска запрещает напрямую править файлы базы периметра обеспечения (базы тестов-храповиков, закрепление активного домена); разрешённые обновления идут через отдельный инструмент обновления базы. |
| `R-enforcement-perimeter-visible` | УТВЕРЖДЕНО | `framework-author` | — | Хэш содержимого закрепляет файлы кода периметра обеспечения: при любом изменении проверка становится КРАСНОЙ, пока базу сознательно не обновят отдельным инструментом. |
| `R-decided-by-verifiable-signature` | УТВЕРЖДЕНО | `framework-author` | — | Подпись decided_by остаётся свободной строкой, которой доверяют через просмотр; привязать её к проверяемому признаку (автору коммита, криптографической подписи) — дело внешней системы удостоверения, для которой в Signoff оставлено поле instrument. |
| `R-run-speed-guarded` | УТВЕРЖДЕНО | `framework-author` | — | Время прогона тестов не растёт незаметно: самонастраивающийся сторож (база — среднее первых 5 локальных прогонов, умноженное на 1,2; хранится на каждой машине вне git) роняет набор, когда прогон превышает базу. |
| `R-confront-includes-aspirations` | УТВЕРЖДЕНО | `framework-author` | — | На шаге CONFRONT оператор сверяет каждое изменение не только с правилами SETTLED, но и с целями графа, стремлениями IMPLEMENTS и ценностями, и сообщает о любом противоречии до записи. |
| `R-agent-conduct-is-rules-not-tests` | УТВЕРЖДЕНО | `framework-author` | — | Поведение агента — самый высокий уровень абстракции — не выдаётся за проверенное кодом: что код может проверить, то ENFORCED с настоящим тестом; что может проверить только совесть, то честное правило PROSE; одно явно отделено от другого. |
| `R-delegation-is-a-file` | УТВЕРЖДЕНО | `framework-author` | A-finite-context-operators | Каждая передача задачи агенту записывается файлом под контролем версий в delegations/ (DG-\<n>.md), поэтому историю всех передач хранит git. |
| `R-signoff-preserved-in-substrate` | УТВЕРЖДЕНО | `framework-author` | A-stakeholders-care, A-bootstrap-self-applies | Подписанный человеком ConflictTransition или AssumptionTransition сохраняет в узле графа подтверждение (Signoff) с именем решившего. |
| `R-project-root-not-hardcoded` | УТВЕРЖДЕНО | `framework-author` | — | paths.ProjectRoot() находит корень проекта потребителя в постоянном порядке: HOTAM_SPEC_PROJECT_ROOT, затем родитель HOTAM_SPEC_DOMAINS_ROOT, затем метки, найденные вверх от рабочего каталога. Для каталога без меток вне копии фреймворка корня нет. |
| `R-per-node-json-store` | ОТКЛОНЕНО | `framework-author` | — | Each graph node (Requirement/Conflict/Assumption/...) shall be persisted in its own separate JSON file, with a schema validating each file on load, instead of living in the single graph.py. |
| `R-requirement-freshness-fields` | УТВЕРЖДЕНО | `framework-author` | A-most-knowledge-crystallizable | У требования есть необязательные поля свежести (last_reviewed_at, review_after, evidence, source_refs) и ПРОИЗВОДНАЯ история изменений узла, которая только дополняется (history: набор HistoryEntry). Каждую запись HistoryEntry пишет система предложений из разницы полей при каждом изменении уже существующего узла: никогда при первом создании и никогда руками. История СТРУКТУРНО правильна: у каждой записи непустые отметка времени и описание, а отметки не убывают. |
| `R-core-periphery-import-ratchet` | УТВЕРЖДЕНО | `framework-author` | A-core-periphery-layering-holds | Модуль ядра (онтология, граф, предложения, слой инвариантов) никогда не импортирует модуль периферии (внимание, рефлексия, внутренности генератора): зависимость между ядром и периферией направлена только в одну сторону. |
| `R-wheel-build-atomic-verified` | ОТКЛОНЕНО | `framework-author` | A-python-stack | A release artifact shall be produced by a single atomic build command that fuses population + build + a self-check refusing to emit an artifact whose shipped tool-member names do not match the source-of-truth tool set on disk. |
| `R-binary-enforcement-gradient` | ОТКЛОНЕНО | `framework-author` | — | The three-level enforcement gradient (PROSE/STRUCTURAL/ENFORCED) shall be collapsed into a binary ENFORCED/NOT_ENFORCED distinction plus a separate inherently_prose flag, because the middle STRUCTURAL tier is redundant. |
| `R-engine-docs-fingerprint-current` | ОТКЛОНЕНО | `framework-author` | A-finite-context-operators, A-compaction-loses-working | A domain's committed docs/gen/ENGINE-VERSION.md, if present, SHALL carry a stamped engine content fingerprint matching the current engine's own fingerprint (gate.EngineDocsFingerprint), so that a domain whose generated docs were produced by a different engine build is mechanically surfaced as stale. |
| `R-pipeline-stage-names-verbatim` | УТВЕРЖДЕНО | `framework-author` | — | `hotam gen-spec` показывает каждый шаг процесса в PIPELINE.md под тем именем, которое дал автор, а идентификатор из кода — только пометкой рядом. |
| `R-claim-authority-is-one-way` | УТВЕРЖДЕНО | `framework-author` | — | Если домен однажды был с claim_authority "scenario", а его манифест больше этого не объявляет, об этом сообщается. |

## Заинтересованные стороны

| id | имя | домен |
|---|---|---|
| `framework-author` | Framework author | framework integrity, direction, philosophical premises |
| `ai-agent` | AI agent | the three roles (Detector / Socratic / Historian) and the hard boundary |
| `domain-user` | Domain user | a practitioner populating their business domain under spec/content/ |
| `framework-reviewer` | Framework reviewer | independent resolvership of tensions between author and AI |

## Допущения

| id | статус | владелец | утверждение |
|---|---|---|---|
| `A-python-stack` | ПОДТВЕРЖДЕНО | `framework-author` | The framework rests on one concrete, toolable implementation stack: Go, as a single module with the internal/* packages and the cmd/hotam CLI, verified by `go test ./...`. |
| `A-stakeholders-care` | ПОДТВЕРЖДЕНО | `framework-author` | At least two distinct human stakeholders exist who are willing to resolver conflicts. |
| `A-prose-suffices` | ОПРОВЕРГНУТО | `ai-agent` | For the bulk of requirements, EARS-style prose claims plus structural invariants suffice; formal predicates are reserved for the critical core. — [DEAD] Resolver verdict 2026-07-03 (V2), verbatim: «кажется, теста никогда не достаточно. У всего должны быть модели, модели должны иметь простые методы (которые легко читаются (пару строчек), и текстовое поисание, по которому легко проверить, что имплементация метода соотвествует описанию. И должны быть тесты, которые вызывают эти методы. Еще должны быть стейты ... это мы в самом начале собуждали. Тексты сами по себе - это воздух без зелми». Prose alone never sufficed: a claim is trustworthy only when grounded in a model (short readable methods + description checkable against implementation + tests invoking them + states). REPLACED by the HOLDS assumption A-text-grounded-in-models; all 37 dependent requirements were re-linked onto it before this kill. |
| `A-graph-fits-memory` | ПОДТВЕРЖДЕНО | `framework-author` | The whole graph of a domain fits in the memory of one process; streaming is not required. |
| `A-content-free-honest` | ПОДТВЕРЖДЕНО | `framework-author` | An empty spec/content/ is a legitimate ship state — the framework's value is real even before any domain is populated. |
| `A-bootstrap-self-applies` | РЕАЛИЗУЕТ | `framework-reviewer` | The framework can model its own design coherently — Hotam-Spec's own methodology fits its own ontology with no special-casing. — [IMPLEMENTS] Resolver verdict 2026-07-03 (verbatim): 'нужно еще один статус - IMPLEMENTS - значит, что мы пытаемся это сделать, мы стремимся к этому, хотим этого'. A-bootstrap-self-applies is not a fact under question but an aspiration we strive toward — re-typed from UNCERTAIN (58 dependents, top pulse line) to the volitional IMPLEMENTS род rather than re-affirmed HOLDS. Changes род and drops the P4 doubt signal honestly. |
| `A-finite-context-operators` | ПОДТВЕРЖДЕНО | `framework-author` | Operators are finite-context agents; an operator's problem domain must fit its context. |
| `A-compaction-loses-working` | ПОДТВЕРЖДЕНО | `ai-agent` | Knowledge living only in working context is lost on context auto-compaction; only the crystallized substrate survives. |
| `A-most-knowledge-crystallizable` | РЕАЛИЗУЕТ | `framework-reviewer` | Most knowledge can be expressed as a node; where it cannot, that resistance is itself a signal of a missing ontology type. — [IMPLEMENTS] Resolver verdict 2026-07-03 (V3), variant B verbatim: «Б - мы к этому стремимся, при нахождении несоответствия пытаемся исправить на месте сами или через агента-руку». This is not a fact-claim about the world but a VOLITIONAL striving (R-assumption-implements-state): most knowledge is not KNOWN to be crystallizable, but the operator STRIVES to crystallize it and, on finding a mismatch, repairs it in place itself or via a hand-agent. Re-typing UNCERTAIN → IMPLEMENTS retires the standing P4 doubt signal and records the aspiration. |
| `A-conflict-is-a-node-not-an-edge` | ПОДТВЕРЖДЕНО | `framework-author` | A contradiction can only carry its shared knowledge (axis, context, shared root) if it is modeled as a first-class NODE; a `conflicts_with` edge between requirements holds nothing and cannot be clustered or resolvered. |
| `A-agent-code-imports-framework-directionally` | ПОДТВЕРЖДЕНО | `framework-author` | The dependency arrow between agent code and the framework body runs one way only: an agent's code may import hotam_spec.* as shared infrastructure, but hotam_spec.* (and spec/tools/*.py) must never import back from any agent's private tools/ directory. — [HOLDS] Re-stated 2026-07-12 for the Go port: the 'framework body' the original statement called hotam_spec.* is now the Go framework packages (internal/* and cmd/hotam), and the 'shared tools' it called spec/tools/*.py are not yet ported. The directional principle is unchanged -- an agent's code may import the framework body, and the framework body must never import back from any agent's private tools/ directory. The assumption HOLDS (no agent has been scaffolded in the Go port, so the arrow is vacuously one-way); only the package identifiers were Python-isms, now corrected to the Go packages. |
| `A-framework-shared-infra-no-owner` | ПОДТВЕРЖДЕНО | `framework-author` | The framework body (hotam_spec.*) is shared infrastructure any agent's code may import; it is owned by no single agent -- ownership is a governance convention, not a per-agent claim. — [HOLDS] Re-stated 2026-07-12 for the Go port: the 'framework body' the original statement called hotam_spec.* is now the Go framework packages (internal/* and cmd/hotam). It is shared infrastructure any agent's code may import and is owned by no single agent -- ownership is a governance convention, not a per-agent claim. The assumption HOLDS unchanged in essence; only the package identifier was a Python-ism, now corrected to the Go packages. |
| `A-text-grounded-in-models` | ПОДТВЕРЖДЕНО | `domain-user` | Text alone is air without ground: every claim is grounded in a model that has short readable methods, a textual description checkable against the method's implementation, tests that invoke those methods, and states (lifecycles). A requirement resting on this assumption is trustworthy only insofar as such a grounding model exists behind it. |
| `A-single-human-wears-all-hats` | ПОДТВЕРЖДЕНО | `domain-user` | In the current phase all stakeholder roles (domain-user/framework-reviewer/framework-author in self, dev-resolver/pipeline-operator in hotam-dev) are worn by one human; role-separation checks guard structure, not real independence |
| `A-ontology-transfers` | НЕОПРЕДЕЛЁННО | `framework-author` | The Hotam-Spec ontology (Requirement/Conflict/Assumption/Axis/EntityType/Operator/Goal/Process, plus the check_* invariant layer and the enforcement gradient PROSE->STRUCTURAL->ENFORCED) transfers to a real external, non-meta business domain (a first-time consumer populating an empty graph.py under domains/\<name>/ for their own product/process) without needing to reshape the ontology itself. — [UNCERTAIN] Re-stated 2026-07-12 for the Go port: the original statement's 'empty graph.py under domains/\<name>/' is now 'empty graph.json under domains/\<name>/' (the Go CLI's graph is plain JSON data at domains/\<name>/graph.json, written only via hotam apply-proposal). The ontology-transfer premise is unchanged -- the Requirement/Conflict/Assumption/Axis/EntityType/Operator/Goal/Process types, the check_* invariant layer, and the PROSE->STRUCTURAL->ENFORCED gradient transfer to a real external business domain without reshaping the ontology. Still UNCERTAIN: unproven by a first external Go consumer. |
| `A-core-periphery-layering-holds` | ПОДТВЕРЖДЕНО | `framework-author` | The framework body already splits, purely in code, into a core stratum (the typed node classes plus the graph/proposal/invariant layers built directly on them, including scope_projection which is consumed inside a core check) and a periphery stratum built OVER a fully-formed graph (attention, reflection, invariants_table_engine); the dependency arrow runs one way only -- periphery imports core, core never imports periphery. |

## Операторы

| id | сторона | жизненный цикл | бюджет | родитель |
|---|---|---|---|---|
| `OP-director` | `framework-author` | ACTIVE | 150000 (CRYSTAL_CHARS) | — |

## Процессы

| id | жизненный цикл | этапы | роли | управляет |
|---|---|---|---|---|
| `PR-closed-loop` | process-lifecycle | diagnose, propose, approve, apply, regenerate, verify | operator, resolver | — |

## Цели

| id | владелец | жизненный цикл | цель | предикат |
|---|---|---|---|---|
| `GOAL-burn-down-zero` | `OP-director` | ACTIVE | enforcement-gradient | no SETTLED requirement is ENFORCEABLE, unblocked and not ENFORCED |

---

## Требования, созданные из реестра инструментов

Проекция реестра инструментов: по одной записи на каждую запись реестра (R-tool-is-its-own-requirement). Формулировка записи — это текст требования; имя enforcer справочное и не сопоставляется с тестом. Удаление записи удаляет R.

- **R-tool-all-violations** — *prints all invariant violations for a domain graph, exiting 1 if any are found.* [STRUCTURAL·tool · §Invariants] [enforcer: (нет)]
- **R-tool-apply-proposal** — *mechanical writer for resolver-approved JSON proposals.* [STRUCTURAL·tool · §Proposal] [enforcer: (нет)]
- **R-tool-attention** — *the agent-agnostic CLI over the attention core.* [STRUCTURAL·tool · §Attention] [enforcer: (нет)]
- **R-tool-attention-hook** — *the Claude adapter: inject the attention list into context.* [STRUCTURAL·tool · §Attention] [enforcer: (нет)]
- **R-tool-audit-atomicity** — *surfaces Requirements with compound claims and check_* functions with compound conditions, both structural signals for decomposition.* [STRUCTURAL·tool · §Invariants] [enforcer: `test_tool_audit_atomicity`]
- **R-tool-audit-tensions** — *the generative-audit tool: a deterministic, LLM-free shortlist of* [STRUCTURAL·tool · §Loop] [enforcer: `test_tool_audit_tensions`]
- **R-tool-brief** — *single-call orientation aggregator for any anchor: the full card + one-hop neighborhood + freshness (for Requirements), replacing the separate req show + req context + req related + due round-trips.* [STRUCTURAL·tool · §Requirement] [enforcer: (нет)]
- **R-tool-claude-md-diff-watch** — *auto-injects the diff of CLAUDE.md since the operator's last turn into session context via a UserPromptSubmit hook.* [STRUCTURAL·tool · §Operator] [enforcer: (нет)]
- **R-tool-closure** — *per-action verify: did the proposal remove its diagnosis?* [STRUCTURAL·tool · §Closure] [enforcer: (нет)]
- **R-tool-confront** — *the CONFRONT step's tool: ranks a candidate claim's lexical overlap against SETTLED reality and REJECTED history before anything is written.* [STRUCTURAL·tool · §Loop] [enforcer: `test_tool_confront`]
- **R-tool-context** — *the operator's working-context measurement (reader + CLI dispatcher).* [STRUCTURAL·tool · §Context] [enforcer: `test_tool_context`]
- **R-tool-context-producer** — *the producer half of the context cipher, writing a runtime context.json snapshot.* [STRUCTURAL·tool · §Context] [enforcer: (нет)]
- **R-tool-create-agent** — *scaffolds domains/\<name>/agents/\<name>/ as a self-contained sub-operator directory with its own CLAUDE.md, scope definition, tools/, agents/, and README.md.* [STRUCTURAL·tool · §Agent] [enforcer: `test_tool_create_agent`]
- **R-tool-create-axis** — *scaffolds a new Axis into the active domain's controlled-vocabulary* [STRUCTURAL·tool · §Axis] [enforcer: `test_tool_create_axis`]
- **R-tool-create-domain** — *scaffolds domains/\<name>/ as a self-contained business domain with manifest.json, graph.json, tools/, agents/director/, docs/gen/, and CLAUDE.md.* [STRUCTURAL·tool · §Domain] [enforcer: `test_tool_create_domain`]
- **R-tool-create-entity-type** — *scaffolds an EntityType declaration into the active domain's graph via apply_proposal.* [STRUCTURAL·tool · §Entity] [enforcer: `test_tool_create_entity_type`]
- **R-tool-due** — *advisory report of OVERDUE and NEVER-REVIEWED SETTLED requirements; never gates, exit code always 0.* [STRUCTURAL·tool · §Requirement] [enforcer: (нет)]
- **R-tool-emit-cipher** — *emits the three-cipher pulse (top action / debt / context) directly from the active domain's graph.* [STRUCTURAL·tool · §Operator] [enforcer: (нет)]
- **R-tool-evidence** — *collects fresh source-to-method-to-test evidence and preserves observed discrepancies alongside passing proof without changing the source graph.* [STRUCTURAL·tool · §Requirement] [enforcer: (нет)]
- **R-tool-findings** — *lets a human inspect observed findings and record explicit review notes separately without inferring semantic blame or changing proof payloads.* [STRUCTURAL·tool · §Requirement] [enforcer: (нет)]
- **R-tool-gaps** — *shows, per atom, what the recorded examples leave out; advisory, never gates.* [STRUCTURAL·tool · §Requirement] [enforcer: (нет)]
- **R-tool-gate** — *T1 tiered LAND gate: select a targeted enforcer subset instead of the full suite.* [STRUCTURAL·tool · §Closure] [enforcer: `test_tool_gate`]
- **R-tool-gate-status** — *read the runtime land-log.jsonl and answer the commit-boundary question.* [STRUCTURAL·tool · §Closure] [enforcer: `test_tool_gate_status`]
- **R-tool-gen-spec** — *regenerates docs/gen/ from the executable model (methodology + graph), making drift structurally impossible.* [STRUCTURAL·tool · §Generator] [enforcer: (нет)]
- **R-tool-init** — *scaffolds a new domain with an empty graph.json (0 nodes, so all-violations=0), manifest.json, docs/gen/, and a README.md.* [STRUCTURAL·tool · §Domain] [enforcer: (нет)]
- **R-tool-init-project** — *bootstraps an external business project's full Hotam-Spec layout in one call: scaffolds a base domain, writes the project-root marker, and renders the root crystal + all docs/gen/* via gen-spec.* [STRUCTURAL·tool · §Domain] [enforcer: (нет)]
- **R-tool-inspect** — *advisory listing of semantic conflict candidates with evidence: shared-assumption clusters, entity-state suspects, lexical claim overlap, axis co-reference.* [STRUCTURAL·tool · §Conflict] [enforcer: (нет)]
- **R-tool-invoke-agent** — *invokes a sub-agent by loading its CLAUDE.md as the operator-prompt and printing it to stdout.* [STRUCTURAL·tool · §Agent] [enforcer: `test_tool_invoke_agent`]
- **R-tool-land** — *applies a proposal, regenerates the documents and checks the graph again in one step.* [STRUCTURAL·tool · §Closure] [enforcer: `test_tool_land`]
- **R-tool-mark-revisit-evaluated** — *record that a DECIDED conflict's revisit_marker was evaluated.* [STRUCTURAL·tool · §Conflict] [enforcer: `test_tool_mark_revisit_evaluated`]
- **R-tool-mirror** — *records readings and acceptances of a requirement's phrase against its code and test; the engine never issues the verdict.* [STRUCTURAL·tool · §Requirement] [enforcer: (нет)]
- **R-tool-propose** — *drafts valid proposal JSON from flags and runs an automatic confront check before writing, collapsing the draft→confront→write→(land) workflow into one invocation.* [STRUCTURAL·tool · §Proposal] [enforcer: (нет)]
- **R-tool-req** — *compact agentic read interface over the domain graph, answering 'what is R-x' / 'what touches R-x' without loading the full graph.json or a generated doc.* [STRUCTURAL·tool · §Requirement] [enforcer: (нет)]
- **R-tool-review** — *single CLI entry point over the low-traffic review tools.* [STRUCTURAL·tool · §Closure] [enforcer: `test_tool_review`]
- **R-tool-scaffold-registrydump** — *scaffolds the domain-side registrydump program that bridges a consumer domain's spec/ Go module boundary for hotam sync-domain to read.* [STRUCTURAL·tool · §Requirement] [enforcer: (нет)]
- **R-tool-setup-context-hook** — *installs/removes the project-local hook that feeds the context producer.* [STRUCTURAL·tool · §Context] [enforcer: `test_tool_setup_context_hook`]
- **R-tool-setup-hooks** — *generate the committable, portable project sensorium.* [STRUCTURAL·tool · §Operator] [enforcer: `test_tool_setup_hooks`]
- **R-tool-spawn-agent** — *composes a sub-agent's task prompt by prepending the agent's CLAUDE.md crystal, so the subagent boots from substrate (not from raw text).* [STRUCTURAL·tool · §Agent] [enforcer: `test_tool_spawn_agent`]
- **R-tool-spawn-log-isolation-status** — *reads the runtime spawn-log.jsonl and flags mutating agents recorded without worktree isolation.* [STRUCTURAL·tool · §Agent] [enforcer: `test_tool_spawn_log_isolation_status`]
- **R-tool-status** — *single-shot compact summary combining what-now's top action + debt, due's freshness counts, and all-violations' violation count, so an agent doesn't need to run all three separately.* [STRUCTURAL·tool · §Operator] [enforcer: (нет)]
- **R-tool-sync-domain** — *writes the requirements a domain keeps in Go code (atoms and spec/requirements.go) onto its graph.json: a dry run first, then --confirm-hash, behind the same gates as hotam sync-self.* [STRUCTURAL·tool · §Requirement] [enforcer: (нет)]
- **R-tool-sync-self** — *mirrors the engine's own Go requirements registry onto its self-hosting domain graph, gated by a confirm-hash dry-run/confirm handshake plus confront/violation/append-only gates.* [STRUCTURAL·tool · §Requirement] [enforcer: (нет)]
- **R-tool-ticket-comment** — *append a stamped comment to a ticket (and a History "commented" entry).* [STRUCTURAL·tool · §Ticket] [enforcer: `test_tool_ticket_comment`]
- **R-tool-ticket-create** — *create a new on-disk ticket (auto-id, initial status, first History entry).* [STRUCTURAL·tool · §Ticket] [enforcer: `test_tool_ticket_create`]
- **R-tool-ticket-edit** — *edit a ticket's title/body, snapshotting the prior text into History.* [STRUCTURAL·tool · §Ticket] [enforcer: `test_tool_ticket_edit`]
- **R-tool-ticket-list** — *list tickets, optionally filtered by status or assignee (read-only).* [STRUCTURAL·tool · §Ticket] [enforcer: (нет)]
- **R-tool-ticket-move** — *move a ticket to a new status (relocates the file + records the transition in History).* [STRUCTURAL·tool · §Ticket] [enforcer: `test_tool_ticket_move`]
- **R-tool-ticket-show** — *print one ticket's header, body, comments and full History (read-only).* [STRUCTURAL·tool · §Ticket] [enforcer: (нет)]
- **R-tool-upgrade** — *brings a domain up to the current engine: re-vendors engine copies, regenerates docs, prints violations.* [STRUCTURAL·tool · §Generator] [enforcer: (нет)]
- **R-tool-use** — *sets the active-domain preference for the current project by recording it in the project-root marker, so a bare `hotam <command>` targets the chosen domain.* [STRUCTURAL·tool · §Domain] [enforcer: (нет)]
- **R-tool-vendor-ontology** — *vendors the engine's canonical minimal Requirement+Registry mirror into a consumer domain's own spec/ Go module, the infrastructure prerequisite for a domain to author its own Go requirements registry.* [STRUCTURAL·tool · §Requirement] [enforcer: (нет)]
- **R-tool-vendor-recorder** — *vendors the engine's canonical scenario recorder into a consumer domain's own spec/ Go module.* [STRUCTURAL·tool · §Requirement] [enforcer: (нет)]
- **R-tool-version** — *prints the hotam binary's version, commit, and build date.* [STRUCTURAL·tool · §Operator] [enforcer: (нет)]
- **R-tool-what-now** — *derives the prioritized next correct action from any graph state, making being-lost structurally impossible.* [STRUCTURAL·tool · §Harness] [enforcer: (нет)]

---

## Методология (создано из docstring модулей)

### 1. Methodology overview + the closed loop — `hotam_spec.__init__`

Canon: executable methodology for the lifecycle of contradictory requirements.

Hotam-Spec models a body of business requirements NOT as a truth (a single
non-contradictory canon) but as a TENSION GRAPH: many requirements, constantly
changing, mutually contradictory, each resting on assumptions with their own
lifecycle. The goal is the INVERSE of a consistency proof: not to eliminate
contradictions but to guarantee we never fail to SEE them, and to keep them
visible over time as first-class, owned, history-bearing objects.

THE CENTRAL INVERSION (vs the predecessor project):
  the predecessor proves CONSISTENCY — one canon, drift forbidden, conflicts closed
  forever (0 open mechanisms). Hotam-Spec does the OPPOSITE — it makes contradictions
  visible and KEEPS them visible. A contradiction is never silently "fixed"; it
  is a node that transitions through a lifecycle under a human resolver.

THE CENTRAL INSIGHT — Conflict is a connector NODE, not an edge:
  A naive model makes conflict an edge `conflicts_with` between R-87 and R-203.
  That edge holds nothing: remove it and the requirements fall back into
  isolation. Instead a Conflict is a first-class NODE (a mediator) through which
  two otherwise-unconnectable requirements first come to lie in one structure:
  R-87 -> C-12 <- R-203. C-12 carries knowledge belonging to NEITHER member:
    - the TENSION AXIS — along what dimension they diverge (latency vs
      completeness, cost vs flexibility, privacy vs analytics). The axis is born
      only from their meeting.
    - the SHARED CONTEXT — the scenario in which they actually collide (outside
      it they may coexist peacefully).
    - the SHARED ASSUMPTION they interpret differently — often the real root.
  Therefore "to surface a contradiction" technically = to MATERIALIZE the missing
  connector node. The detector's job is redefined: not "find conflicts" but
  "find requirement pairs that SHOULD have a C-node but don't" — latent
  connectors. This catches the invisible, not the already-recorded.

THE THREE INVISIBILITIES the methodology surfaces:
  1. Direct contradictions — two requirements that cannot both hold
     ("<200ms" vs "full synchronous compliance check"). Machine-catchable.
  2. Hidden dependencies — A silently relies on an assumption B negates.
     Contradiction THROUGH a chain — needs a graph, not a list.
  3. Context drift — a requirement meaningful under assumption X, X long false,
     nobody revisited it. Contradiction WITH time — catchable only because
     requirements carry assumptions with their own lifecycle.

THE CLOSED LOOP (why an agent is never lost — the operating procedure):
  State (graph + generated docs + test status)
    -> Diagnosis (`hotam what-now`)
    -> Next-action (typed, prioritized)
    -> Action (change the code or land a proposal)
    -> regenerate (`hotam gen-spec`)
    -> State.
  An agent dropped into the repo in ANY state runs `hotam what-now` and deterministically
  derives the next correct action. "Being lost is structurally impossible" is the
  generalization of the predecessor project's "drift is structurally impossible".

THE AI'S THREE ROLES + THE HARD BOUNDARY:
  - Detector — proposes materializing a missing C-node ("R-114 tensions with this
    along latency-vs-completeness; here is a scenario where both break").
  - Socratic partner — surfaces hidden assumptions, never resolves.
  - Historian — recalls decision rationale + revisit-conditions that have triggered.
  HARD BOUNDARY: the AI NEVER closes a conflict silently. It presents, justifies,
  asks. The decision and its recording stay with the human resolver — otherwise
  invisibility returns, now AI-created.

STORAGE: the store is a JSON graph file (domains/\<name>/graph.json), loaded into
Go structs (internal/ontology). Edges are ids; traversal is plain functions;
invariants are check_* functions that return violations; anti-drift is generator
plus meta-test. With code authority the Requirements are projected from Go code.
No RDF/SHACL/Postgres.

CONTENT-FREE FRAMEWORK: the package itself ships ZERO business data — no example
requirements, no example axes. Hotam-Spec is a blank kit; the framework hosts the
ontology, the invariants, the generator and the harness. A real domain is loaded
from `domains/<name>/graph.json`, loaded via internal/loader into an
internal/ontology.Graph; an empty
content slot is the legitimate ship state. Worked examples live in
cmd/hotam/testdata/corpus/ and are listed in docs/demo/README.md.

Package structure (module = ontology section / methodology chapter):
  stakeholder — Stakeholder: who owns requirements and resolvers conflicts.
  axis        — Axis: one entry of the controlled tension vocabulary.
  assumption  — Assumption: a claim with its own lifecycle (HOLDS/DEAD/UNCERTAIN).
  requirement — Requirement: the claim, its assumptions, owner, typed relations.
  conflict    — Conflict: the first-class connector NODE (axis, context, resolver).
  graph       — Graph container + content loader + traversal helpers
                (no business data here; internal/loader reads domains/\<name>/graph.json).
  invariants  — structural graph invariants (check_* functions returning the
                violation list): the form of the requirement graph that must always
                hold (a resolverless conflict, a dangling member, an OPEN with no
                question — all FAIL here).

CANON-SECTION SCHEME (every public object carries a `Canon: §<name>` label):
  §Requirement, §Conflict, §Assumption, §Axis, §Stakeholder — the ontology;
  §Invariants — the structural rules;
  §Graph — the store and its traversal;
  §Loop — the operating procedure around `hotam what-now`;
  §Ticket — a durable on-disk work item (tickets/\<status>/T-\<n>.md), kept by hand
            together with its History;
  §Glossary — the controlled methodology vocabulary (internal/methodology Sections registry).
  §Constitution — the operator's boot sequence generated from the SETTLED laws;
                  a fresh agent reads this to reconstitute as operator without
                  needing a session checkpoint (M33 resolved — P7).
The generator (`hotam gen-spec`, internal/generator) walks modules in a fixed order
and emits the human layer (REQUIREMENTS.md, TENSIONS.md, OPEN.md, GLOSSARY.md,
CONSTITUTION.md); the byte-identical golden tests (internal/generator/*_test.go)
make regeneration == committed, byte-for-byte.

§Atoms — per-topic narrative files docs/gen/atoms-*.md generated from
  SETTLED requirements grouped by topic (R-docs-generated-from-requirements).

OPERATOR / SUBSTRATE CONCEPTS (deferred layers, terminology anchored here):
  operator — an acting agent that owns a bounded sub-domain of the graph; its
             crystallized substrate is the durable store free of context cost.
  DRIFT_FALLOUT — a DEAD assumption with live dependents that must be revisited.
  latent connector — a requirement pair that SHOULD have a Conflict node but
             doesn't; `hotam inspect` hunts for them.
  three-cipher pulse — the operator's per-turn vital-signs anchored in R-boot-from-substrate
             (context % + top what-now action + unenforced-SETTLED+DRAFT debt count).
  boot ritual — the ORIENT step of the mediation loop in CLAUDE.md, which re-loads
             the operator from the substrate so every reply is grounded in the live
             substrate rather than session memory.

### 2. §Stakeholder — owners and resolvers — `hotam_spec.stakeholder`

Canon: §Stakeholder — Who owns requirements and resolvers conflicts.

A Stakeholder is the human (or role) accountable for a piece of the requirement graph. Two distinct accountabilities exist and MUST stay separate: OWNER of a Requirement (defends that requirement's claim) and RESOLVER of a Conflict (holds the tension between requirements; by construction the resolver is NOT the owner of any member requirement, because a conflict lives BETWEEN stakeholders).

WHY a first-class node (not a free-text 'owner: Finance'): accountability is the external anchor of the whole internal loop. Every OPEN question, every undecided conflict, every dead-assumption fallout resolves to a named stakeholder the harness can point at. Without a stable id there is nobody to escalate to and the loop floats free of reality.

### 3. §Axis — controlled vocabulary of tension dimensions — `hotam_spec.axis`

Canon: §Axis — Controlled vocabulary of tension dimensions.

An Axis names the DIMENSION along which two requirements diverge inside a Conflict (latency vs completeness; cost vs flexibility; privacy vs analytics). The axis is not a property of either requirement — it is born only from their meeting and lives on the connector node (§Conflict).

WHY a controlled vocabulary: conflicts CLUSTER by axis — many C-nodes on one axis are one unresolved ARCHITECTURAL choice, not ten local disputes. Clustering only works if the axis is a normalized, shared slug rather than ad-hoc prose. The vocabulary lives in the graph (not in the engine) because Hotam-Spec is a CONTENT-FREE framework: the framework ships zero axes; each domain owns its own.

### 4. §Assumption — beliefs with a lifecycle — `hotam_spec.assumption`

Canon: §Assumption — A claim with its OWN lifecycle (the root of context drift).

An Assumption is a statement the requirements rest on but that the world can falsify independently ('there is a single customer per account'). It is the mechanism behind the third invisibility — context drift: a requirement was meaningful under assumption X, X is long false, nobody revisited it. That is only catchable because the assumption carries its own status.

WHY assumptions are first-class (not prose inside a requirement): conflicts and requirements INHERIT drift. When an Assumption flips to DEAD, every Conflict and Requirement resting on it must light up at once — one trigger re-opens a whole semantic cluster. A shared assumption interpreted two different ways is also frequently the REAL root of a Conflict (Conflict.shared_assumption).

### 5. §Requirement — the requirement node — `hotam_spec.requirement`

Canon: §Requirement — A claim the system shall satisfy, written as executable code; at its best an atom: a method of an object whose test generates the text.

A Requirement that is a rule of one object is an atom: a method that does exactly what it says, and the test that runs it (the hotamspec recorder) is also the generator of its text, so one run proves the behavior and emits a minimal sentence that mirrors back into the same code. Any other requirement is worded by hand and proven by a check, a scenario or a test; one that only a person can judge says so. As a graph node it is a claim the system shall satisfy, written machine-checkable where possible and otherwise EARS-style ('the system shall ...'). It is NOT a truth: it changes, it contradicts its siblings, and it rests on assumptions that can die. The contradiction itself never lives here; it lives on the Conflict connector node (§Conflict).

WHY Relations are typed links by id (not a generic graph): refines and depends_on are the SUPPORTIVE non-adversarial edges. A contradiction is deliberately NOT among them — you cannot express a conflict as a Requirement field, because a conflict belongs to neither requirement. This is the structural enforcement of 'conflict is a node, not an edge'.

### 6. §Conflict — the connector node — `hotam_spec.conflict`

Canon: §Conflict — The first-class connector NODE between requirements, carrying axis+context+resolver.

A Conflict is NOT an edge between requirements. It is a mediator node through which two otherwise-unconnectable requirements first come to lie in one structure (R-87 -> C-12 <- R-203). The node carries knowledge belonging to NEITHER member: axis (the tension dimension), context (the colliding scenario), and shared_assumption (the assumption they interpret differently — often the real root).

WHY a node, not an edge: an edge conflicts_with holds nothing — remove it and the requirements fall back into isolation. The node holds the axis, context and shared assumption, which exist nowhere else. Conflicts CLUSTER by axis, SPAWN requirements (the parent of a derived requirement), and INHERIT drift (if shared_assumption dies, the whole cluster revives at once).

### 7. §Graph — the store, the loader, and traversal — `hotam_spec.graph`

Canon: §Graph — The requirement store (with its conflict bookkeeping) and its traversal helpers.

The store is a JSON file, domains/\<name>/graph.json, loaded by internal/loader into an internal/ontology.Graph: lists of Axes, Stakeholders, Assumptions, Requirements and Conflicts that name each other by id. The invariants, the generator and the commands all read this one instance. In a domain with code authority the Requirements are a projection of its Go code, written by sync-domain. CONTENT-FREE FRAMEWORK: the engine ships ZERO business data.

WHY traversal lives in functions outside the node types: the ontology types stay pure data and the queries stay in one auditable place. WHY a file and not a database: the graph is reviewed, versioned and merged like the code beside it, and graph.lock refuses a hand edit.

### 8. §Lifecycle — the generic state-machine keystone — `hotam_spec.lifecycle`

Canon: §Lifecycle — The generic state-machine value-type (framework keystone).

Every modeled state machine (Requirement.status, Conflict.lifecycle, and future Operator/Process lifecycles) MUST validate against a framework-supplied Lifecycle constant. This module ships the SHAPE (State / Transition / Lifecycle) plus the canonical framework instances (RequirementStatusLifecycle and ConflictLifecycle). It is content-free: no business data lives here.

WHY one module, two constants: Requirement.status and Conflict.lifecycle are BOTH hand-rolled prefix-test state machines with the same shape. Generalizing them into Lifecycle makes the stored strings the single source of truth, adds a structural invariant that validates stored values against canonical states, and establishes the keystone so Operator.lifecycle / Goal.status / Process.lifecycle in later phases can reuse it — no parallel machinery.

### 9. §Operator — the acting facet of a Stakeholder — `hotam_spec.operator`

Canon: §Operator — The acting facet of a Stakeholder (M20: NEW TYPE).

An Operator is the acting facet of a Stakeholder (§Stakeholder). Where a Stakeholder answers 'who is accountable', an Operator answers 'who can act, within what context, over which slice of the graph'. The two facets MUST stay separate. Every Operator carries a typed anchor starting with 'OP-', references a Stakeholder.id, has a lifecycle matched by OperatorLifecycle, carries a ContextBudget bounding its WORKING store, and optionally has a parent Operator (the delegation hierarchy).

WHY a new type (M20 = new type, not a Stakeholder facet): separating them (Operator is a NEW TYPE referencing Stakeholder) preserves the resolver-distinct boundary at the methodology altitude. A Stakeholder is an accountability node; the acting/context/domain facet lives on Operator. Conflating them would merge accountability with action and re-introduce the invisibility the boundary forbids.

### 10. §Process / §Goal — behavioral aspect (M12) and Goal type (M19) — `hotam_spec.process`

Canon: §Process — The opt-in behavioral aspect (M12): a Lifecycle + ordered Steps + roles_required + drives_entities.

A Process is a Lifecycle + ordered Steps + the roles it requires + the entities it drives. It is the richest contradiction surface (M12) because: two processes driving one entity along incompatible state paths is the canonical hidden contradiction; a step requiring a role no actor provides is a structural dead-end; a method postcondition that violates an entity invariant is a real conflict surfaced as a Conflict node on a behavioral axis.

WHY a behavioral aspect: before §Process the ontology could only express static claims; behavioral contradictions (two processes driving one entity to incompatible states) were invisible. Making Process a first-class aspect with drives_entities (resolving to declared EntityType slugs) and Step.invokes (resolving to a real Lifecycle transition) surfaces those contradictions as addressable Conflicts.

### 11. §Invariants — structural form — `hotam_spec.invariants`

Canon: §Invariants — Structural rules over the requirement store (the check_* layer): requirements and any held conflicts stay well-formed.

These are the spec-stack layer-2 invariants: the SHAPE the graph must always hold, regardless of how many requirements contradict each other. A green run does NOT mean 'no contradictions'; contradictions are expected and welcome. Green means the contradictions are WELL-FORMED: every conflict has an axis, a context and a resolver; no edge dangles; every open hole states its question; every decision justifies itself. A conflict that is invisible (resolverless, axis-less) is the one thing forbidden.

WHY return violations, not bool: the predecessor project's check_* return bool because there the goal is a single pass/fail gate. Here the SAME functions feed the 'what now' diagnosis, which needs the offending id and a human imperative — so the richer return type (Violation) is load-bearing, and holds() recovers the boolean when a test just wants pass/fail.
