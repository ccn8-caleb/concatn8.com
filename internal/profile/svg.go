package profile

import (
	"fmt"
	"html"
	"math"
	"strings"
)

// theme is the site's palette (static/css/site.css :root and its dark
// values). Keep the two in step when the site's colors change.
type theme struct {
	name                               string // light or dark
	bg, surface, text, muted, line     string
	accent, accentBright, accentSoft   string
	accent2, accent2Soft, gold, goldSo string
	glow1, glow2                       string // rgb(... / a) as CSS writes them
}

var themes = []theme{
	{
		name: "light", bg: "#fbfbfa", surface: "#ffffff", text: "#1d1f24", muted: "#5d6270", line: "#e3e4e8",
		accent: "#4d7c0f", accentBright: "#84cc16", accentSoft: "#ecfccb",
		accent2: "#7c3aed", accent2Soft: "#ede9fe", gold: "#8f6512", goldSo: "#f6eedb",
		glow1: "rgb(132 204 22 / 0.20)", glow2: "rgb(124 58 237 / 0.10)",
	},
	{
		name: "dark", bg: "#13151a", surface: "#1a1d24", text: "#e6e7eb", muted: "#9aa0ad", line: "#2a2e38",
		accent: "#a3e635", accentBright: "#a3e635", accentSoft: "#1e2a0f",
		accent2: "#b69cff", accent2Soft: "#282040", gold: "#e3b65f", goldSo: "#352c1b",
		glow1: "rgb(163 230 53 / 0.09)", glow2: "rgb(167 139 250 / 0.12)",
	},
}

// tint is a project's color, as the site's .g-* and .p-* classes set it.
type tint struct{ fg, bright, soft string }

func (t theme) tint(group, slug string) tint {
	switch {
	case slug == "kintsugi":
		return tint{t.gold, t.gold, t.goldSo}
	case group == "japanese":
		return tint{t.accent2, t.accent2, t.accent2Soft}
	default:
		return tint{t.accent, t.accentBright, t.accentSoft}
	}
}

// Width of the full-width images, in px: GitHub's profile README column on
// desktop (846px in any window 1280px or wider, measured December 2026). The
// images are shown at their own size, so on desktop they're drawn 1:1, which
// keeps small text and 1px lines sharp; narrower screens scale them down.
const width = 846.0

// canvas collects an SVG's elements.
type canvas struct {
	w, h  float64
	title string // the image's accessible name
	defs  strings.Builder
	body  strings.Builder
	ids   map[string]string // glyph key to its id in defs
}

func (c *canvas) add(format string, a ...any) { fmt.Fprintf(&c.body, format+"\n", a...) }
func (c *canvas) def(format string, a ...any) { fmt.Fprintf(&c.defs, format+"\n", a...) }

func (c *canvas) String() string {
	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%s" height="%s" viewBox="0 0 %s %s" role="img" aria-label="%s">`+"\n",
		num(c.w), num(c.h), num(c.w), num(c.h), html.EscapeString(c.title))
	fmt.Fprintf(&b, "<title>%s</title>\n", html.EscapeString(c.title))
	if c.defs.Len() > 0 {
		b.WriteString("<defs>\n" + c.defs.String() + "</defs>\n")
	}
	b.WriteString(c.body.String())
	b.WriteString("</svg>\n")
	return b.String()
}

// text draws one line: each glyph's outline is defined once and placed
// with <use>, which keeps text-heavy images small.
func (c *canvas) text(s style, str string, x, y float64, fill string) error {
	gs, err := s.place(str, x, y)
	if err != nil {
		return err
	}
	if len(gs) == 0 {
		return nil
	}
	if c.ids == nil {
		c.ids = map[string]string{}
	}
	var b strings.Builder
	fmt.Fprintf(&b, `<g fill="%s">`, fill)
	for _, g := range gs {
		id, ok := c.ids[g.key]
		if !ok {
			d, err := g.d()
			if err != nil {
				return err
			}
			id = fmt.Sprintf("t%d", len(c.ids))
			c.ids[g.key] = id
			c.def(`<path id="%s" d="%s"/>`, id, d)
		}
		// The baseline on a whole pixel keeps horizontal strokes on the
		// pixel grid at 1:1 (outlines get no hinting). Horizontal positions
		// stay exact: rounding those makes the letter spacing uneven.
		fmt.Fprintf(&b, `<use href="#%s" x="%s" y="%s"/>`, id, num(g.x), num(math.Round(g.y)))
	}
	b.WriteString("</g>")
	c.add("%s", b.String())
	return nil
}

