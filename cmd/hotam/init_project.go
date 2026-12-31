package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/PHPCraftdream/HotamSpec/internal/docbundle"
	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/paths"
	"github.com/PHPCraftdream/HotamSpec/internal/writelock"
)

// defaultInitProjectDomain is the domain name `hotam init-project` scaffolds
// under <dir>/domains/ when --domain is omitted. It is deliberately a neutral,
// multi-domain-friendly name rather than the dir's basename (which would
// duplicate the project name: ./acme/domains/acme) or the framework's own
// self-modeling domain name "hotam-spec-self" (which would be confusing for an
// external business project). init-project records this name as the project's
// active-domain preference in the marker file, so a bare `hotam <command>`
// (no --domain) run from inside the project resolves to domains/<name> via
// resolveDomain's tier-3 marker resolution (cmd/hotam/common.go).
const defaultInitProjectDomain = "main"

// cmdInitProject implements `hotam init-project <dir> [--domain <name>]
// [--today YYYY-MM-DD] [--owner <id>]` — the single onboarding command that bootstraps an
// EXTERNAL business project's full Hotam-Spec layout in one call. Where
// `hotam init <dir>` scaffolds only one bare domain, init-project additionally
// creates the project-root marker (<dir>/.hotam-spec-project) and renders the
// root crystal (CLAUDE.md/AGENTS.md/GEMINI.md) plus every docs/gen/* view, so a
// brand-new adopter lands on a fully working project the instant the command
// returns — "we say HOW, the business builds WHAT using our HOW".
//
// BORN FULLY OBLIGATED (task W6.2):
// the scaffolded base domain is immediately (a) "parent": null in its
// manifest.json (it is the root of the new external project, within the
// framework's own hierarchy — see W6.1's manifest.parent mechanism), (b)
// the "atoms" profile in its manifest.json (expanding, at load, to
// discipline:"full" + requirements_authority:"code" +
// self_executing_atoms:true), UNCONDITIONALLY — not an opt-in
// flag the way --require-provenance is, because a brand-new project has no
// prior soft-discipline history to migrate FROM ("у новых проектов нет
// миграционного окна, обязанность действует с рождения" — no migration
// window, the obligation acts from birth), and (c) equipped with a real
// spec/go.mod + the vendored hotamspec scenario recorder
// (spec/hotamspec/hotamspec.go), so the discipline it is born under is
// immediately actionable, not just declared. Task #364 retired initDomain's
// auto-seeded Requirement (previously R-domain-exists, which used to satisfy
// check_settled_requires_scenario under discipline:full via the
// INHERENTLY_PROSE exemption) — initDomain now writes a genuinely EMPTY
// graph (0 Requirements), which check_settled_requires_scenario (like every
// other per-Requirement invariant) trivially satisfies by iterating zero
// elements, so the freshly-scaffolded domain still passes a REAL
// `hotam all-violations` run with ZERO manual follow-up, proving the "no
// migration window" promise holds from the very first command — now with an
// even simpler proof (nothing to exempt) than the old seed's exemption path.
//
// It is a pure composition of the two existing primitives — initDomain (the
// per-domain scaffold) and genSpec (the doc/crystal generator) — plus a
// marker-file write and the vendored-recorder scaffold (vendorRecorder,
// cmd/hotam/vendor_recorder.go). It does not reimplement any of them: a
// future change to domain scaffolding, doc generation, or recorder vendoring
// flows through init-project for free.
func cmdInitProject(args []string) error {
	fs := newFlagSet("init-project")
	domainName := fs.String("domain", "", "name of the base domain to scaffold under <dir>/domains/ (default: "+defaultInitProjectDomain+")")
	todayFlag := fs.String("today", "", "date in YYYY-MM-DD format (default: system date) — embedded in freshness/status lines of the generated docs and root crystal; pin this for reproducible/byte-identical regeneration")
	requireProvenance := fs.Bool("require-provenance", false, "require source_refs/last_reviewed_at/review_after on every SETTLED requirement that lands as a JSON proposal; requirements written by sync-domain, the way of the default discipline, are not checked (writes require_provenance: true into its manifest.json; see internal/loader.ResolveRequireProvenance)")
	discipline := fs.String("discipline", "full", "discipline mode for the scaffolded base domain: \"full\" (default — BORN FULLY OBLIGATED: vendors the hotamspec scenario recorder + spec/go.mod, requires every SETTLED requirement to carry a scenario-narrated verified_by test) or \"\" (off — no discipline field, no spec/ scaffolding; implemented_by/verified_by with a plain go test is enough, matching a bare `hotam init` domain; to turn it on later, see the steps this command prints)")
	owner := fs.String("owner", "owner", "id of the seed requirement owner scaffolded into spec/stakeholders.go and named in the manifest's atom_defaults (requirements_authority \"code\" projects requirements under this owner; pick the real person/team id here so the first sync-domain passes check_no_dangling_requirement_owner with no manual follow-up)")
	if err := parseCommandFlags(fs, args, 1); err != nil {
		return err
	}

	if fs.NArg() < 1 {
		return fmt.Errorf("usage: hotam init-project <dir> [--domain <name>] [--today YYYY-MM-DD] [--owner <id>] [--require-provenance] [--discipline full|\"\"]")
	}
	rawDir := fs.Arg(0)

	switch *discipline {
	case "full", "":
		// valid.
	default:
		return fmt.Errorf("--discipline must be %q or empty (off), got %q", "full", *discipline)
	}

	dir, err := filepath.Abs(rawDir)
	if err != nil {
		return fmt.Errorf("resolve <dir> %q: %w", rawDir, err)
	}

	domainNameResolved := *domainName
	if domainNameResolved == "" {
		domainNameResolved = defaultInitProjectDomain
	}

	today := *todayFlag
	if today == "" {
		today = time.Now().Format("2006-01-02")
	}
	release, err := writelock.Acquire(dir)
	if err != nil {
		return err
	}
	defer release()

	written, err := initProject(dir, domainNameResolved, today, *requireProvenance, *discipline == "full", *owner)
	if err != nil {
		return err
	}
	for _, p := range written {
		fmt.Println(relPathForDisplay(p))
	}

	domainRel := filepath.Join("domains", domainNameResolved)
	fmt.Printf("initialized project at %s (base domain %q under %s)\n", relPathForDisplay(dir), domainNameResolved, domainRel)
	fmt.Println("next steps:")
	fmt.Printf("  cd %s\n", rawDir)
	fmt.Printf("  # founding order (R-domain-founded-in-wave-order): %s/README.md \"Founding order\".\n", domainRel)
	if *discipline == "full" {
		fmt.Printf("  # requirements come from documented methods and executed values: write the\n")
		fmt.Printf("  # method in %s/spec/model/ with its hotamspec.Fact test;\n", domainRel)
		fmt.Printf("  # %s/spec/requirements.go keeps only REJECTED entries, overrides and prose rules.\n", domainRel)
		fmt.Printf("  # Then project it (dry-run first; show the diff to the owner):\n")
		fmt.Printf("  hotam sync-domain --domain %s --today %s\n", domainRel, today)
		fmt.Printf("  hotam sync-domain --domain %s --today %s --confirm-hash <hex>\n", domainRel, today)
		fmt.Printf("  hotam gen-spec --domain %s --spec\n", domainRel)
		if *requireProvenance {
			fmt.Printf("  # --require-provenance is asked of JSON proposals only: sync-domain does not check it.\n")
		}
		fmt.Printf("  # conflicts/assumptions/other nodes: a Proposed* JSON (see PROPOSAL-REFERENCE.md), then:\n")
	} else {
		fmt.Printf("  # to turn discipline \"full\" on later: make %s/spec a Go module (in that\n", domainRel)
		fmt.Printf("  # directory, new or not: go mod init %s-spec),\n", domainNameResolved)
		fmt.Printf("  # run `hotam vendor-recorder --domain %s`, add \"discipline\": \"full\" to its\n", domainRel)
		fmt.Printf("  # manifest.json, then `hotam gen-spec --domain %s --spec`.\n", domainRel)
		fmt.Printf("  # draft a ProposedRequirement JSON (see PROPOSAL-REFERENCE.md), then:\n")
	}
	fmt.Printf("  hotam land <proposal.json> --domain %s --today %s\n", domainRel, today)
	fmt.Printf("  hotam what-now --domain %s\n", domainRel)
	fmt.Printf("  hotam all-violations --domain %s\n", domainRel)
	// The marker now records the active domain (paths.WriteActiveDomain at
	// scaffold time), so a bare `hotam <command>` with no --domain resolves to
	// domains/<name> from inside the project (resolveDomain tier-3 marker
	// resolution). --domain <path> remains available for scripts/explicitness.
	fmt.Printf("  # the marker records the active domain, so a bare `hotam <command>` (no --domain)\n")
	fmt.Printf("  # works from inside %s; --domain %s remains available for scripts/explicitness.\n", rawDir, domainRel)
	return nil
}

