// Package profile renders the GitHub profile README (github.com/ccn8-caleb)
// from the site's content, so the profile reads as the site's front page:
// the same name, tagline, highlights and project groups, drawn in the
// site's palette and fonts.
//
// GitHub shows a profile README without CSS or web fonts, so everything
// styled is an SVG image (light and dark, picked by <picture>), with the text
// as outlines. Each image links to its page on the site.
package profile

import (
	"fmt"
	"html"
	"net/url"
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

	// image renders one image in both themes.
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

	w("<!-- Generated from concatn8.com's content by `go run . profile` in\n")
	w("     github.com/%s. Edit the content there and regenerate; edits here are overwritten. -->\n\n", s.SourceRepo)

	// Banner.
	eyebrow := s.Title + " · " + s.Location
	if err := image("hero", func(t theme) (string, error) { return hero(fs, t, eyebrow, s.Name, plain(s.Tagline)) }); err != nil {
		return nil, err
	}
	w("<a href=\"%s/\">%s</a>\n\n", base, picture("hero", s.Name+", "+eyebrow+". "+plain(s.Tagline), ` width="100%"`))

	w("%s\n\n", strings.TrimSpace(s.Intro))

	// Availability and the hero's buttons. GitHub is where this is shown,
	// so its button points to the site instead.
	linkedIn := ""
	for _, l := range s.Links {
		if l.Icon == "linkedin" {
			linkedIn = l.URL
		}
	}
	if linkedIn == "" {
		return nil, fmt.Errorf("content/site.yaml: the profile needs a link with icon: linkedin")
	}
	w("<p>\n")
	if s.Status != "" {
		if err := image("status", func(t theme) (string, error) { return status(fs, t, plain(s.Status)) }); err != nil {
			return nil, err
		}
		w("  <a href=\"%s\">%s</a><br>\n", linkedIn, picture("status", plain(s.Status), ""))
	}
	for _, b := range []struct {
		name, label, href string
		primary           bool
	}{
		{"button-cloud", "See my cloud work", base + "/cloud/", true},
		{"button-site", "concatn8.com", base + "/", false},
		{"button-linkedin", "LinkedIn", linkedIn, false},
	} {
		if err := image(b.name, func(t theme) (string, error) { return button(fs, t, b.label, b.primary) }); err != nil {
			return nil, err
		}
		w("  <a href=\"%s\">%s</a>\n", b.href, picture(b.name, b.label, ""))
	}
	w("</p>\n\n")

	// Highlights.
	if len(s.Highlights) > 0 {
		var hs []highlight
		for _, h := range s.Highlights {
			hs = append(hs, highlight{plain(h.Value), plain(h.Label)})
		}
		if err := image("highlights", func(t theme) (string, error) { return highlights(fs, t, hs) }); err != nil {
			return nil, err
		}
		var alt []string
		for _, h := range hs {
			alt = append(alt, h.value+": "+h.label)
		}
		w("<a href=\"%s/\">%s</a>\n\n", base, picture("highlights", strings.Join(alt, "; "), ` width="100%"`))
	}

	// Project groups: a heading, the blurb, and a card per project.
	for _, g := range s.Groups {
		ps := c.ProjectsIn(g.ID)
		if len(ps) == 0 {
			continue
		}
		if err := image("heading-"+g.ID, func(t theme) (string, error) { return heading(fs, t, g.Title) }); err != nil {
			return nil, err
		}
		w("<a href=\"%s/projects/\">%s</a>\n\n", base, picture("heading-"+g.ID, g.Title, ` width="100%"`))
		w("%s\n\n", strings.TrimSpace(g.Blurb))

		cards := make([]card, len(ps))
		for i, p := range ps {
			group, slug := p.Group, p.Slug
			cards[i] = card{
				title:   p.Title,
				summary: plain(p.Summary),
				status:  p.Status,
				foot:    foot(p),
				tint:    func(t theme) tint { return t.tint(group, slug) },
			}
		}
		lines, h, err := cardLayout(fs, cards)
		if err != nil {
			return nil, err
		}
		w("<p>\n")
		for i, p := range ps {
			name := "card-" + p.Slug
			if err := image(name, func(t theme) (string, error) { return projectCard(fs, t, cards[i], lines[i], h) }); err != nil {
				return nil, err
			}
			w("  <a href=\"%s%s\">%s</a>\n", base, p.Path(), picture(name, p.Title+": "+plain(p.Summary), ` width="49%"`))
		}
		w("</p>\n\n")
	}

	w("<p><a href=\"%s/\">More on concatn8.com: cloud work, roadmap and notes →</a></p>\n", base)
	files["README.md"] = readme.String()
	return files, nil
}

// foot is a card's bottom-line text: where the project lives.
func foot(p *site.Project) string {
	switch {
	case p.URL != "":
		if u, err := url.Parse(p.URL); err == nil && u.Host != "" {
			return u.Host
		}
		return p.URL
	case p.Repo != "":
		return "github.com/" + p.Repo
	default:
		return plain(p.RepoNote)
	}
}

// picture is an image in both themes: GitHub picks the dark one when the
// viewer's color scheme is dark.
func picture(name, alt, attrs string) string {
	return fmt.Sprintf(`<picture><source media="(prefers-color-scheme: dark)" srcset="assets/%s-dark.svg"><img alt="%s" src="assets/%s-light.svg"%s></picture>`,
		name, html.EscapeString(alt), name, attrs)
}

// Write renders the profile into dir, the profile repository's checkout. It
// writes README.md and its images, and leaves every other file alone.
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
	return paths, nil
}
