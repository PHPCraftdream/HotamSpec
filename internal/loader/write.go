package loader

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

var (
	// ErrGraphLockMismatch: graph.json was changed outside the writer.
	ErrGraphLockMismatch = errors.New("graph.json does not match graph.lock")
	// ErrGraphLockMissing: a graph with content has no graph.lock.
	ErrGraphLockMissing = errors.New("graph.lock is missing")
	// ErrGraphChanged: graph.json changed between load and write.
	ErrGraphChanged = errors.New("graph.json changed since it was loaded")
	// ErrManifestChanged: manifest.json changed between load and write.
	ErrManifestChanged = errors.New("manifest.json changed since the graph was loaded")
	// ErrPartialWrite: graph.json was replaced and could not be put back.
	ErrPartialWrite = errors.New("graph.json was written but graph.lock was not")
)

// writeLockFile is replaced by tests to fail the second half of a write.
var writeLockFile = writeLock

func WriteGraph(path string, g *ontology.Graph) error {
	return WriteGraphWithNote(path, g, "")
}

// WriteGraphWithNote writes graph.json and graph.lock as one step: either both
// change or neither does. It refuses when the graph on disk is not the one the
// lock pins, or the graph or the manifest is not the one g was loaded from.
func WriteGraphWithNote(path string, g *ontology.Graph, note string) error {
	if g == nil {
		return fmt.Errorf("write graph: nil graph")
	}
	data, err := marshalCanonical(g)
	if err != nil {
		return fmt.Errorf("write graph: marshal: %w", err)
	}
	var previous []byte
	var present bool
	var pins *lockData // the lock the check accepted: it is not read again
	manifest := g.ManifestSHA256
	check := func() error {
		previous, err = os.ReadFile(path)
		if err != nil && !os.IsNotExist(err) {
			return err
		}
		present = err == nil
		if g.SourceSHA256 != "" && g.SourcePath == filepath.Clean(path) && (!present || fsio.TextSHA256(previous) != g.SourceSHA256) {
			return fmt.Errorf("%w: another writer or an editor changed it; nothing was written, run the command again", ErrGraphChanged)
		}
		if g.SourceSHA256 != "" && g.SourcePath == filepath.Clean(path) {
			if err := checkManifest(path, manifest); err != nil {
				return err
			}
		} else if manifest, err = manifestDigest(ManifestPath(path)); err != nil {
			return err
		}
		if !present {
			// A lock without its graph still keeps the one-way doors.
			if pins, err = readLockData(path); err != nil && !os.IsNotExist(err) {
				return fmt.Errorf("%w: %s cannot be read: %v; nothing was written", ErrGraphLockMismatch, LockPath(path), err)
			}
			return nil
		}
		pins, err = checkLockPins(path, previous)
		return err
	}
	if err := atomicWriteFile(path, data, check); err != nil {
		return fmt.Errorf("write graph: %s: %w", path, err)
	}
	lock, lockErr := writeLockFile(path, note, data, pins, manifest)
	if lockErr != nil {
		var restoreErr error
		if now, err := os.ReadFile(path); err != nil || !bytes.Equal(now, data) {
			// Someone saved the graph after the write: theirs stays.
			return fmt.Errorf("write graph: lock: %w: %w; graph.json changed again meanwhile and was left as it is", ErrPartialWrite, lockErr)
		}
		if present {
			restoreErr = atomicWriteFile(path, previous)
		} else {
			restoreErr = fsio.Remove(path)
		}
		if restoreErr != nil {
			return fmt.Errorf("write graph: lock: %w: %w; restoring graph.json failed: %v", ErrPartialWrite, lockErr, restoreErr)
		}
		return fmt.Errorf("write graph: lock: %w (graph.json was put back, nothing was written)", lockErr)
	}
	// Success means the pair on disk is the one written here.
	if now, err := os.ReadFile(path); err != nil || !bytes.Equal(now, data) {
		return fmt.Errorf("write graph: %w: graph.json was changed by someone else right after it; both files were left as they are", ErrGraphChanged)
	}
	if now, err := os.ReadFile(LockPath(path)); err != nil || !bytes.Equal(now, lock) {
		return errors.Join(fmt.Errorf("write graph: %w: graph.lock was changed by someone else right after the write; both files were left as they are", ErrGraphLockMismatch), err)
	}
	g.SourcePath, g.SourceSHA256, g.ManifestSHA256 = filepath.Clean(path), fsio.TextSHA256(data), manifest
	return nil
}

