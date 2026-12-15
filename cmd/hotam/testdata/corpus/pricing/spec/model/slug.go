package model

import (
	"strings"
	"unicode"
)

// Title is free text to be turned into a URL slug.
type Title string

var fold = map[rune]string{
	'é': "e", 'è': "e", 'ê': "e", 'ë': "e", 'á': "a", 'à': "a", 'â': "a", 'ä': "ae", 'ü': "ue", 'ö': "oe",
	'ß': "ss", 'ç': "c", 'ñ': "n", 'ô': "o", 'û': "u", 'î': "i", 'í': "i", 'ó': "o", 'ú': "u", 'ø': "o", 'å': "a",
}

func slugify(s string) string {
	var b strings.Builder
	pendingDash := false
	for _, r := range strings.ToLower(s) {
		rep, folded := fold[r]
		switch {
		case folded:
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)):
			rep = string(r)
		default:
			pendingDash = b.Len() > 0
			continue
		}
		if pendingDash {
			b.WriteByte('-')
			pendingDash = false
		}
		b.WriteString(rep)
	}
	return b.String()
}

// URL slug: lower case, accents folded to ASCII, every run of other characters collapsed to one dash, no leading or trailing dash
func (t Title) Slug() string { return slugify(string(t)) }
