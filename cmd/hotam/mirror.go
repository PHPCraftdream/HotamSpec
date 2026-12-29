package main

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	"github.com/PHPCraftdream/HotamSpec/internal/mirror"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/writelock"
)

const mirrorUsage = `hotam mirror — record a reader's judgment that a requirement's phrase matches its code and test

The engine never issues the verdict: a human or an LLM reads the pair and records
what they concluded. The engine fingerprints the pair, stores the reading, and
reports STALE when the phrase, the implementing code, a declaration that code
reaches (const, table, type, helper) or the test changed after it.

Usage:
  hotam mirror show <requirement-id> [--domain <path>]
        Print the pair on one screen: claim, implementing source, verifying
        source, the pair hash and the state of the latest recorded reading.
  hotam mirror record <requirement-id> --pair-hash <hash> --verdict <v> --reviewer-kind <human|llm>
        --reviewer <name> --rationale <text> [--decision-ref <ref>] [--today YYYY-MM-DD] [--domain <path>]
        Append a reading. --pair-hash must be the hash 'show' printed: if the pair
        changed since, the record is refused, so a reading is always of what was read.
        Verdicts: matches | partial | mismatch | cannot_judge
  hotam mirror stale [--domain <path>]
        List requirements whose latest reading no longer matches the current pair.
  hotam mirror todo [--json] [--domain <path>]
        Where reading is owed: the atoms nobody has read, the readings that went
        stale, and the current readings whose verdict is not "matches" — each of
        those is a question for the analyst, never a quiet edit of phrase or code.
        hotam what-now shows the same as a short band; neither is a diagnosis.
        Once anyone has accepted a rule, it also lists the atoms not accepted
        and the accepted ones that changed since.
  hotam mirror accept <requirement-id> --by <stakeholder> --words <their words>
        --pair-hash <hash> [--pipeline-run <run>] [--instrument personal|DEL]
        [--claude-md <path>] [--today YYYY-MM-DD] [--domain <path>]
        Record that a person (the analyst) accepted the rule as shown: its
        phrase with its examples. It gets a gate_signoffs entry at stage
        "acceptance", SIGNED, with --words verbatim and the pair hash as
        evidence, landed like 'hotam land'. When the phrase, the code or the
        examples change, the acceptance reads "changed since accepted".
        --pair-hash is the hash 'show' printed; a pair that moved since is refused.

Readings are append-only in docs/reviews/mirror-marks.json; they never change the graph.
Acceptances are a person's decisions, so they live in the graph, as gate_signoffs.
`

func printMirrorUsage() { fmt.Print(mirrorUsage) }

func cmdMirror(args []string) error {
	return mirrorCommand(args, os.Stdout)
}

// mirrorCommand is the mirror command writing its show, record, stale and
// todo output to stdout.
func mirrorCommand(args []string, stdout io.Writer) error {
	for _, a := range args {
		if a == "-h" || a == "--help" {
			printMirrorUsage()
			return nil
		}
	}
	sub, rest, ok := splitSubcommand(args)
	if !ok {
		return fmt.Errorf("usage: hotam mirror <show|record|stale|todo|accept> [args] [--domain <path>]")
	}
	switch sub {
	case "show":
		return cmdMirrorShow(rest, stdout)
	case "record":
		return cmdMirrorRecord(rest, stdout)
	case "stale":
		return cmdMirrorStale(rest, stdout)
	case "todo":
		return cmdMirrorTodo(rest, stdout)
	case "accept":
		return cmdMirrorAccept(rest)
	case "help":
		printMirrorUsage()
		return nil
	default:
		return fmt.Errorf("hotam mirror: unknown subcommand %q (want show|record|stale|todo|accept)", sub)
	}
}

func mirrorPair(g *ontology.Graph, req ontology.Requirement) (string, []mirror.Part, error) {
	return mirror.Pair(gate.SpecRootForGraph(g), mirror.ClaimOf(req), req.ImplementedBy, req.VerifiedBy, mirror.AtomRefs(g))
}

func findRequirement(g *ontology.Graph, id string) (ontology.Requirement, bool) {
	for _, r := range g.Requirements {
		if r.ID == id {
			return r, true
		}
	}
	return ontology.Requirement{}, false
}

