package gate

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// TestFileDigestReusedOnlyWhileTheFileIsUnchanged proves the digest cache
// behind the module fingerprint: the digest equals a plain SHA-256 of the
// contents; an unchanged file is answered from memory; a rewrite of the same
// size with its modification time set back is still read again (the change
// time moved); and the module fingerprint follows the contents either way.
func TestFileDigestReusedOnlyWhileTheFileIsUnchanged(t *testing.T) {
	root := t.TempDir()
	write := func(rel, body string) string {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("go.mod", "module example.test/m\n\ngo 1.25\n")
	path := write("p/p.go", "package p\n\nconst A = 1\n")

	entry, err := fileDigest(path, false)
	if err != nil {
		t.Fatal(err)
	}
	want := sha256.Sum256([]byte("package p\n\nconst A = 1\n"))
	if string(entry.sum) != string(want[:]) {
		t.Fatal("the digest is not the SHA-256 of the contents")
	}
	first, err := hashPackageInputs(root, filepath.Join(root, "p"))
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "linux" || runtime.GOOS == "darwin" {
		if _, ok := fileDigests.Load(digestKey{path, false}); !ok {
			t.Fatal("an unchanged file's digest is not remembered")
		}
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	time.Sleep(10 * time.Millisecond)
	write("p/p.go", "package p\n\nconst A = 2\n")
	if err := os.Chtimes(path, info.ModTime(), info.ModTime()); err != nil {
		t.Fatal(err)
	}
	second, err := hashPackageInputs(root, filepath.Join(root, "p"))
	if err != nil {
		t.Fatal(err)
	}
	if second == first {
		t.Fatal("a same-size rewrite with the modification time set back left the fingerprint unchanged")
	}
	write("p/p.go", "package p\n\nconst A = 1\n")
	third, err := hashPackageInputs(root, filepath.Join(root, "p"))
	if err != nil {
		t.Fatal(err)
	}
	if third != first {
		t.Fatal("the fingerprint is not a function of contents only")
	}
}
