package generator

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/PHPCraftdream/HotamSpec/internal/diagnose"
	"github.com/PHPCraftdream/HotamSpec/internal/docbundle"
	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/rules"
)

// Lightweight CONSUMER crystal. The full profile (self-hosting domains)
// keeps the heavy template in claudemd.go byte-for-byte; the consumer profile
// renders this compact one instead: header + goals, the requirement list
// inline (or counts above the budget), a 3-line status, how-to-change, four
// rules, pointers. Optional blocks appear only when non-empty.

// ConsumerRequirementsBudget is the all-or-nothing character budget of the
// inline requirement list in the consumer crystal.
const ConsumerRequirementsBudget = 6000

// RequirementsMDWritten reports whether genSpec writes docs/gen/REQUIREMENTS.md.
// Full profile: whenever the graph is non-empty. Consumer profile: also
// dropped for code-authority + discipline:"full" domains, whose requirement
// text lives in spec/requirements.go and docs/gen/SPEC.md.
func RequirementsMDWritten(g *ontology.Graph, consumer bool) bool {
	if !RequirementsMDHasContent(g) {
		return false
	}
	if consumer && g.RequirementsAuthorityCode && g.Discipline == loader.DisciplineFull {
		return false
	}
	return true
}

// ConsumerHistoryMDHasContent: HISTORY.md has its own data only when a
// requirement was REJECTED or a conflict is, or was, decided or parked.
func ConsumerHistoryMDHasContent(g *ontology.Graph) bool {
	for _, r := range g.Requirements {
		if (rules.Discard{Status: r.Status}).IsHistory() {
			return true
		}
	}
	for _, c := range g.Conflicts {
		if (rules.Ruling{Lifecycle: c.Lifecycle}).IsHistory() || len(c.History) > 0 {
			return true
		}
	}
	return false
}

// ConsumerOpenMDHasContent: OPEN.md has its own data only when something is open.
func ConsumerOpenMDHasContent(g *ontology.Graph) bool {
	for _, r := range g.Requirements {
		if r.IsOpen() {
			return true
		}
	}
	for _, c := range g.Conflicts {
		if c.IsUnresolved() {
			return true
		}
	}
	return false
}

// ConsumerUnenforcedMDHasContent: UNENFORCED.md has its own data only when a
// SETTLED requirement is not ENFORCED or a DRAFT exists.
func ConsumerUnenforcedMDHasContent(g *ontology.Graph) bool {
	for _, r := range g.Requirements {
		if r.Status == ontology.StatusDRAFT {
			return true
		}
		if r.Status == ontology.StatusSETTLED && r.Enforcement != ontology.EnforcementENFORCED {
			return true
		}
	}
	return false
}

var consumerDocPathRE = regexp.MustCompile(`docs/gen/[A-Za-z-]+\.md`)

func collapseWS(s string) string { return strings.Join(strings.Fields(s), " ") }

// consumerLiveRequirements: every non-REJECTED requirement in narrative order.
func consumerLiveRequirements(g *ontology.Graph) []ontology.Requirement {
	var out []ontology.Requirement
	for _, r := range NarrativeOrder(g.Requirements, func(r ontology.Requirement) int { return r.DeclOrder }) {
		if r.Status != ontology.StatusREJECTED {
			out = append(out, r)
		}
	}
	return out
}

func consumerTestNames(verifiedBy []string) string {
	var names []string
	for _, v := range verifiedBy {
		if i := strings.LastIndex(v, ":"); i >= 0 {
			v = v[i+1:]
		}
		names = append(names, v)
	}
	switch {
	case len(names) == 0:
		return ""
	case len(names) <= 2:
		return strings.Join(names, ", ")
	}
	return fmt.Sprintf("%s, %s +%d", names[0], names[1], len(names)-2)
}

func consumerReqLine(g *ontology.Graph, r ontology.Requirement) string {
	claim := collapseWS(shortForm(collapseWS(requirementClaim(g, r)), collapseWS(r.Summary)))
	line := fmt.Sprintf("- %s — %s [%s]", r.ID, claim, flagFor(r.Enforcement))
	if r.Status == ontology.StatusDRAFT {
		line += " DRAFT"
	}
	if t := consumerTestNames(r.VerifiedBy); t != "" {
		line += " ← " + t
	}
	return line
}