// GraphHasNoNodes reports graph.json bytes that hold no node at all: the only
// graph that may lack a graph.lock (a new domain before its first write).
func GraphHasNoNodes(graph []byte) bool {
	var dto graphDTO
	if err := json.Unmarshal(graph, &dto); err != nil || !isJSONObject(graph) {
		return false
	}
	return len(dto.Axes)+len(dto.Stakeholders)+len(dto.Assumptions)+len(dto.Requirements)+len(dto.Conflicts)+
		len(dto.Operators)+len(dto.Processes)+len(dto.Goals)+len(dto.EntityTypes)+len(dto.Entities) == 0
}

// MissingLockAdvice says how to get back a lost graph.lock.
func MissingLockAdvice(graphPath string, graph []byte) string {
	lockPath := LockPath(graphPath)
	return fmt.Sprintf("the pin of graph.json and the one-way doors recorded in it are gone. "+
		"Restore it from version control (git restore %s; if the deletion was committed, git checkout <commit> -- %s). "+
		"Only if this graph never had one: review graph.json, then create %s containing {\"sha256\": \"%s\"}",
		lockPath, lockPath, lockPath, fsio.TextSHA256(graph))
}

// checkLockPins refuses a graph.json that differs from the one graph.lock
// pins. Only a graph without nodes may have no lock yet.
func checkLockPins(graphPath string, graph []byte) (*lockData, error) {
	lock, err := readLockData(graphPath)
	if os.IsNotExist(err) {
		if GraphHasNoNodes(graph) {
			return nil, nil
		}
		return nil, fmt.Errorf("%w: %s; nothing was written", ErrGraphLockMissing, MissingLockAdvice(graphPath, graph))
	}
	if err == nil {
		if _, ok := fsio.MatchSHA256(graph, lock.SHA256); ok {
			return lock, nil
		}
	}
	detail := "it was changed outside hotam (a hand edit or a merge)"
	if err != nil {
		detail = "graph.lock cannot be read: " + err.Error()
	}
	return nil, fmt.Errorf("%w: %s, and writing now would legitimize that; nothing was written. "+
		"Restore both files from version control (git restore %s %s), then make the change through a proposal, sync-self or sync-domain",
		ErrGraphLockMismatch, detail, graphPath, LockPath(graphPath))
}

// CheckWritable fails as a write of this domain's graph would, the pair being as it is.
func CheckWritable(graphPath string) error {
	graph, err := os.ReadFile(graphPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err == nil {
		_, err = checkLockPins(graphPath, graph)
	}
	return err
}

// WriteFileAtomic replaces path with data through a uniquely named temp file.
func WriteFileAtomic(path string, data []byte) error {
	return atomicWriteFile(path, data)
}

// atomicWriteFile runs checks last, right before the rename.
func atomicWriteFile(path string, data []byte, checks ...func() error) error {
	dir := filepath.Dir(path)
	if mkErr := fsio.MkdirAll(dir); mkErr != nil {
		return fmt.Errorf("mkdir %s: %w", dir, mkErr)
	}
	f, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return fmt.Errorf("create temp for %s: %w", path, err)
	}
	tmp := f.Name()
	cleanup := func() { _ = os.Remove(tmp) }
	if _, err := f.Write(data); err != nil {
		f.Close()
		cleanup()
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := f.Sync(); err != nil {
		f.Close()
		cleanup()
		return fmt.Errorf("sync %s: %w", tmp, err)
	}
	if err := f.Close(); err != nil {
		cleanup()
		return fmt.Errorf("close %s: %w", tmp, err)
	}
	if err := os.Chmod(tmp, 0o644); err != nil {
		cleanup()
		return fmt.Errorf("chmod %s: %w", tmp, err)
	}
	for _, check := range checks {
		if err := check(); err != nil {
			cleanup()
			return err
		}
	}
	if err := fsio.CheckExpected(path); err != nil {
		cleanup()
		return err
	}
	if err := os.Rename(tmp, path); err != nil {
		cleanup()
		return fmt.Errorf("rename %s -> %s: %w", tmp, path, err)
	}
	fsio.Wrote(path, data)
	return nil
}
