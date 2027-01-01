package gate

import (
	"path/filepath"
	"testing"
)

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
		if got := SubjectIsMethod("", c.subject, c.link); got != c.want {
			t.Errorf("%s is %s: %v, want %v", c.subject, c.link, got, c.want)
		}
	}
}

// Two packages of one module end alike; on disk the whole path tells them apart.
func TestSubjectIsMethod_ComparesTheWholePath(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	rewrite(t, filepath.Join(root, "spec", "go.mod"), "module example.org/d\n")
	for _, dir := range []string{"model/a", "model/archive/model/a", "model/v1.2", "."} {
		rewrite(t, filepath.Join(root, "spec", filepath.FromSlash(dir), "order.go"), "package a\n")
	}
	for _, c := range []struct {
		subject, link string
		want          bool
	}{
		{"example.org/d/model/a.Order.Total", "spec/model/a/order.go:Order.Total", true},
		{"example.org/d/model/archive/model/a.Order.Total", "spec/model/a/order.go:Order.Total", false},
		{"example.org/d/model/archive/model/a.Order.Total", "spec/model/archive/model/a/order.go:Order.Total", true},
		{"example.org/d/model/v1%2e2.Order.Total", "spec/model/v1.2/order.go:Order.Total", true},
		{"example.org/d.Order.Total", "spec/order.go:Order.Total", true},
		{"example.org/d/model/a.Order.Total", "spec/order.go:Order.Total", false},
		{"example.org/d.Order.Total", "spec/model/a/order.go:Order.Total", false},
		{"a.Order.Total", "spec/model/a/order.go:Order.Total", true},
	} {
		if got := SubjectIsMethod(root, c.subject, c.link); got != c.want {
			t.Errorf("%s is %s: %v, want %v", c.subject, c.link, got, c.want)
		}
	}
}

func TestExactTestPattern(t *testing.T) {
	t.Parallel()
	for test, want := range map[string]string{"": "", "TestA": "^TestA$", "TestA/x.y/z": `^TestA$/^x\.y$/^z$`} {
		if got := exactTestPattern(test); got != want {
			t.Errorf("%q: %s, want %s", test, got, want)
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

// A module named by one word: its root package is no short name of another one.
func TestSubjectIsMethod_RootOfAShortModule(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	rewrite(t, filepath.Join(root, "spec", "go.mod"), "module shop\n")
	rewrite(t, filepath.Join(root, "spec", "order.go"), "package shop\n")
	rewrite(t, filepath.Join(root, "spec", "model", "order.go"), "package model\n")
	for subject, want := range map[string][2]bool{"shop.Order.Total": {true, false}, "shop/model.Order.Total": {false, true}, "model.Order.Total": {true, true}} {
		for i, link := range []string{"spec/order.go:Order.Total", "spec/model/order.go:Order.Total"} {
			if got := SubjectIsMethod(root, subject, link); got != want[i] {
				t.Errorf("%s is %s: %v", subject, link, got)
			}
		}
	}
}
