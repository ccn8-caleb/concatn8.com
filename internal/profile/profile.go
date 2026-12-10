// Package profile renders the GitHub profile README (github.com/ccn8-caleb)
// from the site's content. It's a landing page, not a second portfolio: the
// site's banner, availability and highlights, a way into the portfolio, and
// a compact list of the projects that leads to their repositories, drawn in
// the site's palette and fonts.
//
// GitHub shows a profile README without CSS or web fonts, so everything
// styled is an SVG image (light and dark, picked by <picture>), with the text
// as outlines.
package profile

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ccn8-caleb/concatn8.com/internal/site"
)

// Files are a rendered profile: README.md and assets/*.svg, by path
// relative to the profile repository's root.
type Files map[string]string

// Render builds the profile from English content.
func Render(c *site.Content) (Files, error) {
	fs, err := loadFonts()
	if err != nil {
		return nil, err
	}
	s := c.Site
	base := strings.TrimSuffix(s.BaseURL, "/")
	files := Files{}
	var readme strings.Builder
	w := func(format string, a ...any) { fmt.Fprintf(&readme, format, a...) }

	// image renders one image in both themes, at one size for every screen.
	image := func(name string, draw func(theme) (string, error)) error {
		for _, t := range themes {
			svg, err := draw(t)
			if err != nil {
				return fmt.Errorf("%s (%s): %w", name, t.name, err)
			}
			files["assets/"+name+"-"+t.name+".svg"] = svg
		}
		return nil
	}
	// sized renders one image in both themes for each layout: desktop and
	// phone.
	sized := func(name string, draw func(theme, layout) (string, error)) error {
		for _, l := range layouts {
			if err := image(name+l.name, func(t theme) (string, error) { return draw(t, l) }); err != nil {
				return err
			}
		}
		return nil
	}

	w("<!-- Generated from concatn8.com's content (github.com/%s, `go run . profile`)\n", s.SourceRepo)
	w("     after each deployment of the site. Edit the content there; edits here are overwritten. -->\n\n")

	// Banner.
	eyebrow := s.Title + " · " + s.Location
	if err := sized("hero", func(t theme, l layout) (string, error) { return hero(fs, t, l, eyebrow, s.Name, plain(s.Tagline)) }); err != nil {
		return nil, err
	}
	w("<a href=\"%s/\">%s</a>\n\n", base, picture("hero", s.Name+", "+eyebrow+". "+plain(s.Tagline), true))

	// Availability, and buttons into the portfolio. GitHub is where this
	// is shown, so the site's GitHub button becomes the portfolio's.
	linkedIn := ""
	for _, l := range s.Links {
		if l.Icon == "linkedin" {
			linkedIn = l.URL
		}
	}
	if linkedIn == "" {
		return nil, fmt.Errorf("content/site.yaml: the profile needs a link with icon: linkedin")
	}
	if s.Status != "" {
		if err := sized("status", func(t theme, l layout) (string, error) { return status(fs, t, l, plain(s.Status)) }); err != nil {
			return nil, err
		}
		// Its own paragraph, so there's a line's space before the buttons.
		w("<p><a href=\"%s\">%s</a></p>\n\n", linkedIn, picture("status", plain(s.Status), true))
	}
	w("<p>\n")
	for _, b := range []struct {
		name, label, href string
		primary           bool
	}{
		{"button-portfolio", "View the portfolio", base + "/", true},
		{"button-cloud", "See my cloud work", base + "/cloud/", false},
		{"button-linkedin", "LinkedIn", linkedIn, false},
	} {
		if err := image(b.name, func(t theme) (string, error) { return button(fs, t, b.label, b.primary) }); err != nil {
			return nil, err
		}
		w("  <a href=\"%s\">%s</a>\n", b.href, picture(b.name, b.label, false))
	}
	w("</p>\n\n")

	// Highlights.
	if len(s.Highlights) > 0 {
		var hs []highlight
		for _, h := range s.Highlights {
			hs = append(hs, highlight{plain(h.Value), plain(h.Label)})
		}
		if err := sized("highlights", func(t theme, l layout) (string, error) { return highlights(fs, t, l, hs) }); err != nil {
			return nil, err
		}
		var alt []string
		for _, h := range hs {
			alt = append(alt, h.value+": "+h.label)
		}
		w("<a href=\"%s/\">%s</a>\n\n", base, picture("highlights", strings.Join(alt, "; "), true))
	}

	// Projects, by the site's groups: a chip each, leading to the
	// repository (or to the project's page when there's no public one).
	for _, g := range s.Groups {
		ps := c.ProjectsIn(g.ID)
		if len(ps) == 0 {
			continue
		}
		if err := sized("label-"+g.ID, func(t theme, l layout) (string, error) { return label(fs, t, l, g.Title) }); err != nil {
			return nil, err
		}
		w("%s\n\n", picture("label-"+g.ID, g.Title, true))
		w("<p>\n")
		for _, p := range ps {
			group, slug := p.Group, p.Slug
			href := base + p.Path()
			where := strings.TrimPrefix(strings.TrimPrefix(href, "https://"), "http://")
			if p.Repo != "" {
				href, where = "https://github.com/"+p.Repo, p.Repo
			}
			ch := chip{title: p.Title, where: where, status: p.Status,
				tint: func(t theme) tint { return t.tint(group, slug) }}
			name := "project-" + p.Slug
			if err := sized(name, func(t theme, l layout) (string, error) { return projectChip(fs, t, l, ch) }); err != nil {
				return nil, err
			}
			w("  <a href=\"%s\">%s</a>\n", href, picture(name, p.Title+": "+plain(p.Summary), true))
		}
		w("</p>\n\n")
	}

	more := "The full story, case studies and roadmap are on concatn8.com →"
	if err := sized("link-portfolio", func(t theme, l layout) (string, error) { return link(fs, t, l, more) }); err != nil {
		return nil, err
	}
	w("<p><a href=\"%s/\">%s</a></p>\n", base, picture("link-portfolio", more, true))
	files["README.md"] = readme.String()
	return files, nil
}