// rainbow is the site's top rule: lime, violet at 65%, gold.
func (c *canvas) rainbow(t theme, id string) {
	c.def(`<linearGradient id="%s" x1="0" x2="1" y1="0" y2="0"><stop offset="0" stop-color="%s"/><stop offset="0.65" stop-color="%s"/><stop offset="1" stop-color="%s"/></linearGradient>`,
		id, t.accentBright, t.accent2, t.gold)
}

// panel is a rounded box with the site's top rule, clipped to its corners.
func (c *canvas) panel(t theme, fill string) {
	c.rainbow(t, "rule")
	c.def(`<clipPath id="round"><rect width="%s" height="%s" rx="12"/></clipPath>`, num(c.w), num(c.h))
	c.add(`<g clip-path="url(#round)">`)
	c.add(`<rect width="%s" height="%s" fill="%s"/>`, num(c.w), num(c.h), fill)
	c.add(`<rect width="%s" height="3" fill="url(#rule)"/>`, num(c.w))
	c.add(`</g>`)
	c.add(`<rect x="0.5" y="0.5" width="%s" height="%s" rx="11.5" fill="none" stroke="%s"/>`, num(c.w-1), num(c.h-1), t.line)
}

// hero is the banner: the wordmark, the eyebrow, the name and the tagline,
// over the home page's two glows.
func hero(fs *fonts, t theme, eyebrow, name, tagline string) (string, error) {
	const pad = 44.0
	mark := style{fs.display, fs.fallback, 20, -0.02}
	eye := style{fs.mono, fs.fallback, 13.5, 0.06}
	big := style{fs.display, fs.fallback, 46, -0.03}
	tag := style{fs.body, fs.fallback, 20, 0}

	lines, err := tag.wrap(tagline, 640)
	if err != nil {
		return "", err
	}
	c := &canvas{w: width, title: name + ": " + eyebrow + ". " + tagline}
	yMark := pad + 14
	yEye := yMark + 54
	yName := yEye + 54
	yTag := yName + 44
	c.h = yTag + float64(len(lines)-1)*30 + pad

	c.panel(t, t.bg)
	c.def(`<radialGradient id="g1" cx="0.3" cy="0.45" r="0.45"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s" stop-opacity="0"/></radialGradient>`, rgb(t.glow1), rgb(t.glow1))
	c.def(`<radialGradient id="g2" cx="0.72" cy="0.6" r="0.45"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s" stop-opacity="0"/></radialGradient>`, rgb(t.glow2), rgb(t.glow2))
	c.add(`<g clip-path="url(#round)"><rect y="3" width="%s" height="%s" fill="url(#g1)" opacity="%s"/><rect y="3" width="%s" height="%s" fill="url(#g2)" opacity="%s"/></g>`,
		num(c.w), num(c.h-3), alpha(t.glow1), num(c.w), num(c.h-3), alpha(t.glow2))

	if err := wordmark(c, mark, t, pad, yMark); err != nil {
		return "", err
	}
	if err := c.text(eye, strings.ToUpper(eyebrow), pad, yEye, t.accent); err != nil {
		return "", err
	}
	if err := c.text(big, name, pad, yName, t.text); err != nil {
		return "", err
	}
	for i, l := range lines {
		if err := c.text(tag, l, pad, yTag+float64(i)*30, t.text); err != nil {
			return "", err
		}
	}
	return c.String(), nil
}

