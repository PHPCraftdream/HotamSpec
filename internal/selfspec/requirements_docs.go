// Origin: one-time bulk extraction by .scratch/selfspec-codegen (task #345, RAC-A) from
// domains/hotam-spec-self/graph.json. That program was a THROWAWAY (run once, never
// committed to git) and is NOT a regeneration path -- it went graph->Go, the OPPOSITE of
// today's sync direction. These literals are HAND-MAINTAINED Go source: edit them directly,
// then mirror Go->graph via `hotam sync-self` (dry-run by default; --confirm-hash to write).
// The "generated" framing describes this file's ORIGIN (task #345's one-time bulk pull from
// the pre-existing JSON graph), not an ongoing regeneration workflow.
//
// Topic: Generated Docs and Glossary.
//
// STRUCTURAL fields only: Claim, Why, Owner, Status, Relations, Assumptions,
// Enforcement, EnforcedBy, Enforceability, MTag, Summary, CreatedAt, SettledAt,
// BlockedOn, ImplementedBy, VerifiedBy, SourceRefs, DeclOrder. EVENT fields
// (History, GateSignoffs, LastReviewedAt, ReviewAfter, Evidence) are
// deliberately absent — MergeIntoGraph passes them through from the graph's
// existing node untouched.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-doc-names-reader", ontology.Requirement{
	ID:             "R-doc-names-reader",
	Claim:          "Every generated doc shall name its reader as an existing Stakeholder id in its header.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Stage E: a generated doc with no named reader is an important-yet-invisible artifact -- nobody is accountable for reading it, so drift between the doc and its audience's actual needs goes unnoticed (the generative law applied to doc plumbing, not just graph nodes). generator.DocReaderRoles (internal/generator/common.go) maps each doc kind to a portable ROLE hint (operator / domain-resolver / framework-maintainer) and generator.ReaderHeaderLine resolves that hint against the DomainDocReaders binding (a code-level role->Stakeholder.id map: operator->ai-agent, domain-resolver->domain-user, framework-maintainer->framework-author), stamping a `reader: <id>` line into every generated doc header (called from each Build* doc renderer: constitution.go, requirements.go, tensions.go, atoms.go, etc.). Resolution NEVER scans stakeholder ids for a role-shaped substring (R-doc-readers-declared-not-guessed): ResolveReader checks the explicit binding table, not a substring guess. The per-domain DOC_READERS manifest field is Not yet implemented: a single hardcoded DomainDocReaders map in common.go is used rather than a per-domain manifest field, so all domains share the same role->stakeholder binding today. check_doc_reader_resolves_to_stakeholder (internal/invariants/dangling.go) is an HONEST NO-OP: it would verify the binding resolves against the graph's Stakeholders, but that check needs the manifest binding (filesystem) which the graph-only invariant contract cannot access — the structural guarantee lives in the generator's ReaderHeaderLine instead. settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84. DEMOTED to PROSE (audit 2026-12-24, P0-3): the named check was an empty stub that could never report a violation.",
	Assumptions:    []string{},
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-anchor-everything"}, {Kind: "refines", Target: "R-drift-structurally-impossible"}},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	BlockedOn:      "blocked on declared document-reader bindings and a check of them; neither exists yet",
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-07-02",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/common.go", "internal/invariants/dangling.go"},
	DeclOrder:      209,
})

var _ = Requirements.MustRegister("R-docs-generated-from-requirements", ontology.Requirement{
	ID:             "R-docs-generated-from-requirements",
	Claim:          "Per-topic narrative files (atoms-operator.md, atoms-substrate.md, atoms-discipline.md, atoms-check.md) shall be generated from SETTLED requirements grouped by topic, written into the active domain's docs/gen/ by the generator.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Director asked: build a system that generates topic-grouped descriptions in the docs folder. BUILD: this phase. The generator (internal/generator/atoms.go) groups SETTLED requirements by topic predicate via selectSettled and renders each group through renderAtoms, producing four atoms-*.md files written into domains/<name>/docs/gen/ by cmd/hotam/gen_spec.go (the layout is per-domain under docs/gen/ rather than at a repo-root docs/methodology/atoms/; the content is the same, the path differs). (Wave 1 seed-coherence pass: enforced_by's second entry previously named a tool source path 'tools/gen_spec.py::build_methodology_atoms' rather than a test — corrected; the requirement stands at PROSE since no dedicated Test* guards the atoms builders, though TestGenerator_DoubleRegenerateIsIdentical exercises them for determinism.) ENFORCED 2026-07-13: TestBuildAtoms_GroupsSettledByTopicAndRendersNonEmpty in internal/generator/atoms_livestate_test.go mechanically verifies this claim. settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84.",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildAtoms_GroupsSettledByTopicAndRendersNonEmpty"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/atoms.go", "cmd/hotam/gen_spec.go"},
	DeclOrder:      77,
})

