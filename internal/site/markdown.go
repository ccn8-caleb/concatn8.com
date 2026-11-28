package site

import (
	"bytes"
	"html/template"
	"regexp"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/extension"
	"github.com/yuin/goldmark/parser"
)

var md = goldmark.New(
	goldmark.WithExtensions(extension.GFM, extension.Typographer,
		// A line break between two Japanese characters is dropped, not turned
		// into a space, so Japanese paragraphs can be wrapped in the source.
		extension.NewCJK(extension.WithEastAsianLineBreaks())),
	goldmark.WithParserOptions(parser.WithAutoHeadingID()),
)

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
