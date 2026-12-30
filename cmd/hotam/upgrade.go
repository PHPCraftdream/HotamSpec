package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
	"github.com/PHPCraftdream/HotamSpec/internal/gate"
	ontologyvendor "github.com/PHPCraftdream/HotamSpec/internal/ontology/vendor"
	recordervendor "github.com/PHPCraftdream/HotamSpec/internal/recorder/vendor"
	"github.com/PHPCraftdream/HotamSpec/internal/writelock"
)

// cmdUpgrade implements `hotam upgrade [--domain <path>] [--today YYYY-MM-DD]`:
// the one-shot post-engine-upgrade refresh for a consumer domain. After the
// engine's canon advances, check_recorder_current / check_ontology_vendor_current
// (stale vendored copies), a stale engine-generated spec/registrydump/main.go,
// and check_domain_claude_md_current / stale docs/gen/* all fire at once;
// today the operator had to remember to run vendor-recorder, vendor-ontology,
// scaffold-registrydump and gen-spec manually. This command chains exactly
// those steps, SKIPPING (never failing) the ones the domain does not use:
//   - vendoring is skipped entirely when spec/go.mod is absent (the domain's
//     spec/ tree is not its own Go module — vendorRecorder/vendorOntology
//     would refuse) or when the vendored copy itself never existed (upgrade
//     refreshes an existing vendor setup, it does not introduce one);
//   - registrydump is refreshed ONLY when it exists AND carries the
//     engine's do-not-edit banner (registrydumpBanner): a file without the
//     banner is treated as hand-modified and left byte-identical, reported
//     in the summary instead of overwritten;
//   - docs + the project crystal are always regenerated via the same genSpec
//     call `hotam gen-spec` makes, with includeSpec=specRenderNeeded(domainDir)
//     — the same gate `hotam land` uses: SPEC.md is re-rendered exactly when
//     check_spec_md_current can fire (a committed SPEC.md exists, or the
//     manifest declares discipline:"full"), keeping the render cheap for
//     domains where the check is an honest no-op. Then all invariant
//     violations are printed exactly like
//     `hotam all-violations` (informational here: the exit code is 0 unless
//     a real error occurs).
//
// Idempotent: every upgrade-owned write goes through writeFileIfChanged, so
// a second run on an already-current domain rewrites nothing.
func cmdUpgrade(args []string) (finalErr error) {
	fs := newFlagSet("upgrade")
	domain := fs.String("domain", "", "domain directory (default: "+defaultDomainRel+")")
	todayFlag := fs.String("today", "", "date in YYYY-MM-DD format (default: system date) — threaded into the regenerated docs and crystal, same as gen-spec --today")
	if err := parseCommandFlags(fs, args, 0); err != nil {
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
	today := *todayFlag
	if today == "" {
		today = time.Now().Format("2006-01-02")
	}
	claudeMDPath := resolveClaudeMDPath(domainDir, "")

	session := gate.NewExecutionSession()
	defer func() { finalErr = errors.Join(finalErr, session.Close()) }()
	lines, err := runUpgradeSteps(session, domainDir, claudeMDPath, today)
	if err != nil {
		return err
	}
	fmt.Printf("hotam upgrade — %s\n", relPathForDisplay(domainDir))
	for _, l := range lines {
		fmt.Println(l)
	}

	// Print the final all-violations result the SAME way cmdAllViolations
	// does — but violations are informational output here, never an exit
	// code: the operator asked for a refresh, and the violation list tells
	// them what (if anything) still needs a manual step (e.g. the
	// hand-modified registrydump case above).
	violations, err := allViolationsIn(session, domainDir, today)
	if err != nil {
		return err
	}
	for _, v := range violations {
		fmt.Printf("[%s] %s: %s\n", v.Check, v.ID, v.Message)
	}
	if len(violations) > 0 {
		fmt.Fprintf(os.Stderr, "%d violation(s) found\n", len(violations))
		return printAdvisorySection(domainDir)
	}
	fmt.Println("0 violations — graph clean")
	return printAdvisorySection(domainDir)
}

// runUpgradeSteps performs the refresh and returns human-readable per-step
// summary lines ("refreshed: <path>", "skipped: <path> (<reason>)", ...) so
// tests can assert behavior without parsing stdout. Tests run in session, if the
// command has one.
func runUpgradeSteps(session *gate.ExecutionSession, domainDir, claudeMDPath, today string) (lines []string, err error) {
	specDir := filepath.Join(domainDir, "spec")
	_, specGoModErr := os.Stat(filepath.Join(specDir, "go.mod"))
	hasSpecModule := specGoModErr == nil

	// A failed step must not leave the earlier ones applied.
	snapshot, err := snapshotDomain(domainDir, claudeMDPath, snapshotTree{root: specDir, suffix: ".go"})
	if err != nil {
		return nil, fmt.Errorf("upgrade: %w", err)
	}
	defer func() {
		if err != nil {
			err = snapshot.undo(err)
		}
	}()

	// Recorder re-vendor: only when the domain already vendors it.
	recorderTarget := filepath.Join(specDir, "hotamspec", "hotamspec.go")
	switch {
	case !hasSpecModule:
		lines = append(lines, "skipped: spec/hotamspec (no spec/go.mod — domain has no authored spec/ Go module)")
	case !fileExists(recorderTarget):
		lines = append(lines, "skipped: spec/hotamspec (never vendored — run `hotam vendor-recorder` to introduce it)")
	case fileEquals(recorderTarget, []byte(recordervendor.Source())):
		lines = append(lines, "already current: spec/hotamspec/hotamspec.go")
	default:
		if _, err := vendorRecorder(domainDir); err != nil {
			return lines, fmt.Errorf("upgrade: re-vendor recorder: %w", err)
		}
		lines = append(lines, "refreshed: spec/hotamspec/hotamspec.go")
	}

	// Ontology mirror re-vendor: only when the domain already vendors it.
	ontologyReq := filepath.Join(specDir, "hotamontology", "requirement.go")
	switch {
	case !hasSpecModule:
		lines = append(lines, "skipped: spec/hotamontology (no spec/go.mod — domain has no authored spec/ Go module)")
	case !fileExists(ontologyReq):
		lines = append(lines, "skipped: spec/hotamontology (never vendored — run `hotam vendor-ontology` to introduce it)")
	case ontologyCurrent(specDir):
		lines = append(lines, "already current: spec/hotamontology/")
	default:
		if _, err := vendorOntology(domainDir); err != nil {
			return lines, fmt.Errorf("upgrade: re-vendor ontology: %w", err)
		}
		lines = append(lines, "refreshed: spec/hotamontology/")
	}

	// Registrydump refresh: only when it exists AND is engine-generated
	// (carries the do-not-edit banner). A banner-less file is hand-modified —
	// never overwritten, reported so the operator knows it will drift from
	// the current template.
	rdTarget := filepath.Join(specDir, "registrydump", "main.go")
	switch {
	case !hasSpecModule || !fileExists(rdTarget):
		lines = append(lines, "skipped: spec/registrydump/main.go (not present — nothing generated to refresh)")
	default:
		rd, err := fsio.ReadText(rdTarget)
		if err != nil {
			return lines, fmt.Errorf("upgrade: read %s: %w", rdTarget, err)
		}
		if !strings.HasPrefix(string(rd), registrydumpBanner) {
			lines = append(lines, "kept (hand-modified, no engine banner): spec/registrydump/main.go — NOT overwritten")
			break
		}
		modulePath, err := readGoModModulePath(filepath.Join(specDir, "go.mod"))
		if err != nil {
			return lines, fmt.Errorf("upgrade: registrydump refresh: %w", err)
		}
		expected := []byte(registrydumpSource(modulePath, declaresStakeholders(specDir)))
		changed, err := writeFileIfChanged(rdTarget, expected)
		if err != nil {
			return lines, fmt.Errorf("upgrade: registrydump refresh: %w", err)
		}
		if changed {
			lines = append(lines, "refreshed: spec/registrydump/main.go")
		} else {
			lines = append(lines, "already current: spec/registrydump/main.go")
		}
	}

	// Docs + crystal: the same genSpec call `hotam land` makes, with the same
	// defaults (profile resolved from the domain's manifest, crystal path via
	// resolveClaudeMDPath) and the same includeSpec gate — specRenderNeeded
	// re-renders SPEC.md exactly when check_spec_md_current can fire (a
	// committed SPEC.md exists or discipline is "full"); without it, one
	// upgrade pass leaves such a domain non-converged (stale SPEC.md, and a
	// crystal whose LIVE-STATE snapshot disagrees with the post-pass state).
	//
	// genSpec rewrites every projection it renders, so the count it returns is
	// the size of the projection, not the change. The summary reports what the
	// pass actually changed: the rendered files whose bytes differ from what
	// stood before it (a new file counts as changed).
	before := snapshotRendered(domainDir, claudeMDPath)
	written, removed, err := genSpecIn(session, domainDir, claudeMDPath, today, "", specRenderNeeded(domainDir))
	if err != nil {
		return lines, fmt.Errorf("upgrade: regenerate docs: %w", err)
	}
	changed := changedSince(before, written)
	lines = append(lines, fmt.Sprintf("regenerated: docs + crystal (%d of %d file(s) changed, %d stale removed)", changed, len(written), len(removed)))
	return lines, nil
}

// snapshotRendered reads the bytes of every file genSpec may rewrite: the
// domain tree and the files beside the crystal (CLAUDE.md and its siblings).
// Keys are absolute paths, so they match genSpec's results however the
// domain path was spelled.
func snapshotRendered(domainDir, claudeMDPath string) map[string][]byte {
	snap := map[string][]byte{}
	keep := func(path string) {
		abs, err := filepath.Abs(path)
		if err != nil {
			return
		}
		if b, err := os.ReadFile(abs); err == nil {
			snap[abs] = b
		}
	}
	_ = filepath.WalkDir(domainDir, func(path string, d os.DirEntry, err error) error {
		if err == nil && d.Type().IsRegular() {
			keep(path)
		}
		return nil
	})
	if claudeMDPath != "" {
		if entries, err := os.ReadDir(filepath.Dir(claudeMDPath)); err == nil {
			for _, e := range entries {
				if e.Type().IsRegular() {
					keep(filepath.Join(filepath.Dir(claudeMDPath), e.Name()))
				}
			}
		}
	}
	return snap
}

// changedSince counts the written files whose bytes differ from the snapshot
// taken before they were rendered; a file absent from the snapshot is new.
func changedSince(before map[string][]byte, written []string) int {
	n := 0
	for _, path := range written {
		abs, err := filepath.Abs(path)
		if err != nil {
			n++
			continue
		}
		now, err := os.ReadFile(abs)
		old, had := before[abs]
		if err != nil || !had || !fsio.TextEqual(old, now) {
			n++
		}
	}
	return n
}

// ontologyCurrent reports whether all three vendored ontology mirror files
// already byte-match the engine's canon — the idempotency check that lets a
// second upgrade run skip the vendorOntology write entirely.
func ontologyCurrent(specDir string) bool {
	pairs := [][2]string{
		{filepath.Join(specDir, "hotamontology", "requirement.go"), ontologyvendor.RequirementSource()},
		{filepath.Join(specDir, "hotamontology", "registry.go"), ontologyvendor.RegistrySource()},
		{filepath.Join(specDir, "hotamontology", "stakeholder.go"), ontologyvendor.StakeholderSource()},
	}
	for _, p := range pairs {
		if !fileEquals(p[0], []byte(p[1])) {
			return false
		}
	}
	return true
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func fileEquals(path string, want []byte) bool {
	got, err := os.ReadFile(path)
	return err == nil && fsio.TextEqual(got, want)
}

// writeFileIfChanged writes want to path only when the on-disk bytes differ,
// so an already-current domain's second upgrade run touches nothing (mtimes
// included). Returns whether a write happened.
func writeFileIfChanged(path string, want []byte) (bool, error) {
	if fileEquals(path, want) {
		return false, nil
	}
	return true, writeFileMkdir(path, want)
}