var _ = Requirements.MustRegister("R-entities-md-generated", ontology.Requirement{
	ID:             "R-entities-md-generated",
	Claim:          "domains/<name>/docs/gen/ENTITIES.md shall be generated from the domain's graph by gen-spec, listing every EntityType with its lifecycle Mermaid diagram, fields, covering check_entity_* invariants, and instances.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Substrate-generates-operator extended to the entity layer. ENTITIES.md is the per-domain entity registry; the generator writes it deterministically (LF, utf-8) from the in-memory graph. Implementation: BuildEntities in internal/generator/entities.go renders the EntityType sections (Mermaid lifecycle diagram, field table, covering enforcers, instances) and is called by gen-spec (cmd/hotam/gen_spec.go) which writes the file to domains/<name>/docs/gen/ENTITIES.md. The invariant check_entities_md_lists_all_types is registered but is a NO-OP (it is a filesystem-coherence check that does not fit the pure-graph Check signature; the structural guarantee is carried by the byte-identity test layer instead, internal/generator/byteidentical_test.go). Anti-drift is enforced by byte-identical regeneration tests. settled_at RESTORED 2026-07-13 from git HEAD 9af0176 (pre-corruption value) after a mutate.go bug this session silently reset it on content-only updates; see task #84. DEMOTED to PROSE (audit 2026-12-24, P0-3): the named check was an empty stub that could never report a violation.",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "PROSE",
	EnforcedBy:     []string{},
	BlockedOn:      "blocked on a check that reads the generated ENTITIES.md from disk; it does not exist yet",
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/entities.go", "cmd/hotam/gen_spec.go"},
	DeclOrder:      174,
})

