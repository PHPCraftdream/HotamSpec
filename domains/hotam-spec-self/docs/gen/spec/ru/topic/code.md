<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->
читатель: domain-user

# Собственный код движка

[Содержание](../../../SPEC.ru.md)

## Требования

<a id="rule-R-committed-code-no-home-writes"></a>

### `R-committed-code-no-home-writes`

В закоммиченном исходном коде фреймворка (internal/*, cmd/hotam/*) домашний каталог машины никогда не встречается вместе с вызовом записи в файловую систему.

**Зачем:** The framework is a guest on the host: it lives strictly inside the repository it was launched in, and everything outside is untouched unless the user explicitly asks (resolver verdict 2026-07-05). The test is narrow: it flags a non-test function under internal/ or cmd/hotam/ that both refers to the home directory and calls a listed write function. It does not cover os.OpenFile, os/user, or what a live agent does at runtime (R-work-within-launch-dir).

**Доказано:** `TestLaunchDirWriteScope_NoHomeWriteColocation` · **Опирается на:** [`R-work-within-launch-dir`](domain.md#rule-R-work-within-launch-dir)

<a id="rule-R-shared-tools-in-spec-tools"></a>

### `R-shared-tools-in-spec-tools`

Каждый инструмент реестра methodology.Tools со статусом Implemented — подкоманда в таблице команд cmd/hotam/main.go с уникальным именем.

**Зачем:** One registry with each command declared once leaves no private tool namespace to leak and makes every tool available to all operators. Per-agent tool customization waits until a sub-agent is actually spawned.

**Доказано:** `TestSharedTools_InSpecTools`

<a id="rule-R-core-imports-stdlib-or-hotam-spec-only"></a>

### `R-core-imports-stdlib-or-hotam-spec-only`

Каждый импорт в основных пакетах Go (internal/*, cmd/hotam/*) ведёт в стандартную библиотеку Go или в сам модуль hotam: сторонних зависимостей нет.

**Зачем:** This is the mechanically checkable half of backend neutrality 'by construction' (R-backend-scope): with no third-party imports, no backend dependency can creep into the core unnoticed.

**Доказано:** `TestCoreImports_StdlibOrHotamSpecOnly` · **Опирается на:** [`R-backend-scope`](operator.md#rule-R-backend-scope)

<a id="rule-R-agent-code-imports-framework"></a>

### `R-agent-code-imports-framework`

Тело фреймворка (пакеты Go `internal/*` и `cmd/hotam`) никогда не импортирует из личных каталогов agents/ или tools/ агента или домена; код агента может импортировать фреймворк как общую инфраструктуру.

**Зачем:** The dependency is one-way: private agent code may rely on the shared framework, never the reverse. The source scan proves only the forbidden direction; whether agent code uses the framework is its own choice.

**Доказано:** `TestAgentCode_ImportsFramework`

<a id="rule-R-framework-suite-tiered"></a>

### `R-framework-suite-tiered`

Каждый тест относится ровно к одному из двух уровней ответственности: «фреймворк» (механика internal/) или «домен» (конкретное содержание собственного домена). Поэтому уровень фреймворка можно выбрать отдельно, и он самодостаточен.

**Зачем:** The framework's own tests must be runnable first and separately, which needs them to be a named, selectable subset; tests that assume self-domain content fail under another active domain. Not implemented: there is no tier partition.

**Пока не доказано, ждёт:** blocked on test-tiering infrastructure (build tags / package layout, absent)

<a id="rule-R-framework-suite-domain-independent"></a>

### `R-framework-suite-domain-independent`

Тесты фреймворка проходят при ЛЮБОМ активном домене и без него: они не зависят от того, какой бизнес-домен выбран.

**Зачем:** Business must always be able to assume the framework works; being working is the framework's own responsibility, so it must prove its health without depending on any business domain's content. Not implemented: the suite has no framework/domain partition and no re-run under a foreign domain pin.

**Пока не доказано, ждёт:** blocked on test-tiering infrastructure — independence is only assertable once the partition exists

<a id="rule-R-run-speed-guarded"></a>

### `R-run-speed-guarded`

Время прогона тестов не растёт незаметно: самонастраивающийся сторож (база — среднее первых 5 локальных прогонов, умноженное на 1,2; хранится на каждой машине вне git) роняет набор, когда прогон превышает базу.

**Зачем:** Resolver's verbatim need (2026-07-05): real speed must be guarded by code-law; machines differ so no hardcoded constant — first 5 runs calibrate, +20% headroom, per-machine gitignored file. Closes the speed-vs-verification tension (C-ec1ec532 in hotam-dev) with a mediating rule: speed cannot silently regress.

**Пока не доказано, ждёт:** blocked on a timing harness + per-machine baseline store (both absent)

<a id="rule-R-core-periphery-import-ratchet"></a>

### `R-core-periphery-import-ratchet`

Модуль ядра (онтология, граф, предложения, слой инвариантов) никогда не импортирует модуль периферии (внимание, рефлексия, внутренности генератора): зависимость между ядром и периферией направлена только в одну сторону.

**Зачем:** The dependency arrow must also point one way inside the module, so the core never depends on its consumers. It complements R-core-imports-stdlib-or-hotam-spec-only, which guards imports from outside the module.

**Доказано:** `TestCorePeriphery_ImportRatchet`
