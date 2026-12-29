# manifest.json reference

`domains/<name>/manifest.json` says what a domain is and which rules it takes on. It is written by hand, beside
`graph.json`. After a change run `hotam gen-spec --domain <path>`. An unknown key is ignored with a warning; an unknown
value of a key with fixed values is an error.

A new project starts with this (`hotam init-project`):

```json
{
  "self_hosting": false,
  "parent": null,
  "profile": "atoms",
  "atom_defaults": {"owner": "owner", "status": "SETTLED", "why": "Confirmed by the owner.",
                    "created_at": "2026-12-28", "settled_at": "2026-12-28"}
}
```

Usually you add `purpose`, `goals` and `director` first.

## What the domain is

| Key | Value | Meaning |
|---|---|---|
| `purpose` | text | one line on what the domain is for; shown at the top of the crystal |
| `goals` | list of texts | what it should achieve; shown there too |
| `director` | text | the role or person who decides; also the default owner of atoms |
| `charter` | text | one line on the nature of the domain, when the purpose is not enough |
| `parent` | domain name or `null` | the domain this one belongs to; `null` for a root domain. The key itself must be present |
| `orientation_faq` | list of `{question, keywords, link, assert}` | questions a newcomer must be able to answer from the crystal; `all-violations` reports one whose keywords or link are missing there |
| `languages`, `default_language` | list of `en`, `ru`, `zh`; one of them | the languages of the documents ([contract §13.1](AUTHORED-SPEC-CONTRACT.md#131-language-and-source-text-contract)) |
| `crystal_languages` | list of codes from `languages` | the languages `CLAUDE.md` is written in; must include `default_language`. Without it every language has one (`CLAUDE.<lang>.md`) |
| `self_hosting` | `true` / `false` | `true` only for this repository's own domain |

## How requirements are written

| Key | Value | Meaning |
|---|---|---|
| `profile` | `"atoms"` | shorthand for the next four with the values `"full"`, `"code"`, `true`, `"consumer"`; a key you set yourself wins |
| `discipline` | `"full"` | every SETTLED requirement needs code and a recording test |
| `requirements_authority` | `"code"` | requirements come from Go code through `sync-domain`; JSON proposals for them are refused |
| `self_executing_atoms` | `true` | documented methods run by `Fact`/`Holds` are requirements |
| `gen_profile` | `"consumer"` / `"full"` | which documents are generated; without the key, `full` |
| `atom_defaults` | `{owner, status, why, created_at, settled_at}` | what an atom gets when nothing else says it |
| `self_executing_atom_packages`, `atom_recorder_import_path` | package list; import path | atoms in the repository's root module instead of `spec/` ([contract §14](AUTHORED-SPEC-CONTRACT.md#14-atoms-in-the-self-hosting-domain)) |
| `conformance` | object | rule cases (`rule_cases`), whether `gen-spec` writes a page of evidence per rule and case (`evidence_pages`, `true` unless set to `false`; then `gen-spec` also removes the ones it wrote before, and `hotam evidence` prints the same on demand), the points of a source (`clauses`), `profiles`, `compositions`, `document_sections` ([contract §13](AUTHORED-SPEC-CONTRACT.md#13-atomic-multilingual-and-conformance-specifications)) |
| `specification_sources` | list of `{id, path, version, sha256}` | the texts the requirements come from, pinned by hash |
| `topics` | list of `{id, title, titles}` | the table of contents, in reading order: `SPEC.md` then opens with these topics and each has a page `docs/gen/spec/topic/<id>.md`. A requirement belongs to its `topic`, else to the file its method lives in (`parcel.go` is `parcel`); one outside the list is a violation. `title` is in the default language; `titles` holds it in every other one. Has no effect together with `document_sections` |

## Stricter rules you can take on

Each is off until declared. Those marked *one-way* are remembered in `graph.lock`: dropping the key later is a violation,
and only a reviewed hand edit of the lock takes it back.

| Key | Value | Meaning |
|---|---|---|
| `atom_shape` | `"strict"` | atoms and their helpers stay short enough to check at a glance; one-way |
| `claim_authority` | `"scenario"` | with `discipline: "full"`: a requirement's text must equal the title of its scenario; one-way |
| `public_surface_authority` | `"linked"` | every exported symbol of `spec/` is linked to a requirement or marked `INFRASTRUCTURE:` or `IGNORED:` with a reason; one-way |
| `scenario_authority` | `"quality"` | a scenario has a title, the right requirement id, a `Then`, and its steps in order; one-way |
| `require_provenance` | `true` | a Requirement proposal that ends SETTLED must name its source and review dates; requirements written by `sync-domain` are not affected |
| `review_skips_guarded` | `true` | the review calendar skips requirements that a failing check or an arriving feature would reopen anyway |
| `gate_stage_order` | list of texts | the stages of a staged process, in order, for `GateSignoffBatch` |
| `gate_cohort` | `{statuses, exclude}` | which requirements count when `orientation_faq` asserts how many passed a stage |

`discipline: "full"` is one-way too.

## Environment variables

| Variable | Meaning |
|---|---|
| `HOTAM_DOMAIN` | the active domain by name, when `--domain` is not given |
| `HOTAM_VERIFIED_BY_EXEC_TIMEOUT` | how long one run of a package's tests may take, as a Go duration (`5m`); 180 s by default |
| `HOTAM_SPEC_PROJECT_ROOT`, `HOTAM_SPEC_DOMAINS_ROOT` | the project directory, or its `domains/` directory; they win over searching upward from the current directory |
