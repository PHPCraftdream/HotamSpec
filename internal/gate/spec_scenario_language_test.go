package gate

import (
	"reflect"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func TestScenarioReadsInThePageLanguage(t *testing.T) {
	t.Parallel()
	story := specArtifact{
		ReqID: "R-pay", Test: "TestPay", Verdict: "pass", Title: "An order is paid",
		TitleIn: ontology.LocalizedText{"ru": "Заказ оплачен"},
		Steps: []specArtifactStep{
			{Kind: "when", Desc: "the customer pays", In: ontology.LocalizedText{"ru": "покупатель платит"}},
			{Kind: "then", Desc: "cents charged 300", Passed: true, Subject: "cents charged", Value: "300", In: ontology.LocalizedText{"ru": "списано центов 300"}},
			{Kind: "then", Desc: "the order is closed", Passed: true},
		},
	}
	row := SpecRow{outcomes: []specTestOutcome{{passed: true, artifacts: []specArtifact{story}}}}
	lines, err := renderAnalystScenarios(row, "ru")
	if err != nil {
		t.Fatal(err)
	}
	page := strings.Join(lines, "\n")
	for _, want := range []string{"Заказ оплачен", "покупатель платит", "списано центов 300", "the order is closed"} {
		if !strings.Contains(page, want) {
			t.Errorf("Russian page lacks %q:\n%s", want, page)
		}
	}
	for _, unwanted := range []string{"An order is paid", "the customer pays"} {
		if strings.Contains(page, unwanted) {
			t.Errorf("Russian page shows %q beside its translation:\n%s", unwanted, page)
		}
	}

	g := &ontology.Graph{Languages: []string{"en", "ru"}, DefaultLanguage: "en"}
	if got, want := UntranslatedScenarios(g, map[string]SpecRow{"R-pay": row}), []string{"R-pay (ru)"}; !reflect.DeepEqual(got, want) {
		t.Errorf("UntranslatedScenarios = %v, want %v", got, want)
	}
	story.Steps[2].In = ontology.LocalizedText{"ru": "заказ закрыт"}
	if got := UntranslatedScenarios(g, map[string]SpecRow{"R-pay": row}); len(got) != 0 {
		t.Errorf("a translated story is listed: %v", got)
	}
}