// picture is an image in both themes: GitHub picks the dark one when the
// viewer's color scheme is dark. A sized image also has a phone set, picked
// on narrow screens (the first matching <source> wins, so they come first).
//
// A signed-in viewer can fix GitHub's theme to light or dark. GitHub's
// themed-picture script then rewrites every <source> whose media contains
// "prefers-color-scheme: dark" (or light, with that one space) to match
// always or never, dropping the rest of the query. The phone sources spell
// it without the space, so the script leaves them alone and they keep
// their width: desktop shows the desktop images in every theme setting.
// The cost: on a phone, a fixed GitHub theme that differs from the phone's
// own light/dark setting gets the phone's.
const phoneDark = "(prefers-color-scheme:dark)"

func picture(name, alt string, sized bool) string {
	var b strings.Builder
	b.WriteString("<picture>")
	if sized {
		for _, l := range layouts {
			if l.media != "" {
				fmt.Fprintf(&b, `<source media="%s and %s" srcset="assets/%s%s-dark.svg">`, l.media, phoneDark, name, l.name)
				fmt.Fprintf(&b, `<source media="%s" srcset="assets/%s%s-light.svg">`, l.media, name, l.name)
			}
		}
	}
	fmt.Fprintf(&b, `<source media="(prefers-color-scheme: dark)" srcset="assets/%s-dark.svg"><img alt="%s" src="assets/%s-light.svg"></picture>`,
		name, html.EscapeString(alt), name)
	return b.String()
}

// Write renders the profile into dir, the profile repository's checkout. It
// writes README.md and its images, and removes any other SVG in assets/,
// which is the generator's own folder: an image the README stopped using
// would otherwise linger. Every other file is left alone.
func Write(c *site.Content, dir string) ([]string, error) {
	files, err := Render(c)
	if err != nil {
		return nil, err
	}
	var paths []string
	for p := range files {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		full := filepath.Join(dir, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(full, []byte(files[p]), 0o644); err != nil {
			return nil, err
		}
	}
	old, err := filepath.Glob(filepath.Join(dir, "assets", "*.svg"))
	if err != nil {
		return nil, err
	}
	for _, f := range old {
		if _, ok := files["assets/"+filepath.Base(f)]; !ok {
			if err := os.Remove(f); err != nil {
				return nil, err
			}
		}
	}
	return paths, nil
}
