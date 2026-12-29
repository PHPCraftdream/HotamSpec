package gate

import (
	"encoding/base64"
	"fmt"
	"go/token"
	"math"
	"path"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// spec_analyst.go renders the rule page of an atom domain the way an analyst
// reads it: each object in declaration order with its fields, then its rules;
// each rule its phrase and a table of examples "case · input → result". The
// technical layer (requirement ids, status, test paths, "held") stays in the
// evidence pages the rule links to. A sectioned specification (claims
// starting with "§") keeps its own section order and no object headings.

// analystView reports whether the domain's rule page is written for an
// analyst: a consumer atom domain, or the rule-case root that lists all its
// rules. The engine's own domain gets such a page for a package whose every
// requirement is an atom; its mixed pages keep the technical layout, because
// their reader cites requirement ids.
func analystView(g *ontology.Graph) bool {
	if g.SelfHosting {
		return onlyAtoms(g.Requirements)
	}
	return g.SelfExecutingAtoms || (g.Conformance != nil && g.Conformance.RuleCases)
}

func onlyAtoms(reqs []ontology.Requirement) bool {
	for _, r := range reqs {
		if !r.AtomDiscovered {
			return false
		}
	}
	return len(reqs) > 0
}

// analystGroup is one object of the page: its rules in declaration order.
type analystGroup struct {
	name   string
	object *ModelObject
	reqs   []ontology.Requirement
}

// requirementOwner names the package directory and receiver type of a
// requirement's first implemented_by method; ok is false for anything else.
func requirementOwner(r ontology.Requirement) (dir, typeName string, ok bool) {
	if len(r.ImplementedBy) == 0 {
		return "", "", false
	}
	file, symbol, parsed := ParseFileColonSymbol(r.ImplementedBy[0])
	if !parsed {
		return "", "", false
	}
	typeName, _, ok = strings.Cut(symbol, ".")
	if !ok || typeName == "" {
		return "", "", false
	}
	return path.Dir(file), typeName, true
}

// sectionedClaims reports whether any requirement's claim opens with a
// section key ("§3.1 …"): such a page keeps its authored section order.
func sectionedClaims(reqs []ontology.Requirement) bool {
	for _, r := range reqs {
		if strings.HasPrefix(r.Claim, "§") {
			return true
		}
	}
	return false
}

// analystGroups orders requirements by object: objects by the first
// declaration of any of their rules, rules by declaration order, and
// requirements without a receiver type last, under an empty name.
func analystGroups(reqs []ontology.Requirement, models []ModelFile) []analystGroup {
	objects := map[string]*ModelObject{}
	for i := range models {
		dir := path.Dir(models[i].RelPath)
		for j := range models[i].Objects {
			key := dir + "\x00" + models[i].Objects[j].Name
			if _, seen := objects[key]; !seen {
				objects[key] = &models[i].Objects[j]
			}
		}
	}
	sorted := make([]ontology.Requirement, len(reqs))
	copy(sorted, reqs)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].DeclOrder != sorted[j].DeclOrder {
			return sorted[i].DeclOrder < sorted[j].DeclOrder
		}
		return sorted[i].ID < sorted[j].ID
	})
	index := map[string]int{}
	names := map[string]map[string]bool{}
	var groups []analystGroup
	var rest []ontology.Requirement
	for _, r := range sorted {
		dir, typeName, ok := requirementOwner(r)
		if !ok {
			rest = append(rest, r)
			continue
		}
		key := dir + "\x00" + typeName
		at, seen := index[key]
		if !seen {
			at = len(groups)
			index[key] = at
			groups = append(groups, analystGroup{name: typeName, object: objects[key]})
			if names[typeName] == nil {
				names[typeName] = map[string]bool{}
			}
			names[typeName][dir] = true
		}
		groups[at].reqs = append(groups[at].reqs, r)
	}
	for i := range groups {
		if len(names[groups[i].name]) > 1 {
			dir, _, _ := requirementOwner(groups[i].reqs[0])
			groups[i].name += " (" + dir + ")"
		}
	}
	if len(rest) > 0 {
		groups = append(groups, analystGroup{reqs: rest})
	}
	return groups
}

