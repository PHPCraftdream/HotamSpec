package gate

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestSpecLocalizedAtomSteps(t *testing.T) {
	for _, defaultLanguage := range []string{"ru", "en"} {
		t.Run("default_"+defaultLanguage, func(t *testing.T) {
			root := writeAtomPipelineFixture(t, map[string]string{
				"manifest.json": `{"self_hosting":false}`,
				"spec/model/atoms.go": `package model
type Role string
const (
// >>>>> lang=ru
// переводчик
// >>>>> lang=en
// translator
RoleTranslator Role = "переводчик"
)
type Box struct{}
// >>>>> lang=ru
// Значение
// >>>>> lang=en
// Value
func (Box) Value() Role { return RoleTranslator }
// >>>>> lang=ru
// Условие соблюдено
// >>>>> lang=en
// The condition holds
func (Box) Holds() bool { return true }
// >>>>> lang=ru
// Правило выполнено
// >>>>> lang=en
// The rule applies
func (Box) Rule() int { return 7 }
`,
			})
			g := &ontology.Graph{DomainDir: root, Languages: []string{"ru", "en"}, DefaultLanguage: defaultLanguage, Conformance: &ontology.ConformanceConfig{RuleCases: true}}
			index, err := NewAtomSourceIndexForGraph(g)
			if err != nil {
				t.Fatal(err)
			}
			subject := func(method string) string { return "example.test/pipeline/model.Box." + method }
			intValue := func(text string) *ontology.ObservedValue {
				return &ontology.ObservedValue{Kind: "integer", Integer: text}
			}
			tests := []struct {
				name, mode       string
				steps            []AtomStep
				own              specObservation
				resultRU         string
				resultEN         string
				givenRU, givenEN string
				foreignRU        []string
				foreignEN        []string
			}{
				{"fact_constant", "fact", []AtomStep{{Subject: subject("Value"), Value: "переводчик"}},
					specObservation{Name: subject("Value"), Passed: true, Expected: "переводчик", Actual: "переводчик"},
					"| переводчик |", "| translator |", "", "", []string{"translator"}, []string{"Значение", "переводчик"}},
				{"holds_constant_evidence", "holds", []AtomStep{{Subject: subject("Holds"), Value: "true"}, {Subject: subject("Value"), Value: "переводчик"}},
					specObservation{Name: subject("Holds"), Passed: true, Expected: "true", Actual: "true"},
					"| да |", "| yes |", "Значение — переводчик", "Value — translator", []string{"The condition holds", "translator"}, []string{"Условие соблюдено", "переводчик"}},
				{"rule_constant_evidence", "rule", []AtomStep{{Subject: subject("Rule"), Value: "7"}, {Subject: subject("Value"), Value: "переводчик"}},
					specObservation{Name: subject("Rule"), Passed: true, RawExpected: intValue("7"), RawActual: intValue("7")},
					"| 7 |", "| 7 |", "Значение — переводчик", "Value — translator", []string{"The rule applies", "translator"}, []string{"Правило выполнено", "переводчик"}},
			}
			// artifact builds what atomRecordingOutcome keeps: the raw steps
			// annotated first, then rewritten into prose.
			artifact := func(a AtomArtifact, own specObservation) specArtifact {
				raw := specArtifact{ReqID: a.ReqID, Mode: a.Mode, Verdict: a.Verdict}
				if a.Case != nil {
					raw.Case = &ontology.CaseDefinition{ID: a.Case.ID}
				}
				for i, step := range a.Steps {
					rawStep := specArtifactStep{Kind: "then", Subject: step.Subject, Value: step.Value}
					if i == 0 {
						rawStep.Observations = []specObservation{own}
					}
					raw.Steps = append(raw.Steps, rawStep)
				}
				annotateAtomArtifact(index, &raw)
				steps, err := humanizeAtomSteps(index, a)
				if err != nil {
					t.Fatal(err)
				}
				raw.Steps = steps
				return raw
			}
			for _, tc := range tests {
				t.Run(tc.name, func(t *testing.T) {
					a := AtomArtifact{ReqID: "R-" + tc.name, Mode: tc.mode, Verdict: "pass", Steps: tc.steps}
					if tc.mode == "rule" {
						a.Case = &AtomCaseContext{ID: "case-rule"}
					}
					steps, err := humanizeAtomSteps(index, a)
					if err != nil {
						t.Fatal(err)
					}
					raw, err := json.Marshal(steps[0])
					if err != nil {
						t.Fatal(err)
					}
					var restored specArtifactStep
					if err = json.Unmarshal(raw, &restored); err != nil {
						t.Fatal(err)
					}
					if restored.Texts != nil {
						t.Fatal("localized texts unexpectedly entered serialized artifact schema")
					}
					g.Requirements = []ontology.Requirement{{ID: a.ReqID, Claim: "Source", ClaimTexts: ontology.LocalizedText{"ru": "Русская норма", "en": "English norm"}, Status: ontology.StatusSETTLED, VerifiedBy: []string{"spec/model/atoms_test.go:TestAtom"}}}
					rows := map[string]SpecRow{a.ReqID: {req: g.Requirements[0], outcomes: []specTestOutcome{{entry: g.Requirements[0].VerifiedBy[0], artifacts: []specArtifact{artifact(a, tc.own)}}}}}
					for _, lang := range []string{"ru", "en"} {
						heading, result, given, foreignPhrases := "### Русская норма", tc.resultRU, tc.givenRU, tc.foreignRU
						if lang == "en" {
							heading, result, given, foreignPhrases = "### English norm", tc.resultEN, tc.givenEN, tc.foreignEN
						}
						doc, err := BuildSpecFromRowsForLanguage(g, rows, lang)
						if err != nil {
							t.Fatal(err)
						}
						for _, foreign := range foreignPhrases {
							if strings.Contains(doc, foreign) {
								t.Fatalf("foreign phrase %q in %s document:\n%s", foreign, lang, doc)
							}
						}
						if !strings.Contains(doc, heading) || !strings.Contains(doc, result) || (given != "" && !strings.Contains(doc, given)) {
							t.Fatalf("wrong %s rule page, expected heading=%q result=%q given=%q:\n%s", lang, heading, result, given, doc)
						}
						shards, err := BuildSpecDocumentsFromRows(g, rows)
						if err != nil {
							t.Fatal(err)
						}
						shard, ok := shards[specShardKey(t, g, lang, "model.md")]
						if !ok {
							t.Fatalf("missing localized shard for %s", lang)
						}
						if !strings.Contains(shard, result) || (given != "" && !strings.Contains(shard, given)) {
							t.Fatalf("wrong %s shard:\n%s", lang, shard)
						}
						for _, foreign := range foreignPhrases {
							if strings.Contains(shard, foreign) {
								t.Fatalf("foreign phrase %q in %s shard:\n%s", foreign, lang, shard)
							}
						}
					}
				})
			}
			failed := AtomArtifact{ReqID: "R-failed", Mode: "rule", Verdict: "fail", Case: &AtomCaseContext{ID: "failed"}, Steps: []AtomStep{{Subject: subject("Rule"), Value: "9"}, {Subject: subject("Value"), Value: "переводчик"}}}
			failedReq := ontology.Requirement{ID: failed.ReqID, Claim: "Source", ClaimTexts: ontology.LocalizedText{"ru": "Русская норма", "en": "English norm"}, Status: ontology.StatusSETTLED, VerifiedBy: []string{"spec/model/atoms_test.go:TestAtom"}}
			fg := *g
			fg.Requirements = []ontology.Requirement{failedReq}
			failedArtifact := artifact(failed, specObservation{Name: subject("Rule"), RawExpected: intValue("7"), RawActual: intValue("9")})
			fr := map[string]SpecRow{failed.ReqID: {req: failedReq, outcomes: []specTestOutcome{{entry: failedReq.VerifiedBy[0], failedArtifacts: []specArtifact{failedArtifact}}}}}
			for _, lang := range []string{"ru", "en"} {
				doc, err := BuildSpecFromRowsForLanguage(&fg, fr, lang)
				if err != nil {
					t.Fatal(err)
				}
				row, foreign := "| failed | Значение — переводчик | 7 | **ОШИБКА** 9 |", "Value — translator"
				if lang == "en" {
					row, foreign = "| failed | Value — translator | 7 | **FAILED** 9 |", "Значение — переводчик"
				}
				if !strings.Contains(doc, row) || strings.Contains(doc, foreign) {
					t.Fatalf("failed locale row mismatch %s, want %q:\n%s", lang, row, doc)
				}
				shards, err := BuildSpecDocumentsFromRows(&fg, fr)
				if err != nil {
					t.Fatal(err)
				}
				shard, ok := shards[specShardKey(t, g, lang, "model.md")]
				if !ok || !strings.Contains(shard, row) || strings.Contains(shard, foreign) {
					t.Fatalf("failed shard mismatch %s:\n%s", lang, shard)
				}
			}
		})
	}
}

