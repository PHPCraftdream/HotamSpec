package gate

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"sync/atomic"

	"github.com/PHPCraftdream/HotamSpec/internal/docbundle"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

// inputWalks counts fingerprints taken, so a test can see that the steps of
// one request share the request's fingerprint.
var inputWalks atomic.Int64

// InputWalkCount counts the fingerprints taken by this process.
func InputWalkCount() int64 { return inputWalks.Load() }

// hashPackageInputs fingerprints actual contents, never publication dates,
// mtimes or file sizes. Streaming bounds memory even for large input fixtures;
// there is no process-lifetime copy of the source tree to become stale. Each
// file's content digest is reused while the kernel's write metadata for it is
// unchanged (fileDigest); the fingerprint is the same as reading every file.
func hashPackageInputs(moduleRoot, pkgDir string) (string, error) {
	_ = pkgDir
	inputWalks.Add(1)
	inputs, err := moduleInputPaths(moduleRoot)
	if err != nil {
		return "", err
	}
	h := sha256.New()
	for _, relative := range inputs {
		sum, err := fileDigest(filepath.Join(moduleRoot, filepath.FromSlash(relative)))
		if err != nil {
			return "", err
		}
		h.Write([]byte(relative + "\x00"))
		h.Write(sum)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

var buildOutputExtensions = map[string]bool{
	".exe":   true,
	".dll":   true,
	".so":    true,
	".dylib": true,
	".test":  true,
}

func isBuildOutputExtension(name string) bool {
	return buildOutputExtensions[strings.ToLower(filepath.Ext(name))]
}

// isWholeInput: everything below testdata is a test's data, whatever it is
// called, and the go command builds what the vendor directory at the module root
// holds. A package of the module named vendor is an ordinary directory.
func isWholeInput(relative string) bool {
	return relative == "vendor" || strings.HasPrefix(relative, "vendor/") || slices.Contains(strings.Split(relative, "/"), "testdata")
}

// isPublishedSegment: a file the engine publishes under a docs/ or
// framework/ directory it owns.
func isPublishedSegment(relative string) bool {
	segments := strings.Split(relative, "/")
	for index, segment := range segments {
		if segment != "docs" && segment != "framework" {
			continue
		}
		suffix := strings.Join(segments[index:], "/")
		// Human notes on findings, written by `hotam findings review`.
		if suffix == "docs/reviews/finding-reviews.json" {
			return true
		}
		if segment == "docs" && docbundle.OwnedDomainPath(suffix) {
			return true
		}
		if segment == "framework" && docbundle.OwnedProjectPath(suffix) {
			return true
		}
	}
	return false
}

func isCrystalName(name string) bool {
	return name == "CLAUDE.md" || name == "AGENTS.md" || name == "GEMINI.md" || docbundle.OwnedCrystalPath(name)
}

// A domain can live beneath another Go module while its executable spec owns a
// nested module. Fingerprint the actual declared owners, never the enclosing
// checkout merely because walking up from DomainDir happens to find its go.mod.
func hashExecutionInputs(graph *ontology.Graph, inputsOf func(root string) (string, error)) (string, error) {
	root := SpecRootForGraph(graph)
	owners := make(map[string]bool)
	asked := make(map[string]bool) // many references share a directory
	addOwner := func(directory string) {
		if asked[directory] {
			return
		}
		asked[directory] = true
		if module, ok := ModuleRoot(directory); ok {
			owners[filepath.Clean(module)] = true
		}
	}
	specModule := filepath.Join(root, "spec")
	if len(graph.SelfExecutingAtomPackages) == 0 {
		if _, err := os.Stat(filepath.Join(specModule, "go.mod")); err == nil {
			owners[specModule] = true
		} else if !os.IsNotExist(err) {
			return "", err
		}
	}
	if len(owners) == 0 {
		addOwner(root)
	}
	for _, requirement := range graph.Requirements {
		if requirement.Status == ontology.StatusREJECTED {
			continue
		}
		for _, references := range [][]string{specTestReferences(requirement), requirement.ImplementedBy} {
			for _, reference := range references {
				if file, _, ok := ParseFileColonSymbol(strings.TrimSpace(reference)); ok {
					addOwner(filepath.Dir(filepath.Join(root, filepath.FromSlash(file))))
				}
			}
		}
	}
	if len(owners) == 0 {
		owners[root] = true
	}
	ordered := make([]string, 0, len(owners))
	for owner := range owners {
		ordered = append(ordered, owner)
	}
	sort.Strings(ordered)
	digest := sha256.New()
	for _, owner := range ordered {
		hash, err := inputsOf(owner)
		if err != nil {
			return "", err
		}
		digest.Write([]byte(checkoutRelativeOwner(root, owner) + "\x00" + hash + "\n"))
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

// checkoutRelativeOwner names an input owner by its place relative to the spec
// root, never by its absolute path. The fingerprint is stamped into committed
// evidence journals, so it must be the same for the same inputs wherever the
// project is checked out (a CI clone, a colleague's machine).
func checkoutRelativeOwner(root, owner string) string {
	if relative, err := filepath.Rel(root, owner); err == nil {
		return filepath.ToSlash(relative)
	}
	return filepath.Base(owner)
}

// ExecutionInputsFingerprint identifies authored inputs, excluding publications.
func ExecutionInputsFingerprint(graph *ontology.Graph) (string, error) {
	return hashExecutionInputs(graph, func(root string) (string, error) { return hashPackageInputs(root, root) })
}