// emptyRequirementsGoTemplate is the spec/requirements.go a code-authority
// project is born with: an empty registry in the spec root package. %s is the
// spec module path (documentation only; the import is module-relative).
const emptyRequirementsGoTemplate = `// Requirements of this domain, authored as code (manifest
// requirements_authority: "code"). Under the atoms profile the documented methods
// in model/ and their hotamspec.Fact/Holds tests are the requirements; this file
// holds only REJECTED entries, overrides and rules no test can run (prose).
// Project both with ` + "`hotam sync-domain`" + `.
// Module: %s.
package spec

import hotamontology "%[1]s/hotamontology"

var Requirements = hotamontology.New[hotamontology.Requirement]()
`

// emptyStakeholdersGoTemplate is the spec/stakeholders.go a code-authority
// project is born with: the seed requirement owner every code-discovered
// requirement is attributed to via manifest atom_defaults. Writing it BEFORE
// scaffoldRegistrydump runs makes declaresStakeholders pick the envelope
// registrydump template on the very first scaffold, so the first sync-domain
// never blocks on check_no_dangling_requirement_owner. %[1]s is the spec
// module path (documentation only; the import is module-relative), %[2]s the
// owner id, %[3]s the domain name.
const emptyStakeholdersGoTemplate = `// Seed stakeholder of this domain: the default requirement owner
// referenced by manifest atom_defaults (requirements_authority "code").
package spec

import hotamontology "%[1]s/hotamontology"

var Stakeholders = hotamontology.New[hotamontology.Stakeholder]()

var _ = Stakeholders.MustRegister(%[2]q, hotamontology.Stakeholder{ID: %[2]q, Name: %[2]q, Domain: %[3]q})
`

