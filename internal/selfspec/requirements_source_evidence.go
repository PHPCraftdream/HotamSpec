package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-specification-source-bytes-current", ontology.Requirement{
	ID:    "R-specification-source-bytes-current",
	Topic: "source",
	ClaimTexts: ontology.LocalizedText{
		"en": "An explicitly declared specification source carries its identity, path, declared version and SHA-256; its current bytes are checked against that digest. Missing, invalid and drifted sources are reported as structural failures, not as semantic proof or an invented version.",
		"ru": "У явно объявленного источника спецификации есть идентификатор, путь, объявленная версия и SHA-256, и его текущие байты сверяются с этой суммой. О пропавшем, неверном или изменившемся источнике сообщается как о структурном сбое; это не смысловое доказательство и не выдуманная версия.",
	},
	Owner: "framework-author", Status: "SETTLED",
	Why:         "Source drift must remain visible when executable requirements cite a frozen external specification. The new duty activates through specification_sources, not a pre-existing discipline flag.",
	Enforcement: "ENFORCED", Enforceability: "ENFORCEABLE",
	EnforcedBy: []string{"check_specification_sources_current"},
	CreatedAt:  "2026-10-02", SettledAt: "2026-10-02",
	SourceRefs: []string{"internal/source/source.go", "internal/invariants/source_evidence.go", "internal/ontology/source_evidence.go"},
})

var _ = Requirements.MustRegister("R-source-clause-links-resolve", ontology.Requirement{
	ID:    "R-source-clause-links-resolve",
	Topic: "source",
	ClaimTexts: ontology.LocalizedText{
		"en": "An explicitly authored source_links entry resolves to a declared source and an existing heading or line range. A valid source-to-method-to-test link establishes traceability, not automatic semantic completeness.",
		"ru": "Явно написанная запись source_links ведёт к объявленному источнику и существующему заголовку или диапазону строк. Верная связь «источник — метод — тест» устанавливает прослеживаемость, а не автоматическую смысловую полноту.",
	},
	Owner: "framework-author", Status: "SETTLED",
	Why:         "SourceLinks provide the typed seam from a source clause to its executable carrier and recorded observations. Legacy free-text SourceRefs retain their existing meaning.",
	Enforcement: "ENFORCED", Enforceability: "ENFORCEABLE",
	EnforcedBy: []string{"check_source_links_resolve"},
	CreatedAt:  "2026-10-02", SettledAt: "2026-10-02",
	SourceRefs: []string{"internal/source/source.go", "internal/invariants/source_evidence.go", "internal/ontology/source_evidence.go"},
})

var _ = Requirements.MustRegister("R-coverage-qualification-is-authored", ontology.Requirement{
	ID:    "R-coverage-qualification-is-authored",
	Topic: "source",
	Owner: "framework-author", Status: "SETTLED",
	Why:         "A declared limitation differs from an observed test verdict and must not hide an actual discrepancy.",
	Enforcement: "ENFORCED", Enforceability: "ENFORCEABLE",
	EnforcedBy: []string{"check_coverage_declarations_justified"},
	CreatedAt:  "2026-10-02", SettledAt: "2026-10-02",
	SourceRefs:    []string{"internal/source/source.go", "internal/invariants/source_evidence.go", "internal/ontology/source_evidence.go"},
	ImplementedBy: []string{"internal/rules/record.go:Qualification.IsAuthored"},
})

var _ = Requirements.MustRegister("R-coverage-qualification-gives-its-reason", ontology.Requirement{
	ID:             "R-coverage-qualification-gives-its-reason",
	Topic:          "source",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "A limitation without a reason cannot be reviewed.",
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-coverage-qualification-is-authored"}},
	Enforcement:    "ENFORCED",
	Enforceability: "ENFORCEABLE",
	EnforcedBy:     []string{"check_coverage_declarations_justified"},
	CreatedAt:      "2026-12-28",
	SettledAt:      "2026-12-28",
	ImplementedBy:  []string{"internal/rules/record.go:Qualification.HasRationale"},
})

var _ = Requirements.MustRegister("R-unreachable-coverage-names-its-profile", ontology.Requirement{
	ID:             "R-unreachable-coverage-names-its-profile",
	Topic:          "source",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Unreachable holds only for a particular environment.",
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-coverage-qualification-is-authored"}},
	Enforcement:    "ENFORCED",
	Enforceability: "ENFORCEABLE",
	EnforcedBy:     []string{"check_coverage_declarations_justified"},
	CreatedAt:      "2026-12-28",
	SettledAt:      "2026-12-28",
	ImplementedBy:  []string{"internal/rules/record.go:Qualification.NamesProfile"},
})

var _ = Requirements.MustRegister("R-coverage-qualification-names-its-source", ontology.Requirement{
	ID:             "R-coverage-qualification-names-its-source",
	Topic:          "source",
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The limitation must lead back to the clause it limits.",
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-coverage-qualification-is-authored"}},
	Enforcement:    "ENFORCED",
	Enforceability: "ENFORCEABLE",
	EnforcedBy:     []string{"check_coverage_declarations_justified"},
	CreatedAt:      "2026-12-28",
	SettledAt:      "2026-12-28",
	ImplementedBy:  []string{"internal/rules/record.go:Qualification.NamesSource"},
})
