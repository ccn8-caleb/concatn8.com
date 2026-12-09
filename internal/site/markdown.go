package site

import (
	"bytes"
	"html/template"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"
)

var md = goldmark.New(
	goldmark.WithExtensions(extension.GFM, extension.Typographer,
		// A line break between two Japanese characters is dropped, not turned
		// into a space, so Japanese paragraphs can be wrapped in the source.
		// softBreaks below applies the rule where goldmark's own check misses.
		extension.NewCJK(extension.WithEastAsianLineBreaks())),
	goldmark.WithParserOptions(parser.WithAutoHeadingID(),
		parser.WithASTTransformers(util.Prioritized(softBreaks{}, 999))),
)

// softBreaks settles every soft line break (a newline inside a paragraph)
// before rendering: it is dropped between two wide East Asian characters and
// kept as a newline otherwise (joinsAcrossBreak). goldmark applies that rule only when the text on both sides of
// the break is plain text in the same parent. A break before a link, bold or
// code was dropped even between English words ("that<a>…"), and a break after
// one was kept even between Japanese characters (a space inside a word).
// Here the characters on each side are found wherever they are nested.
type softBreaks struct{}

func (softBreaks) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	source := reader.Source()
	var leaves []ast.Node // text in document order: *ast.Text and *ast.String
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		switch n.(type) {
		case *ast.Text, *ast.String:
			if entering {
				leaves = append(leaves, n)
			}
		}
		return ast.WalkContinue, nil
	})
	value := func(n ast.Node) []byte {
		if t, ok := n.(*ast.Text); ok {
			return t.Value(source)
		}
		return n.(*ast.String).Value
	}
	for i, n := range leaves {
		t, ok := n.(*ast.Text)
		if !ok || !t.SoftLineBreak() || t.HardLineBreak() {
			continue
		}
		if _, inCode := t.Parent().(*ast.CodeSpan); inCode {
			continue // code spans render their own newlines, as spaces
		}
		block := inlineBlock(t)
		var before, after rune = -1, -1
		for j := i; j >= 0 && before < 0 && inlineBlock(leaves[j]) == block; j-- {
			if v := value(leaves[j]); len(v) > 0 {
				before, _ = utf8.DecodeLastRune(v)
			}
		}
		for j := i + 1; j < len(leaves) && after < 0 && inlineBlock(leaves[j]) == block; j++ {
			if v := value(leaves[j]); len(v) > 0 {
				after, _ = utf8.DecodeRune(v)
			}
		}
		t.SetSoftLineBreak(false)
		if !joinsAcrossBreak(before, after) {
			t.Parent().InsertAfter(t.Parent(), t, ast.NewString([]byte("\n")))
		}
	}
}

// joinsAcrossBreak reports whether a line break between before and after is
// dropped rather than kept as a space: between two wide East Asian characters
// (goldmark's rule), and next to wide East Asian punctuation such as 、。「」（）,
// which never takes a space ("環境は、\n[build-helpers]").
func joinsAcrossBreak(before, after rune) bool {
	wide := util.IsEastAsianWideRune
	widePunct := func(r rune) bool { // goldmark's wide set leaves out fullwidth （）！？
		w := util.EastAsianWidth(r)
		return (w == "W" || w == "F") && unicode.IsPunct(r)
	}
	return (wide(before) && wide(after)) || widePunct(before) || widePunct(after)
}

// inlineBlock is the block (paragraph, heading, …) that holds inline node n.
func inlineBlock(n ast.Node) ast.Node {
	for n != nil && n.Type() != ast.TypeBlock {
		n = n.Parent()
	}
	return n
}

// markdown renders trusted, repo-authored Markdown. Raw HTML in it is dropped
// (goldmark's default), so content files can't inject markup by accident.
func markdown(src string) template.HTML {
	var buf bytes.Buffer
	if err := md.Convert([]byte(src), &buf); err != nil {
		// Convert only fails on writer errors, which bytes.Buffer never returns.
		panic(err)
	}
	return template.HTML(buf.String())
}

// inlineMarkdown renders a one-paragraph string without the wrapping <p>.
func inlineMarkdown(src string) template.HTML {
	s := strings.TrimSpace(string(markdown(src)))
	if strings.HasPrefix(s, "<p>") && strings.HasSuffix(s, "</p>") && strings.Count(s, "<p>") == 1 {
		s = s[len("<p>") : len(s)-len("</p>")]
	}
	return template.HTML(s)
}

// siteHref matches root-relative links in rendered HTML, skipping the shared
// assets and feed that only exist once, at the root.
var siteHref = regexp.MustCompile(`href="/([^/"][^"]*)?"`)

var sharedPaths = []string{"css/", "js/", "fonts/", "img/", "favicon.svg", "feed.xml", "robots.txt", "sitemap.xml"}

// localizeLinks points root-relative page links in h at the prefixed copy of
// the site: href="/cloud/" becomes href="/ja/cloud/" for prefix "/ja".
func localizeLinks(h template.HTML, prefix string) template.HTML {
	if prefix == "" {
		return h
	}
	return template.HTML(siteHref.ReplaceAllStringFunc(string(h), func(m string) string {
		return `href="` + localPath(m[len(`href="`):len(m)-1], prefix) + `"`
	}))
}

// localPath prefixes one root-relative path, leaving shared files and paths
// that are already prefixed alone.
func localPath(p, prefix string) string {
	if prefix == "" || !strings.HasPrefix(p, "/") || strings.HasPrefix(p, "//") ||
		p == prefix || strings.HasPrefix(p, prefix+"/") {
		return p
	}
	for _, s := range sharedPaths {
		if strings.HasPrefix(p[1:], s) {
			return p
		}
	}
	return prefix + p
}
