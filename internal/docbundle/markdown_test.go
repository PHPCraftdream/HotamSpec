package docbundle

import "testing"

func TestEscapeMarkdownTags(t *testing.T) {
	cases := []struct{ name, in, want string }{
		{"placeholder", "spec/<name>/x\n", "spec/\\<name>/x\n"},
		{"single letter a", "agents/<a>/\n", "agents/\\<a>/\n"},
		{"closing and declaration", "</name> <!x> <?y>\n", "\\</name> \\<!x> \\<?y>\n"},
		{"not a tag", "a < b, x<=1, <-, <5\n", "a < b, x<=1, <-, <5\n"},
		{"code span", "`<a>` then <b>\n", "`<a>` then \\<b>\n"},
		{"double backtick span", "``x ` <a>`` <b>\n", "``x ` <a>`` \\<b>\n"},
		{"span over two lines", "`one\n<a>` <b>\n", "`one\n<a>` \\<b>\n"},
		{"unclosed backtick", "a ` <b>\n", "a ` \\<b>\n"},
		{"escaped backtick", "\\` <b> \\`\n", "\\` \\<b> \\`\n"},
		{"span ends at list item", "- a ` b\n- <c> `\n", "- a ` b\n- \\<c> `\n"},
		{"table row", "| `<a>` | <b> |\n", "| `<a>` | \\<b> |\n"},
		{"fence", "```\n<a>\n```\n<b>\n", "```\n<a>\n```\n\\<b>\n"},
		{"tilde fence holding backticks", "~~~~\n```\n<a>\n~~~~\n<b>\n", "~~~~\n```\n<a>\n~~~~\n\\<b>\n"},
		{"quoted fence", "> ```go\n> <a>\n> ```\n", "> ```go\n> <a>\n> ```\n"},
		{"indented code", "text\n\n    <a>\n    <b>\n\n<c>\n", "text\n\n    <a>\n    <b>\n\n\\<c>\n"},
		{"list continuation", "- item\n\n    <a>\n", "- item\n\n    \\<a>\n"},
		{"indented wrap", "text\n    <a>\n", "text\n    \\<a>\n"},
		{"comment", "<!-- <a> -->\n<!--\n\n<b>\n-->\n<c>\n", "<!-- <a> -->\n<!--\n\n<b>\n-->\n\\<c>\n"},
		{"comment after text", "text\n<!--\n\n<b>\n-->\n<c>\n", "text\n<!--\n\n<b>\n-->\n\\<c>\n"},
		{"comment opened mid-line", "a <!--\n\n<b>\n", "a \\<!--\n\n\\<b>\n"},
		{"kept html", "<a id=\"x\"></a> a<br>b<br /> <details><summary>s</summary></details>\n",
			"<a id=\"x\"></a> a<br>b<br /> <details><summary>s</summary></details>\n"},
		{"autolink", "<https://example.org/a> <a@example.org>\n", "<https://example.org/a> <a@example.org>\n"},
		{"already escaped", "\\<a> \\\\<b>\n", "\\<a> \\\\\\<b>\n"},
		{"crlf", "<a>\r\n\r\n<b>", "\\<a>\r\n\r\n\\<b>"},
	}
	for _, c := range cases {
		got := EscapeMarkdownTags(c.in)
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
		if again := EscapeMarkdownTags(got); again != got {
			t.Errorf("%s: second pass changed %q into %q", c.name, got, again)
		}
	}
}
