package model

import (
	"testing"

	"counter-spec/hotamspec"
)

func TestCounterNext(t *testing.T) {
	hotamspec.Fact(t, Counter{Value: 1}.Next, 2, hotamspec.WithCase(hotamspec.CaseContext{ID: "next-one"}), hotamspec.WithInput(Counter{Value: 1}))
	hotamspec.Fact(t, Counter{Value: 9}.Next, 10, hotamspec.WithCase(hotamspec.CaseContext{ID: "next-nine"}), hotamspec.WithInput(Counter{Value: 9}))
}
