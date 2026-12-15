package model

import (
	"fmt"
	"testing"

	"access-spec/hotamspec"
)

// TestRequestAllowed walks the whole access matrix, one case per cell, plus
// the owner exception and a role nobody declared.
func TestRequestAllowed(t *testing.T) {
	for _, row := range []struct {
		req  Request
		want bool
	}{
		{Request{Viewer, Read, false}, true},
		{Request{Viewer, Write, false}, false},
		{Request{Viewer, Delete, false}, false},
		{Request{Viewer, Share, false}, false},
		{Request{Editor, Read, false}, true},
		{Request{Editor, Write, false}, true},
		{Request{Editor, Delete, false}, false},
		{Request{Editor, Share, false}, true},
		{Request{Admin, Read, false}, true},
		{Request{Admin, Write, false}, true},
		{Request{Admin, Delete, false}, true},
		{Request{Admin, Share, false}, true},
		{Request{Viewer, Share, true}, true},
		{Request{Viewer, Delete, true}, false},
		{Request{"guest", Read, false}, false},
	} {
		id := fmt.Sprintf("%s-%s", row.req.Role, row.req.Action)
		if row.req.Owner {
			id += "-own-document"
		}
		hotamspec.Holds(t, row.req.Allowed, hotamspec.Expect(row.want), hotamspec.WithInput(row.req),
			hotamspec.WithCase(hotamspec.CaseContext{ID: id, Operation: "authorize", Target: "document"}))
	}
}
