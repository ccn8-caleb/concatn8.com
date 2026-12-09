package site

import "testing"

// A line break in the source becomes a newline (a space in the browser), except
// between two Japanese characters, where it is dropped. That has to hold when
// either side of the break is inside a link, bold or code.
func TestSoftLineBreaks(t *testing.T) {
	for _, c := range []struct{ src, want string }{
		{"word\nnext", "<p>word\nnext</p>\n"},
		{"日本\n語", "<p>日本語</p>\n"},
		{"日本\nword", "<p>日本\nword</p>\n"},
		{"word\n[link](/x/) after", "<p>word\n<a href=\"/x/\">link</a> after</p>\n"},
		{"word\n**bold** after", "<p>word\n<strong>bold</strong> after</p>\n"},
		{"word\n`code`", "<p>word\n<code>code</code></p>\n"},
		{"[link](/x/)\nword", "<p><a href=\"/x/\">link</a>\nword</p>\n"},
		{"日本\n[リンク](/x/)", "<p>日本<a href=\"/x/\">リンク</a></p>\n"},
		{"日本\n**語**", "<p>日本<strong>語</strong></p>\n"},
		{"**日本**\n語", "<p><strong>日本</strong>語</p>\n"},
		{"[日本](/x/)\n**語**", "<p><a href=\"/x/\">日本</a><strong>語</strong></p>\n"},
		{"環境は、\n[build-helpers](/x/) の", "<p>環境は、<a href=\"/x/\">build-helpers</a> の</p>\n"},
		{"（`Staging`\nと）", "<p>（<code>Staging</code>\nと）</p>\n"},
		{"Kubernetes\n（予定）", "<p>Kubernetes（予定）</p>\n"},
		{"revision,\n`bh aca` fails", "<p>revision,\n<code>bh aca</code> fails</p>\n"},
		{"`a\nb`", "<p><code>a b</code></p>\n"},
		{"word  \nnext", "<p>word<br>\nnext</p>\n"},
	} {
		if got := string(markdown(c.src)); got != c.want {
			t.Errorf("markdown(%q)\n got %q\nwant %q", c.src, got, c.want)
		}
	}
}
