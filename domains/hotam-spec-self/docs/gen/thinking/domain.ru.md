<!-- СГЕНЕРИРОВАНО из graph.json домена — не редактировать вручную. Изменения: methodology/graph -> hotam gen-spec -->

# §Domain

## Канон

A self-contained business domain directory (domains/\<name>/) with a manifest, graph.json, docs/gen/ and its authored spec/; tools/ and agents/ appear only when used.

## Описание

Every command resolves the active domain the same way: an explicit --domain \<path>; else the HOTAM_DOMAIN env var, a domain name; else the active_domain recorded in the project's .hotam-spec-project marker, set by init-project or `hotam use <name>`; else domains/hotam-spec-self, this repository's own default. The second and third print one line on stderr, so a bare command never silently targets an unexpected domain.

## Обоснование

WHY a single resolver: several copies of this walk once disagreed, and a command wrote to a domain nobody named. With one implementation the commands cannot diverge.
