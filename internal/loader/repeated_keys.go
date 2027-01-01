package loader

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
)

// CheckRepeatedKeys refuses JSON that gives one key of an object twice: the decoder
// would keep the last value and drop the others without a word. into is what the JSON
// is decoded into: the decoder takes the name of a struct field in any case, so owner
// and OWNER are one key there and two in a map. data must be valid JSON.
func CheckRepeatedKeys(data []byte, into any) error {
	r := keyReader{data: data}
	if path := r.value(reflect.TypeOf(into)); path != "" {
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

// value reads a value that is decoded into t, nil where that is not known.
func (r *keyReader) value(t reflect.Type) string {
	for t != nil && t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch r.peek() {
	case '"':
		r.text()
	case '{':
		return r.object(t)
	case '[':
		r.at++
		var item reflect.Type
		if t != nil && (t.Kind() == reflect.Slice || t.Kind() == reflect.Array) {
			item = t.Elem()
		}
		for i := 0; ; i++ {
			switch r.peek() {
			case 0:
				return ""
			case ']':
				r.at++
				return ""
			}
			if path := r.value(item); path != "" {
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

func (r *keyReader) object(t reflect.Type) string {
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
		name, inside := fieldOf(t, key)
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
		if path := r.value(inside); path != "" {
			return "." + key + path
		}
	}
}

// fieldOf is the name by which key is one with others in an object decoded into t, and
// the type of its value.
func fieldOf(t reflect.Type, key string) (string, reflect.Type) {
	if t == nil {
		return key, nil
	}
	switch t.Kind() {
	case reflect.Map:
		return key, t.Elem()
	case reflect.Struct:
		for _, exact := range []bool{true, false} {
			for _, field := range fieldsOf(t) {
				if field.name == key || !exact && strings.EqualFold(field.name, key) {
					return field.name, field.t
				}
			}
		}
	}
	return key, nil
}

type jsonField struct {
	name string
	t    reflect.Type
}

var jsonFields sync.Map // reflect.Type -> []jsonField

func fieldsOf(t reflect.Type) []jsonField {
	if known, ok := jsonFields.Load(t); ok {
		return known.([]jsonField)
	}
	var fields []jsonField
	for _, field := range reflect.VisibleFields(t) {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "" {
			name = field.Name
		}
		if field.IsExported() && name != "-" {
			fields = append(fields, jsonField{name, field.Type})
		}
	}
	jsonFields.Store(t, fields)
	return fields
}