// wordmark draws conca+n8 with the site's drawn plus: two violet bars,
// 0.54em square, centered on the x-height.
func wordmark(c *canvas, s style, t theme, x, y float64) error {
	if err := c.text(s, "conca", x, y, t.text); err != nil {
		return err
	}
	w, err := s.width("conca")
	if err != nil {
		return err
	}
	x += w + s.track*s.size + 0.06*s.size
	side, bar := 0.54*s.size, 0.18*s.size
	mid := y - 0.36*s.size // about half the x-height above the baseline
	c.add(`<rect x="%s" y="%s" width="%s" height="%s" rx="1" fill="%s"/>`, num(x), num(mid-bar/2), num(side), num(bar), t.accent2)
	c.add(`<rect x="%s" y="%s" width="%s" height="%s" rx="1" fill="%s"/>`, num(x+side/2-bar/2), num(mid-side/2), num(bar), num(side), t.accent2)
	x += side + 0.06*s.size + s.track*s.size
	return c.text(s, "n8", x, y, t.text)
}

// highlight is one proof point.
type highlight struct{ value, label string }

// highlights is the home page's strip: four columns under the top rule,
// values alternating lime and violet.
func highlights(fs *fonts, t theme, hs []highlight) (string, error) {
	val := style{fs.display, fs.fallback, 19, -0.02}
	lab := style{fs.body, fs.fallback, 14, 0}
	const padX, padY = 20.0, 22.0
	col := width / float64(len(hs))
	wrapped := make([][]string, len(hs))
	maxLines := 0
	for i, h := range hs {
		l, err := lab.wrap(h.label, col-2*padX)
		if err != nil {
			return "", err
		}
		wrapped[i] = l
		maxLines = max(maxLines, len(l))
	}
	var title []string
	for _, h := range hs {
		title = append(title, h.value+": "+h.label)
	}
	c := &canvas{w: width, title: strings.Join(title, "; ")}
	c.h = padY + 22 + 12 + float64(maxLines)*20 + padY - 6
	c.panel(t, t.surface)
	for i, h := range hs {
		left := math.Round(float64(i) * col)
		x := left + padX
		if i > 0 {
			c.add(`<rect x="%s" y="3" width="1" height="%s" fill="%s"/>`, num(left), num(c.h-3), t.line)
		}
		color := t.accent
		if i%2 == 1 {
			color = t.accent2
		}
		if err := c.text(val, h.value, x, padY+20, color); err != nil {
			return "", err
		}
		for j, l := range wrapped[i] {
			if err := c.text(lab, l, x, padY+20+26+float64(j)*20, t.muted); err != nil {
				return "", err
			}
		}
	}
	return c.String(), nil
}

// label is a group's name in the site's .label style: small mono capitals,
// with the gradient underline.
func label(fs *fonts, t theme, title string) (string, error) {
	s := style{fs.mono, fs.fallback, 12.5, 0.06}
	c := &canvas{w: width, h: 30, title: title}
	c.rainbow(t, "rule")
	if err := c.text(s, strings.ToUpper(title), 0, 16, t.muted); err != nil {
		return "", err
	}
	c.add(`<rect y="24" width="32" height="2.5" rx="1.25" fill="url(#rule)"/>`)
	return c.String(), nil
}

// chip is one project in the repository list: its name and where it lives,
// with the group's stripe on the left and its status on the right.
type chip struct {
	title, where, status string
	tint                 func(theme) tint
}

// Chips sit two to a row at their own size: two of them plus the space
// between the images must fit the column, or the second one wraps.
const chipWidth = 419.0

