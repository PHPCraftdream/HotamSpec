package fsio

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"hash"
	"os"
	"strings"
)

// A file compared with what the engine expects is compared as text: CRLF, which
// git writes under core.autocrlf, reads as LF. A lone CR stays, and binary data
// (a NUL in the first 8000 bytes, git's own test) is left as it is.

const binarySniff = 8000

var crlf, lf = []byte("\r\n"), []byte("\n")

func isBinary(data []byte) bool {
	return bytes.IndexByte(data[:min(len(data), binarySniff)], 0) >= 0
}

// Text returns data with CRLF line endings turned into LF.
func Text(data []byte) []byte {
	if isBinary(data) || !bytes.Contains(data, crlf) {
		return data
	}
	return bytes.ReplaceAll(data, crlf, lf)
}

// ReadText is os.ReadFile followed by Text.
func ReadText(path string) ([]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Text(data), nil
}

// TextEqual reports whether a and b differ in line endings at most.
func TextEqual(a, b []byte) bool { return bytes.Equal(Text(a), Text(b)) }

// TextSHA256 is the hex SHA-256 of Text(data).
func TextSHA256(data []byte) string { return rawSHA256(Text(data)) }

func rawSHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// MatchSHA256 checks a declared pin, which may have been taken from either kind
// of checkout: the bytes as they are, their LF form or their CRLF form. digest
// is the form that matched, else the LF one, so it does not depend on the checkout.
func MatchSHA256(data []byte, pin string) (digest string, ok bool) {
	text := Text(data)
	digest = rawSHA256(text)
	if strings.EqualFold(digest, pin) {
		return digest, true
	}
	if isBinary(data) {
		return digest, false
	}
	// A CR already before a LF was folded into it above.
	for _, form := range [][]byte{data, bytes.ReplaceAll(text, lf, crlf)} {
		if sum := rawSHA256(form); strings.EqualFold(sum, pin) {
			return sum, true
		}
	}
	return digest, false
}

// TextHash is SHA-256 over Text of a stream; call Sum once, after the last Write.
type TextHash struct {
	h               hash.Hash
	started, binary bool
	heldCR          bool
}

func NewTextHash() *TextHash { return &TextHash{h: sha256.New()} }

func (t *TextHash) Write(p []byte) (int, error) {
	n := len(p)
	if n == 0 {
		return 0, nil
	}
	if !t.started {
		t.started, t.binary = true, isBinary(p)
	}
	if t.binary {
		t.h.Write(p)
		return n, nil
	}
	if t.heldCR {
		t.heldCR = false
		if p[0] != '\n' {
			t.h.Write([]byte{'\r'})
		}
	}
	// A trailing CR waits for the next chunk.
	if p[len(p)-1] == '\r' {
		t.heldCR, p = true, p[:len(p)-1]
	}
	if bytes.Contains(p, crlf) {
		p = bytes.ReplaceAll(p, crlf, lf)
	}
	t.h.Write(p)
	return n, nil
}

func (t *TextHash) Sum() []byte {
	if t.heldCR {
		t.heldCR = false
		t.h.Write([]byte{'\r'})
	}
	return t.h.Sum(nil)
}