// renderAnalystObject renders an object's heading, its doc comment and its
// exported fields with their types (and docs, when any field has one).
func renderAnalystObject(g *ontology.Graph, group analystGroup, language string) ([]string, error) {
	if group.name == "" {
		heading, err := specText(language, "## Other rules")
		if err != nil {
			return nil, err
		}
		return []string{heading, ""}, nil
	}
	lines := []string{"## " + group.name, ""}
	if group.object == nil {
		return lines, nil
	}
	doc, err := localizedDoc(g, group.object.RawDoc, language)
	if err != nil {
		return nil, fmt.Errorf("doc comment of %s: %w", group.name, err)
	}
	if doc != "" {
		lines = append(lines, specCell(doc), "")
	}
	var fields []ModelField
	var docs []string
	documented := false
	for _, field := range group.object.Fields {
		if field.Name == "" || field.Name == "_" || !isExportedName(field.Name) {
			continue
		}
		doc, err := localizedDoc(g, field.RawDoc, language)
		if err != nil {
			return nil, fmt.Errorf("doc comment of %s.%s: %w", group.name, field.Name, err)
		}
		fields = append(fields, field)
		docs = append(docs, doc)
		documented = documented || doc != ""
	}
	if len(fields) == 0 {
		return lines, nil
	}
	label, err := specText(language, "Fields")
	if err != nil {
		return nil, err
	}
	if !documented {
		parts := make([]string, 0, len(fields))
		for _, field := range fields {
			parts = append(parts, field.Name+" (`"+field.Typ+"`)")
		}
		return append(lines, "**"+label+":** "+strings.Join(parts, ", "), ""), nil
	}
	lines = append(lines, "**"+label+":**", "")
	for i, field := range fields {
		line := "- " + field.Name + " (`" + field.Typ + "`)"
		if doc := docs[i]; doc != "" {
			line += " — " + specCell(doc)
		}
		lines = append(lines, line)
	}
	return append(lines, ""), nil
}

func isExportedName(name string) bool { return token.IsExported(name) }

// localizedDoc picks a type's or field's description for the page language.
// ">>>>> lang=" blocks are chosen like rule phrases: a multilingual domain
// needs every language. An unmarked comment is default-language text, so
// other pages omit it rather than show a foreign one.
func localizedDoc(g *ontology.Graph, raw, language string) (string, error) {
	blocks := map[string][]string{}
	var plain []string
	current := ""
	for _, line := range strings.Split(raw, "\n") {
		line = strings.TrimSpace(line)
		if marker, ok := strings.CutPrefix(line, ">>>>> lang="); ok {
			current = marker
			blocks[current] = []string{}
			continue
		}
		if line == "" {
			continue
		}
		if current == "" {
			plain = append(plain, line)
		} else {
			blocks[current] = append(blocks[current], line)
		}
	}
	multilingual := len(g.Languages) > 1
	if len(blocks) == 0 {
		primary := g.DefaultLanguage
		if primary == "" && len(g.Languages) > 0 {
			primary = g.Languages[0]
		}
		if multilingual && language != primary {
			return "", nil
		}
		return strings.Join(plain, " "), nil
	}
	if text := strings.Join(blocks[language], " "); text != "" {
		return text, nil
	}
	if multilingual {
		return "", fmt.Errorf("no text for language %q", language)
	}
	return strings.Join(plain, " "), nil
}

// analystExample is one executed case as the analyst reads it.
type analystExample struct {
	caseID   string
	given    string
	input    *ontology.ObservedValue
	result   string
	observed string
	failed   bool
}

// analystValue names a recorded result in the reader's terms: yes or no for
// a yes/no atom, a constant's name in the reader's language, "—" for none.
func analystValue(artifact specArtifact, text, language string) (string, error) {
	if text == "<nil>" {
		return "—", nil
	}
	if artifact.boolResult || artifact.Mode == "holds" {
		return analystAnswer(text, language)
	}
	if names, ok := artifact.valueNames[text]; ok {
		if name, ok := names[language]; ok && strings.TrimSpace(name) != "" {
			return name, nil
		}
	}
	return text, nil
}