// domainNamePattern: the name is a directory, a Go module and part of its imports.
var domainNamePattern = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9._-]*[A-Za-z0-9])?$`)

func checkProjectNames(domainName, owner string) error {
	if !domainNamePattern.MatchString(domainName) {
		return fmt.Errorf("--domain %q must be one directory name of letters, digits, '-', '_' and '.', as it also names a Go module", domainName)
	}
	if strings.TrimSpace(owner) != owner || owner == "" || strings.ContainsFunc(owner, unicode.IsControl) {
		return fmt.Errorf("--owner %q must be an id without spaces around it or control characters", owner)
	}
	return nil
}

// refuseExistingScaffold fails, before any write, if a file init-project would overwrite exists.
func refuseExistingScaffold(dir, domainName string, requireProvenance, disciplineFull bool) error {
	var existing []string
	for _, path := range scaffoldTargets(filepath.Join(dir, "domains", domainName), requireProvenance, disciplineFull) {
		if _, err := os.Lstat(path); err == nil {
			existing = append(existing, path)
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("stat %s: %w", path, err)
		}
	}
	// SPEC.md is rendered too, but a generated one is safe to replace.
	if spec := filepath.Join(dir, "domains", domainName, "docs", "gen", "SPEC.md"); disciplineFull && isAuthoredFile(spec) {
		existing = append(existing, spec)
	}
	if len(existing) > 0 {
		return fmt.Errorf("refusing to init-project: these files already exist and would be overwritten; nothing was written. Remove or rename them:\n  %s", strings.Join(existing, "\n  "))
	}
	return nil
}

// scaffoldTargets lists the domain files init-project writes over. README.md is
// kept when present, and so is manifest.json unless a flag makes us rewrite it.
func scaffoldTargets(domainDir string, requireProvenance, disciplineFull bool) []string {
	graphPath := graphPathForDomain(domainDir)
	targets := []string{graphPath, loader.LockPath(graphPath)}
	if disciplineFull || requireProvenance {
		targets = append(targets, filepath.Join(domainDir, "manifest.json"))
	}
	if disciplineFull {
		for _, relative := range []string{
			"go.mod",
			"requirements.go",
			"stakeholders.go",
			"hotamspec/hotamspec.go",
			"hotamontology/requirement.go",
			"hotamontology/registry.go",
			"hotamontology/stakeholder.go",
			"registrydump/main.go",
		} {
			targets = append(targets, filepath.Join(domainDir, "spec", filepath.FromSlash(relative)))
		}
	}
	return targets
}

// rootCrystals are the crystal files init-project may write at the root.
func rootCrystals(dir string) []string {
	files := docbundle.CrystalCandidates(dir)
	for _, name := range []string{"CLAUDE.md", "AGENTS.md", "GEMINI.md"} {
		files = append(files, filepath.Join(dir, name))
	}
	return files
}

// initProject performs the full project bootstrap and returns every path it
// wrote, in write order, so cmdInitProject and the init-project tests can both
// assert on exactly what landed on disk (mirroring initDomain's return-list-of-
// written-paths convention). It refuses to overwrite an existing project:
//   - <dir>/.hotam-spec-project already exists → a project was already
//     bootstrapped here (re-running init-project would clobber its crystal).
//   - <dir>/CLAUDE.md, AGENTS.md or GEMINI.md is hand-written.
//   - a scaffold file it would overwrite already exists.
//
// Both checks mirror initDomain's own "refusing to init: %s already exists"
// discipline for graph.json — same spirit (never silently destroy existing
// work), new guard points appropriate to a project-root scaffold.
func initProject(dir, domainName, today string, requireProvenance bool, disciplineFull bool, owner string) (written []string, retErr error) {
	if err := checkProjectNames(domainName, owner); err != nil {
		return nil, err
	}
	// (1) Refuse to overwrite an existing project. Check both guard points
	// BEFORE writing anything, so a refusal leaves the target untouched.
	markerPath := filepath.Join(dir, paths.MarkerFilename)
	if _, err := os.Stat(markerPath); err == nil {
		return nil, fmt.Errorf("refusing to init-project: %s already exists (project already bootstrapped at %s)", markerPath, dir)
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("stat %s: %w", markerPath, err)
	}
	claudeMDPath := filepath.Join(dir, "CLAUDE.md")
	if err := refuseAuthoredFiles("init-project", crystalGroup(claudeMDPath)); err != nil {
		return nil, err
	}
	if err := refuseExistingScaffold(dir, domainName, requireProvenance, disciplineFull); err != nil {
		return nil, err
	}

	// (2) Scaffold the base domain at <dir>/domains/<name> via the EXISTING
	// initDomain — do not reimplement domain scaffolding. Any failure from
	// here on removes what was written, so the command can simply be re-run.
	domainDir := filepath.Join(dir, "domains", domainName)
	snapshot, err := snapshotFiles(
		append([]string{markerPath, filepath.Join(dir, ".gitattributes")}, rootCrystals(dir)...),
		snapshotTree{root: domainDir}, snapshotTree{root: filepath.Join(dir, "framework"), suffix: ".md"})
	if err != nil {
		return nil, fmt.Errorf("init-project: %w", err)
	}
	defer snapshot.release()
	defer func() {
		if retErr != nil {
			retErr = snapshot.undo(retErr)
			written = nil
		}
	}()
	written, err = initDomain(domainDir, domainName, today)
	if err != nil {
		return nil, err
	}

	// (2b) initDomain already writes "parent": null into the manifest (D6 —
	// this base domain has no parent WITHIN the framework's own hierarchy,
	// it IS the root of the new external project). When disciplineFull is
	// true (the default — the scenario-spec design, task W6.2:
	// "init-project создаёт под-проект СРАЗУ с discipline: full ... у новых
	// проектов нет миграционного окна, обязанность действует с рождения"),
	// the composed write names the "atoms" profile instead of the scattered
	// equivalent flags: at load, internal/loader expands it to
	// discipline:"full" + requirements_authority:"code" +
	// self_executing_atoms:true + gen_profile:"consumer" — exactly the
	// born-obligated, Fact/Holds-enabled default a new project needs.
	// `--discipline ""` (disciplineFull
	// false) is an explicit escape hatch, added after dogfooding a
	// business domain (life, task-adjacent to #340-352) that wanted NO
	// framework code sitting in it before any real content existed — the
	// domain is still fully usable via implemented_by/verified_by + a plain
	// go test, it just doesn't force scenario-narrated tests; `hotam
	// vendor-recorder` can flip discipline:full on later if ever wanted.
	// --require-provenance composes independently of --discipline, in the
	// SAME write, never a second blind overwrite (R12-b; see cmdInit's own
	// composition comment for the landmine this avoids when combining
	// flags). When NEITHER disciplineFull nor requireProvenance is set,
	// initDomain's own manifest write already stands as the final one —
	// skipping this block here matches bare `hotam init`'s output exactly.
	manifestPath := filepath.Join(domainDir, "manifest.json")
	if disciplineFull || requireProvenance {
		manifest := "{\"self_hosting\": false, \"parent\": null"
		if !disciplineFull {
			manifest += ", \"gen_profile\": \"consumer\"" // the atoms profile brings its own
		} else {
			manifest += ", \"profile\": \"atoms\""
			// atom_defaults names the code-discovered requirements' default
			// owner/lifecycle — without it the first sync-domain blocks on
			// check_no_dangling_requirement_owner until the user hand-writes it.
			ownerJSON, err := json.Marshal(owner)
			if err != nil {
				return written, err
			}
			manifest += fmt.Sprintf(", \"atom_defaults\": {\"owner\": %s, \"status\": \"SETTLED\", \"why\": %q, \"created_at\": %q, \"settled_at\": %q}", ownerJSON, "Confirmed by the owner.", today, today)
		}
		if requireProvenance {
			manifest += ", \"require_provenance\": true"
		}
		manifest += "}\n"
		if err := writeFileMkdir(manifestPath, []byte(manifest)); err != nil {
			return written, fmt.Errorf("write %s: %w", manifestPath, err)
		}
	}

	// (2c) Scaffold the vendored hotamspec scenario recorder from birth —
	// the second half of "born fully obligated"
	// (task W6.2): a domain born discipline:"full" needs a
	// real spec/ Go module and a vendored recorder available immediately,
	// not after a manual follow-up step. Two sub-steps, in order:
	//
	//   (i) write <domainDir>/spec/go.mod — a fresh, minimal Go module.
	//       Module-naming convention (module <domain-name>-spec, go 1.25)
	//       mirrors the established shape already used by every consumer
	//       domain in the sibling consumer repo (domains/acme/spec/go.mod,
	//       domains/globex/spec/go.mod), for consistency across the whole
	//       framework's consumer domains.
	//   (ii) call the EXISTING vendorRecorder(domainDir) (cmd/hotam/
	//        vendor_recorder.go) — do NOT reimplement the vendoring logic,
	//        it already copies the canonical recorder source (internal/
	//        recorder/canon/hotamspec.go), banner-stamped do-not-edit, into
	//        spec/hotamspec/hotamspec.go. It REQUIRES spec/go.mod to exist
	//        first (see its own doc comment), hence (i) before (ii).
	//
	// Both skipped entirely when disciplineFull is false — an opted-out
	// domain gets no spec/ tree at all from init-project, matching bare
	// `hotam init`; the domain's own future spec/model, spec/application,
	// spec/tests are then authored by hand with no engine scaffolding
	// pre-existing to explain away.
	if disciplineFull {
		specGoModPath := filepath.Join(domainDir, "spec", "go.mod")
		specGoMod := fmt.Sprintf("module %s-spec\n\ngo 1.25\n", domainName)
		if err := writeFileMkdir(specGoModPath, []byte(specGoMod)); err != nil {
			return written, fmt.Errorf("write %s: %w", specGoModPath, err)
		}
		written = append(written, specGoModPath)

		recorderPath, err := vendorRecorder(domainDir)
		if err != nil {
			return written, fmt.Errorf("vendor recorder into %s: %w", domainDir, err)
		}
		written = append(written, recorderPath)

		// (ii-b) The atoms profile turns self_executing_atoms on from birth,
		// and the atom checks scan <domainDir>/spec/model — create the (for
		// now empty) directory so a freshly-scaffolded domain stays
		// all-violations-clean before any model is authored.
		if err := fsio.MkdirAll(filepath.Join(domainDir, "spec", "model")); err != nil {
			return written, fmt.Errorf("create spec/model: %w", err)
		}

		// (iii) Requirements-in-code from birth: vendored ontology mirror,
		// the registrydump bridge, and an empty spec/requirements.go (the
		// registry `hotam sync-domain` projects onto graph.json).
		ontologyPaths, err := vendorOntology(domainDir)
		if err != nil {
			return written, fmt.Errorf("vendor ontology into %s: %w", domainDir, err)
		}
		written = append(written, ontologyPaths...)

		// (iii-b) Seed the requirement owner BEFORE scaffoldRegistrydump: the
		// registrydump scaffold scans spec/ via declaresStakeholders, so a
		// Stakeholders registry present at that point makes the FIRST
		// scaffolded main.go already print the {"requirements":[...],
		// "stakeholders":[...]} envelope sync-domain reads — no manual
		// vendor-ontology/scaffold-registrydump re-run needed. Together with
		// the manifest atom_defaults written in (2b), the first sync-domain
		// passes check_no_dangling_requirement_owner with zero manual steps.
		stakeholdersPath := filepath.Join(domainDir, "spec", "stakeholders.go")
		stakeholdersSrc := fmt.Sprintf(emptyStakeholdersGoTemplate, domainName+"-spec", owner, domainName)
		if err := writeFileMkdir(stakeholdersPath, []byte(stakeholdersSrc)); err != nil {
			return written, fmt.Errorf("write %s: %w", stakeholdersPath, err)
		}
		written = append(written, stakeholdersPath)

		dumpPath, err := scaffoldRegistrydump(domainDir)
		if err != nil {
			return written, fmt.Errorf("scaffold registrydump into %s: %w", domainDir, err)
		}
		written = append(written, dumpPath)

		requirementsPath := filepath.Join(domainDir, "spec", "requirements.go")
		requirementsSrc := fmt.Sprintf(emptyRequirementsGoTemplate, domainName+"-spec")
		if err := writeFileMkdir(requirementsPath, []byte(requirementsSrc)); err != nil {
			return written, fmt.Errorf("write %s: %w", requirementsPath, err)
		}
		written = append(written, requirementsPath)
	}

	// (3) Write the project-root marker, recording the scaffolded domain as the
	// active-domain preference. paths.WriteActiveDomain writes
	// {"active_domain": "<name>"} as 2-space-indented JSON with a trailing
	// newline. internal/paths R4 resolution (searchMarkerFileUpward) only ever
	// checks file EXISTENCE via os.Stat — it never parses content — so this
	// JSON payload is purely additive and does not change project-root
	// detection. It lets a bare `hotam <command>` resolve to domains/<name>
	// from inside the project (resolveDomain tier 3).
	if err := paths.WriteActiveDomain(markerPath, domainName); err != nil {
		return written, fmt.Errorf("write %s: %w", markerPath, err)
	}
	written = append(written, markerPath)

	attributes, err := ensureGitattributes(dir)
	if err != nil {
		return written, err
	}
	if attributes != "" {
		written = append(written, attributes)
	}

	// (4) Generate the root crystal + all domain docs via the EXISTING genSpec.
	// claudeMDPath points at <dir>/CLAUDE.md so the crystal (CLAUDE.md +
	// AGENTS.md + GEMINI.md) lands at the project root and docs/gen/* lands
	// under <dir>/domains/<name>/docs/gen/. repoRootForDomain (gen_spec.go)
	// derives the repo root from the domains/<name> layout, so the DOMAIN-MAP
	// block lists the scaffolded domain correctly with no extra plumbing.
	//
	// includeSpec=disciplineFull (task W7.2, @fx finding F3 fix, later made
	// conditional alongside the --discipline flag above): a discipline:full
	// domain must render SPEC.md from birth, or check_spec_md_current fires a
	// violation for a discipline:full domain with no docs/gen/SPEC.md on disk
	// -- init-project must render it immediately, or the freshly-scaffolded
	// domain would fail its own first `all-violations` run and violate D6's
	// "no migration window" promise (the exact contract task #273/W6.2 exists
	// to prove). A brand-new domain has zero verified_by entries at this
	// point (task #364: initDomain now scaffolds a genuinely empty graph, 0
	// Requirements at all), so this BuildSpec pass is a fast, empty render --
	// no real `go test` recording work exists to do yet. A disciplineFull=false domain skips SPEC.md entirely
	// (check_spec_md_current is an honest no-op for it), matching bare
	// `hotam init`.
	genWritten, _, err := genSpec(domainDir, claudeMDPath, today, "", disciplineFull)
	if err != nil {
		return written, err
	}
	written = append(written, genWritten...)

	return written, nil
}