// consumerFullTextPointer names where the full requirement text lives.
func consumerFullTextPointer(g *ontology.Graph, domainName string) string {
	switch {
	case RequirementsMDWritten(g, true):
		return fmt.Sprintf("`%s`, `hotam req list --domain domains/%s`", localizedDomainDocPath(g, domainName, "REQUIREMENTS.md"), domainName)
	case g.RequirementsAuthorityCode:
		return fmt.Sprintf("`%s`, `domains/%s/spec/requirements.go`, `hotam req list --domain domains/%s`", localizedDomainDocPath(g, domainName, "SPEC.md"), domainName, domainName)
	}
	return fmt.Sprintf("`hotam req list --domain domains/%s`", domainName)
}

// linkBase is the way from the directory of the crystal at selfCrystalPath to the
// domain: a Markdown link starts at the file that holds it. domainDir is where the
// domain is, "" for its place in the project.
func linkBase(repoRoot, domainName, domainDir, selfCrystalPath string) string {
	base := "domains/" + domainName
	if selfCrystalPath != "" {
		if domainDir == "" {
			domainDir = filepath.Join(repoRoot, "domains", domainName)
		}
		from, fromErr := filepath.Abs(filepath.Dir(selfCrystalPath))
		to, toErr := filepath.Abs(domainDir)
		if rel, err := filepath.Rel(from, to); fromErr == nil && toErr == nil && err == nil {
			base = filepath.ToSlash(rel)
		}
	}
	return strings.TrimPrefix(base+"/", "./")
}

// packagePage is the page a reader of package pkg opens, from the domain directory;
// "" when none is published.
func packagePage(g *ontology.Graph, pkg string) string {
	layout, err := docbundle.NewLayout(g.Languages, g.DefaultLanguage)
	if err != nil {
		panic(err)
	}
	switch {
	case !g.SelfExecutingAtoms && !layout.Multilingual() && (g.Discipline != loader.DisciplineFull || RequirementsMDWritten(g, true)):
		// SPEC.md is there only if someone asked for it.
		if RequirementsMDWritten(g, true) {
			return localizedDocumentPath(g, "docs/gen/REQUIREMENTS.md")
		}
		return ""
	case !gate.HasSpecPackagePage(g, layout, pkg):
		return localizedDocumentPath(g, "docs/gen/SPEC.md")
	}
	page, err := layout.SpecShardPath(renderLanguage(g), pkg+".md")
	if err != nil {
		panic(err)
	}
	return filepath.ToSlash(page)
}

