package loader

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// CheckRepeatedKeys refuses JSON that names one key of an object twice: the decoder
// would keep the last value and drop the others without a word. The names of the
// outermost object are fields of a Go struct, which the decoder takes in any case.
// data must be valid JSON.
func CheckRepeatedKeys(data []byte) error {
	r := keyReader{data: data}
	if path := r.value(true); path != "" {
		return fmt.Errorf("the key %s is given twice", strings.TrimPrefix(path, "."))
	}
	return nil
}

// keyReader walks JSON; its methods return the path of a repeated key, or "".
type keyReader struct {
	data []byte
	at   int
}

// peek skips to the next token; 0 is the end.
func (r *keyReader) peek() byte {
	for ; r.at < len(r.data); r.at++ {
		switch c := r.data[r.at]; c {
		case ' ', '\t', '\r', '\n', ',', ':':
		default:
			return c
		}
	}
	return 0
}

func (r *keyReader) text() []byte {
	from := r.at
	for r.at++; r.at < len(r.data) && r.data[r.at] != '"'; r.at++ {
		if r.data[r.at] == '\\' {
			r.at++
		}
	}
	r.at = min(r.at+1, len(r.data))
	return r.data[from:r.at]
}

func (r *keyReader) value(outermost bool) string {
	switch r.peek() {
	case '"':
		r.text()
	case '{':
		return r.object(outermost)
	case '[':
		r.at++
		for i := 0; ; i++ {
			switch r.peek() {
			case 0:
				return ""
			case ']':
				r.at++
				return ""
			}
			if path := r.value(false); path != "" {
				return "[" + strconv.Itoa(i) + "]" + path
			}
		}
	default: // a number, true, false or null
		for r.at < len(r.data) && bytes.IndexByte([]byte(",]} \t\r\n"), r.data[r.at]) < 0 {
			r.at++
		}
	}
	return ""
}

func (r *keyReader) object(outermost bool) string {
	r.at++
	var few []string // a struct has few keys, a map may have many
	var many map[string]bool
	for {
		if next := r.peek(); next != '"' {
			r.at++
			return ""
		}
		raw := r.text()
		key := string(bytes.Trim(raw, `"`))
		if bytes.IndexByte(raw, '\\') >= 0 {
			_ = json.Unmarshal(raw, &key)
		}
		name := key
		if outermost {
			name = strings.ToLower(key)
		}
		if many[name] || slices.Contains(few, name) {
			return "." + key
		}
		if len(few) < 32 {
			few = append(few, name)
		} else {
			if many == nil {
				many = map[string]bool{}
			}
			many[name] = true
		}
		if path := r.value(false); path != "" {
			return "." + key + path
		}
	}
}
