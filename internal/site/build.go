package site

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type Options struct {
	Root    string
	Out     string
	Drafts  bool
	Offline bool
	Dev     bool // inject the live-reload script (serve only)
}

type navItem struct {
	Label, Path string
}

// pageData is what every template receives. Page-specific values are in Data.
type pageData struct {
	*Content
	Title       string
	Description string
	Path        string
	Section     string
	Nav         []navItem
	Alt         []altLink // the same page in each language, for the switch and hreflang
	Dev         bool
	Built       time.Time
	Data        any
}

type altLink struct {
	Lang, Label, Path string
	Current           bool
}

var langLabels = map[string]string{"en": "EN", "ja": "日本語"}

// Build renders the whole site into opt.Out, replacing what is there: English
// at the root and every other language under /<lang>/.
func Build(opt Options) error {
	start := time.Now()
	if err := resetDir(opt.Root, opt.Out); err != nil {
		return err
	}
	if err := copyTree(filepath.Join(opt.Root, "static"), opt.Out); err != nil {
		return err
	}
	var gh map[string]*RepoInfo
	var runs map[string]*WorkflowRun
	var paths []string
	var en *Content
	for _, lang := range Languages {
		c, err := Load(opt.Root, opt.Drafts, lang)
		if err != nil {
			return err
		}
		if gh == nil {
			gh = fetchRepos(c.Repos(), filepath.Join(opt.Root, ".cache", "github.json"), opt.Offline)
			en = c
		}
		for _, p := range c.Projects {
			p.GH = gh[p.Repo]
		}
		if runs == nil {
			runs = fetchRuns(runKeys(c), filepath.Join(opt.Root, ".cache", "github-runs.json"), opt.Offline)
		}
		for i := range c.Showcases.Items {
			if sc := &c.Showcases.Items[i]; sc.Pipe != nil {
				sc.Pipe.attachRun(runs[runKey(*sc)])
			}
		}
		tpls, err := loadTemplates(filepath.Join(opt.Root, "templates"), lang)
		if err != nil {
			return err
		}
		r := &renderer{opt: opt, c: c, tpls: tpls, built: start.UTC(), t: translator(lang)}
		if err := r.renderAll(); err != nil {
			return err
		}
		paths = append(paths, r.paths...)
	}
	if err := writeSitemap(opt.Out, en.Site.BaseURL, paths); err != nil {
		return err
	}
	if err := writeFeed(opt.Out, en); err != nil {
		return err
	}
	log.Printf("built %d pages into %s in %s", len(paths), opt.Out, time.Since(start).Round(time.Millisecond))
	return nil
}

func (r *renderer) renderAll() error {
	c, p := r.c, r.c.Prefix
	nav := func(label, path string) {
		if r.err == nil {
			var l string
			l, r.err = r.t(label)
			r.nav = append(r.nav, navItem{l, p + path})
		}
	}
	nav("Cloud", "/cloud/")
	nav("Projects", "/projects/")
	nav("Roadmap", "/roadmap/")
	if len(c.Notes) > 0 {
		nav("Notes", "/notes/")
	}
	for _, pg := range c.Pages {
		if pg.Nav {
			label := pg.NavText
			if label == "" {
				label = pg.Title
			}
			r.nav = append(r.nav, navItem{label, pg.Path()})
		}
	}

	r.render("/", "home", "", c.Site.Tagline, nil)
	r.render("/cloud/", "cloud", r.tr("Cloud & platform work"), r.tr("AWS and Kubernetes work: certifications, migrations and infrastructure as code."), nil)
	r.render("/projects/", "projects", r.tr("Projects"), fmt.Sprintf(r.tr("Open-source tools and platform projects by %s."), c.Site.Name), nil)
	for _, pr := range c.Projects {
		r.render(strings.TrimPrefix(pr.Path(), p), "project", pr.Title, pr.Summary, pr)
	}
	r.render("/roadmap/", "roadmap", r.tr("Roadmap"), r.tr("Where I'm headed: career goals, learning plans and project roadmaps."), nil)
	if len(c.Notes) > 0 {
		r.render("/notes/", "notes", r.tr("Notes"), r.tr("Short writing on infrastructure, tools and building with AI."), nil)
		for _, n := range c.Notes {
			r.render(strings.TrimPrefix(n.Path(), p), "note", n.Title, n.Summary, n)
		}
	}
	for _, pg := range c.Pages {
		r.render(strings.TrimPrefix(pg.Path(), p), "page", pg.Title, pg.Summary, pg)
	}
	if c.Lang == "en" {
		// GitHub Pages serves one 404 for the whole site; it is bilingual.
		r.renderFile("404.html", "/404.html", "404", "Page not found", "", nil, false)
	}
	return r.err
}

type renderer struct {
	opt   Options
	c     *Content
	tpls  map[string]*template.Template
	t     func(string) (string, error)
	nav   []navItem
	built time.Time
	paths []string // canonical paths, for the sitemap
	err   error
}

// tr translates a UI string, recording the first missing translation.
func (r *renderer) tr(s string) string {
	v, err := r.t(s)
	if err != nil && r.err == nil {
		r.err = err
	}
	return v
}

// render writes one page. path is language-neutral ("/cloud/"); the
// language prefix is added here.
func (r *renderer) render(path, tpl, title, desc string, data any) {
	full := r.c.Prefix + path
	r.renderFile(filepath.Join(strings.TrimPrefix(full, "/"), "index.html"), full, tpl, title, desc, data, true)
	r.paths = append(r.paths, full)
}

