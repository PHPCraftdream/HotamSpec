package main

import (
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/selfspec"
)

func TestSyncDryRunSaysAMoveInOneLine(t *testing.T) {
	report := &selfspec.SyncReport{Reordered: []selfspec.SyncReorder{{ID: "R-b", From: 1, To: 2}}}
	var out strings.Builder
	renderDomainSyncDryRun(&out, report, nil, "h", &domainSyncGateReport{}, nil, nil)
	if got := out.String(); strings.Contains(got, "no differences") || strings.Contains(got, "[CHANGED]") ||
		!strings.Contains(got, "[REORDERED] 1 requirement(s)") || !strings.Contains(got, "R-b 1->2") {
		t.Fatalf("dry run:\n%s", got)
	}
}
