package fsio

import (
	"bytes"
	"crypto/sha256"
	"testing"
)

func TestTextFoldsOnlyCRLF(t *testing.T) {
	for in, want := range map[string]string{
		"a\r\nb\r\n": "a\nb\n",
		"a\rb\n":     "a\rb\n",
		"a\r\r\nb":   "a\r\nb",
		"a\r":        "a\r",
		"\x00a\r\n":  "\x00a\r\n",
	} {
		if got := string(Text([]byte(in))); got != want {
			t.Errorf("Text(%q) = %q, want %q", in, got, want)
		}
		// The streaming form agrees at every chunk boundary.
		for cut := 0; cut <= len(in); cut++ {
			if in[0] == 0 && cut == 0 {
				continue
			}
			h := NewTextHash()
			h.Write([]byte(in[:cut]))
			h.Write([]byte(in[cut:]))
			sum := sha256.Sum256([]byte(want))
			if !bytes.Equal(h.Sum(), sum[:]) {
				t.Errorf("TextHash(%q) cut at %d differs", in, cut)
			}
		}
	}
}

func TestMatchSHA256AcceptsEitherCheckoutAndNothingElse(t *testing.T) {
	lfForm, crlfForm := []byte("one\ntwo\n"), []byte("one\r\ntwo\r\n")
	for _, pinned := range [][]byte{lfForm, crlfForm} {
		pin := rawSHA256(pinned)
		for _, onDisk := range [][]byte{lfForm, crlfForm} {
			if got, ok := MatchSHA256(onDisk, pin); !ok || got != pin {
				t.Errorf("pin of %q against %q: %v", pinned, onDisk, ok)
			}
		}
		for _, edited := range []string{"one\ntwo!\n", "one\rtwo\n", "one\ntwo"} {
			if _, ok := MatchSHA256([]byte(edited), pin); ok {
				t.Errorf("%q matches the pin of %q", edited, pinned)
			}
		}
	}
}