// renderConsumerRequirements renders the requirement list block body; base is the way
// to the domain from the crystal (linkBase).
func renderConsumerRequirements(g *ontology.Graph, domainName, base string) string {
	reqs := consumerLiveRequirements(g)
	if len(reqs) == 0 {
		return serviceText(g, "## Requirements") + "\n\n" + serviceText(g, "_(none yet)_")
	}
	lines := make([]string, len(reqs))
	size := 0
	for i, r := range reqs {
		lines[i] = consumerReqLine(g, r)
		size += utf8.RuneCountInString(lines[i]) + 1
	}
	if size <= ConsumerRequirementsBudget {
		head := serviceText(g, "## Requirements (%d) — id — claim [E enforced|S structural|P prose] ← verified_by", len(reqs))
		return head + "\n\n" + strings.Join(lines, "\n")
	}
	var e, s, p int
	var notEnforced []string
	for _, r := range reqs {
		switch flagFor(r.Enforcement) {
		case "E":
			e++
		case "S":
			s++
		default:
			p++
		}
		if r.Status == ontology.StatusDRAFT || r.Enforcement != ontology.EnforcementENFORCED {
			tag := flagFor(r.Enforcement)
			if r.Status == ontology.StatusDRAFT {
				tag += ",DRAFT"
			}
			notEnforced = append(notEnforced, r.ID+"["+tag+"]")
		}
	}
	out := []string{
		serviceText(g, "## Requirements (%d)", len(reqs)),
		"",
		serviceText(g, "E (enforced) %d · S (structural) %d · P (prose) %d. Inline list omitted: over %d chars.", e, s, p, ConsumerRequirementsBudget),
		serviceText(g, "Full text: %s.", consumerFullTextPointer(g, domainName)),
	}
	groups := make(map[string][]ontology.Requirement)
	for _, r := range reqs {
		groups[gate.SpecPackage(r)] = append(groups[gate.SpecPackage(r)], r)
	}
	packages := make([]string, 0, len(groups))
	for pkg := range groups {
		packages = append(packages, pkg)
	}
	sort.Strings(packages)
	out = append(out, "", serviceText(g, "| Package | Requirements | E | S | P |"), "|---|---:|---:|---:|---:|")
	for _, pkg := range packages {
		var enforced, structural, prose int
		for _, r := range groups[pkg] {
			switch flagFor(r.Enforcement) {
			case "E":
				enforced++
			case "S":
				structural++
			default:
				prose++
			}
		}
		name := pkg
		if page := packagePage(g, pkg); page != "" {
			name = fmt.Sprintf("[%s](%s)", pkg, base+page)
		}
		out = append(out, fmt.Sprintf("| %s | %d | %d | %d | %d |", name, len(groups[pkg]), enforced, structural, prose))
	}
	if len(notEnforced) == 0 {
		out = append(out, serviceText(g, "DRAFT or not ENFORCED: none."))
	} else if len(notEnforced) <= consumerNotEnforcedCap {
		out = append(out, serviceText(g, "DRAFT or not ENFORCED (%d): %s.", len(notEnforced), strings.Join(notEnforced, ", ")))
	} else {
		out = append(out, serviceText(g, "DRAFT or not ENFORCED (%d): %s, … and %d more (`hotam req list --domain domains/%s`).", len(notEnforced), strings.Join(notEnforced[:consumerNotEnforcedCap], ", "), len(notEnforced)-consumerNotEnforcedCap, domainName))
	}
	return strings.Join(out, "\n")
}

