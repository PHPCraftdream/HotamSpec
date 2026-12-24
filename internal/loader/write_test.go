package loader

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/PHPCraftdream/HotamSpec/internal/ontology"
)

func writtenGraph(t *testing.T) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "graph.json")
	if err := WriteGraph(path, &ontology.Graph{}); err != nil {
		t.Fatal(err)
	}
	return path
}

func readBytes(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func loaded(t *testing.T, path string) *ontology.Graph {
	t.Helper()
	g, err := LoadGraph(path)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

// Two writers that loaded the same graph: the second must not silently drop
// the first one's change.
func TestWriteGraph_SecondWriterOfTheSameLoadIsRefused(t *testing.T) {
	t.Parallel()
	path := writtenGraph(t)
	first, second := loaded(t, path), loaded(t, path)
	first.Stakeholders = append(first.Stakeholders, ontology.Stakeholder{ID: "first", Name: "first", Domain: "d"})
	second.Stakeholders = append(second.Stakeholders, ontology.Stakeholder{ID: "second", Name: "second", Domain: "d"})
	if err := WriteGraph(path, first); err != nil {
		t.Fatal(err)
	}
	after := readBytes(t, path)
	if err := WriteGraph(path, second); !errors.Is(err, ErrGraphChanged) {
		t.Fatalf("want ErrGraphChanged, got %v", err)
	}
	if !bytes.Equal(after, readBytes(t, path)) {
		t.Fatal("the refused write changed graph.json")
	}
	// The same graph value can be written again after its own write.
	if err := WriteGraph(path, first); err != nil {
		t.Fatalf("second write of one writer: %v", err)
	}
}

func TestWriteGraph_RefusesAHandEditedGraph(t *testing.T) {
	t.Parallel()
	path := writtenGraph(t)
	lock := readBytes(t, LockPath(path))
	edited := append(readBytes(t, path), '\n')
	if err := os.WriteFile(path, edited, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteGraph(path, loaded(t, path)); !errors.Is(err, ErrGraphLockMismatch) {
		t.Fatalf("want ErrGraphLockMismatch, got %v", err)
	}
	if !bytes.Equal(edited, readBytes(t, path)) || !bytes.Equal(lock, readBytes(t, LockPath(path))) {
		t.Fatal("the refused write changed graph.json or graph.lock")
	}
}

func TestWriteGraph_FirstWriteWithoutLock(t *testing.T) {
	t.Parallel()
	path := writtenGraph(t)
	if err := os.Remove(LockPath(path)); err != nil {
		t.Fatal(err)
	}
	if err := WriteGraph(path, loaded(t, path)); err != nil {
		t.Fatalf("bootstrap write: %v", err)
	}
}

func TestWriteGraph_LockFailureLeavesNoGraph(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "graph.json")
	if err := os.Mkdir(LockPath(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := WriteGraph(path, &ontology.Graph{}); err == nil {
		t.Fatal("want a lock write error")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("graph.json left behind: %v", err)
	}
}

// Not parallel: it replaces writeLockFile.
func TestWriteGraph_LockFailurePutsTheGraphBack(t *testing.T) {
	path := writtenGraph(t)
	before := readBytes(t, path)
	g := loaded(t, path)
	g.Stakeholders = append(g.Stakeholders, ontology.Stakeholder{ID: "new", Name: "new", Domain: "d"})
	writeLockFile = func(string, string) error { return errors.New("disk full") }
	defer func() { writeLockFile = WriteLock }()
	if err := WriteGraph(path, g); err == nil {
		t.Fatal("want a lock write error")
	}
	if !bytes.Equal(before, readBytes(t, path)) {
		t.Fatal("graph.json was not put back")
	}
}

// A deleted graph.lock must not turn a graph with nodes into an unpinned one;
// a graph without nodes takes its first write without a lock.
func TestWriteGraph_MissingLock(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "graph.json")
	if err := os.WriteFile(path, []byte(`{"schema_version":3}`), 0o644); err != nil {
		t.Fatal(err)
	}
	g := &ontology.Graph{Stakeholders: []ontology.Stakeholder{{ID: "a", Name: "a", Domain: "d"}}}
	if err := WriteGraph(path, g); err != nil {
		t.Fatalf("first write of a graph without nodes: %v", err)
	}
	if err := os.Remove(LockPath(path)); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	g.Stakeholders[0].Name = "b"
	err = WriteGraph(path, g)
	if !errors.Is(err, ErrGraphLockMissing) || !strings.Contains(err.Error(), "git restore") {
		t.Fatalf("want ErrGraphLockMissing with advice, got %v", err)
	}
	if after, _ := os.ReadFile(path); string(after) != string(before) {
		t.Fatal("a refused write changed graph.json")
	}
	// The advice's last resort works.
	pin := err.Error()[strings.Index(err.Error(), `{"sha256"`):]
	pin = pin[:strings.Index(pin, "}")+1]
	if err := os.WriteFile(LockPath(path), []byte(pin), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := WriteGraph(path, g); err != nil {
		t.Fatalf("after recreating the lock: %v", err)
	}
}

// A follow-up write without a note must not erase what the write before it
// recorded.
func TestWriteGraph_KeepsTheNoteOfThePreviousWrite(t *testing.T) {
	t.Parallel()
	path := writtenGraph(t)
	if err := WriteGraphWithNote(path, &ontology.Graph{}, "sync-self: 1 changed"); err != nil {
		t.Fatal(err)
	}
	if err := WriteGraph(path, &ontology.Graph{}); err != nil {
		t.Fatal(err)
	}
	lock, err := readLockData(path)
	if err != nil {
		t.Fatal(err)
	}
	if lock.Note != "sync-self: 1 changed" {
		t.Errorf("note = %q", lock.Note)
	}
}
