package loader

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/localization"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

var languageTagPattern = regexp.MustCompile(`^[a-z]{2,8}(?:-[a-z0-9]{1,8})*$`)

// validateDomainManifest enforces the language catalog/default contract and
// structural conformance declaration validity before manifest data is used.
func validateDomainManifest(m *DomainManifest) error {
	if m == nil {
		return fmt.Errorf("nil manifest")
	}
	if err := validateManifestValues(m); err != nil {
		return err
	}
	if err := validateLanguages(m.Languages, m.DefaultLanguage); err != nil {
		return err
	}
	if err := validateCrystalLanguages(m.CrystalLanguages, m.Languages, m.DefaultLanguage); err != nil {
		return err
	}
	if err := validateSelfExecutingAtomPackages(m.SelfExecutingAtomPackages, m.AtomRecorderImportPath); err != nil {
		return err
	}
	if err := validateTopics(m.Topics, m.Languages, m.DefaultLanguage); err != nil {
		return err
	}
	issues := ontology.ValidateConformance(&ontology.Graph{
		Conformance:          m.Conformance,
		SpecificationSources: m.SpecificationSources,
	})
	if len(issues) > 0 {
		parts := make([]string, len(issues))
		for i, issue := range issues {
			parts[i] = fmt.Sprintf("%s: %s", issue.ID, issue.Message)
		}
		return fmt.Errorf("invalid manifest conformance: %s", strings.Join(parts, "; "))
	}
	return nil
}