func TestLocalizedGivenSingleLanguagePrimaryText(t *testing.T) {
	for _, lang := range []string{"ru", "en"} {
		steps := []specArtifactStep{{Kind: "given", Desc: map[string]string{"ru": "Значение — переводчик.", "en": "Value — translator."}[lang], Subject: "Box.Value", Value: "7"}}
		got, err := renderSpecSteps(steps, "")
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]string{"ru": "- Given Значение — переводчик.", "en": "- Given Value — translator."}[lang]
		if len(got) != 1 || got[0] != want {
			t.Fatalf("%s primary rendering=%q want %q", lang, got, want)
		}
		steps[0].Texts = ontology.LocalizedText{"ru": "Русский", "zh": "中文"}
		if _, err = renderSpecSteps(steps, "en"); err == nil {
			t.Fatal("empty localized map should refuse missing locale")
		}
		steps[0].Texts = ontology.LocalizedText{"en": " "}
		if _, err = renderSpecSteps(steps, "en"); err == nil {
			t.Fatal("whitespace localized text should refuse")
		}
	}
}

func TestRenderSpecStepsLegacySubjectBytes(t *testing.T) {
	got, err := renderSpecSteps([]specArtifactStep{{Subject: "Box.Value", Value: "7"}}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0] != "- `Box.Value` — 7" {
		t.Fatalf("legacy rendering changed: %#v", got)
	}
}

func TestRenderSpecStepsMissingLocalizedAtomLanguage(t *testing.T) {
	_, err := renderSpecSteps([]specArtifactStep{{Kind: "then", Desc: "Русский", Texts: ontology.LocalizedText{"ru": "Русский"}, Passed: true}}, "en")
	if err == nil || !strings.Contains(err.Error(), `language "en"`) {
		t.Fatalf("missing locale error=%v", err)
	}
}

func TestRenderSpecStepsScenarioEqReadsAsThen(t *testing.T) {
	steps := []specArtifactStep{
		{Kind: "given", Desc: "an order of 2 pens"},
		{Kind: "then", Desc: "cents charged 300", Subject: "cents charged", Value: "300", Passed: true},
		{Kind: "then", Desc: "units left 1", Subject: "units left", Value: "1"},
	}
	got, err := renderSpecSteps(steps, "")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"- Given an order of 2 pens", "- Then cents charged 300 — **held**", "- Then units left 1 — **FAILED**"}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Fatalf("scenario Eq rendering = %#v, want %#v", got, want)
	}
}
