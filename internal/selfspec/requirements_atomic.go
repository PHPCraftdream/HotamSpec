// Hand-maintained canonical requirements for the atomic multilingual and
// conformance checks. Keep these Go declarations in sync with their graph
// projection through `hotam sync-self`.
package selfspec

import "github.com/PHPCraftdream/HotamSpec/internal/ontology"

var _ = Requirements.MustRegister("R-language-bundle-complete", ontology.Requirement{
	ID:    "R-language-bundle-complete",
	Topic: "language",
	ClaimTexts: ontology.LocalizedText{
		"en": "For a domain declaring more than one language, each atom has exactly one non-empty source phrase for every declared language; malformed, duplicate, unknown, or missing language blocks are reported. This is structural translation completeness, not semantic equivalence.",
		"ru": "В домене, который объявил больше одного языка, у каждого атома ровно одна непустая исходная фраза на каждом объявленном языке; о неправильных, повторных, неизвестных и пропущенных языковых блоках сообщается. Это структурная полнота перевода, а не равенство смысла.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "The language bundle has its own translation-completeness trigger; enabling an older atom or scenario mode must not silently impose a later obligation.",
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-opt-in-trigger-owns-its-own-obligations"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_language_bundle_complete"},
	Enforceability: "ENFORCEABLE",
	CreatedAt:      "2026-10-04",
	SettledAt:      "2026-10-04",
	SourceRefs:     []string{"docs/PLAN-atomic-multilingual-spec.md", "docs/AUTHORED-SPEC-CONTRACT.md"},
	DeclOrder:      0,
	ImplementedBy:  []string{"internal/invariants/language_bundle.go:checkLanguageBundleComplete"},
	VerifiedBy:     []string{"internal/invariants/language_bundle_test.go:TestCheckLanguageBundleComplete_SecondLanguage"},
})

var _ = Requirements.MustRegister("R-language-outputs-current", ontology.Requirement{
	ID:    "R-language-outputs-current",
	Topic: "language",
	ClaimTexts: ontology.LocalizedText{
		"en": "Whenever a domain explicitly declares a language list, the expected generated language bundle is fresh across every emitted localized document, SPEC index and shard, and boot crystal; the default language keeps the file names of a one-language domain.",
		"ru": "Когда домен явно объявляет список языков, ожидаемый комплект на всех языках свеж целиком: каждый выпускаемый документ, оглавление и страницы SPEC и кристалл запуска. Основной язык сохраняет имена файлов одноязычного домена.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Freshness must cover the complete expected output inventory rather than only the legacy SPEC.md; explicit single-language locales also change service-rendered content and have their own freshness trigger.",
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-opt-in-trigger-owns-its-own-obligations"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_language_outputs_current"},
	Enforceability: "ENFORCEABLE",
	CreatedAt:      "2026-10-04",
	SettledAt:      "2026-10-04",
	SourceRefs:     []string{"docs/PLAN-atomic-multilingual-spec.md", "docs/AUTHORED-SPEC-CONTRACT.md"},
	DeclOrder:      0,
	ImplementedBy:  []string{"cmd/hotam/language_freshness_wiring.go:checkLanguageOutputsCurrentReal"},
})

var _ = Requirements.MustRegister("R-conformance-audit-own-fields", ontology.Requirement{
	ID:    "R-conformance-audit-own-fields",
	Topic: "source",
	ClaimTexts: ontology.LocalizedText{
		"en": "The conformance audit is triggered only by its own declared rule_cases, clauses, profiles, compositions, or requirement atom_kind, cases, clause_links, strength, applicability, or precedence fields. It validates and reports declared structural conformance evidence without claiming semantic completeness, corpus-wide compliance, or automatic implementation blame.",
		"ru": "Аудит соответствия запускают только его собственные объявленные rule_cases, clauses, profiles, compositions или поля требования atom_kind, cases, clause_links, strength, applicability и precedence. Он проверяет и показывает объявленные структурные свидетельства соответствия и не заявляет о смысловой полноте, о соответствии всему корпусу или о том, что виновата реализация.",
	},
	Owner:          "framework-author",
	Status:         "SETTLED",
	Why:            "Clause inventories, rule cases, profiles and composition provenance introduce distinct obligations; an existing language, discipline, or self-executing opt-in is not consent to those obligations.",
	Relations:      []ontology.Relation{{Kind: "refines", Target: "R-opt-in-trigger-owns-its-own-obligations"}},
	Enforcement:    "ENFORCED",
	EnforcedBy:     []string{"check_conformance_audit"},
	Enforceability: "ENFORCEABLE",
	CreatedAt:      "2026-10-04",
	SettledAt:      "2026-10-04",
	SourceRefs:     []string{"docs/PLAN-atomic-conformance-spec.md", "docs/AUTHORED-SPEC-CONTRACT.md"},
	DeclOrder:      0,
	ImplementedBy:  []string{"internal/invariants/conformance_audit.go:checkConformanceAudit"},
})
