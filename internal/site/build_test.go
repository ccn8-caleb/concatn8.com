package site

import (
	"html/template"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// buildFixture builds the real site (offline) into a temp dir.
func buildFixture(t *testing.T, drafts bool) string {
	t.Helper()
	out := t.TempDir()
	if err := Build(Options{Root: "../..", Out: out, Drafts: drafts, Offline: true}); err != nil {
		t.Fatalf("build: %v", err)
	}
	return out
}

func TestBuildProducesPages(t *testing.T) {
	out := buildFixture(t, false)
	for _, f := range []string{
		"index.html", "cloud/index.html", "projects/index.html", "roadmap/index.html",
		"projects/kintsugi/index.html", "404.html", "sitemap.xml", "CNAME", "css/site.css",
		"ja/index.html", "ja/cloud/index.html", "ja/projects/index.html", "ja/roadmap/index.html",
		"ja/projects/kintsugi/index.html",
	} {
		if _, err := os.Stat(filepath.Join(out, f)); err != nil {
			t.Errorf("missing %s", f)
		}
	}
}

func TestDraftsStayOutOfProduction(t *testing.T) {
	out := buildFixture(t, false)
	if _, err := os.Stat(filepath.Join(out, "ai", "index.html")); err == nil {
		t.Error("draft page /ai/ was published")
	}
	home, _ := os.ReadFile(filepath.Join(out, "index.html"))
	if strings.Contains(string(home), ">draft<") {
		t.Error("draft badge on the production home page")
	}
}

// A Japanese file that translates only the front matter keeps the English body,
// which must say it's English; a translated body must not.
func TestEnglishBodyUnderJapaneseTitle(t *testing.T) {
	dir := t.TempDir()
	for name, text := range map[string]string{
		"a.md": "---\ntitle: A\n---\nhello\n", "a.ja.md": "---\ntitle: あ\n---\n",
		"b.md": "---\ntitle: B\n---\nhello\n", "b.ja.md": "---\ntitle: び\n---\nこんにちは\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := map[string]string{}
	err := eachMarkdown(dir, "ja", "/ja", func(slug, _ string, _ [][]byte, body template.HTML) error {
		got[slug] = string(body)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got["a"], `<div lang="en">`) {
		t.Errorf("English body isn't tagged: %q", got["a"])
	}
	if strings.Contains(got["b"], "lang=") {
		t.Errorf("Japanese body is tagged as English: %q", got["b"])
	}
}

func TestRoadmapPageLeavesOutOptedOutProjects(t *testing.T) {
	out := buildFixture(t, false)
	b, _ := os.ReadFile(filepath.Join(out, "roadmap", "index.html"))
	if !strings.Contains(string(b), "/projects/kintsugi/") || strings.Contains(string(b), "/projects/shaberi/") {
		t.Error("the roadmap page should list Kintsugi and not Shaberi (roadmap_page: false)")
	}
}

var hrefRE = regexp.MustCompile(`(?:href|src)="(/[^"#?]*)`)

// TestInternalLinksResolve checks every root-relative link in every page, with
// drafts on so draft pages are checked too.
func TestInternalLinksResolve(t *testing.T) {
	out := buildFixture(t, true)
	filepath.WalkDir(out, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".html") {
			return err
		}
		b, _ := os.ReadFile(p)
		for _, m := range hrefRE.FindAllStringSubmatch(string(b), -1) {
			target := filepath.Join(out, filepath.FromSlash(m[1]))
			if strings.HasSuffix(m[1], "/") {
				target = filepath.Join(target, "index.html")
			}
			if _, err := os.Stat(target); err != nil {
				rel, _ := filepath.Rel(out, p)
				t.Errorf("%s: broken link %s", rel, m[1])
			}
		}
		return nil
	})
}

func TestSplitFrontMatter(t *testing.T) {
	fm, body, err := splitFrontMatter([]byte("---\ntitle: x\n---\nhello\n"))
	if err != nil || string(fm) != "title: x" || string(body) != "hello\n" {
		t.Fatalf("got %q %q %v", fm, body, err)
	}
	if _, _, err := splitFrontMatter([]byte("no front matter")); err == nil {
		t.Error("want error without front matter")
	}
}

func TestDecodeStrictRejectsUnknownFields(t *testing.T) {
	var p Project
	if err := decodeStrict([]byte("title: x\ntitel: y\n"), &p); err == nil {
		t.Error("want error for unknown field")
	}
}

func TestResetDirRefusesProjectRoot(t *testing.T) {
	root := t.TempDir()
	for _, out := range []string{root, filepath.Dir(root)} {
		if err := resetDir(root, out); err == nil {
			t.Errorf("resetDir(%s) should refuse", out)
		}
	}
}

var jaHrefRE = regexp.MustCompile(`<a [^>]*href="(/[^"]*)"[^>]*>`)

// TestJapanesePagesStayInJapanese: every page link on a /ja/ page points into
// /ja/, except the language switch, which links to the English page.
func TestJapanesePagesStayInJapanese(t *testing.T) {
	out := buildFixture(t, true)
	filepath.WalkDir(filepath.Join(out, "ja"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".html") {
			return err
		}
		b, _ := os.ReadFile(p)
		page := string(b)
		rel, _ := filepath.Rel(out, p)
		if !strings.Contains(page, `<html lang="ja">`) {
			t.Errorf("%s: not marked lang=ja", rel)
		}
		for _, m := range jaHrefRE.FindAllStringSubmatch(page, -1) {
			if strings.HasPrefix(m[1], "/ja/") || m[1] == "/feed.xml" || strings.Contains(m[0], `data-lang="en"`) {
				continue
			}
			t.Errorf("%s: link to English page %s", rel, m[1])
		}
		return nil
	})
}