func (r *renderer) renderFile(file, path, tpl, title, desc string, data any, alts bool) {
	if r.err != nil {
		return
	}
	t, ok := r.tpls[tpl]
	if !ok {
		r.err = fmt.Errorf("no template %q", tpl)
		return
	}
	neutral := strings.TrimPrefix(path, r.c.Prefix)
	section := strings.SplitN(strings.Trim(neutral, "/"), "/", 2)[0]
	pd := pageData{
		Content: r.c, Title: title, Description: desc, Path: path,
		Section: r.c.Prefix + "/" + section + "/", Nav: r.nav, Dev: r.opt.Dev, Built: r.built, Data: data,
	}
	if alts {
		for _, l := range Languages {
			pd.Alt = append(pd.Alt, altLink{l, langLabels[l], prefixFor(l) + neutral, l == r.c.Lang})
		}
	}
	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, "base", pd); err != nil {
		r.err = fmt.Errorf("render %s: %w", path, err)
		return
	}
	r.err = writeFile(filepath.Join(r.opt.Out, file), buf.Bytes())
}

func loadTemplates(dir, lang string) (map[string]*template.Template, error) {
	base, err := template.New("").Funcs(funcsFor(lang)).ParseFiles(
		filepath.Join(dir, "base.html"), filepath.Join(dir, "partials.html"))
	if err != nil {
		return nil, err
	}
	pages, err := filepath.Glob(filepath.Join(dir, "pages", "*.html"))
	if err != nil {
		return nil, err
	}
	out := map[string]*template.Template{}
	for _, f := range pages {
		t, err := template.Must(base.Clone()).ParseFiles(f)
		if err != nil {
			return nil, err
		}
		out[strings.TrimSuffix(filepath.Base(f), ".html")] = t
	}
	return out, nil
}

// resetDir empties out, refusing anything that could contain the project itself.
func resetDir(root, out string) error {
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	absOut, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	if rel, err := filepath.Rel(absOut, absRoot); err != nil || !strings.HasPrefix(rel, "..") {
		return fmt.Errorf("refusing to clear %s: it contains the project root", absOut)
	}
	if err := os.RemoveAll(absOut); err != nil {
		return err
	}
	return os.MkdirAll(absOut, 0o755)
}

func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		o, err := os.Create(target)
		if err != nil {
			return err
		}
		if _, err := io.Copy(o, in); err != nil {
			o.Close()
			return err
		}
		return o.Close()
	})
}

func writeFile(path string, b []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, b, 0o644)
}

func absURL(base, path string) string {
	return strings.TrimSuffix(base, "/") + path
}

func writeSitemap(out, base string, paths []string) error {
	type url struct {
		Loc string `xml:"loc"`
	}
	type urlset struct {
		XMLName xml.Name `xml:"urlset"`
		NS      string   `xml:"xmlns,attr"`
		URLs    []url    `xml:"url"`
	}
	s := urlset{NS: "http://www.sitemaps.org/schemas/sitemap/0.9"}
	for _, p := range paths {
		s.URLs = append(s.URLs, url{absURL(base, p)})
	}
	return writeXML(filepath.Join(out, "sitemap.xml"), s)
}

// writeFeed writes the Atom feed of notes. It's English only.
func writeFeed(out string, c *Content) error {
	if len(c.Notes) == 0 {
		return nil
	}
	type link struct {
		Href string `xml:"href,attr"`
		Rel  string `xml:"rel,attr,omitempty"`
	}
	type entry struct {
		Title   string `xml:"title"`
		Link    link   `xml:"link"`
		ID      string `xml:"id"`
		Updated string `xml:"updated"`
		Summary string `xml:"summary,omitempty"`
		Content struct {
			Type string `xml:"type,attr"`
			Body string `xml:",chardata"`
		} `xml:"content"`
	}
	type feed struct {
		XMLName xml.Name `xml:"feed"`
		NS      string   `xml:"xmlns,attr"`
		Title   string   `xml:"title"`
		ID      string   `xml:"id"`
		Updated string   `xml:"updated"`
		Author  struct {
			Name string `xml:"name"`
		} `xml:"author"`
		Links   []link  `xml:"link"`
		Entries []entry `xml:"entry"`
	}
	abs := func(p string) string { return absURL(c.Site.BaseURL, p) }
	f := feed{
		NS: "http://www.w3.org/2005/Atom", Title: c.Site.Name + " — Notes",
		ID: abs("/notes/"), Updated: c.Notes[0].Date.Format(time.RFC3339),
		Links: []link{{Href: abs("/notes/")}, {Href: abs("/feed.xml"), Rel: "self"}},
	}
	f.Author.Name = c.Site.Name
	for _, n := range c.Notes {
		e := entry{Title: n.Title, Link: link{Href: abs(n.Path())}, ID: abs(n.Path()),
			Updated: n.Date.Format(time.RFC3339), Summary: n.Summary}
		e.Content.Type, e.Content.Body = "html", string(n.Body)
		f.Entries = append(f.Entries, e)
	}
	return writeXML(filepath.Join(out, "feed.xml"), f)
}

func writeXML(path string, v any) error {
	b, err := xml.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, append([]byte(xml.Header), append(b, '\n')...))
}

func runKey(sc Showcase) string {
	branch := sc.Branch
	if branch == "" {
		branch = "master"
	}
	return sc.Repo + "|" + filepath.Base(sc.File) + "|" + branch
}

func runKeys(c *Content) []string {
	var keys []string
	for _, sc := range c.Showcases.Items {
		if sc.Pipe != nil && sc.Repo != "" && sc.Pipe.System == "GitHub Actions" {
			keys = append(keys, runKey(sc))
		}
	}
	return keys
}
