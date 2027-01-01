package gate

import (
	"bytes"
	"crypto/sha256"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/PHPCraftdream/HotamSpec/internal/fsio"
)

// fileDigests remembers, for the life of the process, each input file's
// content digest together with the metadata the kernel changes on every write
// to it: size, modification time, change time, device and inode. A file whose
// metadata is unchanged is not read again. The fingerprint itself stays a
// function of contents only; the metadata only decides whether to re-read.
// The change time cannot be set back by a user, so rewriting a file with the
// same size and a restored modification time is still seen. Where the
// platform exposes no change time, nothing is remembered and every file is
// read on every call.
var fileDigests sync.Map // digestKey -> digestEntry

// digestKey: a file has two digests. A build and a test read its bytes; a journal that
// is committed must say the same on a checkout with other line endings.
type digestKey struct {
	path     string
	portable bool
}

// fileStamp is the metadata a cached digest is valid for.
type fileStamp struct {
	size, mtime, ctime int64
	dev, ino           uint64
}

type digestEntry struct {
	stamp  fileStamp
	sum    []byte
	embeds []string // patterns of //go:embed, of a Go file
}

var digestBuffers = sync.Pool{New: func() any { b := make([]byte, 64<<10); return &b }}

// readerOnly hides os.File's WriteTo so io.CopyBuffer uses the pooled buffer
// instead of allocating one per file.
type readerOnly struct{ io.Reader }

// fileDigest digests the file's contents, reading it only when its stamp changed since
// the last read in this process.
func fileDigest(path string, portable bool) (digestEntry, error) {
	key := digestKey{path, portable}
	remembered := func(info os.FileInfo) (stamp fileStamp, stamped bool, known *digestEntry) {
		stamp, stamped = stampOf(info)
		if stamped {
			if cached, found := fileDigests.Load(key); found {
				if entry := cached.(digestEntry); entry.stamp == stamp {
					known = &entry
				}
			}
		}
		return stamp, stamped, known
	}
	// An unchanged file costs one stat: it is opened only to be read.
	if info, err := os.Stat(path); err == nil {
		if _, _, known := remembered(info); known != nil {
			return *known, nil
		}
	}
	file, err := os.Open(path)
	if err != nil {
		return digestEntry{}, err
	}
	defer file.Close()
	before, err := file.Stat()
	if err != nil {
		return digestEntry{}, err
	}
	stamp, stamped, known := remembered(before)
	if known != nil {
		return *known, nil
	}
	entry := digestEntry{stamp: stamp}
	var source bytes.Buffer
	var in io.Reader = readerOnly{file}
	if strings.HasSuffix(path, ".go") {
		in = io.TeeReader(in, &source)
	}
	buf := digestBuffers.Get().(*[]byte)
	defer digestBuffers.Put(buf)
	if portable {
		h := fsio.NewTextHash()
		_, err = io.CopyBuffer(h, in, *buf)
		entry.sum = h.Sum()
	} else {
		h := sha256.New()
		_, err = io.CopyBuffer(h, in, *buf)
		entry.sum = h.Sum(nil)
	}
	if err != nil {
		return digestEntry{}, err
	}
	entry.embeds = embedPatterns(source.Bytes())
	if stamped {
		// Remember the digest only if the file did not change while it was read.
		if after, err := file.Stat(); err == nil {
			if again, ok := stampOf(after); ok && again == stamp {
				fileDigests.Store(key, entry)
			}
		}
	}
	return entry, nil
}

// embedPatterns are the patterns of the //go:embed lines of a Go source.
func embedPatterns(source []byte) []string {
	var patterns []string
	for rest := source; ; {
		_, after, found := bytes.Cut(rest, []byte("//go:embed "))
		if !found {
			return patterns
		}
		line, next, _ := bytes.Cut(after, []byte("\n"))
		for _, word := range modWords(string(line)) {
			patterns = append(patterns, strings.TrimPrefix(word, "all:"))
		}
		rest = next
	}
}