func TestLocalPath(t *testing.T) {
	for in, want := range map[string]string{
		"/cloud/":         "/ja/cloud/",
		"/":               "/ja/",
		"/ja/cloud/":      "/ja/cloud/",
		"/css/site.css":   "/css/site.css",
		"/feed.xml":       "/feed.xml",
		"//cdn.example/x": "//cdn.example/x",
		"https://x.com/":  "https://x.com/",
		"#top":            "#top",
	} {
		if got := localPath(in, "/ja"); got != want {
			t.Errorf("localPath(%q) = %q, want %q", in, got, want)
		}
	}
	if got := localizeLinks(`<a href="/cloud/">x</a> <a href="/fonts/a.woff2">`, "/ja"); got != `<a href="/ja/cloud/">x</a> <a href="/fonts/a.woff2">` {
		t.Errorf("localizeLinks: %s", got)
	}
}

// TestTranslationOverlay: a translation replaces only the fields it sets.
func TestTranslationOverlay(t *testing.T) {
	root := t.TempDir()
	write := func(name, body string) {
		p := filepath.Join(root, "content", name)
		os.MkdirAll(filepath.Dir(p), 0o755)
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("site.yaml", "name: N\ntagline: Hello\ngroups: [{id: g, title: G}]\n")
	write("site.ja.yaml", "tagline: こんにちは\n")
	write("cloud.yaml", "intro: x\n")
	write("roadmap.yaml", "intro: x\n")
	write("projects/a.md", "---\ntitle: A\ngroup: g\nsummary: Sum\nstack: [Go]\n---\nEnglish body\n")
	write("projects/a.ja.md", "---\nsummary: 要約\n---\n")
	write("projects/b.md", "---\ntitle: B\ngroup: g\nsummary: S\n---\n")

	c, err := Load(root, false, "ja")
	if err != nil {
		t.Fatal(err)
	}
	if c.Site.Name != "N" || c.Site.Tagline != "こんにちは" || c.Langs["site"] != "ja" || c.Langs["cloud"] != "en" {
		t.Errorf("site overlay: %+v %v", c.Site, c.Langs)
	}
	a, b := c.Projects[0], c.Projects[1]
	if a.Title != "A" || a.Summary != "要約" || len(a.Stack) != 1 || !strings.Contains(string(a.Body), "English body") || a.Lang != "ja" {
		t.Errorf("project overlay: %+v", a)
	}
	if a.Path() != "/ja/projects/a/" || b.Lang != "en" {
		t.Errorf("paths/langs: %s %s", a.Path(), b.Lang)
	}

	write("projects/c.ja.md", "---\ntitle: orphan\n---\n")
	if _, err := Load(root, false, "ja"); err == nil {
		t.Error("want error for a translation with no original")
	}
}

// TestStylesheetBracesBalance catches an unclosed block, which makes browsers
// silently drop every rule after it.
func TestStylesheetBracesBalance(t *testing.T) {
	b, err := os.ReadFile("../../static/css/site.css")
	if err != nil {
		t.Fatal(err)
	}
	css := regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(string(b), "")
	depth := 0
	for i, line := range strings.Split(css, "\n") {
		depth += strings.Count(line, "{") - strings.Count(line, "}")
		if depth < 0 {
			t.Fatalf("site.css: unmatched } near line %d (comments stripped)", i+1)
		}
	}
	if depth != 0 {
		t.Fatalf("site.css: %d unclosed {", depth)
	}
}

var cssURLRE = regexp.MustCompile(`url\("?(/[^")]+)"?\)`)

// TestStylesheetURLsResolve checks every root-relative url() in the
// stylesheets, such as the self-hosted font files.
func TestStylesheetURLsResolve(t *testing.T) {
	files, _ := filepath.Glob("../../static/css/*.css")
	n := 0
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range cssURLRE.FindAllStringSubmatch(string(b), -1) {
			n++
			if _, err := os.Stat(filepath.Join("../../static", filepath.FromSlash(m[1]))); err != nil {
				t.Errorf("%s: missing %s", filepath.Base(f), m[1])
			}
		}
	}
	if n == 0 {
		t.Error("found no url() references; is the pattern wrong?")
	}
}

// A space between two Japanese characters is almost always a wrapped source
// line that turned into a space (YAML folding or a Markdown soft break).
var cjkSpaceRE = regexp.MustCompile(`[\p{Han}\p{Hiragana}\p{Katakana}ー、。・「」（）] +\x00*[\p{Han}\p{Hiragana}\p{Katakana}ー「（]`)

func TestNoStraySpacesInJapanese(t *testing.T) {
	out := buildFixture(t, true)
	filepath.WalkDir(filepath.Join(out, "ja"), func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".html") {
			return err
		}
		b, _ := os.ReadFile(p)
		// Tags become \x00, so a space between two elements (a title and its
		// badge) isn't flagged, but one inside text before a <strong> is.
		text := regexp.MustCompile(`<[^>]*>`).ReplaceAllString(string(b), "\x00")
		for _, m := range cjkSpaceRE.FindAllString(text, -1) {
			rel, _ := filepath.Rel(out, p)
			t.Errorf("%s: stray space in %q", rel, m)
		}
		return nil
	})
}
