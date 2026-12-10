package profile

import (
	"encoding/xml"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/ccn8-caleb/concatn8.com/internal/site"
)

// TestRender builds the profile from the real content: every project in a
// group gets a chip linking to its repository (or its page here when it has
// no public one), every image the README uses is
// rendered in both themes, and every image is well-formed SVG with its text
// drawn as outlines and an accessible name.
func TestRender(t *testing.T) {
	c, err := site.Load("../..", false, "en")
	if err != nil {
		t.Fatal(err)
	}
	files, err := Render(c)
	if err != nil {
		t.Fatal(err)
	}
	readme := files["README.md"]
	if readme == "" {
		t.Fatal("no README.md")
	}
	base := strings.TrimSuffix(c.Site.BaseURL, "/")
	for _, g := range c.Site.Groups {
		for _, p := range c.ProjectsIn(g.ID) {
			want := base + p.Path()
			if p.Repo != "" {
				want = "https://github.com/" + p.Repo
			}
			if !strings.Contains(readme, `href="`+want+`"`) {
				t.Errorf("README has no link to %s for %s", want, p.Title)
			}
		}
	}

	used := map[string]bool{}
	for _, m := range regexp.MustCompile(`(?:src|srcset)="(assets/[^"]+)"`).FindAllStringSubmatch(readme, -1) {
		used[m[1]] = true
		if _, ok := files[m[1]]; !ok {
			t.Errorf("README uses %s, which wasn't rendered", m[1])
		}
	}
	for name, svg := range files {
		if !strings.HasSuffix(name, ".svg") {
			continue
		}
		if !used[name] {
			t.Errorf("%s is rendered but the README doesn't use it", name)
		}
		checkSVG(t, name, svg)
	}

	// GitHub's themed-picture script replaces the whole media of a source
	// containing "prefers-color-scheme: light" or "…: dark" (see picture),
	// so a source that also checks the width must not contain either.
	for _, m := range regexp.MustCompile(`<source media="([^"]+)"`).FindAllStringSubmatch(readme, -1) {
		if strings.Contains(m[1], "width") && regexp.MustCompile(`prefers-color-scheme: (light|dark)`).MatchString(m[1]) {
			t.Errorf("GitHub's theme switch would drop the width from %q", m[1])
		}
	}
}

func checkSVG(t *testing.T, name, svg string) {
	t.Helper()
	d := xml.NewDecoder(strings.NewReader(svg))
	title := false
	for {
		tok, err := d.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Errorf("%s: not well-formed: %v", name, err)
			return
		}
		if se, ok := tok.(xml.StartElement); ok {
			switch se.Name.Local {
			case "text", "tspan", "image", "style":
				// Text must be outlines (no web fonts on GitHub), and
				// nothing may be loaded from outside the file.
				t.Errorf("%s: has a <%s> element", name, se.Name.Local)
			case "title":
				title = true
			}
		}
	}
	if !title {
		t.Errorf("%s: no <title>", name)
	}
}

func TestWrap(t *testing.T) {
	fs, err := loadFonts()
	if err != nil {
		t.Fatal(err)
	}
	s := style{fs.body, fs.fallback, 15, 0}
	text := "Break Japanese sentences into their parts, match grammar patterns, and drill them."
	lines, err := s.wrap(text, 200)
	if err != nil {
		t.Fatal(err)
	}
	if len(lines) < 2 {
		t.Fatalf("got %d line(s), want the text wrapped", len(lines))
	}
	for _, l := range lines {
		if w, _ := s.width(l); w > 200 && strings.Contains(l, " ") {
			t.Errorf("line %q is %.0fpx, wider than 200", l, w)
		}
	}
	if got := strings.Join(lines, " "); got != text {
		t.Errorf("wrapping changed the text: %q", got)
	}
}

// A character no font has is an error, not a gap in the image.
func TestMissingGlyph(t *testing.T) {
	fs, err := loadFonts()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := (style{fs.body, fs.fallback, 15, 0}).width("snow ☃"); err == nil {
		t.Error("want an error for a character no font has")
	}
	// The arrow is drawn, so it's fine.
	if _, err := (style{fs.body, fs.fallback, 15, 0}).width("VM → Kubernetes"); err != nil {
		t.Error(err)
	}
}

// Write replaces the generated files, removes images the README no longer
// uses, and leaves everything outside assets/*.svg alone.
func TestWrite(t *testing.T) {
	c, err := site.Load("../..", false, "en")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{
		"assets/old-card-light.svg": "<svg/>",
		"assets/photo.png":          "png",
		"LICENSE":                   "mine",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	paths, err := Write(c, dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range paths {
		if _, err := os.Stat(filepath.Join(dir, p)); err != nil {
			t.Errorf("%s wasn't written: %v", p, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "assets/old-card-light.svg")); !os.IsNotExist(err) {
		t.Error("an SVG the README doesn't use was kept")
	}
	for _, keep := range []string{"assets/photo.png", "LICENSE"} {
		if _, err := os.Stat(filepath.Join(dir, keep)); err != nil {
			t.Errorf("%s was removed: %v", keep, err)
		}
	}
}
