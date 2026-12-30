package rules

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// >>>>> lang=en
// Abridged is a text and the summary its author gave it, if any.
//
// >>>>> lang=ru
// Abridged — текст и краткое изложение, которое дал автор, если оно есть.
type Abridged struct {
	Text    string
	Summary string
}

// >>>>> lang=en
// The short form of a text is its summary, else its first sentence when it is plain where that sentence ends, else the whole text
//
// >>>>> lang=ru
// Краткая форма текста — его изложение; если его нет — первое предложение, когда ясно, где оно кончается; иначе весь текст
func (a Abridged) Short() string {
	if summary := strings.TrimSpace(a.Summary); summary != "" {
		return summary
	}
	return firstWholeSentence(a.Text)
}

// firstWholeSentence returns the leading sentence of text: a '.', '!' or '?'
// followed by whitespace and an uppercase letter (or a line break, or the end),
// or a CJK terminator. In doubt (abbreviation, number, caseless script) the
// whole trimmed text is returned: a short form never loses meaning.
//
//hotam:composite where a sentence ends is found by reading the text rune by rune
func firstWholeSentence(text string) string {
	runes := []rune(strings.TrimSpace(text))
	for i := 0; i < len(runes); i++ {
		switch runes[i] {
		case '。', '！', '？':
			end := i + 1
			for end < len(runes) && strings.ContainsRune(sentenceClosers, runes[end]) {
				end++
			}
			if end > i+1 && end < len(runes) { // a quote inside a sentence that goes on
				continue
			}
			return string(runes[:end])
		case '.', '!', '?':
			end := i + 1
			for end < len(runes) && strings.ContainsRune(sentenceClosers, runes[end]) {
				end++
			}
			if end == len(runes) || !unicode.IsSpace(runes[end]) {
				continue
			}
			if runes[i] == '.' && (abbreviationBefore(runes[:i]) || isListNumber(runes[:i])) {
				continue
			}
			next, newline := end, false
			for next < len(runes) && unicode.IsSpace(runes[next]) {
				newline = newline || runes[next] == '\n'
				next++
			}
			for next < len(runes) && strings.ContainsRune(sentenceOpeners, runes[next]) {
				next++
			}
			if newline || (next < len(runes) && unicode.IsUpper(runes[next])) {
				return string(runes[:end])
			}
		}
	}
	return string(runes)
}

// isListNumber: the text starts "1." or "1.1." and goes on.
func isListNumber(before []rune) bool { return strings.Trim(string(before), "0123456789.") == "" }

const (
	sentenceClosers = ")]}\"'»”’`*_」』）】"
	sentenceOpeners = "([{\"'«“‘„`*_§"
)

// longAbbreviations: abbreviations longer than two letters that often precede
// a capitalized word.
var longAbbreviations = map[string]bool{
	"approx": true, "art": true, "cf": true, "etc": true, "fig": true, "inc": true, "ltd": true,
	"prof": true, "sec": true, "vol": true, "mrs": true, "vols": true,
	"dept": true, "univ": true, "corp": true, "capt": true, "gen": true, "sen": true, "rev": true, "eds": true, "напр": true, "прим": true, "просп": true, "рис": true, "руб": true,
	"коп": true, "тыс": true, "млн": true, "млрд": true, "стр": true, "таб": true, "пер": true,
	"обл": true, "пос": true, "наб": true, "тел": true, "доп": true, "мин": true, "макс": true,
}

// abbreviationBefore reports whether the word ending at a period looks like an
// abbreviation: one or two letters, dotted letters ("т.е", "U.S") or listed.
func abbreviationBefore(runes []rune) bool {
	start := len(runes)
	for start > 0 && (unicode.IsLetter(runes[start-1]) || runes[start-1] == '.') {
		start--
	}
	word := string(runes[start:])
	n := utf8.RuneCountInString(word)
	return n > 0 && (n <= 2 || strings.Contains(word, ".") || longAbbreviations[strings.ToLower(word)])
}