// analystGiven joins the supporting facts an example rests on, in the
// reader's language.
func analystGiven(artifact specArtifact, language string) string {
	var parts []string
	for _, step := range artifact.Steps {
		if step.Kind != "given" || step.Subject == "" || step.Subject == artifact.subject {
			continue
		}
		text := step.Desc
		if localized, ok := step.Texts[language]; ok && strings.TrimSpace(localized) != "" {
			text = localized
		}
		parts = append(parts, strings.TrimSuffix(strings.TrimSpace(text), "."))
	}
	return strings.Join(parts, "; ")
}

// analystExamples reads one row per executed atom case: its case id, its
// input, the result the rule requires and, for a failed case, what the code
// returned. Supporting evidence and nested comparisons stay in the evidence.
func analystExamples(row SpecRow, language string) ([]analystExample, bool, error) {
	var examples []analystExample
	seen := map[string]bool{}
	for _, outcome := range row.outcomes {
		for _, artifacts := range [][]specArtifact{outcome.artifacts, outcome.failedArtifacts} {
			for _, artifact := range artifacts {
				if artifact.Mode == "" {
					continue
				}
				if artifact.Case != nil && len(artifact.Case.Fixtures) > 0 {
					continue
				}
				example := analystExample{failed: artifact.Verdict != "pass"}
				if artifact.Case != nil {
					example.caseID = artifact.Case.ID
				}
				own := artifact.own
				expected, actual := artifact.value, ""
				if own != nil {
					expected, actual = own.Expected, own.Actual
					example.input = own.RawInput
				}
				var result, observed string
				var err error
				if own != nil && own.RawExpected != nil {
					text, ok, cellErr := analystCell(own.RawExpected, language)
					if cellErr != nil || !ok {
						return nil, false, cellErr
					}
					if result, err = analystValue(artifact, text, language); err != nil {
						return nil, false, err
					}
					if example.failed && own.RawActual != nil {
						text, ok, cellErr := analystCell(own.RawActual, language)
						if cellErr != nil || !ok {
							return nil, false, cellErr
						}
						if observed, err = analystValue(artifact, text, language); err != nil {
							return nil, false, err
						}
					}
				} else {
					if result, err = analystValue(artifact, expected, language); err != nil {
						return nil, false, err
					}
					if example.failed {
						if observed, err = analystValue(artifact, actual, language); err != nil {
							return nil, false, err
						}
					}
				}
				example.given = analystGiven(artifact, language)
				example.result, example.observed = result, observed
				if result == "" || !analystInline(result) || !analystInline(observed) || !analystInline(example.given) {
					return nil, false, nil
				}
				inputText, ok, err := analystCell(example.input, language)
				if err != nil || !ok {
					return nil, false, err
				}
				key := example.caseID + "\x00" + example.given + "\x00" + inputText + "\x00" + result + "\x00" + observed
				if seen[key] {
					continue
				}
				seen[key] = true
				examples = append(examples, example)
			}
		}
	}
	return examples, true, nil
}

