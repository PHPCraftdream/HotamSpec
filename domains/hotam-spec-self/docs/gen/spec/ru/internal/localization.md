<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Спецификация предметной области

Правила предметной области заданы исполняемыми методами модели и сгруппированы по объектам, к которым относятся. Каждое правило формулирует обязательное поведение; его примеры показывают случай, вход и требуемый результат, а неуспешная проверка показывает, что вернул код. Контекст исполнения и полные наблюдения вынесены в технические свидетельства. Успешные примеры не доказывают исчерпывающего покрытия.

**Предметных правил:** 3; **с записанными проверками:** 3; **без объявленной проверки:** 0.

---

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

<a id="rule-R-catalog-translated"></a>

### Служебный текст можно написать на английском, языке его источника, и на языке, где есть его авторский перевод

**Объект и операция:** `Catalog.Translated`

| Случай | Language | Template | Результат |
|---|---|---|---|
| catalog-template-in-english | en | ## No such section | да |
| catalog-template-known | ru | ## Status | да |
| catalog-template-unknown | ru | ## No such section | нет |

**Исполненные проверки:** успешно 3; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.

## MissingTranslation

<a id="rule-R-missing-translation-message"></a>

### Ошибка о недостающем переводе называет язык и шаблон

**Объект и операция:** `MissingTranslation.Message`

| Случай | Language | Template | Результат |
|---|---|---|---|
| missing-translation-german | de | ## Status | missing authored translation for locale "de" and template "## Status" |

**Исполненные проверки:** успешно 1; неуспешно 0. Примеры не доказывают исчерпывающее покрытие входов.
