<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Языки

[Содержание](../../../SPEC.ru.md)

## Catalog

Catalog — служебный текст и язык, на котором он нужен.

**Поля:** Language (`string`), Template (`string`)

<a id="rule-R-catalog-supported"></a>

### Служебный текст есть на английском, в том числе когда язык не назван, и на каждом языке с каталогом

**Объект и операция:** `Catalog.Supported`

| Случай | Language | Template | Результат |
|---|---|---|---|
| catalog-language-unnamed | "" | ## Status | да |
| catalog-language-en | en | ## Status | да |
| catalog-language-ru | ru | ## Status | да |
| catalog-language-de | de | ## Status | нет |
| catalog-language-upper-case | RU | ## Status | нет |

**Исполненные проверки:** успешно 5; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-catalog-supported`

**Зачем:** Generated service text exists only for languages with a catalog. Without this check a domain could ask for a language the engine cannot write.

**Код:** [`Catalog.Supported`](../../../../../../../internal/localization/atoms.go) · **Доказано:** [`TestAtomCatalogSupported`](../../../../../../../internal/localization/atoms_test.go), `TestSupportedCatalogLocales`

<a id="rule-R-catalog-translated"></a>

### Служебный текст можно написать на английском, языке его источника, и на языке, где есть его авторский перевод

**Объект и операция:** `Catalog.Translated`

| Случай | Language | Template | Результат |
|---|---|---|---|
| catalog-template-in-english | en | ## No such section | да |
| catalog-template-known | ru | ## Status | да |
| catalog-template-unknown | ru | ## No such section | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-catalog-translated`

**Зачем:** Every service phrase needs its own authored translation. Without this a document in one language would silently lose or mix in text of another.

**Код:** [`Catalog.Translated`](../../../../../../../internal/localization/atoms.go) · **Доказано:** [`TestAtomCatalogTranslated`](../../../../../../../internal/localization/atoms_test.go), `TestLookupAndTextRefuseMissingTranslationsWithoutFallback`

## MissingTranslation

<a id="rule-R-missing-translation-message"></a>

### Ошибка о недостающем переводе называет язык и шаблон

**Объект и операция:** `MissingTranslation.Message`

| Случай | Language | Template | Результат |
|---|---|---|---|
| missing-translation-german | de | ## Status | missing authored translation for locale "de" and template "## Status" |

**Исполненные проверки:** успешно 1; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

`R-missing-translation-message`

**Зачем:** The author has to know which locale and which template to translate. A general failure would leave them searching the catalogs.

**Код:** [`MissingTranslation.Message`](../../../../../../../internal/localization/atoms.go) · **Доказано:** [`TestAtomMissingTranslationMessage`](../../../../../../../internal/localization/atoms_test.go), `TestLookupAndTextRefuseMissingTranslationsWithoutFallback`

## Требования

<a id="rule-R-language-bundle-complete"></a>

### `R-language-bundle-complete`

В домене, который объявил больше одного языка, у каждого атома ровно одна непустая исходная фраза на каждом объявленном языке; о неправильных, повторных, неизвестных и пропущенных языковых блоках сообщается. Это структурная полнота перевода, а не равенство смысла.

**Домен, который объявил второй язык, получает отказ, пока у каждого правила нет фразы на нём**

- Дано: домен, который объявляет два языка, английский и русский
- Дано: одно правило в его коде описано только по-английски
- Когда домен проверяют
- Тогда проверка отказывает — **выполнено**
- Тогда в отказе сказано, что нет русской фразы — **выполнено**
- Когда русскую фразу добавляют и проверяют домен снова
- Тогда ни о чём не сообщается — **выполнено**

**Зачем:** The language bundle has its own translation-completeness trigger; enabling an older atom or scenario mode must not silently impose a later obligation.

**Код:** [`checkLanguageBundleComplete`](../../../../../../../internal/invariants/language_bundle.go) · **Доказано:** [`TestCheckLanguageBundleComplete_SecondLanguage`](../../../../../../../internal/invariants/language_bundle_test.go), `check_language_bundle_complete` · **Опирается на:** [`R-opt-in-trigger-owns-its-own-obligations`](opt-in.md#rule-R-opt-in-trigger-owns-its-own-obligations)

<a id="rule-R-language-outputs-current"></a>

### `R-language-outputs-current`

Когда домен явно объявляет список языков, ожидаемый комплект на всех языках свеж целиком: каждый выпускаемый документ, оглавление и страницы SPEC и кристалл запуска. Основной язык сохраняет имена файлов одноязычного домена.

**Зачем:** Freshness must cover the complete expected output inventory rather than only the legacy SPEC.md; explicit single-language locales also change service-rendered content and have their own freshness trigger.

**Код:** [`checkLanguageOutputsCurrentReal`](../../../../../../../cmd/hotam/language_freshness_wiring.go) · **Доказано:** `check_language_outputs_current` · **Опирается на:** [`R-opt-in-trigger-owns-its-own-obligations`](opt-in.md#rule-R-opt-in-trigger-owns-its-own-obligations)

<a id="rule-R-scenario-worded-whole"></a>

### `R-scenario-worded-whole`

Если сценарий даёт заголовок или шаг на другом языке, он даёт на этом языке заголовок и все шаги; иначе его тест падает и называет недостающее. Сценарий без таких переводов не получает обязанностей и показывается как написан.

**Зачем:** A story translated in part reads as a page in two languages at once. Scenario.In is its own consent: declaring a second language alone must not make existing scenarios fail.

**Код:** [`requireWholeTranslation`](../../../../../../../internal/recorder/canon/hotamspec.go) · **Доказано:** [`TestScenario_In_WordsTheWholeStoryOrFails`](../../../../../../../internal/recorder/canon/hotamspec_test.go), [`TestScenario_In_PartialTranslationIsRecordedAsFailed`](../../../../../../../internal/recorder/canon/hotamspec_test.go) · **Опирается на:** [`R-opt-in-trigger-owns-its-own-obligations`](opt-in.md#rule-R-opt-in-trigger-owns-its-own-obligations)
