package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/mirror"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/proposal"
	"github.com/PHPCraftdream/HotamSpec/internal/writelock"
)

// pairNotShownEvidence marks an acceptance recorded without --pair-hash: the
// pair was current at recording, not checked against what the person saw.
const pairNotShownEvidence = "shown-pair:unconfirmed"

// acceptance is one person's answer to rules shown to them: who, in their
// own words, for which pair, on which date.
type acceptance struct {
	By          string
	Words       string
	PairHash    string
	PipelineRun string
	Instrument  string
	Date        string
}

// cmdMirrorAccept records that a person accepted rules as they were shown
// (their phrase with their examples) and lands it like `hotam land`: the graph
// is never edited by hand, and a refused write leaves nothing behind.
func cmdMirrorAccept(args []string) error {
	fs := newFlagSet("mirror accept")
	domain := fs.String("domain", "", "domain directory (default: "+defaultDomainRel+")")
	by := fs.String("by", "", "the stakeholder who accepted, as declared in the domain's stakeholders (required)")
	words := fs.String("words", "", "what they wrote, verbatim (required)")
	pairHash := fs.String("pair-hash", "", "the hash `hotam mirror show` printed when the rule was shown; refused if the pair changed since (one requirement only)")
	run := fs.String("pipeline-run", "", "pipeline run to record under (default: acceptance-<today>)")
	instrument := fs.String("instrument", ontology.SignoffInstrumentPersonal, "personal (their own words) | DEL (given under a delegation)")
	today := fs.String("today", "", "date YYYY-MM-DD (default: system date)")
	claudeMD := fs.String("claude-md", "", "path to CLAUDE.md (passed through to gen-spec)")
	if err := parseCommandFlags(fs, args, anyArgs); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return fmt.Errorf("usage: hotam mirror accept <requirement-id>... --by <stakeholder> --words <their words> [--pair-hash <hash>] [--today YYYY-MM-DD] [--domain <path>]")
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
	date := *today
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}
	batch, err := acceptanceBatch(g, fs.Args(), acceptance{By: *by, Words: *words, PairHash: *pairHash,
		PipelineRun: *run, Instrument: *instrument, Date: date})
	if err != nil {
		return fmt.Errorf("hotam mirror accept: %w", err)
	}
	if *pairHash == "" {
		for _, e := range batch.Entries {
			fmt.Printf("note: %s — no --pair-hash: recording the current pair %s as %q, not checked against what was shown; pass the hash `hotam mirror show` printed\n",
				e.RequirementID, strings.TrimPrefix(e.Evidence[0], mirror.PairEvidencePrefix), pairNotShownEvidence)
		}
	}
	if _, err := landProposalValue(batch, domainDir, *claudeMD, date, landAckOptions{}, false); err != nil {
		return err
	}
	for _, e := range batch.Entries {
		fmt.Printf("accepted: %s by %s on %s (%s)\n", e.RequirementID, e.DecidedBy, e.Date, e.Evidence[0])
	}
	return nil
}

// acceptanceBatch checks an acceptance against g and builds the proposal that
// records it: one SIGNED gate_signoffs entry per requirement at the acceptance
// stage, with the person's words verbatim and the current pair hash as
// evidence. It refuses a person who is not a stakeholder, empty words, an
// unknown or REJECTED requirement, a pair that cannot be fingerprinted, and a
// shown pair hash that is no longer current.
func acceptanceBatch(g *ontology.Graph, ids []string, a acceptance) (proposal.ProposedGateSignoffBatch, error) {
	var batch proposal.ProposedGateSignoffBatch
	if strings.TrimSpace(a.Words) == "" {
		return batch, fmt.Errorf("--words is required: record what they wrote, verbatim")
	}
	if a.PairHash != "" && len(ids) != 1 {
		return batch, fmt.Errorf("--pair-hash names one pair; accept one requirement per call when passing it")
	}
	if _, ok := ontology.SignoffInstruments[a.Instrument]; !ok {
		return batch, fmt.Errorf("--instrument must be personal or DEL, got %q", a.Instrument)
	}
	if _, known := ontology.StakeholderIDs(g)[a.By]; !known {
		return batch, fmt.Errorf("--by %q is not a stakeholder of this domain (declared: %s) — declare the person who accepts first", a.By, strings.Join(sortedStakeholderIDs(g), ", "))
	}
	run := a.PipelineRun
	if run == "" {
		run = ontology.GateStageAcceptance + "-" + a.Date
	}
	for _, id := range ids {
		req, found := findRequirement(g, id)
		if !found {
			return batch, fmt.Errorf("requirement %q not found", id)
		}
		if req.Status == "REJECTED" {
			return batch, fmt.Errorf("%s is REJECTED; there is nothing to accept", id)
		}
		current, _, err := mirrorPair(g, req)
		if err != nil {
			return batch, fmt.Errorf("cannot fingerprint %s: %w", id, err)
		}
		if a.PairHash != "" && a.PairHash != current {
			return batch, fmt.Errorf("the pair of %s changed since it was shown (shown %s, current %s) — show the rule again before recording", id, a.PairHash, current)
		}
		evidence := []string{mirror.PairEvidencePrefix + current}
		if a.PairHash == "" {
			evidence = append(evidence, pairNotShownEvidence)
		}
		batch.Entries = append(batch.Entries, proposal.GateSignoffEntry{
			RequirementID: id,
			Stage:         ontology.GateStageAcceptance,
			State:         ontology.GateSignoffStateSigned,
			Evidence:      evidence,
			PipelineRun:   run,
			DecidedBy:     a.By,
			Date:          a.Date,
			Verbatim:      a.Words,
			Instrument:    a.Instrument,
		})
	}
	return batch, nil
}

func sortedStakeholderIDs(g *ontology.Graph) []string {
	ids := make([]string, 0, len(g.Stakeholders))
	for _, s := range g.Stakeholders {
		ids = append(ids, s.ID)
	}
	sort.Strings(ids)
	return ids
}
