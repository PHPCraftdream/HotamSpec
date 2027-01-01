package main

import (
	"fmt"
	"reflect"
	"sort"
	"strings"

	"github.com/PHPCraftdream/HotamSpec/internal/invariants"
)

// convergeCrystalReaders renders again what reads the crystal. specDocs are the SPEC
// pages this run made; what is on disk may still hold pages it is about to remove.
func convergeCrystalReaders(pr projection, specDocs map[string]string, madeSpec bool) ([]string, error) {
	return runCrystalFixpoint(pr.violations, func() []invariants.Violation { return invariants.CrystalReaderViolations(pr.g) }, func(patched []invariants.Violation) ([]string, error) {
		pr.violations = patched
		var paths []string
		var contents [][]byte
		add := func(files []projectedFile) {
			for _, file := range files {
				paths = append(paths, file.path)
				contents = append(contents, file.content)
			}
		}
		charCount, err := pr.charCount()
		if err != nil {
			return nil, err
		}

		if pr.localized() {
			if !madeSpec {
				if specDocs, err = existingSpecDocsForLanguageViews(pr.genDir, pr.layout); err != nil {
					return nil, fmt.Errorf("read existing SPEC views: %w", err)
				}
			}
			files, err := pr.localizedDocuments(specDocs)
			if err != nil {
				return nil, fmt.Errorf("gen-spec fixpoint: %w", err)
			}
			var owned []projectedFile
			for _, file := range files {
				if !isAuthoredFrameworkFile(pr.frameworkDir(), file.path) {
					owned = append(owned, file)
				}
			}
			if err := pr.validateLocalizedTargets(owned); err != nil {
				return nil, err
			}
			add(owned)
		}
		add(pr.pulseFiles(charCount))
		crystals, err := pr.crystalFiles()
		if err != nil {
			return nil, err
		}
		add(crystals)
		if err := writeFilesParallel(paths, contents); err != nil {
			return nil, err
		}
		return paths, nil
	})
}

// maxCrystalFixpointRenders bounds how many times the crystal is re-rendered.
const maxCrystalFixpointRenders = 3

// runCrystalFixpoint re-renders until the crystal-reader violations stop changing.
// It fails, naming the checks still moving, when the bound is exhausted.
func runCrystalFixpoint(snapshot []invariants.Violation, readers func() []invariants.Violation, render func(patched []invariants.Violation) ([]string, error)) ([]string, error) {
	readerChecks := make(map[string]bool, len(invariants.CrystalReaderCheckNames))
	for _, name := range invariants.CrystalReaderCheckNames {
		readerChecks[name] = true
	}
	written := []string{}
	for renders := 0; ; renders++ {
		patched := make([]invariants.Violation, 0, len(snapshot))
		for _, v := range snapshot {
			if !readerChecks[v.Check] {
				patched = append(patched, v)
			}
		}
		read := readers()
		if err := invariants.Undecided(read); err != nil {
			return written, fmt.Errorf("gen-spec fixpoint: %w", err)
		}
		patched = append(patched, read...)
		if sameViolationMultiset(patched, snapshot) {
			return written, nil
		}
		if renders == maxCrystalFixpointRenders {
			return written, nonConvergedCrystalReaders(snapshot, patched)
		}
		paths, err := render(patched)
		if err != nil {
			return nil, err
		}
		written = append(written, paths...)
		snapshot = patched
	}
}

// nonConvergedCrystalReaders names the crystal-reader checks whose violations differ between two passes.
func nonConvergedCrystalReaders(prev, next []invariants.Violation) error {
	var names []string
	for _, name := range invariants.CrystalReaderCheckNames {
		if !sameViolationMultiset(filterViolations(prev, name), filterViolations(next, name)) {
			names = append(names, name)
		}
	}
	return fmt.Errorf("gen-spec fixpoint did not converge after %d renders; crystal-reader checks still changing: %s", maxCrystalFixpointRenders, strings.Join(names, ", "))
}

func filterViolations(in []invariants.Violation, check string) []invariants.Violation {
	var out []invariants.Violation
	for _, v := range in {
		if v.Check == check {
			out = append(out, v)
		}
	}
	return out
}

func sameViolationMultiset(a, b []invariants.Violation) bool {
	key := func(in []invariants.Violation) []invariants.Violation {
		out := append([]invariants.Violation(nil), in...)
		sort.Slice(out, func(i, j int) bool {
			if out[i].Check != out[j].Check {
				return out[i].Check < out[j].Check
			}
			if out[i].ID != out[j].ID {
				return out[i].ID < out[j].ID
			}
			return out[i].Message < out[j].Message
		})
		return out
	}
	return reflect.DeepEqual(key(a), key(b))
}
