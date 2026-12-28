package ontology

import "testing"

func TestTopicOf(t *testing.T) {
	t.Parallel()
	for want, r := range map[string]Requirement{
		"fees":          {Topic: "fees", ImplementedBy: []string{"spec/model/parcel.go:Parcel.Fee"}},
		"parcel":        {ImplementedBy: []string{"spec/model/parcel.go:Parcel.Fee", "spec/model/fee.go:Fee"}},
		"state-machine": {ImplementedBy: []string{`internal\rules\state_machine.go:Machine.CanRest`}},
		"":              {},
	} {
		if got := TopicOf(r); got != want {
			t.Errorf("TopicOf(%v) = %q, want %q", r.ImplementedBy, got, want)
		}
	}
	topic := Topic{Title: "Fees", Titles: LocalizedText{"ru": "Сборы"}}
	if topic.TitleIn("ru") != "Сборы" || topic.TitleIn("en") != "Fees" {
		t.Errorf("titles: %q, %q", topic.TitleIn("ru"), topic.TitleIn("en"))
	}
}
