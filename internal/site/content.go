package site

import (
	"bytes"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Content is everything loaded from content/, in one language.
type Content struct {
	Lang   string            // "en" or "ja"
	Prefix string            // URL prefix: "" for English, "/ja" for Japanese
	Langs  map[string]string // language each YAML file actually came in, by name

	Site     Site
	Cloud    Cloud
	Roadmap  Roadmap
	Projects []*Project
	Notes    []*Note
	Pages    []*Page
}

type Site struct {
	Name       string      `yaml:"name"`
	Title      string      `yaml:"title"`
	Location   string      `yaml:"location"`
	Tagline    string      `yaml:"tagline"`
	Status     string      `yaml:"status"`
	Intro      string      `yaml:"intro"`
	BaseURL    string      `yaml:"base_url"`
	SourceRepo string      `yaml:"source_repo"`
	Links      []Link      `yaml:"links"`
	Highlights []Highlight `yaml:"highlights"`
	Groups     []Group     `yaml:"groups"`
	Now        []string    `yaml:"now"`
}

type Link struct {
	Label string `yaml:"label"`
	URL   string `yaml:"url"`
	Icon  string `yaml:"icon"` // github or linkedin (see the "icon" template)
}

// Highlight is a proof point on the home page: a short value and what it means.
type Highlight struct {
	Value string `yaml:"value"`
	Label string `yaml:"label"`
	Href  string `yaml:"href"`
}

type Group struct {
	ID    string `yaml:"id"`
	Title string `yaml:"title"`
	Blurb string `yaml:"blurb"`
}

type Cloud struct {
	Intro          string       `yaml:"intro"`
	Certifications []Cert       `yaml:"certifications"`
	Experience     []Experience `yaml:"experience"`
	Skills         []SkillGroup `yaml:"skills"`
}

type Cert struct {
	Name    string `yaml:"name"`
	Code    string `yaml:"code"`
	Issuer  string `yaml:"issuer"`
	Earned  string `yaml:"earned"`
	Current bool   `yaml:"current"`
}

type Experience struct {
	Context  string   `yaml:"context"`
	Role     string   `yaml:"role"`
	Summary  string   `yaml:"summary"`
	Outcomes []string `yaml:"outcomes"`
	Services []string `yaml:"services"`
	Tools    []string `yaml:"tools"`
}

type SkillGroup struct {
	Name  string   `yaml:"name"`
	Items []string `yaml:"items"`
}

type Roadmap struct {
	Intro    string      `yaml:"intro"`
	Goals    []Goal      `yaml:"goals"`
	Personal []Milestone `yaml:"personal"`
}

type Goal struct {
	Title string `yaml:"title"`
	Body  string `yaml:"body"`
}

// Brand replaces the laptop-and-phone mockup for projects that aren't apps
// (template collections, this site). Paths are under static/.
type Brand struct {
	Logo     string `yaml:"logo"`      // full lockup image (light backgrounds)
	LogoDark string `yaml:"logo_dark"` // the same for dark backgrounds
	Icon     string `yaml:"icon"`      // a square service icon, shown with Label
	Label    string `yaml:"label"`     // product name next to Icon
	Alt      string `yaml:"alt"`       // what the logo says, when there's no Label
	Wide     bool   `yaml:"wide"`      // a long, thin logo: shown wider so its text stays legible
	Wordmark bool   `yaml:"wordmark"`  // the site's own conca+n8 mark
}

// Preview tells tools/shots what to capture for a project's laptop-and-phone
// mockup. The site only validates it; the screenshots are committed files.
type Preview struct {
	URL      string   `yaml:"url"`       // page to capture; defaults to the project's url
	Click    []string `yaml:"click"`     // CSS selectors to click first, in order
	Ready    string   `yaml:"ready"`     // CSS selector to wait for before capturing
	Wait     int      `yaml:"wait"`      // extra settle time in ms
	Skip     bool     `yaml:"skip"`      // don't capture this project
	Login    string   `yaml:"login"`     // endpoint to sign in at first (credentials from $SHOTS_LOGIN)
	Manual   bool     `yaml:"manual"`    // capture only with -only (e.g. a local dev server)
	CSS      string   `yaml:"css"`       // added to the page before the capture
	ThemeKey string   `yaml:"theme_key"` // localStorage key the app keeps "light"/"dark" in
}

// Milestone is one roadmap item. Status is done, now, next or later.
type Milestone struct {
	Title  string `yaml:"title"`
	When   string `yaml:"when"`
	Status string `yaml:"status"`
	Detail string `yaml:"detail"`
}

type Project struct {
	Title    string      `yaml:"title"`
	Group    string      `yaml:"group"`
	Order    int         `yaml:"order"`
	Featured bool        `yaml:"featured"`
	Summary  string      `yaml:"summary"`
	Why      string      `yaml:"why"`
	Status   string      `yaml:"status"`
	URL      string      `yaml:"url"`
	Repo     string      `yaml:"repo"`      // owner/name, public repos only
	RepoNote string      `yaml:"repo_note"` // shown instead of a repo link
	Stack    []string    `yaml:"stack"`
	Roadmap  []Milestone `yaml:"roadmap"`
	// RoadmapPage false keeps the roadmap off /roadmap/; the project page still shows it.
	RoadmapPage *bool    `yaml:"roadmap_page"`
	Preview     *Preview `yaml:"preview"` // how tools/shots captures the mockup screenshots
	Brand       *Brand   `yaml:"brand"`   // shown instead of a mockup: a logo, icon or the site's wordmark

	Slug   string        `yaml:"-"`
	Body   template.HTML `yaml:"-"`
	GH     *RepoInfo     `yaml:"-"`
	Shots  bool          `yaml:"-"` // static/img/projects/<slug>-{desktop,mobile}.webp exist
	Dark   bool          `yaml:"-"` // and the -dark.webp versions too
	Lang   string        `yaml:"-"` // language the text came in
	Prefix string        `yaml:"-"`
}

type Note struct {
	Title   string    `yaml:"title"`
	Date    time.Time `yaml:"date"`
	Summary string    `yaml:"summary"`
	Tags    []string  `yaml:"tags"`
	Draft   bool      `yaml:"draft"`

	Slug   string        `yaml:"-"`
	Body   template.HTML `yaml:"-"`
	Lang   string        `yaml:"-"`
	Prefix string        `yaml:"-"`
}

// Page is a free-form Markdown page served at /<slug>/.
type Page struct {
	Title   string `yaml:"title"`
	Summary string `yaml:"summary"`
	Nav     bool   `yaml:"nav"`
	NavText string `yaml:"nav_label"` // shorter header label; defaults to Title
	Order   int    `yaml:"order"`
	Draft   bool   `yaml:"draft"`

	Slug   string        `yaml:"-"`
	Body   template.HTML `yaml:"-"`
	Lang   string        `yaml:"-"`
	Prefix string        `yaml:"-"`
}

func (p *Project) Path() string { return p.Prefix + "/projects/" + p.Slug + "/" }
func (n *Note) Path() string    { return n.Prefix + "/notes/" + n.Slug + "/" }
func (p *Page) Path() string    { return p.Prefix + "/" + p.Slug + "/" }

// Languages the site is built in. English is the source; every other language
// is an overlay of optional *.<lang>.yaml / *.<lang>.md files next to it.
var Languages = []string{"en", "ja"}

func prefixFor(lang string) string {
	if lang == "en" {
		return ""
	}
	return "/" + lang
}

// Load reads content/ under root in one language. Drafts are dropped unless
// drafts is true.
//
// For a language other than English, a translation file is decoded on top of
// the English one: site.ja.yaml over site.yaml, kintsugi.ja.md over
// kintsugi.md. Fields it leaves out keep their English values (lists are
// replaced whole), and a translated Markdown file may leave its body empty to
// keep the English body. Anything without a translation is tagged lang="en" on
// the page.
func Load(root string, drafts bool, lang string) (*Content, error) {
	dir := filepath.Join(root, "content")
	prefix := prefixFor(lang)
	c := &Content{Lang: lang, Prefix: prefix, Langs: map[string]string{}}
	for name, dst := range map[string]any{
		"site":    &c.Site,
		"cloud":   &c.Cloud,
		"roadmap": &c.Roadmap,
	} {
		if err := readYAML(filepath.Join(dir, name+".yaml"), dst); err != nil {
			return nil, err
		}
		c.Langs[name] = "en"
		if lang == "en" {
			continue
		}
		tr := filepath.Join(dir, name+"."+lang+".yaml")
		if _, err := os.Stat(tr); err == nil {
			if err := readYAML(tr, dst); err != nil {
				return nil, err
			}
			c.Langs[name] = lang
		}
	}

	md := func(sub string, fn func(slug, lang string, fms [][]byte, body template.HTML) error) error {
		return eachMarkdown(filepath.Join(dir, sub), lang, prefix, fn)
	}
	err := md("projects", func(slug, l string, fms [][]byte, body template.HTML) error {
		p := &Project{Slug: slug, Body: body, Lang: l, Prefix: prefix}
		c.Projects = append(c.Projects, p)
		return decodeAll(fms, p)
	})
	if err != nil {
		return nil, err
	}
	err = md("notes", func(slug, l string, fms [][]byte, body template.HTML) error {
		n := &Note{Slug: slug, Body: body, Lang: l, Prefix: prefix}
		if err := decodeAll(fms, n); err != nil {
			return err
		}
		if !n.Draft || drafts {
			c.Notes = append(c.Notes, n)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	err = md("pages", func(slug, l string, fms [][]byte, body template.HTML) error {
		p := &Page{Slug: slug, Body: body, Lang: l, Prefix: prefix}
		if err := decodeAll(fms, p); err != nil {
			return err
		}
		if !p.Draft || drafts {
			c.Pages = append(c.Pages, p)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	for _, p := range c.Projects {
		img := func(name string) bool {
			return fileExists(filepath.Join(root, "static", "img", "projects", p.Slug+"-"+name+".webp"))
		}
		p.Shots = img("desktop") && img("mobile")
		p.Dark = p.Shots && img("desktop-dark") && img("mobile-dark")
	}
	sort.SliceStable(c.Projects, func(i, j int) bool { return c.Projects[i].Order < c.Projects[j].Order })
	sort.SliceStable(c.Notes, func(i, j int) bool { return c.Notes[i].Date.After(c.Notes[j].Date) })
	sort.SliceStable(c.Pages, func(i, j int) bool { return c.Pages[i].Order < c.Pages[j].Order })
	return c, c.validate()
}

func (c *Content) validate() error {
	groups := map[string]bool{}
	for _, g := range c.Site.Groups {
		groups[g.ID] = true
	}
	for _, p := range c.Projects {
		if p.Title == "" || p.Summary == "" {
			return fmt.Errorf("project %s: title and summary are required", p.Slug)
		}
		if !groups[p.Group] {
			return fmt.Errorf("project %s: unknown group %q (define it in site.yaml)", p.Slug, p.Group)
		}
		for _, m := range p.Roadmap {
			if err := checkStatus(m); err != nil {
				return fmt.Errorf("project %s: %w", p.Slug, err)
			}
		}
	}
	for _, m := range c.Roadmap.Personal {
		if err := checkStatus(m); err != nil {
			return fmt.Errorf("roadmap.yaml: %w", err)
		}
	}
	return nil
}

func checkStatus(m Milestone) error {
	switch m.Status {
	case "done", "now", "next", "later":
		return nil
	}
	return fmt.Errorf("milestone %q: status must be done, now, next or later, not %q", m.Title, m.Status)
}

// OnRoadmapPage reports whether the project is listed on /roadmap/.
func (p *Project) OnRoadmapPage() bool {
	return len(p.Roadmap) > 0 && (p.RoadmapPage == nil || *p.RoadmapPage)
}

// ProjectsIn returns the projects of one group, in order.
func (c *Content) ProjectsIn(group string) []*Project {
	var out []*Project
	for _, p := range c.Projects {
		if p.Group == group {
			out = append(out, p)
		}
	}
	return out
}

func (c *Content) Featured() []*Project {
	var out []*Project
	for _, p := range c.Projects {
		if p.Featured {
			out = append(out, p)
		}
	}
	return out
}

// Repos lists the public repos to enrich from the GitHub API.
func (c *Content) Repos() []string {
	var out []string
	for _, p := range c.Projects {
		if p.Repo != "" {
			out = append(out, p.Repo)
		}
	}
	return out
}

func readYAML(path string, dst any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := decodeStrict(b, dst); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

// decodeStrict rejects unknown keys, so a typo in hand-edited content fails the
// build instead of silently vanishing.
func decodeStrict(b []byte, dst any) error {
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	err := dec.Decode(dst)
	if err == io.EOF {
		return nil // empty document
	}
	return err
}

// decodeAll decodes each front matter block onto dst in turn: the original,
// then its translation.
func decodeAll(fms [][]byte, dst any) error {
	for _, fm := range fms {
		if err := decodeStrict(fm, dst); err != nil {
			return err
		}
	}
	return nil
}

// eachMarkdown calls fn for every English .md file in dir with its slug, the
// language its text came in, front matter and rendered body. When lang isn't
// English and <slug>.<lang>.md exists, its front matter is passed after the
// English one's (so fn decodes it on top) and its body, if any, replaces the
// English body; an English body under a translated title is tagged lang="en".
// Internal links in bodies get the language prefix. A missing
// dir is fine.
func eachMarkdown(dir, lang, prefix string, fn func(slug, lang string, fms [][]byte, body template.HTML) error) error {
	files, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		slug := strings.TrimSuffix(filepath.Base(f), ".md")
		if strings.Contains(slug, ".") {
			if l := slug[strings.LastIndex(slug, ".")+1:]; !slices.Contains(Languages, l) || l == "en" {
				return fmt.Errorf("%s: unknown language suffix %q", f, l)
			}
			if _, err := os.Stat(strings.TrimSuffix(f, slug[strings.LastIndex(slug, "."):]+".md") + ".md"); err != nil {
				return fmt.Errorf("%s: translation has no English original", f)
			}
			continue // a translation; handled with its original
		}
		fm, body, err := readMarkdown(f)
		if err != nil {
			return err
		}
		got, bodyLang := "en", "en"
		var trFM []byte
		if lang != "en" {
			tr := filepath.Join(dir, slug+"."+lang+".md")
			if _, err := os.Stat(tr); err == nil {
				tfm, tbody, err := readMarkdown(tr)
				if err != nil {
					return err
				}
				trFM, got = tfm, lang
				if strings.TrimSpace(string(tbody)) != "" {
					body, bodyLang = tbody, lang
				}
			}
		}
		fms := [][]byte{fm}
		if trFM != nil {
			fms = append(fms, trFM)
		}
		html := localizeLinks(markdown(string(body)), prefix)
		if bodyLang != got && html != "" { // translated front matter, English body
			html = `<div lang="en">` + html + `</div>`
		}
		if err := fn(slug, got, fms, html); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
	}
	return nil
}

func readMarkdown(f string) (fm, body []byte, err error) {
	b, err := os.ReadFile(f)
	if err != nil {
		return nil, nil, err
	}
	fm, body, err = splitFrontMatter(b)
	if err != nil {
		return nil, nil, fmt.Errorf("%s: %w", f, err)
	}
	return fm, body, nil
}

func splitFrontMatter(b []byte) (fm, body []byte, err error) {
	s := strings.ReplaceAll(string(b), "\r\n", "\n")
	if !strings.HasPrefix(s, "---\n") {
		return nil, nil, fmt.Errorf("missing front matter (file must start with ---)")
	}
	rest := s[len("---\n"):]
	end := strings.Index(rest, "\n---\n")
	if end < 0 {
		if strings.HasSuffix(rest, "\n---") {
			return []byte(strings.TrimSuffix(rest, "\n---")), nil, nil
		}
		return nil, nil, fmt.Errorf("unterminated front matter")
	}
	return []byte(rest[:end]), []byte(rest[end+len("\n---\n"):]), nil
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}