func cmdMirrorShow(args []string, stdout io.Writer) error {
	id, rest, ok := splitSubcommand(args)
	if !ok {
		return fmt.Errorf("usage: hotam mirror show <requirement-id> [--domain <path>]")
	}
	fs := newFlagSet("mirror show")
	domain := fs.String("domain", "", "domain directory (default: "+defaultDomainRel+")")
	if err := parseCommandFlags(fs, rest, 0); err != nil {
		return err
	}
	domainDir, err := resolveDomain(*domain)
	if err != nil {
		return err
	}
	g, err := loadDomainGraph(domainDir)
	if err != nil {
		return err
	}
	req, found := findRequirement(g, id)
	if !found {
		return fmt.Errorf("hotam mirror: requirement %q not found in %s", id, domainDir)
	}
	hash, parts, err := mirrorPair(g, req)
	if err != nil {
		return fmt.Errorf("hotam mirror: cannot fingerprint %s: %w", id, err)
	}
	marks, err := mirror.Load(domainDir)
	if err != nil {
		return err
	}
	state, latest := mirror.StateOf(marks, id, hash)

	var b strings.Builder
	fmt.Fprintf(&b, "%s [%s]\n", req.ID, req.Status)
	for _, p := range parts {
		if p.Label == "claim" {
			fmt.Fprintf(&b, "\nCLAIM\n%s\n", p.Text)
			continue
		}
		fmt.Fprintf(&b, "\n%s  %s\n%s\n", strings.ToUpper(p.Label), p.Ref, p.Text)
	}
	if len(req.ImplementedBy) == 0 && len(req.VerifiedBy) == 0 {
		b.WriteString("\n(no implemented_by / verified_by: only the claim is fingerprinted)\n")
	}
	fmt.Fprintf(&b, "\npair hash: %s\nreading:   %s", hash, state)
	if latest != nil {
		fmt.Fprintf(&b, " — %s by %s (%s) on %s: %s", latest.Verdict, latest.Reviewer, latest.ReviewerKind, latest.Date, latest.Rationale)
	}
	if state == mirror.StateStale && latest.OldFingerprint() {
		fmt.Fprintf(&b, "\n           %s; read it again", mirror.OldFingerprintNote)
	}
	b.WriteString("\n")
	fmt.Fprint(stdout, b.String())
	return nil
}

func cmdMirrorRecord(args []string, stdout io.Writer) error {
	id, rest, ok := splitSubcommand(args)
	if !ok {
		return fmt.Errorf("usage: hotam mirror record <requirement-id> --pair-hash <hash> --verdict <v> --reviewer-kind <human|llm> --reviewer <name> --rationale <text>")
	}
	fs := newFlagSet("mirror record")
	domain := fs.String("domain", "", "domain directory (default: "+defaultDomainRel+")")
	pairHash := fs.String("pair-hash", "", "the pair hash printed by 'hotam mirror show' (required)")
	verdict := fs.String("verdict", "", "matches | partial | mismatch | cannot_judge")
	kind := fs.String("reviewer-kind", "", "human | llm")
	reviewer := fs.String("reviewer", "", "who read the pair (a name, or the model for llm)")
	rationale := fs.String("rationale", "", "what was read and why the verdict follows")
	decisionRef := fs.String("decision-ref", "", "optional reference to where the decision is recorded")
	today := fs.String("today", "", "date YYYY-MM-DD (default: system date)")
	if err := parseCommandFlags(fs, rest, 0); err != nil {
		return err
	}
	domainDir, err := resolveDomain(*domain)
	if err != nil {
		return err
	}
	release, err := writelock.Acquire(domainDir)
	if err != nil {
		return err
	}
	defer release()
	g, err := loadDomainGraph(domainDir)
	if err != nil {
		return err
	}
	req, found := findRequirement(g, id)
	if !found {
		return fmt.Errorf("hotam mirror: requirement %q not found in %s", id, domainDir)
	}
	current, _, err := mirrorPair(g, req)
	if err != nil {
		return fmt.Errorf("hotam mirror: cannot fingerprint %s: %w", id, err)
	}
	if *pairHash == "" {
		return fmt.Errorf("hotam mirror record: --pair-hash is required (run `hotam mirror show %s` and pass the hash it prints)", id)
	}
	if *pairHash != current {
		return fmt.Errorf("hotam mirror record: the pair of %s changed since it was shown (shown %s, current %s) — read it again with `hotam mirror show`", id, *pairHash, current)
	}
	date := *today
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	mark := mirror.Mark{RequirementID: id, PairHash: current, Verdict: *verdict, ReviewerKind: *kind,
		Reviewer: *reviewer, Date: date, Rationale: *rationale, DecisionRef: *decisionRef, PairVersion: mirror.PairVersion}
	if err := mirror.Append(domainDir, mark); err != nil {
		return err
	}
	fmt.Fprintf(stdout, "recorded: %s — %s by %s (%s) on %s\n", id, mark.Verdict, mark.Reviewer, mark.ReviewerKind, mark.Date)
	return nil
}

