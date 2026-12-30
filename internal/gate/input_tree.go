package gate

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/PHPCraftdream/HotamSpec/internal/paths"
)

// dirListings remembers, for the life of the process, each directory's
// entries together with the directory's own stamp. The kernel changes a
// directory's modification and change times whenever an entry is added,
// removed or renamed in it, so an unchanged stamp means an unchanged listing
// and the directory is not opened again. Where the platform gives no change
// time nothing is remembered (stampOf reports false) and every directory is
// read on every walk.
var dirListings sync.Map // absolute directory -> dirListing

// dirReads counts directories actually read, so a test can see the listing
// cache answer.
var dirReads atomic.Int64

type dirListing struct {
	stamp   fileStamp
	entries []dirEntry
}

type dirEntry struct {
	name    string
	dir     bool // a directory, not a link to one
	regular bool
}

// listDir returns the directory's entries in name order, as os.ReadDir does.
// The stamp is the directory's own, followed through a link (a module root may
// be reached through one), since a link's stamp does not change with the
// entries of the directory it names.
func listDir(path string) ([]dirEntry, error) {
	before, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	stamp, stamped := stampOf(before)
	if stamped {
		if cached, ok := dirListings.Load(path); ok {
			if listing := cached.(dirListing); listing.stamp == stamp {
				return listing.entries, nil
			}
		}
	}
	read, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	dirReads.Add(1)
	entries := make([]dirEntry, len(read))
	for i, entry := range read {
		kind := entry.Type()
		entries[i] = dirEntry{name: entry.Name(), dir: kind.IsDir(), regular: kind.IsRegular()}
	}
	if stamped {
		// Remember the listing only if the directory did not change while it
		// was read.
		if after, err := os.Stat(path); err == nil {
			if again, ok := stampOf(after); ok && again == stamp {
				dirListings.Store(path, dirListing{stamp: stamp, entries: entries})
			}
		}
	}
	return entries, nil
}

func hasEntry(entries []dirEntry, name string) bool {
	i := sort.Search(len(entries), func(i int) bool { return entries[i].name >= name })
	return i < len(entries) && entries[i].name == name
}

// moduleInputPaths lists, slash-separated and relative to the module root,
// the authored input files of the module: every regular file except build
// outputs and published outputs, below every directory except dot
// directories and nested modules or worktrees (a directory holding a go.mod or
// a .git). Nothing is cut below testdata or vendor: a fixture is an input as it
// stands, and the go command builds what vendor holds, be it dependencies or a
// package of that name.
func moduleInputPaths(moduleRoot string) ([]string, error) {
	var out []string
	var walk func(abs, rel string, entries []dirEntry) error
	walk = func(abs, rel string, entries []dirEntry) error {
		for _, entry := range entries {
			childAbs := abs + string(filepath.Separator) + entry.name
			childRel := entry.name
			if rel != "" {
				childRel = rel + "/" + entry.name
			}
			if entry.dir {
				if strings.HasPrefix(entry.name, ".") {
					continue
				}
				children, err := listDir(childAbs)
				if err != nil {
					return err
				}
				if (hasEntry(children, "go.mod") || hasEntry(children, ".git")) && !hasSegment(childRel, "testdata") && !hasSegment(childRel, "vendor") {
					continue
				}
				if err := walk(childAbs, childRel, children); err != nil {
					return err
				}
				continue
			}
			if !entry.regular || isBuildOutputExtension(entry.name) {
				continue
			}
			if !isAuthoredFixturePath(childRel) && isPublishedOutputListed(childRel, entry.name, rel == "", entries) {
				continue
			}
			out = append(out, childRel)
		}
		return nil
	}
	root := filepath.Clean(moduleRoot)
	entries, err := listDir(root)
	if err != nil {
		return nil, err
	}
	if err := walk(root, "", entries); err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

// isPublishedOutputListed: a published file, or a crystal at the module root
// or beside a project marker, told from the listing of its own directory.
func isPublishedOutputListed(relative, name string, atRoot bool, siblings []dirEntry) bool {
	if isPublishedSegment(relative) {
		return true
	}
	if !isCrystalName(name) {
		return false
	}
	return atRoot || hasEntry(siblings, paths.MarkerFilename)
}
