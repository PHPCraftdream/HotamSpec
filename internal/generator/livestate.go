package generator

import (
	"regexp"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/diagnose"
	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

const hostCharWarn = 130000
const hostCharCap = 150000

var bandLabel = map[int]string{
	0: "REFLECTION",
	1: "STRUCTURE",
	2: "DRIFT_FALLOUT",
	3: "CONFLICT_STALLED",
	4: "OPEN_ITEM",
	5: "LATENT_CONNECTOR",
	6: "PENDING_PROPOSAL",
	7: "ADVISORY",
}

const ctxLineStatic = "context: UNMEASURED — measuring working-context requires host cooperation the framework will not touch (R-work-within-launch-dir); it measures only if the local stdin payload honestly carries ctx_pct — R-unmeasured-cipher-names-host-boundary"

// LiveStateMDHasContent reports whether docs/gen/live-state.md carries real
// domain content — i.e. whether the graph is non-empty (task #364: withheld
// entirely from the docs/gen/ write set when the domain has zero axes/
// stakeholders/requirements/conflicts/assumptions/operators/processes/goals/
// entity_types/entities, mirroring the conditional-write pattern
// DECISIONS.md/ENTITIES.md/TENSIONS.md/PIPELINE.md/MODELS.md already use).
// Note: the crystal's own embedded LIVE-STATE block (CLAUDE.md/AGENTS.md/
// GEMINI.md) is UNAFFECTED by this predicate — the root crystal keeps
// rendering its live-state pulse regardless of domain content, this gate
// only withholds the STANDALONE docs/gen/live-state.md projection.
func LiveStateMDHasContent(g *ontology.Graph) bool {
	return !g.IsEmpty()
}

func BuildLiveState(g *ontology.Graph, domainName string, claudeMDCharCount int, today string) string {
	return buildLiveStateWithViolations(g, domainName, claudeMDCharCount, today, invariants.AllViolations(g), false)
}

// BuildLiveStateWithViolationsRoot is BuildLiveStateWithViolations with the
// repo root threaded through, so any absolute path under it embedded in a
// violation message (e.g. check_spec_md_current's rendered file path) is
// rewritten to a root-relative, forward-slashed path before the standalone
// docs/gen/live-state.md is rendered — no machine-specific absolute path
// leaks into the committed document. repoRoot "" keeps the legacy
// (unrewritten) form for callers that have no root.
func BuildLiveStateWithViolationsRoot(g *ontology.Graph, domainName string, claudeMDCharCount int, today string, violations []invariants.Violation, repoRoot string) string {
	return rewriteRepoAbsPaths(repoRoot, buildLiveStateWithViolations(g, domainName, claudeMDCharCount, today, violations, false))
}

// BuildStandaloneLiveStateRoot renders the standalone docs/gen/live-state.md:
// BuildLiveStateWithViolationsRoot plus a `- **generated:** <today>` line. Only
// that stamp depends on `today`; its freshness check renders as of the stamped
// date. The crystal's embedded LIVE-STATE block and AGENT-CONTEXT use the unstamped
// builders: a date there would rewrite CLAUDE.md daily.
func BuildStandaloneLiveStateRoot(g *ontology.Graph, domainName string, claudeMDCharCount int, today string, violations []invariants.Violation, repoRoot string) string {
	return rewriteRepoAbsPaths(repoRoot, buildLiveStateWithViolations(g, domainName, claudeMDCharCount, today, violations, true))
}

// BuildLiveStateWithViolations is BuildLiveState's core, parameterized over
// an already-computed violations slice instead of computing
// invariants.AllViolations(g) itself. Exported (not merely
// package-private) so cmd/hotam/gen_spec.go's genSpec can compute
// invariants.AllViolations(g) exactly ONCE and thread the SAME result
// through every render that needs it (live-state.md, AGENT-CONTEXT.md, the
// crystal's own LIVE-STATE block AND its DOMAIN-MAP self-entry) — both for
// efficiency (removes what used to be a redundant second/third/fourth
// AllViolations(g) pass per gen-spec run) and correctness (see
// ViolationsOverride's doc comment in claudemd.go: DOMAIN-MAP's per-domain
// pulse, including the active domain's OWN self-entry, must use this exact
// SAME violations value or its "open actions" count can silently disagree
// with LIVE-STATE's for the identical domain, one block apart in the same
// file — a real bug found while implementing check_domain_claude_md_current,
// E4). BuildLiveState above remains the entry point every caller that does
// NOT need this consistency (a standalone BuildLiveState call with no
// DOMAIN-MAP block alongside it) uses unchanged.
func BuildLiveStateWithViolations(g *ontology.Graph, domainName string, claudeMDCharCount int, today string, violations []invariants.Violation) string {
	return buildLiveStateWithViolations(g, domainName, claudeMDCharCount, today, violations, false)
}

func buildLiveStateWithViolations(g *ontology.Graph, domainName string, claudeMDCharCount int, today string, violations []invariants.Violation, stampDate bool) string {
	if domainName == "" {
		domainName = "hotam-spec-self"
	}
	signals := diagnose.DiagnoseSignalsWithViolations(g, diagnose.NoCalendar, violations)
	var topLine string
	if sig, ok := diagnose.NextAction(signals); ok {
		msg := projectionMessage(g, domainName, signalText(g, sig))
		topLine = serviceText(g, "[P%d] %s on `%s` — %s", sig.Priority, serviceText(g, bandLabel[sig.Priority]), sig.Target, msg)
	} else {
		topLine = serviceText(g, "none — graph clean")
	}

	var settledTotal, settledEnforced, draft, openReqs, closeable, waiting int
	for _, r := range g.Requirements {
		if r.Status == ontology.StatusSETTLED {
			settledTotal++
			if r.Enforcement == ontology.EnforcementENFORCED {
				settledEnforced++
			}
			if r.IsCloseableDebtNow() {
				closeable++
			}
			if r.IsFeatureBlockedDebt() {
				waiting++
			}
		}
		if r.Status == ontology.StatusDRAFT {
			draft++
		}
		if r.IsOpen() {
			openReqs++
		}
	}
	debtLine := serviceText(g, "%d/%d SETTLED ENFORCED · %d DRAFT · %d OPEN · %d closeable debt (ENFORCEABLE, still PROSE/STRUCTURAL) · %d waiting for a missing feature", settledEnforced, settledTotal, draft, openReqs, closeable, waiting)

	nodes := len(g.Requirements) + len(g.Conflicts) + len(g.Assumptions)
	opBudget := 0
	opMeasure := ontology.BudgetMeasureNODE_COUNT
	budgetDeclared := false
	if len(g.Operators) > 0 {
		opBudget = g.Operators[0].ContextBudget.Limit
		opMeasure = g.Operators[0].ContextBudget.Measure
		budgetDeclared = opBudget > 0
	}

	// budgetDeclared is false both when a domain declares no Operator at all
	// (g.Operators empty, e.g. globex — a consumer domain with no OP-...
	// node yet) and when an Operator exists but its ContextBudget.Limit is
	// genuinely the zero-value (never configured). Either way, computing
	// "headroom" against a 0 budget yields a large NEGATIVE number that
	// reads as an alarming false signal on literally the first content line
	// of the pulse a fresh agent reads (external review R4 §4.6, task
	// #337). Render the honest "not set" form instead of a misleading
	// negative headroom — no arithmetic against a budget that was never
	// declared. Domains that DO declare a real budget (opBudget > 0, e.g.
	// hotam-spec-self) are unaffected: this branch is unreachable for them.
	var budgetLine string
	if !budgetDeclared {
		budgetLine = serviceText(g, "- **graph:** %d nodes (req+conflict+assumption); OP-director budget: not set (no context_budget declared — headroom not computed)", nodes)
	} else if opMeasure == ontology.BudgetMeasureCRYSTAL_CHARS {
		used := claudeMDCharCount
		budgetLine = serviceText(g, "- **graph:** %d nodes (req+conflict+assumption); OP-director budget %d chars (CRYSTAL_CHARS measure) — resident crystal %d chars (headroom %d)", nodes, opBudget, used, opBudget-used)
	} else {
		budgetLine = serviceText(g, "- **graph:** %d nodes (req+conflict+assumption); OP-director budget %d nodes (NODE_COUNT measure) (headroom %d)", nodes, opBudget, opBudget-nodes)
	}

	approxSize := claudeMDCharCount
	var crystalLine string
	if approxSize >= hostCharCap {
		crystalLine = serviceText(g, "OVER host cap %d chars — split/distill required", hostCharCap)
	} else if approxSize >= hostCharWarn {
		crystalLine = serviceText(g, "NEAR — approaching %d char warn threshold (host cap %d)", hostCharWarn, hostCharCap)
	} else {
		crystalLine = serviceText(g, "OK — under %d char warn threshold (host cap %d)", hostCharWarn, hostCharCap)
	}

	lines := []string{
		serviceText(g, "### Live state (autogenerated by `hotam gen-spec` — do not hand-edit)"),
		publicationDateMarkerPrefix + today + " -->",
		"",
	}
	if stampDate {
		lines = append(lines, serviceText(g, "- **generated:** %s", today))
	}
	lines = append(lines,
		serviceText(g, "- **top action:** %s", topLine),
		serviceText(g, "- **debt:** %s", debtLine),
		budgetLine,
		serviceText(g, "- **crystal:** %s", crystalLine),
		serviceText(g, "- %s", serviceText(g, ctxLineStatic)),
	)
	return strings.Join(lines, "\n")
}

// publicationDateMarkerPrefix opens the machine marker line that
// buildLiveStateWithViolations writes for freshness checks.
const publicationDateMarkerPrefix = "<!-- hotam-publication-date: "

// withoutPublicationDateMarker drops the marker line from a live-state block
// for the artifacts that must stay byte-stable across calendar days (the
// crystal).
func withoutPublicationDateMarker(block string) string {
	lines := strings.Split(block, "\n")
	kept := lines[:0]
	for _, line := range lines {
		if !strings.HasPrefix(line, publicationDateMarkerPrefix) {
			kept = append(kept, line)
		}
	}
	return strings.Join(kept, "\n")
}

// headline is the first line of a signal message. The rest is run-to-run
// output (a failing test's log), which a committed projection must not embed:
// it would never match its own re-render.
func headline(message string) string {
	line, _, _ := strings.Cut(message, "\n")
	return line
}

// signalText is a signal's message in the language of the document.
func signalText(g *ontology.Graph, s diagnose.Signal) string {
	return s.Say(func(template string, args ...any) string { return serviceText(g, template, args...) })
}

// bareGenDocRE matches a domain-relative docs/gen page, not one already
// written as part of a longer path.
var bareGenDocRE = regexp.MustCompile(`(^|[^\w/\\.-])docs/gen/([A-Za-z][\w-]*\.md)`)

// projectionMessage is a signal message fit for a committed projection: its
// headline, with "docs/gen/X.md" (diagnose knows no domain name) made a path
// from the project root.
func projectionMessage(g *ontology.Graph, domainName, message string) string {
	return bareGenDocRE.ReplaceAllStringFunc(headline(message), func(match string) string {
		m := bareGenDocRE.FindStringSubmatch(match)
		return m[1] + localizedDomainDocPath(g, domainName, m[2])
	})
}