// renderConsumerStatus renders the 3-line status body.
func renderConsumerStatus(g *ontology.Graph, violations []invariants.Violation) string {
	signals := diagnose.DiagnoseSignalsWithViolations(g, diagnose.NoCalendar, violations)
	top := serviceText(g, "none — graph clean")
	if sig, ok := diagnose.NextAction(signals); ok {
		msg := collapseWS(shortForm(collapseWS(headline(signalText(g, sig))), summaryForTarget(g, sig.Target)))
		msg = consumerDocPathRE.ReplaceAllString(msg, "hotam what-now")
		top = fmt.Sprintf("[P%d] `%s` — %s", sig.Priority, sig.Target, msg)
	}
	var settled, enforced, draft, closeable, waiting int
	for _, r := range g.Requirements {
		if r.Status == ontology.StatusSETTLED {
			settled++
			if r.Enforcement == ontology.EnforcementENFORCED {
				enforced++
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
	}
	return strings.Join([]string{
		serviceText(g, "## Status"),
		"",
		serviceText(g, "- **top action:** %s (all: `hotam what-now`)", top),
		serviceText(g, "- **debt:** %d/%d SETTLED ENFORCED · %d DRAFT · %d closeable · %d waiting for a missing feature", enforced, settled, draft, closeable, waiting),
		serviceText(g, "- **violations:** %d (`hotam all-violations`)", len(violations)),
	}, "\n")
}

// consumerTensionCap bounds each list of the TENSIONS block: the crystal stays
// small and points at `hotam what-now` for the rest.
const consumerTensionCap = 6

// consumerNotEnforcedCap bounds the DRAFT/not-ENFORCED id list.
const consumerNotEnforcedCap = 20

// renderConsumerTensions renders what a reader must not miss at boot: the
// conflicts nobody has decided yet and the assumptions that are uncertain or
// dead. It is "" for a domain with neither, so a clean domain's crystal is
// unchanged.
func renderConsumerTensions(g *ontology.Graph) string {
	var open []ontology.Conflict
	for _, c := range NarrativeOrder(g.Conflicts, func(c ontology.Conflict) int { return c.DeclOrder }) {
		if c.IsUnresolved() {
			open = append(open, c)
		}
	}
	var risky []ontology.Assumption
	for _, a := range NarrativeOrder(g.Assumptions, func(a ontology.Assumption) int { return a.DeclOrder }) {
		if a.Status == ontology.AssumptionUNCERTAIN || a.Status == ontology.AssumptionDEAD {
			risky = append(risky, a)
		}
	}
	if len(open) == 0 && len(risky) == 0 {
		return ""
	}
	var out []string
	if len(open) > 0 {
		out = append(out, serviceText(g, "## Open tensions"), "")
		for i, c := range open {
			if i == consumerTensionCap {
				out = append(out, serviceText(g, "- … and %d more (`hotam what-now`)", len(open)-consumerTensionCap))
				break
			}
			out = append(out, serviceText(g, "- `%s` %s — %s — resolver `%s` (%s)", c.ID, c.Axis, backtickedList(c.Members), c.Resolver, c.Lifecycle))
		}
	}
	if len(risky) > 0 {
		if len(out) > 0 {
			out = append(out, "")
		}
		out = append(out, serviceText(g, "## Assumptions at risk"), "")
		for i, a := range risky {
			if i == consumerTensionCap {
				out = append(out, serviceText(g, "- … and %d more (`hotam what-now`)", len(risky)-consumerTensionCap))
				break
			}
			out = append(out, serviceText(g, "- `%s` %s — %s", a.ID, a.Status, collapseWS(a.Statement)))
		}
	}
	return strings.Join(out, "\n")
}

// renderConsumerHowToChange renders the change workflow, branching on the
// domain's requirements authority / discipline.
func renderConsumerHowToChange(g *ontology.Graph, domainName string) string {
	d := "domains/" + domainName
	var lines []string
	lines = append(lines, serviceText(g, "## How to change"))
	lines = append(lines, "")
	switch {
	case g.SelfExecutingAtoms:
		lines = append(lines,
			serviceText(g, "Requirements come from documented methods and executed values (`self_executing_atoms: true`)."),
			serviceText(g, "1. Edit the documented value method and `hotamspec.Fact(t, object.Method, want)` test; use `hotamspec.Holds(t, object.Predicate, evidence...)` for relations."),
			serviceText(g, "2. Keep `%s/spec/requirements.go` for REJECTED entries, explicit overrides and rules no test can run (prose) only.", d),
			serviceText(g, "3. `hotam sync-domain --domain %s` prints the diff and hash; present them to the owner.", d),
			serviceText(g, "4. After approval: `hotam sync-domain --domain %s --today YYYY-MM-DD --confirm-hash <hex>`.", d),
			serviceText(g, "5. `hotam gen-spec --domain %s --spec`, then `hotam all-violations --domain %s` must print 0.", d, d),
			"",
			serviceText(g, "Examples show every case of a rule; the analyst reads them:"),
			serviceText(g, "- a threshold: an example on each side of the edge and one at the edge itself;"),
			serviceText(g, "- a yes/no: the case where the answer is no (`hotamspec.Expect(false)`); a law that holds for every input is marked `//hotam:invariant`;"),
			serviceText(g, "- an enumeration: every value;"),
			serviceText(g, "- money: the rounding, shown on an exact half;"),
			serviceText(g, "- time: \"now\" is a field of the object, never the clock."),
			serviceText(g, "Business values (deadlines, amounts, limits, rounding rules) are never invented: ask the analyst. A guess you are forced to make is an Assumption with status UNCERTAIN, listed under Assumptions at risk."),
			serviceText(g, "The analyst's task is kept verbatim in `%s/sources/` and declared in `specification_sources`; each of its points is a clause in `conformance.clauses`, and each atom links the clause it answers. A clause no atom answers stays a violation, carried over on every write, until one does (docs/DESCRIBING-ANY-SPEC.md).", d),
			serviceText(g, "After each edit: `hotam gaps --changed --domain %s` lists what the examples still leave out; `hotam gaps --model --domain %s` shows the holes in the structure.", d, d),
			serviceText(g, "After `hotam sync-domain`: `hotam mirror todo --domain %s` lists the rules nobody has read against their code yet and those whose code changed since; read each with `hotam mirror show <id>` and record what you found with `hotam mirror record <id> … --reviewer-kind llm`. A phrase that says something its code does not do is a question for the analyst, never a quiet edit of either.", d),
			serviceText(g, "When the analyst accepts a rule shown to them (its phrase with its examples), record their words: `hotam mirror accept <id> --by <analyst> --pair-hash <hash from hotam mirror show> --words \"<what they wrote>\" --domain %s`. From then on `hotam mirror todo` lists the rules not yet accepted and those whose phrase, code or examples changed since they were accepted; show those again.", d),
		)
	case g.RequirementsAuthorityCode:
		lines = append(lines,
			serviceText(g, "Requirements live in code (`requirements_authority: code`); `hotam land` refuses Requirement/Rejection JSON here."),
			serviceText(g, "1. Edit the scenario test and the requirement literal in `%s/spec/requirements.go`.", d),
			serviceText(g, "2. `hotam sync-domain --domain %s` (dry-run) prints the diff and its hash.", d),
			serviceText(g, "3. Present the diff to the owner; the resolver decides."),
			serviceText(g, "4. After approval: `hotam sync-domain --domain %s --today YYYY-MM-DD --confirm-hash <hex>`.", d),
			serviceText(g, "5. `hotam all-violations --domain %s` must print 0.", d),
			serviceText(g, "Conflicts, assumptions and other non-requirement nodes: a Proposed* JSON, then `hotam land <file.json> --domain %s --today YYYY-MM-DD`.", d),
		)
	case g.Discipline == loader.DisciplineFull:
		lines = append(lines,
			serviceText(g, "1. Write the scenario test (hotamspec recorder) that proves the behavior; its run also generates the requirement text."),
			serviceText(g, "2. Draft a ProposedRequirement JSON citing it in `verified_by`; present it with the R-ids it touches; the resolver decides."),
			serviceText(g, "3. After approval: `hotam land <file.json> --domain %s --today YYYY-MM-DD`.", d),
			serviceText(g, "4. `hotam all-violations --domain %s` must print 0.", d),
		)
	default:
		lines = append(lines,
			serviceText(g, "1. Draft a ProposedRequirement JSON (any Proposed* kind); present it with the R-ids it touches; the resolver decides."),
			serviceText(g, "2. After approval: `hotam land <file.json> --domain %s --today YYYY-MM-DD`.", d),
			serviceText(g, "3. `hotam all-violations --domain %s` must print 0.", d),
		)
	}
	return strings.Join(lines, "\n")
}

func renderConsumerRules(g *ontology.Graph) string {
	return strings.Join([]string{
		serviceText(g, "## Rules"),
		"",
		serviceText(g, "1. The resolver decides: present options with their R-ids; never close a conflict or settle a requirement yourself."),
		serviceText(g, "2. Cite R-ids (`R-…`/`C-…`/`A-…`), not vibes."),
		serviceText(g, "3. Speak the domain's language, not the framework's, unless the human uses the framework's terms first."),
		serviceText(g, "4. Never hand-edit `graph.json`, `docs/gen/` or this file: they are generated."),
		"",
		serviceText(g, "Modality: when a claim asserts a hard always/never/must/must-not/only/any, in any language, write the ALL-CAPS token (ALWAYS, NEVER, MUST, MUST NOT, ONLY, ANY) into the claim text; `hotam confront` detects conflicts by them."),
	}, "\n")
}

func renderConsumerPointers(g *ontology.Graph, domainName string) string {
	return strings.Join([]string{
		serviceText(g, "## Pointers"),
		"",
		serviceText(g, "`hotam what-now` — next actions · `hotam req show <id>` — one requirement · `hotam -h` — all commands · `domains/%s/README.md` — domain guide.", domainName),
	}, "\n")
}

// consumerRejectedBlock renders the anti-relitigation block, or "" when
// nothing was rejected with a known replacement.
func consumerRejectedBlock(g *ontology.Graph) string {
	body := RenderRecentlyRejectedBlock(g)
	emptyNotice := serviceText(g, "_(no anti-relitigation entries — nothing recently rejected.)_")
	if strings.Contains(body, emptyNotice) {
		return ""
	}
	body = strings.TrimPrefix(body, serviceText(g, generatedHeaderComment)+"\n\n")
	body = strings.ReplaceAll(body, " Full list: `spec/docs/gen/HISTORY.md`.", "")
	body = strings.ReplaceAll(body, "full history + WHY: `spec/docs/gen/HISTORY.md`, `hotam req show <id>`", "WHY: `hotam req show <id>`")
	return body
}

// consumerDomainCount counts domains/<name>/ directories (not "_"-prefixed).
func consumerDomainCount(repoRoot string, domainGraphs map[string]*ontology.Graph) int {
	entries, err := os.ReadDir(filepath.Join(repoRoot, "domains"))
	if err != nil {
		return len(domainGraphs)
	}
	n := 0
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), "_") {
			n++
		}
	}
	return n
}

