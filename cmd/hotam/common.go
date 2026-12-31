package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
	"github.com/PHPCraftdream/HotamSpec/internal/loader"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
	"github.com/PHPCraftdream/HotamSpec/internal/paths"
)

func newFlagSet(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	return fs
}

type commandExit struct {
	code  int
	cause error
}

func (exit *commandExit) Error() string {
	if exit.cause != nil {
		return exit.cause.Error()
	}
	return fmt.Sprintf("command exited with status %d", exit.code)
}

func (exit *commandExit) Unwrap() error { return exit.cause }

// anyArgs lifts parseCommandFlags' positional-argument limit.
const anyArgs = -1

// parseCommandFlags parses args, then refuses more than maxArgs positionals
// and a malformed --today, before the command does any work.
func parseCommandFlags(fs *flag.FlagSet, args []string, maxArgs int) error {
	if err := fs.Parse(args); err != nil {
		code := 2
		if errors.Is(err, flag.ErrHelp) {
			code = 0
		}
		return &commandExit{code: code, cause: err}
	}
	if err := limitArgs(fs, maxArgs); err != nil {
		return err
	}
	return checkTodayFlag(fs)
}

func limitArgs(fs *flag.FlagSet, maxArgs int) error {
	if maxArgs == anyArgs || fs.NArg() <= maxArgs {
		return nil
	}
	msg := fmt.Sprintf("unexpected argument(s) %q: at most %d positional argument(s) allowed", fs.Args()[maxArgs:], maxArgs)
	// init-project's --domain is a name, not a path.
	if fs.Lookup("domain") != nil && fs.Name() != "init-project" {
		msg += "; to choose a domain pass --domain <path>"
	}
	return errors.New(msg)
}

// dateFlags are the flags that take a date, on whichever command has them.
var dateFlags = []string{"today", "created-at", "last-reviewed-at", "review-after"}

func checkTodayFlag(fs *flag.FlagSet) error {
	for _, name := range dateFlags {
		f := fs.Lookup(name)
		if f == nil || f.Value.String() == "" {
			continue
		}
		if _, err := time.Parse("2006-01-02", f.Value.String()); err != nil {
			return fmt.Errorf("--%s %q is not a calendar date in YYYY-MM-DD form", name, f.Value.String())
		}
	}
	return nil
}

// defaultDomainRel is the legacy relative path "domains/<name>" used in
// --domain flag-help strings across this package (gen-spec, status, req, …).
// It stays accurate as a help-text description because tier 4 (legacy default)
// still resolves to exactly this path for this repository's own self-hosting
// workflow and for any project with no recorded active-domain preference.
const defaultDomainRel = "domains/hotam-spec-self"

// defaultDomainName is the tier-4 (legacy) domain NAME used when neither the
// HOTAM_DOMAIN env var nor a marker-file active_domain preference yields a
// name. It is the domain-name component of defaultDomainRel above.
const defaultDomainName = "hotam-spec-self"

// resolveDomain resolves the target domain directory for a command, applying a
// 4-tier active-domain resolution order. The project root is resolved ONCE via
// paths.ProjectRootOrRaise(); the domain NAME is then picked by
// resolveActiveDomainName and joined as <root>/domains/<name>.
//
// Resolution tiers (highest priority first):
//
//  1. Explicit --domain <path> (domainFlag != ""): resolved verbatim via
//     filepath.Abs. No project-root resolution — byte-identical to
//     pre-active-domain behavior so every script/flag-based call is
//     unaffected. The sole exception is an advisory (never fatal) N5 hint on
//     stderr when domainFlag has no path separator AND the resolved path
//     does not exist — a likely sign the caller passed a domain NAME (as
//     `hotam use` accepts) where a PATH was expected; see the inline comment
//     at the hint's call site for the exact conditions.
//  2. HOTAM_DOMAIN env var: a domain NAME resolved as <root>/domains/<name>.
//     Emits one stderr notice ("resolved domain: <name> (via HOTAM_DOMAIN env)").
//  3. active_domain recorded in the .hotam-spec-project marker file
//     (paths.ReadActiveDomain). Emits one stderr notice
//     ("resolved domain: <name> (via .hotam-spec-project marker)").
//  4. Legacy default defaultDomainName ("hotam-spec-self"): SILENT, so this
//     repository's own everyday bare-command usage and any test relying on the
//     silent default see zero new output.
//
// Tiers 2 and 3 emit a single stderr line (never stdout) so an agent is never
// surprised by which domain a bare command silently targeted ("honesty over
// magic"), while the unsurprising tier-1 and tier-4 cases stay noise-free.
func resolveDomain(domainFlag string) (string, error) {
	dir, err := resolveDomainPath(domainFlag)
	if err == nil {
		warnUnknownManifestKeys(os.Stderr, dir)
	}
	return dir, err
}

var warnedManifests sync.Map

// warnUnknownManifestKeys names, once per domain, the manifest keys nothing reads.
func warnUnknownManifestKeys(w io.Writer, domainDir string) {
	keys := loader.UnknownManifestKeys(domainDir)
	if _, warned := warnedManifests.LoadOrStore(domainDir, true); len(keys) == 0 || warned {
		return
	}
	fmt.Fprintf(w, "warning: %s: unknown manifest key(s) ignored: %s\n", filepath.Join(domainDir, "manifest.json"), strings.Join(keys, ", "))
}

