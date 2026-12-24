package docbundle

import (
	"regexp"
	"strings"
)

var (
	mdFence     = regexp.MustCompile("^(`{3,}[^`]*|~{3,}.*)$")
	mdListItem  = regexp.MustCompile(`^([-*+]|[0-9]{1,9}[.)])(\s|$)`)
	mdKeptHTML  = regexp.MustCompile(`^(<a\s+(id|name|href)="[^"<>]*"\s*/?>|</a>|<br\s*/?>|</?(details|summary)>)`)
	mdAutolink  = regexp.MustCompile(`^<([A-Za-z][A-Za-z0-9+.-]{1,31}:[^\s<>]*|[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,})>`)
	mdTagOpener = regexp.MustCompile(`^<[A-Za-z/!?]`)
)

// EscapeMarkdownTags writes `\<` wherever a viewer would take prose such as
// <name> for an HTML tag and hide it. Code, comments, autolinks and the HTML
// the generators emit stay as written. Applying it twice changes nothing.
func EscapeMarkdownTags(document string) string {
	var out, block strings.Builder
	inComment := false
	fence := "" // the open fence marker
	blank, code, list := true, false, false
	flush := func() {
		escapeBlock(&out, block.String(), &inComment)
		block.Reset()
	}
	for _, line := range strings.SplitAfter(document, "\n") {
		text := strings.TrimRight(line, "\r\n")
		body := strings.TrimLeft(text, " \t>")
		indented := strings.HasPrefix(text, "    ") || strings.HasPrefix(text, "\t")
		switch {
		case fence != "":
			out.WriteString(line)
			if strings.HasPrefix(body, fence) && strings.Trim(body, fence[:1]+" \t") == "" {
				fence = ""
			}
			continue
		case !inComment && mdFence.MatchString(body):
			flush()
			fence = body[:len(body)-len(strings.TrimLeft(body, body[:1]))]
			out.WriteString(line)
			blank, code = false, false
			continue
		case !inComment && indented && !list && (blank || code) && body != "":
			flush()
			out.WriteString(line)
			blank, code = false, true
			continue
		}
		code = false
		if strings.TrimSpace(text) == "" {
			flush()
			out.WriteString(line)
			blank = true
			continue
		}
		item := mdListItem.MatchString(body)
		if item {
			list = true
		} else if blank && !indented && text == strings.TrimLeft(text, " ") {
			list = false
		}
		blank = false
		single := strings.HasPrefix(body, "|") || strings.HasPrefix(body, "#")
		if single || item {
			flush()
		}
		block.WriteString(line)
		if single {
			flush()
		}
	}
	flush()
	return out.String()
}

// escapeBlock escapes one paragraph, list item, table row or heading.
func escapeBlock(out *strings.Builder, s string, inComment *bool) {
	i := 0
	if *inComment {
		end := strings.Index(s, "-->")
		if end < 0 {
			out.WriteString(s)
			return
		}
		i = end + len("-->")
		out.WriteString(s[:i])
		*inComment = false
	}
	for i < len(s) {
		rest := s[i:]
		n := 1
		switch s[i] {
		case '\\':
			n = min(2, len(rest))
		case '`':
			n = codeSpan(rest)
		case '<':
			if strings.HasPrefix(rest, "<!--") {
				if end := strings.Index(rest[4:], "-->"); end >= 0 {
					n = 4 + end + len("-->")
					break
				}
				// A comment block opening a line runs on past blank lines.
				if strings.TrimSpace(s[strings.LastIndexByte(s[:i], '\n')+1:i]) == "" {
					out.WriteString(rest)
					*inComment = true
					return
				}
			}
			if m := mdKeptHTML.FindString(rest); m != "" {
				n = len(m)
			} else if m := mdAutolink.FindString(rest); m != "" {
				n = len(m)
			} else if mdTagOpener.MatchString(rest) {
				out.WriteByte('\\')
			}
		}
		out.WriteString(rest[:n])
		i += n
	}
}

// codeSpan is the length of the code span opening s, or of its backtick run
// when nothing closes it.
func codeSpan(s string) int {
	open := len(s) - len(strings.TrimLeft(s, "`"))
	for i := open; i < len(s); {
		if s[i] != '`' {
			i++
			continue
		}
		run := len(s[i:]) - len(strings.TrimLeft(s[i:], "`"))
		if run == open {
			return i + run
		}
		i += run
	}
	return open
}