// validateSelfExecutingAtomPackages enforces the root-module atom opt-in
// contract (§14): entries are clean slash-separated relative paths without
// "..", duplicates are rejected, and the recorder import path is required.
// Both keys absent is the honest no-op consumer layout.
func validateSelfExecutingAtomPackages(packages []string, recorderImportPath string) error {
	if len(packages) == 0 {
		return nil
	}
	if strings.TrimSpace(recorderImportPath) == "" {
		return fmt.Errorf("atom_recorder_import_path is required when self_executing_atom_packages is set")
	}
	seen := make(map[string]struct{}, len(packages))
	for i, pkg := range packages {
		if pkg == "" {
			return fmt.Errorf("self_executing_atom_packages[%d] is empty", i)
		}
		// Host-OS independent: a Windows drive path ("C:/x") or a backslash
		// spelling must be rejected on POSIX too, so one manifest means the
		// same thing on every machine.
		if filepath.IsAbs(pkg) || hasWindowsDrivePrefix(pkg) || strings.Contains(pkg, `\`) ||
			filepath.ToSlash(pkg) != pkg || path.Clean(pkg) != pkg ||
			pkg == "." || pkg == ".." || strings.HasPrefix(pkg, "../") || strings.Contains(pkg, "/./") {
			return fmt.Errorf("self_executing_atom_packages[%d] %q is not a clean relative path", i, pkg)
		}
		if _, duplicate := seen[pkg]; duplicate {
			return fmt.Errorf("self_executing_atom_packages contains duplicate entry %q", pkg)
		}
		seen[pkg] = struct{}{}
	}
	return nil
}

// validateCrystalLanguages: the crystal is written in declared languages, the
// default one always among them, since it owns CLAUDE.md.
func validateCrystalLanguages(crystal, languages []string, defaultLanguage string) error {
	if len(crystal) == 0 {
		return nil
	}
	for i, language := range crystal {
		if !slices.Contains(languages, language) || slices.Contains(crystal[:i], language) {
			return fmt.Errorf("crystal_languages[%d] %q must be one of languages %v, named once", i, language, languages)
		}
	}
	if len(languages) > 1 && !slices.Contains(crystal, defaultLanguage) {
		return fmt.Errorf("crystal_languages must include default_language %q", defaultLanguage)
	}
	return nil
}

var topicIDPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

// validateTopics: an id is a file name of its page, so it is unique and plain;
// a multilingual domain titles its topics in every language, title being the default one.
func validateTopics(topics []ontology.Topic, languages []string, defaultLanguage string) error {
	seen := map[string]bool{}
	for i, topic := range topics {
		if !topicIDPattern.MatchString(topic.ID) {
			return fmt.Errorf("topics[%d] id %q must be lower-case words joined by hyphens", i, topic.ID)
		}
		if seen[topic.ID] {
			return fmt.Errorf("topics contains duplicate id %q", topic.ID)
		}
		seen[topic.ID] = true
		if strings.TrimSpace(topic.Title) == "" {
			return fmt.Errorf("topics[%d] %q has no title", i, topic.ID)
		}
		if len(languages) < 2 {
			continue
		}
		for _, language := range languages {
			own, given := topic.Titles[language]
			if language == defaultLanguage && !given {
				continue
			}
			if strings.TrimSpace(own) == "" {
				return fmt.Errorf("topics[%d] %q has no title for language %q in titles", i, topic.ID, language)
			}
		}
	}
	return nil
}

// hasWindowsDrivePrefix reports whether p starts with a drive letter and
// colon ("C:"), an absolute-path spelling that filepath.IsAbs recognizes
// only on Windows.
func hasWindowsDrivePrefix(p string) bool {
	return len(p) >= 2 && p[1] == ':' &&
		(p[0] >= 'a' && p[0] <= 'z' || p[0] >= 'A' && p[0] <= 'Z')
}

func validateAtomicManifestFieldNames(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return fmt.Errorf("manifest must be a JSON object")
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(data, &fields) != nil {
		return nil
	}
	// encoding/json takes a name in any case; whether a key is set is asked by its
	// exact name, so GEN_PROFILE would be read and then overridden as absent.
	for key := range fields {
		for _, expected := range manifestKeys() {
			if strings.EqualFold(key, expected) && key != expected {
				return fmt.Errorf("manifest field %q must use the exact snake_case name %q", key, expected)
			}
		}
	}
	// A null flag would read as a choice against what the profile sets.
	for _, key := range append([]string{"languages", "default_language", "conformance"}, profileKeys()...) {
		if raw, exists := fields[key]; exists && bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return fmt.Errorf("manifest field %q must not be null", key)
		}
	}
	if raw, exists := fields["default_language"]; exists {
		var value string
		if json.Unmarshal(raw, &value) == nil && value == "" {
			return fmt.Errorf("default_language must not be empty when declared")
		}
	}
	return nil
}

func validateLanguages(languages []string, defaultLanguage string) error {
	if languages == nil {
		if defaultLanguage != "" {
			return fmt.Errorf("default_language requires an explicit non-empty languages list")
		}
		return nil
	}
	if len(languages) == 0 {
		return fmt.Errorf("languages must contain at least one supported language")
	}
	seen := make(map[string]struct{}, len(languages))
	for i, language := range languages {
		if !languageTagPattern.MatchString(language) || strings.Contains(language, "..") || strings.ContainsAny(language, `/\\`) {
			return fmt.Errorf("languages[%d] %q is not a safe lowercase language tag", i, language)
		}
		if !localization.Supported(language) {
			return fmt.Errorf("languages[%d] %q has no complete localization catalog", i, language)
		}
		if _, exists := seen[language]; exists {
			return fmt.Errorf("languages[%d] duplicates language %q", i, language)
		}
		seen[language] = struct{}{}
	}
	if defaultLanguage != "" {
		if !languageTagPattern.MatchString(defaultLanguage) || strings.Contains(defaultLanguage, "..") || strings.ContainsAny(defaultLanguage, `/\\`) {
			return fmt.Errorf("default_language %q is not a safe lowercase language tag", defaultLanguage)
		}
		if !localization.Supported(defaultLanguage) {
			return fmt.Errorf("default_language %q has no complete localization catalog", defaultLanguage)
		}
		if _, declared := seen[defaultLanguage]; !declared {
			return fmt.Errorf("default_language %q is not listed in languages", defaultLanguage)
		}
	}
	if len(languages) > 1 && defaultLanguage == "" {
		return fmt.Errorf("default_language is required when multiple languages are declared")
	}
	return nil
}