var _ = Requirements.MustRegister("R-glossary-drift-stable", ontology.Requirement{
	ID:             "R-glossary-drift-stable",
	Claim:          "The committed framework/GLOSSARY.md shall equal the regeneration of the current vocabulary byte-for-byte.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Atom of R-glossary-sync-test (drift-stability concern). Same anti-drift discipline as R-drift-structurally-impossible applied to the glossary. Path and wording corrected 2026-12-25 (docs/reviews/2026-12-25-framework-review.md, P2-2). check_gen_docs_current compares the committed page itself.",
	Assumptions:    []string{"A-text-grounded-in-models", "A-python-stack"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-glossary-sync-test"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildGlossary_ByteIdenticalToFixture", "check_gen_docs_current"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      115,
})

var _ = Requirements.MustRegister("R-glossary-generated", ontology.Requirement{
	ID:             "R-glossary-generated",
	Claim:          "A controlled vocabulary of methodology terms shall be generated as the project-shared framework/GLOSSARY.md.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Atom of R-glossary-sync-test (generation concern). Without a generated glossary, terminology drift is invisible. Path and wording corrected 2026-12-25 (docs/reviews/2026-12-25-framework-review.md, P2-2).",
	Assumptions:    []string{"A-text-grounded-in-models", "A-python-stack"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-glossary-sync-test"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildGlossary_ByteIdenticalToFixture"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      112,
})

var _ = Requirements.MustRegister("R-glossary-sync-fails-dead", ontology.Requirement{
	ID:             "R-glossary-sync-fails-dead",
	Claim:          "The glossary sync test shall fail when a defined vocabulary term is not used anywhere in the framework.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Atom of R-glossary-sync-test (dead-term concern). Dead terms accumulate noise and mislead operators. ENFORCED 2026-07-13: TestAuditGlossarySync_FlagsDeadTerms in internal/generator/open_unenforced_glossary_test.go mechanically verifies this claim.",
	Assumptions:    []string{"A-text-grounded-in-models", "A-python-stack"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-glossary-sync-test"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestAuditGlossarySync_FlagsDeadTerms", "TestGlossarySync_RealRepository"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/glossary_sync.go", "internal/generator/glossary_terms_data.go"},
	DeclOrder:      113,
})

var _ = Requirements.MustRegister("R-glossary-sync-fails-unused", ontology.Requirement{
	ID:             "R-glossary-sync-fails-unused",
	Claim:          "The glossary sync test shall fail when a section-anchor token used in the framework is absent from the glossary.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Atom of R-glossary-sync-test (undefined-term concern). An undefined section-anchor is an unresolved reference that breaks speak-by-reference. ENFORCED 2026-07-13: TestAuditGlossarySync_FlagsUndefinedRefs in internal/generator/open_unenforced_glossary_test.go mechanically verifies this claim.",
	Assumptions:    []string{"A-text-grounded-in-models", "A-python-stack"},
	Relations:      []ontology.Relation{{Kind: "replaces", Target: "R-glossary-sync-test"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestAuditGlossarySync_FlagsUndefinedRefs", "TestGlossarySync_RealRepository"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/glossary_sync.go", "internal/generator/glossary_terms_data.go"},
	DeclOrder:      114,
})

var _ = Requirements.MustRegister("R-glossary-sync-test", ontology.Requirement{
	ID:             "R-glossary-sync-test",
	Claim:          "A controlled vocabulary of methodology terms shall be generated under docs/gen/GLOSSARY.md, with a sync test that fails on undefined or unused terms.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES split into R-glossary-generated + R-glossary-sync-fails-dead + R-glossary-sync-fails-unused + R-glossary-drift-stable (wave 2, decided by framework-author 2026-06-30) — (was: REJECTED — REPLACES split into R-glossary-generated + R-glossary-sync-fails-dead + R-glossary-sync-fails-unused + R-glossary-drift-stable (wave 2, decided by framework-author 2026-06-30) — (was: Terminology drift is its own kind of invisibility — 'axis' / 'dimension', 'resolver' / 'owner', 'conflict' / 'tension' will fragment without it. Now ENFORCED: test_glossary_sync.py fires on any dead vocab or invented §-token, and test_docs_gen.py::test_glossary_md_up_to_date keeps GLOSSARY.md byte-stable.))",
	Assumptions:    []string{"A-text-grounded-in-models", "A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"test_glossary_sync.py", "test_docs_gen.py::test_glossary_md_up_to_date"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      23,
})

var _ = Requirements.MustRegister("R-repo-map-generated", ontology.Requirement{
	ID:             "R-repo-map-generated",
	Claim:          "CLAUDE.md shall contain a REPO-MAP block listing every spec/src/hotam_spec/*.py, spec/tools/*.py, docs/gen/*.md, and spec/content/*.py with a one-line role from its module docstring or front matter.",
	Owner:          "framework-author",
	Status:         "REJECTED",
	Why:            "REJECTED — REPLACES: REPO-MAP offloaded to docs/gen/REPO-MAP.md — duplicated EMBEDDED-TOOLS and bloated crystal — (was: The operator needs a map of the substrate to navigate without grep. Hand-written file lists in CLAUDE.md drift from reality (the 'Files (layers)' section already has). Generating the map from the filesystem + module docstrings makes drift structurally impossible (new file without map entry = red test) and removes a hand-written section from CLAUDE.md. Realizes R-repo-map-generated as the next layer of substrate-generates-operator.)",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"test_repo_map_complete"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "",
	SourceRefs:     []string{},
	DeclOrder:      151,
})

var _ = Requirements.MustRegister("R-shared-thinking-doc-from-canon-sections", ontology.Requirement{
	ID:             "R-shared-thinking-doc-from-canon-sections",
	Claim:          "Each docs/gen/thinking/<topic-slug>.md shall be rendered from its methodology.Sections entry (Canon, Narrative, Why), never hand-written.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The section registry (internal/methodology/sections_data.go) is the one source for each thinking topic, and every invariant points into it by type, so the page cannot drift from what the checks cite (R-drift-structurally-impossible). Path and wording corrected 2026-12-25 (docs/reviews/2026-12-25-framework-review.md, P2-2). The Python prototype collected docstrings instead.",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildThinkingDocsSemanticCompleteness"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{},
	DeclOrder:      167,
})

var _ = Requirements.MustRegister("R-shared-tool-doc-from-docstring-and-help", ontology.Requirement{
	ID:             "R-shared-tool-doc-from-docstring-and-help",
	Claim:          "Each framework/tools/<command>.md shall be a pure function of that tool's methodology.Tool registry entry (Command/Canon/Purpose/Status), generated wholesale with no hand-written content.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A tool doc that diverges from the tool's real declaration is worse than no doc -- it misleads operators. Each tool doc is generated by generator.BuildToolDocs() (internal/generator/tooldocs.go): for every tool in methodology.Tools it renders a single document from the registry fields only -- a status-aware H1 (statusBadge: [IMPLEMENTED]/[PLANNED -- not implemented]), a Status section (statusLine), the Canon section token, and the Purpose line -- and writes it to domains/<domain>/framework/tools/<command>.md via gen-spec (cmd/hotam/gen_spec.go). The whole file is regenerated wholesale on each gen-spec run (a single AUTOGENERATED banner at the top), so there are no inner sentinels and the doc literally cannot diverge from the registry entry that defines the tool. (Historical note: the original mechanism derived two sections from the module docstring + argparse --help output between hand-edit sentinels; that AST-harvest does not apply here.) The single-source discipline is preserved and strengthened. TestBuildToolDocsSemanticCompleteness (internal/generator/thinkingdocs_tooldocs_test.go) verifies every methodology.Tools entry yields a non-empty doc containing its Canon, Purpose, and Command. Path and wording corrected 2026-12-25 (docs/reviews/2026-12-25-framework-review.md, P2-2).",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestBuildToolDocsSemanticCompleteness"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/generator/tooldocs.go", "internal/generator/thinkingdocs_tooldocs_test.go", "cmd/hotam/gen_spec.go"},
	DeclOrder:      166,
})

var _ = Requirements.MustRegister("R-tools-registry-generated", ontology.Requirement{
	ID:             "R-tools-registry-generated",
	Claim:          "The list of available tools shall be generated from a single methodology.Tools registry (internal/methodology), never hand-maintained in prose -- each tool carries its Canon section, purpose, and Implemented/Planned status, and the EMBEDDED-TOOLS block of CLAUDE.md is rendered from it.",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The docs-as-code pattern applied to tool inventories -- a new tool without a registry entry simply does not appear in the tool reference, making drift structurally visible. The registry is methodology.Tools (internal/methodology/tools_data.go), populated via Tools.MustRegister in an init() block: each entry carries Command, Canon (§-section), Purpose (the usage/claim text), and Status (Implemented or Planned). The EMBEDDED-TOOLS block in CLAUDE.md is rendered from this registry (internal/generator), so the tool reference on every gen-spec is always in sync with the declared tool set. A separate data table (internal/generator/tool_reqs.go: toolRequirementData) projects each tool into a STRUCTURAL R-tool-<basename> requirement (R-tool-is-its-own-requirement). (Historical note: the original mechanism scanned spec/tools/*.py and per-agent spec/agents/<name>/tools/*.py on the filesystem; that filesystem scan was replaced by the explicit registry, since tools are now CLI subcommands, not discoverable .py modules — but the 'generated, never hand-maintained in prose' discipline is preserved: both the registry and the tool_reqs table are code, and the rendered output is always derived from them.) PROSE (not ENFORCED): the registry-completeness property has no enforcer test (proven historically by test_repo_map.py::test_repo_map_complete and test_repo_map.py::test_repo_map_tool_xref_present). ENFORCED 2026-07-13: TestRenderEmbeddedToolsBlock_IsPureRegistryProjection in internal/generator/claudemd_coverage_test.go mechanically verifies this claim.",
	Assumptions:    []string{"A-python-stack"},
	Relations:      []ontology.Relation{},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"TestRenderEmbeddedToolsBlock_IsPureRegistryProjection"},
	MTag:           "",
	Enforceability: "ENFORCEABLE",
	Summary:        "",
	CreatedAt:      "2026-06-30",
	SettledAt:      "2026-07-12",
	SourceRefs:     []string{"internal/methodology/tools_data.go", "internal/generator/tool_reqs.go", "internal/generator/claudemd.go"},
	DeclOrder:      94,
})