// renderAnalystTable renders examples as one table: a case column when any
// case has an id, the input by field when every input is a flat object of
// the same fields (declaration order when a model type has exactly those
// fields), the result, and what the code returned when any case failed.
func renderAnalystTable(examples []analystExample, models []ModelFile, language string) ([]string, error) {
	if len(examples) == 0 {
		return nil, nil
	}
	hasCase, hasGiven, hasInput, failed := false, false, false, false
	for _, example := range examples {
		hasCase = hasCase || example.caseID != ""
		hasGiven = hasGiven || example.given != ""
		hasInput = hasInput || example.input != nil
		failed = failed || example.failed
	}
	fields := analystInputFields(examples, models, language)
	var header []string
	if hasCase {
		label, err := specText(language, "Case")
		if err != nil {
			return nil, err
		}
		header = append(header, label)
	}
	if hasGiven {
		label, err := specText(language, "Given")
		if err != nil {
			return nil, err
		}
		header = append(header, label)
	}
	if fields != nil {
		header = append(header, fields...)
	} else if hasInput {
		label, err := specText(language, "Input")
		if err != nil {
			return nil, err
		}
		header = append(header, label)
	}
	label, err := specText(language, "Result")
	if err != nil {
		return nil, err
	}
	header = append(header, label)
	if failed {
		label, err := specText(language, "Actual")
		if err != nil {
			return nil, err
		}
		header = append(header, label)
	}
	separator := make([]string, len(header))
	for i := range separator {
		separator[i] = "---"
	}
	lines := []string{"| " + strings.Join(header, " | ") + " |", "|" + strings.Join(separator, "|") + "|"}
	for _, example := range examples {
		var cells []string
		if hasCase {
			cells = append(cells, specCell(example.caseID))
		}
		if hasGiven {
			cells = append(cells, specCell(example.given))
		}
		switch {
		case fields != nil:
			for _, field := range fields {
				value := (*ontology.ObservedValue)(nil)
				if example.input != nil {
					if v, ok := example.input.Fields[field]; ok {
						value = &v
					}
				}
				text, _, err := analystCell(value, language)
				if err != nil {
					return nil, err
				}
				cells = append(cells, specCell(text))
			}
		case hasInput:
			text, _, err := analystCell(example.input, language)
			if err != nil {
				return nil, err
			}
			cells = append(cells, specCell(text))
		}
		cells = append(cells, specCell(example.result))
		if failed {
			observed := ""
			if example.failed {
				marker, err := specText(language, "FAILED")
				if err != nil {
					return nil, err
				}
				observed = "**" + marker + "**"
				if example.observed != "" {
					observed += " " + specCell(example.observed)
				}
			}
			cells = append(cells, observed)
		}
		lines = append(lines, "| "+strings.Join(cells, " | ")+" |")
	}
	return append(lines, ""), nil
}

// analystInputFields returns the input columns when every present input is
// an object with the same fields, at most six, each a short single value or
// list; else nil.
func analystInputFields(examples []analystExample, models []ModelFile, language string) []string {
	var keys []string
	for _, example := range examples {
		if example.input == nil {
			continue
		}
		if example.input.Kind != "object" || len(example.input.Fields) == 0 || len(example.input.Fields) > 6 {
			return nil
		}
		names := make([]string, 0, len(example.input.Fields))
		for name, value := range example.input.Fields {
			if value.Kind == "object" {
				return nil
			}
			if text, ok, err := analystCell(&value, language); err != nil || !ok || len(text) > 40 {
				return nil
			}
			names = append(names, name)
		}
		sort.Strings(names)
		if keys == nil {
			keys = names
		} else if strings.Join(keys, "\x00") != strings.Join(names, "\x00") {
			return nil
		}
	}
	if keys == nil {
		return nil
	}
	for _, file := range models {
		for _, object := range file.Objects {
			var declared []string
			for _, field := range object.Fields {
				if isExportedName(field.Name) {
					declared = append(declared, field.Name)
				}
			}
			sortedDeclared := append([]string(nil), declared...)
			sort.Strings(sortedDeclared)
			if strings.Join(sortedDeclared, "\x00") == strings.Join(keys, "\x00") {
				return declared
			}
		}
	}
	return keys
}

// analystAnswer turns a recorded yes/no answer into the reader's language.
func analystAnswer(text, language string) (string, error) {
	switch text {
	case "true":
		return specText(language, "yes")
	case "false":
		return specText(language, "no")
	}
	return text, nil
}

// analystInline reports whether text fits one table cell.
func analystInline(text string) bool {
	return !strings.ContainsAny(text, "\n\r") && utf8.RuneCountInString(text) <= 160
}