// renderConsumerCrystal renders the whole lightweight consumer crystal,
// through the durable-notes marker line.
func renderConsumerCrystal(g *ontology.Graph, domainName, repoRoot string, domainGraphs map[string]*ontology.Graph, today string, violations *ViolationsOverride, selfCrystalPath string) string {
	var viol []invariants.Violation
	if violations != nil {
		viol = violations.Violations
	} else {
		viol = invariants.AllViolations(g)
	}

	var parts []string
	add := func(name, body string) {
		if body != "" {
			parts = append(parts, WrapBlock(name, body))
		}
	}

	// Essence: goals/director/charter only when declared.
	graphPath := filepath.Join(repoRoot, "domains", domainName, "graph.json")
	if _, err := os.Stat(loader.ManifestPath(graphPath)); err != nil && g.DomainDir != "" {
		graphPath = filepath.Join(g.DomainDir, "graph.json") // a domain that stands by itself
	}
	m := loader.ResolveDomainPresentation(graphPath)
	var essence []string
	if m.Charter != "" {
		essence = append(essence, serviceText(g, "- **charter** — %s", collapseWS(m.Charter)))
	}
	if len(m.Goals) > 0 {
		essence = append(essence, serviceText(g, "- **goals** — %s", strings.Join(m.Goals, ", ")))
	}
	if m.Director != "" {
		essence = append(essence, serviceText(g, "- **director** — %s", m.Director))
	}
	add("PROJECT-ESSENCE", strings.Join(essence, "\n"))

	if len(g.Stakeholders) > 0 {
		var st []string
		for _, s := range NarrativeOrder(g.Stakeholders, func(s ontology.Stakeholder) int { return s.DeclOrder }) {
			st = append(st, fmt.Sprintf("`%s` %s", s.ID, collapseWS(s.Name)))
		}
		add("STAKEHOLDERS", serviceText(g, "Stakeholders: %s", strings.Join(st, " · ")))
	}

	add("REQUIREMENTS", renderConsumerRequirements(g, domainName, linkBase(repoRoot, domainName, g.DomainDir, selfCrystalPath)))
	add("STATUS", renderConsumerStatus(g, viol))
	add("TENSIONS", renderConsumerTensions(g))

	if consumerDomainCount(repoRoot, domainGraphs) > 1 {
		dm := renderDomainMapBlockWithLanguage(g.RenderLanguage, repoRoot, domainGraphs, today, violations, selfCrystalPath)
		dm = strings.TrimPrefix(rewriteRepoAbsPaths(repoRoot, dm), serviceText(g, generatedHeaderComment)+"\n\n")
		add("DOMAIN-MAP", dm)
	}
	if g.ParentDeclared && g.Parent != "" {
		add("PARENT-PROJECT", serviceText(g, "Parent project: `%s`.", g.Parent))
	}
	rejected := consumerRejectedBlock(g)
	if rejected != "" {
		historyPath := "domains/" + domainName + "/" + localizedDocumentPath(g, "docs/gen/HISTORY.md")
		rejected = strings.ReplaceAll(rejected, "spec/docs/gen/HISTORY.md", historyPath)
		add("RECENTLY-REJECTED", rejected)
	}

	add("HOW-TO-CHANGE", renderConsumerHowToChange(g, domainName))
	add("RULES", renderConsumerRules(g))
	add("POINTERS", renderConsumerPointers(g, domainName))

	header := consumerHeaderLine(repoRoot, domainName)
	var sb strings.Builder
	sb.WriteString(header + "\n\n")
	sb.WriteString(serviceText(g, generatedHeaderComment) + "\n\n")
	sb.WriteString(strings.Join(parts, "\n\n"))
	sb.WriteString("\n\n" + DurableNotesMarkerLine + "\n")
	return sb.String()
}