func resolveDomainPath(domainFlag string) (string, error) {
	if domainFlag != "" {
		abs, err := filepath.Abs(domainFlag)
		if err != nil {
			return "", fmt.Errorf("resolve --domain %q: %w", domainFlag, err)
		}
		// N5 advisory hint (never fatal, never blocks): a bare NAME with no
		// path separator that does not exist on disk is almost certainly a
		// user passing an active-domain NAME (the kind `hotam use` accepts)
		// where this flag expects a PATH — e.g. --domain hotam-spec-self
		// instead of --domain domains/hotam-spec-self. Without this, the
		// resulting error surfaces later as a confusing "no such file"
		// buried inside a graph-load path. A single-segment name that DOES
		// exist (a legitimately named directory checked out at CWD) must
		// NOT get a spurious hint, so this only fires when both conditions
		// hold.
		if !strings.ContainsAny(domainFlag, "/\\") {
			if _, statErr := os.Stat(abs); statErr != nil {
				fmt.Fprintf(os.Stderr, "hint: --domain %q looks like a domain NAME, not a path, and no such directory exists here — did you mean %q?\n", domainFlag, "domains/"+domainFlag)
			}
		}
		return abs, nil
	}
	root, err := paths.ProjectRootOrRaise()
	if err != nil {
		return "", err
	}
	name, source := resolveActiveDomainName(root)
	if source != "" {
		fmt.Fprintf(os.Stderr, "resolved domain: %s (via %s)\n", name, source)
	}
	return filepath.Join(root, "domains", name), nil
}

// resolveActiveDomainName picks the active domain NAME for a resolved project
// root, returning the name and a human-readable source describing where it came
// from. A non-empty source means a genuinely new magic-resolution path (tiers 2
// or 3) fired and should be reported on stderr; source == "" means the silent
// tier-4 legacy default applies and must produce no notice.
//
// Priority order:
//
//  1. HOTAM_DOMAIN env var (paths.EnvActiveDomain), trimmed of whitespace —
//     source "HOTAM_DOMAIN env".
//  2. active_domain in the <root>/.hotam-spec-project marker — source
//     ".hotam-spec-project marker".
//  3. Legacy default defaultDomainName — source "" (silent).
func resolveActiveDomainName(root string) (name, source string) {
	if env := strings.TrimSpace(os.Getenv(paths.EnvActiveDomain)); env != "" {
		return env, "HOTAM_DOMAIN env"
	}
	markerPath := filepath.Join(root, paths.MarkerFilename)
	if n, ok := paths.ReadActiveDomain(markerPath); ok {
		return n, ".hotam-spec-project marker"
	}
	return defaultDomainName, ""
}

func graphPathForDomain(domainDir string) string {
	return filepath.Join(domainDir, "graph.json")
}

// closeSession ends the session of a command that came to err. Temporary files that
// cannot be removed are no failure of what the command did: reported as one, a
// change that landed would be tried again.
func closeSession(err error, session interface{ Close() error }) error {
	closeErr := session.Close()
	if err != nil {
		return errors.Join(err, closeErr)
	}
	if closeErr != nil {
		fmt.Fprintf(os.Stderr, "warning: the command is done, but its temporary files could not be removed: %v\n", closeErr)
	}
	return nil
}

func loadDomainGraph(domainDir string) (*ontology.Graph, error) {
	gp := graphPathForDomain(domainDir)
	g, err := loader.LoadGraph(gp)
	if err != nil {
		return nil, err
	}
	return g, nil
}

// writeFileMkdir and writeFilesParallel used to live here as unexported
// functions. Task #336 (R4F-race-ratchet — fourth external review's final
// synthesis §4.5) extracted them into internal/fsio: writeFilesParallel was
// real in-process goroutine concurrency (one goroutine per file, sync.
// WaitGroup) sitting in cmd/hotam, which CI's test-race job deliberately
// excludes wholesale (task #327 — cmd/hotam's e2e tests spawn a compiled
// subprocess `-race` on the parent process can't instrument, so running
// -race over the whole package buys little for a lot of wall-clock). That
// blanket exclusion silently swallowed this one function that DID benefit
// from -race. Extracting it into its own package lets internal/fsio join
// the -race scope (see .github/workflows/ci.yml's test-race job and
// TestRaceRatchet_GoroutinePackagesCoveredByCI in internal/selfcheck) while
// the rest of cmd/hotam's e2e-heavy tests stay out of it as intended.
func writeFileMkdir(path string, data []byte) error {
	return fsio.WriteFileMkdir(path, data)
}

func writeFilesParallel(paths []string, contents [][]byte) error {
	return fsio.WriteFilesParallel(paths, contents)
}

func domainNameFromDir(domainDir string) string {
	return filepath.Base(domainDir)
}

func relPathForDisplay(path string) string {
	cwd, err := os.Getwd()
	if err != nil {
		return path
	}
	rel, err := filepath.Rel(cwd, path)
	if err != nil {
		return path
	}
	return rel
}