func cmdMirrorStale(args []string, stdout io.Writer) error {
	fs := newFlagSet("mirror stale")
	domain := fs.String("domain", "", "domain directory (default: "+defaultDomainRel+")")
	if err := parseCommandFlags(fs, args, 0); err != nil {
		return err
	}
	domainDir, err := resolveDomain(*domain)
	if err != nil {
		return err
	}
	g, err := loadDomainGraph(domainDir)
	if err != nil {
		return err
	}
	marks, err := mirror.Load(domainDir)
	if err != nil {
		return err
	}
	seen := map[string]bool{}
	var stale []string
	for _, m := range marks {
		if seen[m.RequirementID] {
			continue
		}
		seen[m.RequirementID] = true
		req, found := findRequirement(g, m.RequirementID)
		if !found {
			stale = append(stale, m.RequirementID+" (requirement no longer exists)")
			continue
		}
		hash, _, perr := mirrorPair(g, req)
		if perr != nil {
			stale = append(stale, m.RequirementID+" (pair cannot be fingerprinted: "+perr.Error()+")")
			continue
		}
		if state, latest := mirror.StateOf(marks, m.RequirementID, hash); state == mirror.StateStale {
			line := m.RequirementID
			if latest.OldFingerprint() {
				line += " (" + mirror.OldFingerprintNote + ")"
			}
			stale = append(stale, line)
		}
	}
	sort.Strings(stale)
	if len(stale) == 0 {
		fmt.Fprintf(stdout, "mirror: %d requirement(s) with a recorded reading, none stale\n", len(seen))
		return nil
	}
	fmt.Fprintf(stdout, "mirror: %d of %d read requirement(s) are STALE — read again:\n", len(stale), len(seen))
	for _, id := range stale {
		fmt.Fprintln(stdout, "  "+id)
	}
	return nil
}

func cmdMirrorTodo(args []string, stdout io.Writer) error {
	fs := newFlagSet("mirror todo")
	domain := fs.String("domain", "", "domain directory (default: "+defaultDomainRel+")")
	asJSON := fs.Bool("json", false, "emit machine-readable JSON")
	if err := parseCommandFlags(fs, args, 0); err != nil {
		return err
	}
	domainDir, err := resolveDomain(*domain)
	if err != nil {
		return err
	}
	survey, err := surveyReadings(domainDir)
	if err != nil {
		return err
	}
	if *asJSON {
		return printJSONTo(stdout, survey)
	}
	fmt.Fprint(stdout, formatMirrorTodo(survey))
	return nil
}

// surveyReadings loads the domain's graph and marks and takes the survey.
func surveyReadings(domainDir string) (mirror.Survey, error) {
	g, err := loadDomainGraph(domainDir)
	if err != nil {
		return mirror.Survey{}, err
	}
	marks, err := mirror.Load(domainDir)
	if err != nil {
		return mirror.Survey{}, err
	}
	return mirror.Take(g, marks), nil
}

func formatMirrorTodo(s mirror.Survey) string {
	var b strings.Builder
	fmt.Fprintf(&b, "mirror: %d atom(s); %d unread, %d stale, %d to ask the analyst, %d read and current\n",
		s.Atoms, len(s.Unread), len(s.Stale), len(s.Questions), s.Current)
	if s.Accepting {
		fmt.Fprintf(&b, "acceptance: %d accepted and current, %d not accepted, %d changed since accepted\n",
			s.Accepted, len(s.Unaccepted), len(s.AcceptedChanged))
	} else {
		b.WriteString("acceptance: none recorded yet — when the analyst accepts a rule in chat, record it with `hotam mirror accept`\n")
	}
	if !s.Owed() {
		b.WriteString("nothing to read: every reading is of the current pair\n")
	}
	list := func(title string, ids []string) {
		if len(ids) == 0 {
			return
		}
		fmt.Fprintf(&b, "\n%s\n", title)
		for _, id := range ids {
			fmt.Fprintf(&b, "  %s\n", id)
		}
	}
	list("unread — read each with `hotam mirror show <id>`, then record what you found with `hotam mirror record`:", s.Unread)
	list("stale — the phrase, the code or the test changed after the reading; read it again:", s.Stale)
	if len(s.Questions) > 0 {
		b.WriteString("\nask the analyst — the reading found the phrase and the code apart; never fix either quietly:\n")
		for _, q := range s.Questions {
			fmt.Fprintf(&b, "  %s  %s — %s\n", q.RequirementID, q.Verdict, q.Note)
		}
	}
	if len(s.Unreadable) > 0 {
		b.WriteString("\ncannot be fingerprinted — fix the link first:\n")
		for _, q := range s.Unreadable {
			fmt.Fprintf(&b, "  %s — %s\n", q.RequirementID, q.Note)
		}
	}
	list("not accepted — show the analyst the rule (its phrase with its examples) and record their answer with `hotam mirror accept <id> --by <analyst> --pair-hash <hash from hotam mirror show> --words \"<their words>\"`:", s.Unaccepted)
	list("changed since accepted — the phrase, the code or the examples changed after the analyst accepted; show the rule again:", s.AcceptedChanged)
	list(mirror.OldFingerprintNote+" — nothing may have changed, but it cannot be checked:", s.OldFingerprint)
	return b.String()
}