// analystCell renders a typed value on one line in the reader's terms: yes
// or no, numbers as written, text as is, an object as "Field: value", "—"
// for nothing. ok is false when the value does not fit a cell (source text
// or a long or multi-line value): the page then shows value blocks instead.
func analystCell(value *ontology.ObservedValue, language string) (string, bool, error) {
	if value == nil {
		return "—", true, nil
	}
	var text string
	switch value.Kind {
	case "null":
		text = "—"
	case "text":
		if value.Text == nil {
			return "", false, nil
		}
		text = *value.Text
		if text == "" {
			text = `""`
		}
	case "bool":
		if value.Bool == nil {
			return "", false, nil
		}
		var err error
		if text, err = analystAnswer(strconv.FormatBool(*value.Bool), language); err != nil {
			return "", false, err
		}
	case "integer":
		text = value.Integer
	case "float":
		bits, err := strconv.ParseUint(value.FloatBits, 16, 64)
		if err != nil {
			return "", false, nil
		}
		text = strconv.FormatFloat(math.Float64frombits(bits), 'g', -1, 64)
	case "bytes":
		if _, source := readableSourceBytes(value); source {
			return "", false, nil
		}
		raw, err := base64.StdEncoding.DecodeString(value.Bytes)
		if err != nil {
			return "", false, nil
		}
		text = fmt.Sprintf("hex: % X", raw)
	case "object":
		names := make([]string, 0, len(value.Fields))
		for name := range value.Fields {
			names = append(names, name)
		}
		sort.Strings(names)
		parts := make([]string, 0, len(names))
		for _, name := range names {
			field := value.Fields[name]
			inner, ok, err := analystCell(&field, language)
			if err != nil || !ok {
				return "", ok, err
			}
			parts = append(parts, name+": "+inner)
		}
		text = strings.Join(parts, ", ")
	case "array":
		parts := make([]string, 0, len(value.Items))
		for i := range value.Items {
			inner, ok, err := analystCell(&value.Items[i], language)
			if err != nil || !ok {
				return "", ok, err
			}
			parts = append(parts, inner)
		}
		text = "[" + strings.Join(parts, ", ") + "]"
	default:
		return "", false, nil
	}
	return text, analystInline(text), nil
}

// renderAnalystScenarios renders a rule's scenario narratives: the story's
// title and its steps, a passing check stated plainly. A failed scenario
// keeps its technical report.
func renderAnalystScenarios(row SpecRow, language string) ([]string, error) {
	var lines []string
	for _, outcome := range row.outcomes {
		for _, artifact := range outcome.failedArtifacts {
			if artifact.Mode != "" {
				continue
			}
			rendered, err := renderFailedSpecArtifact(artifact, language)
			if err != nil {
				return nil, err
			}
			lines = append(lines, rendered...)
		}
		for _, artifact := range outcome.artifacts {
			if artifact.Mode != "" {
				continue
			}
			if title := strings.TrimSpace(translated(artifact.TitleIn, artifact.Title, language)); title != "" {
				label, err := specText(language, "**Scenario:** %s", specCell(title))
				if err != nil {
					return nil, err
				}
				lines = append(lines, label, "")
			}
			steps, err := renderSpecStepsWith(artifact.Steps, language, false)
			if err != nil {
				return nil, err
			}
			lines = append(lines, steps...)
			lines = append(lines, "")
		}
	}
	return lines, nil
}

// UntranslatedScenarios lists, as "id (language)", the requirements whose
// scenario has a title or a step without the author's text in a declared
// language: the page of that language shows it as written.
func UntranslatedScenarios(g *ontology.Graph, rows map[string]SpecRow) []string {
	var missing []string
	for id, row := range rows {
		for _, language := range g.Languages {
			if language != g.DefaultLanguage && len(g.Languages) > 1 && !row.narratedIn(language) {
				missing = append(missing, id+" ("+language+")")
			}
		}
	}
	sort.Strings(missing)
	return missing
}

func (row SpecRow) narratedIn(language string) bool {
	for _, outcome := range row.outcomes {
		for _, artifact := range outcome.artifacts {
			if artifact.Mode != "" {
				continue
			}
			if artifact.TitleIn[language] == "" {
				return false
			}
			for _, step := range artifact.Steps {
				if step.Desc != "" && step.In[language] == "" {
					return false
				}
			}
		}
	}
	return true
}