func projectChip(fs *fonts, t theme, ch chip) (string, error) {
	name := style{fs.display, fs.fallback, 15, -0.01}
	where := style{fs.body, fs.fallback, 13, 0}
	pill := style{fs.strong, fs.fallback, 12, 0}
	tn := ch.tint(t)
	c := &canvas{w: chipWidth, h: 62, title: ch.title + " (" + ch.where + ")"}
	c.def(`<clipPath id="round"><rect width="%s" height="%s" rx="10"/></clipPath>`, num(c.w), num(c.h))
	c.add(`<g clip-path="url(#round)"><rect width="%s" height="%s" fill="%s"/><rect width="4" height="%s" fill="%s"/></g>`,
		num(c.w), num(c.h), t.surface, num(c.h), tn.bright)
	c.add(`<rect x="0.5" y="0.5" width="%s" height="%s" rx="9.5" fill="none" stroke="%s"/>`, num(c.w-1), num(c.h-1), t.line)
	if err := c.text(name, ch.title, 20, 27, t.text); err != nil {
		return "", err
	}
	if err := c.text(where, ch.where, 20, 46, t.muted); err != nil {
		return "", err
	}
	if ch.status != "" {
		w, err := pill.width(ch.status)
		if err != nil {
			return "", err
		}
		x := c.w - 16 - (w + 18)
		c.add(`<rect x="%s" y="20" width="%s" height="22" rx="11" fill="%s"/>`, num(x), num(w+18), tn.soft)
		if err := c.text(pill, ch.status, x+9, 35.5, tn.fg); err != nil {
			return "", err
		}
	}
	return c.String(), nil
}

// button is the site's .btn: outlined, or the lime gradient when primary.
func button(fs *fonts, t theme, label string, primary bool) (string, error) {
	s := style{fs.body, fs.fallback, 15, 0}
	fill, ink := t.surface, t.text
	if primary {
		s.face = fs.strong
		ink = "#172505"
	}
	w, err := s.width(label)
	if err != nil {
		return "", err
	}
	c := &canvas{w: math.Ceil(w + 2*17), h: 40, title: label}
	if primary {
		c.def(`<linearGradient id="lime" x1="0" y1="0" x2="1" y2="0.55"><stop offset="0" stop-color="#bef264"/><stop offset="1" stop-color="#84cc16"/></linearGradient>`)
		c.add(`<rect width="%s" height="40" rx="9" fill="url(#lime)"/>`, num(c.w))
	} else {
		c.add(`<rect x="0.5" y="0.5" width="%s" height="39" rx="8.5" fill="%s" stroke="%s"/>`, num(c.w-1), fill, t.line)
	}
	if err := c.text(s, label, 17, 25.5, ink); err != nil {
		return "", err
	}
	return c.String(), nil
}

// status is the home page's availability pill, with its green dot.
func status(fs *fonts, t theme, label string) (string, error) {
	s := style{fs.body, fs.fallback, 15, 0}
	w, err := s.width(label)
	if err != nil {
		return "", err
	}
	c := &canvas{w: math.Ceil(w + 12 + 9 + 10 + 15), h: 36, title: label}
	c.add(`<rect x="0.5" y="0.5" width="%s" height="35" rx="17.5" fill="%s" fill-opacity="0.10" stroke="%s" stroke-opacity="0.30"/>`, num(c.w-1), t.accent, t.accent)
	c.add(`<circle cx="16.5" cy="18" r="4.5" fill="%s"/>`, t.accent)
	if err := c.text(s, label, 31, 23, t.text); err != nil {
		return "", err
	}
	return c.String(), nil
}

// link is the site's text link (a in site.css): lime, with a thin underline
// set a little below the baseline. GitHub can't color a README's own links,
// so a link meant to look like the site's is an image.
func link(fs *fonts, t theme, label string) (string, error) {
	s := style{fs.body, fs.fallback, 16, 0}
	w, err := s.width(label)
	if err != nil {
		return "", err
	}
	c := &canvas{w: math.Ceil(w + 2), h: 26, title: label}
	if err := c.text(s, label, 1, 18, t.accent); err != nil {
		return "", err
	}
	c.add(`<rect x="1" y="%s" width="%s" height="1" fill="%s"/>`, num(18+0.18*16), num(w), t.accent)
	return c.String(), nil
}

// rgb and alpha split CSS's "rgb(r g b / a)", which SVG 1.1 renderers
// don't all read, into a color and an opacity.
func rgb(css string) string {
	in := strings.TrimSuffix(strings.TrimPrefix(css, "rgb("), ")")
	color, _, _ := strings.Cut(in, "/")
	return "rgb(" + strings.Join(strings.Fields(color), ",") + ")"
}

func alpha(css string) string {
	_, a, ok := strings.Cut(strings.TrimSuffix(css, ")"), "/")
	if !ok {
		return "1"
	}
	return strings.TrimSpace(a)
}
