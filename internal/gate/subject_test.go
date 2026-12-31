package gate

import "testing"

func TestSubjectIsMethod(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		subject, link string
		want          bool
	}{
		{"post-spec/model.Parcel.Price", "spec/model/parcel.go:Parcel.Price", true},
		{"post-spec/model/a.Parcel.Price", "spec/model/a/parcel.go:Parcel.Price", true},
		{"post-spec/model/b.Parcel.Price", "spec/model/a/parcel.go:Parcel.Price", false},
		{"example.org/x/internal/rules.Parcel.Price", "internal/rules/parcel.go:Parcel.Price", true},
		{"example.org/x/internal/other.Parcel.Price", "internal/rules/parcel.go:Parcel.Price", false},
		{"post-spec/model.BigParcel.Price", "spec/model/parcel.go:Parcel.Price", false},
		{"model.Parcel.Price", "spec/model/parcel.go:Parcel.Price", true},
		{"Parcel.Price", "spec/model/parcel.go:Parcel.Price", true},
		{"post-spec/model.Parcel.Price", "spec/model/parcel.go", false},
	} {
		if got := SubjectIsMethod(c.subject, c.link); got != c.want {
			t.Errorf("%s is %s: %v, want %v", c.subject, c.link, got, c.want)
		}
	}
}

func TestRecordedLine(t *testing.T) {
	t.Parallel()
	const record = `{"req_id":"R-a","test":"TestA","title":"","steps":[],"verdict":"pass"}`
	const quoting = `{"req_id":"R-a","test":"TestA","title":"says HOTAMSPEC_ARTIFACT:x","steps":[],"verdict":"pass"}`
	for line, want := range map[string]string{
		"HOTAMSPEC_ARTIFACT:" + record:                           record,
		"HOTAMSPEC_ARTIFACT:" + quoting:                          quoting,
		"printed before HOTAMSPEC_ARTIFACT:" + record:            record,
		"about HOTAMSPEC_ARTIFACT: HOTAMSPEC_ARTIFACT:" + record: record,
		"about HOTAMSPEC_ARTIFACT: in prose":                     "",
		"HOTAMSPEC_ARTIFACT:{\"req_id\":":                        "damaged",
	} {
		raw, damaged := recordedLine(line)
		got := string(raw)
		if damaged {
			got = "damaged"
		}
		if got != want {
			t.Errorf("%q: %q, want %q", line, got, want)
		}
	}
}
