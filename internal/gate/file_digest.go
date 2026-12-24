package gate

import (
	"io"
	"os"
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
var fileDigests sync.Map // absolute path -> digestEntry

// fileStamp is the metadata a cached digest is valid for.
type fileStamp struct {
	size, mtime, ctime int64
	dev, ino           uint64
}

type digestEntry struct {
	stamp fileStamp
	sum   []byte
}

var digestBuffers = sync.Pool{New: func() any { b := make([]byte, 64<<10); return &b }}

// readerOnly hides os.File's WriteTo so io.CopyBuffer uses the pooled buffer
// instead of allocating one per file.
type readerOnly struct{ io.Reader }

// fileDigest returns the SHA-256 of the file's contents, reading it only when
// its stamp changed since the last read in this process.
func fileDigest(path string) ([]byte, error) {
	// An unchanged file costs one stat: it is opened only to be read.
	if info, err := os.Stat(path); err == nil {
		if stamp, ok := stampOf(info); ok {
			if cached, found := fileDigests.Load(path); found {
				if entry := cached.(digestEntry); entry.stamp == stamp {
					return entry.sum, nil
				}
			}
		}
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	before, err := file.Stat()
	if err != nil {
		return nil, err
	}
	stamp, stamped := stampOf(before)
	if stamped {
		if cached, ok := fileDigests.Load(path); ok {
			if entry := cached.(digestEntry); entry.stamp == stamp {
				return entry.sum, nil
			}
		}
	}
	h := fsio.NewTextHash()
	buf := digestBuffers.Get().(*[]byte)
	_, err = io.CopyBuffer(h, readerOnly{file}, *buf)
	digestBuffers.Put(buf)
	if err != nil {
		return nil, err
	}
	sum := h.Sum()
	if stamped {
		// Remember the digest only if the file did not change while it was read.
		if after, err := file.Stat(); err == nil {
			if again, ok := stampOf(after); ok && again == stamp {
				fileDigests.Store(path, digestEntry{stamp: stamp, sum: sum})
			}
		}
	}
	return sum, nil
}
