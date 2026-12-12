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
	name                             string // light or dark
	bg, surface, text, muted, line   string
	accent, accentBright, accentSoft string
	accent2, accent2Soft, gold       string
	glow1, glow2                     string // rgb(... / a) as CSS writes them
}

var themes = []theme{
	{
		name: "light", bg: "#fbfbfa", surface: "#ffffff", text: "#1d1f24", muted: "#5d6270", line: "#e3e4e8",
		accent: "#4d7c0f", accentBright: "#84cc16", accentSoft: "#ecfccb",
		accent2: "#7c3aed", accent2Soft: "#ede9fe", gold: "#8f6512",
		glow1: "rgb(132 204 22 / 0.20)", glow2: "rgb(124 58 237 / 0.10)",
	},
	{
		name: "dark", bg: "#13151a", surface: "#1a1d24", text: "#e6e7eb", muted: "#9aa0ad", line: "#2a2e38",
		accent: "#a3e635", accentBright: "#a3e635", accentSoft: "#1e2a0f",
		accent2: "#b69cff", accent2Soft: "#282040", gold: "#e3b65f",
		glow1: "rgb(163 230 53 / 0.09)", glow2: "rgb(167 139 250 / 0.12)",
	},
}

// tint is a project's color, as the site's .g-* and .p-* classes set it.
// The status pill has its own pair: Kintsugi's is green, not gold.
type tint struct{ bright, pill, pillSoft string }

func (t theme) tint(group, slug string) tint {
	switch {
	case slug == "kintsugi":
		return tint{t.gold, t.accent, t.accentSoft}
	case group == "japanese":
		return tint{t.accent2, t.accent2, t.accent2Soft}
	default:
		return tint{t.accentBright, t.accent, t.accentSoft}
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

// layout is one set of image sizes. GitHub's README column is 846px on
// desktop but about 310–330px on a phone, where the desktop images would
// shrink to 40%, so phones get images drawn for their width (see picture).
type layout struct {
	name  string // file name suffix: "" for wide, "-narrow"
	media string // the <source> media query that picks it; "" for the default
	width float64

	pad, mark, eye, big, tag, tagLine float64 // hero: padding, then type sizes
	cols                              int     // highlight columns
	chipWidth                         float64 // chips: two to a row on desktop, one on a phone
	wrap                              float64 // widest a status pill or link may be; 0 for any
}

var (
	wide = layout{
		width: width,
		pad:   44, mark: 20, eye: 13.5, big: 46, tag: 20, tagLine: 30,
		cols: 4, chipWidth: chipWidth,
	}
	// narrow is drawn for the widest common phone column (Pixel 7: 330px;
	// iPhone 13: 308px, where it's shown at 93%).
	narrow = layout{
		name: "-narrow", media: "(max-width: 767px)", width: 330,
		pad: 22, mark: 17, eye: 11.5, big: 31, tag: 16.5, tagLine: 24,
		cols: 2, chipWidth: 330, wrap: 330,
	}
	layouts = []layout{wide, narrow}
)

// hero is the banner: the wordmark, the eyebrow, the name and the tagline,
// over the home page's two glows.
func hero(fs *fonts, t theme, l layout, eyebrow, name, tagline string) (string, error) {
	pad := l.pad
	k := l.big / 46 // vertical rhythm, relative to the desktop banner
	mark := style{fs.display, fs.fallback, l.mark, -0.02}
	eye := style{fs.mono, fs.fallback, l.eye, 0.06}
	big := style{fs.display, fs.fallback, l.big, -0.03}
	tag := style{fs.body, fs.fallback, l.tag, 0}

	// The eyebrow breaks at its " · " first, so "Tokyo, Japan" stays whole.
	var eyeLines []string
	for _, part := range strings.Split(strings.ToUpper(eyebrow), " · ") {
		if n := len(eyeLines); n > 0 {
			if w, err := eye.width(eyeLines[n-1] + " · " + part); err != nil {
				return "", err
			} else if w <= l.width-2*pad {
				eyeLines[n-1] += " · " + part
				continue
			}
		}
		ls, err := eye.wrap(part, l.width-2*pad)
		if err != nil {
			return "", err
		}
		eyeLines = append(eyeLines, ls...)
	}
	lines, err := tag.wrap(tagline, min(640, l.width-2*pad))
	if err != nil {
		return "", err
	}
	c := &canvas{w: l.width, title: name + ": " + eyebrow + ". " + tagline}
	yMark := pad + l.mark*0.7
	yEye := yMark + 54*k
	eyeLine := l.eye * 1.7
	yName := yEye + float64(len(eyeLines)-1)*eyeLine + 54*k
	yTag := yName + 44*k
	c.h = math.Round(yTag + float64(len(lines)-1)*l.tagLine + pad)

	c.panel(t, t.bg)
	c.def(`<radialGradient id="g1" cx="0.3" cy="0.45" r="0.45"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s" stop-opacity="0"/></radialGradient>`, rgb(t.glow1), rgb(t.glow1))
	c.def(`<radialGradient id="g2" cx="0.72" cy="0.6" r="0.45"><stop offset="0" stop-color="%s"/><stop offset="1" stop-color="%s" stop-opacity="0"/></radialGradient>`, rgb(t.glow2), rgb(t.glow2))
	c.add(`<g clip-path="url(#round)"><rect y="3" width="%s" height="%s" fill="url(#g1)" opacity="%s"/><rect y="3" width="%s" height="%s" fill="url(#g2)" opacity="%s"/></g>`,
		num(c.w), num(c.h-3), alpha(t.glow1), num(c.w), num(c.h-3), alpha(t.glow2))

	if err := wordmark(c, mark, t, pad, yMark); err != nil {
		return "", err
	}
	for i, e := range eyeLines {
		if err := c.text(eye, e, pad, yEye+float64(i)*eyeLine, t.accent); err != nil {
			return "", err
		}
	}
	if err := c.text(big, name, pad, yName, t.text); err != nil {
		return "", err
	}
	for i, ln := range lines {
		if err := c.text(tag, ln, pad, yTag+float64(i)*l.tagLine, t.text); err != nil {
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

// highlights is the home page's strip under the top rule, values
// alternating lime and violet: four across on desktop, two by two on a phone.
func highlights(fs *fonts, t theme, l layout, hs []highlight) (string, error) {
	val := style{fs.display, fs.fallback, 19, -0.02}
	lab := style{fs.body, fs.fallback, 14, 0}
	const padX, padY = 20.0, 22.0
	col := l.width / float64(l.cols)
	wrapped := make([][]string, len(hs))
	for i, h := range hs {
		w, err := lab.wrap(h.label, col-2*padX)
		if err != nil {
			return "", err
		}
		wrapped[i] = w
	}
	// Each row is as tall as its longest label.
	var rowTop []float64
	top := 0.0
	for r := 0; r*l.cols < len(hs); r++ {
		most := 0
		for i := r * l.cols; i < min(len(hs), (r+1)*l.cols); i++ {
			most = max(most, len(wrapped[i]))
		}
		rowTop = append(rowTop, top)
		top += math.Round(padY + 22 + 12 + float64(most)*20 + padY - 6)
	}
	var title []string
	for _, h := range hs {
		title = append(title, h.value+": "+h.label)
	}
	c := &canvas{w: l.width, h: top, title: strings.Join(title, "; ")}
	c.panel(t, t.surface)
	rowEnd := func(r int) float64 {
		if r+1 < len(rowTop) {
			return rowTop[r+1]
		}
		return c.h
	}
	for r := range rowTop {
		if r > 0 {
			c.add(`<rect y="%s" width="%s" height="1" fill="%s"/>`, num(rowTop[r]), num(c.w), t.line)
		}
	}
	for i, h := range hs {
		r, k := i/l.cols, i%l.cols
		left := math.Round(float64(k) * col)
		y0 := rowTop[r]
		if k > 0 {
			y := max(y0, 3)
			c.add(`<rect x="%s" y="%s" width="1" height="%s" fill="%s"/>`, num(left), num(y), num(rowEnd(r)-y), t.line)
		}
		color := t.accent
		if i%2 == 1 {
			color = t.accent2
		}
		x := left + padX
		if err := c.text(val, h.value, x, y0+padY+20, color); err != nil {
			return "", err
		}
		for j, ln := range wrapped[i] {
			if err := c.text(lab, ln, x, y0+padY+20+26+float64(j)*20, t.muted); err != nil {
				return "", err
			}
		}
	}
	return c.String(), nil
}

// label is a group's name in the site's .label style: small mono capitals,
// with the gradient underline.
func label(fs *fonts, t theme, l layout, title string) (string, error) {
	s := style{fs.mono, fs.fallback, 12.5, 0.06}
	c := &canvas{w: l.width, h: 30, title: title}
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

func projectChip(fs *fonts, t theme, l layout, ch chip) (string, error) {
	name := style{fs.display, fs.fallback, 15, -0.01}
	where := style{fs.body, fs.fallback, 13, 0}
	pill := style{fs.strong, fs.fallback, 12, 0}
	tn := ch.tint(t)
	c := &canvas{w: l.chipWidth, h: 62, title: ch.title + " (" + ch.where + ")"}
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
		// Centered on the chip, unless the address would run under it;
		// then it sits on the title's line instead.
		y := 20.0
		if ww, err := where.width(ch.where); err != nil {
			return "", err
		} else if 20+ww > x-8 {
			y = 10
		}
		c.add(`<rect x="%s" y="%s" width="%s" height="22" rx="11" fill="%s"/>`, num(x), num(y), num(w+18), tn.pillSoft)
		if err := c.text(pill, ch.status, x+9, y+15.5, tn.pill); err != nil {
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

// status is the home page's availability pill, with its green dot. On a
// phone it wraps onto a second line instead of shrinking.
func status(fs *fonts, t theme, l layout, label string) (string, error) {
	s := style{fs.body, fs.fallback, 15, 0}
	const left, right, line = 31.0, 15.0, 21.0
	lines := []string{label}
	if l.wrap > 0 {
		var err error
		if lines, err = s.wrap(label, l.wrap-left-right); err != nil {
			return "", err
		}
	}
	w := 0.0
	for _, ln := range lines {
		lw, err := s.width(ln)
		if err != nil {
			return "", err
		}
		w = max(w, lw)
	}
	c := &canvas{w: math.Ceil(w + left + right), h: 36 + float64(len(lines)-1)*line, title: label}
	c.add(`<rect x="0.5" y="0.5" width="%s" height="%s" rx="17.5" fill="%s" fill-opacity="0.10" stroke="%s" stroke-opacity="0.30"/>`, num(c.w-1), num(c.h-1), t.accent, t.accent)
	c.add(`<circle cx="16.5" cy="18" r="4.5" fill="%s"/>`, t.accent)
	for i, ln := range lines {
		if err := c.text(s, ln, left, 23+float64(i)*line, t.text); err != nil {
			return "", err
		}
	}
	return c.String(), nil
}

// link is the site's text link (a in site.css): lime, with a thin underline
// set a little below the baseline. GitHub can't color a README's own links,
// so a link meant to look like the site's is an image. On a phone it wraps.
func link(fs *fonts, t theme, l layout, label string) (string, error) {
	s := style{fs.body, fs.fallback, 16, 0}
	const line = 24.0
	lines := []string{label}
	if l.wrap > 0 {
		var err error
		if lines, err = s.wrap(label, l.wrap-2); err != nil {
			return "", err
		}
	}
	widths := make([]float64, len(lines))
	most := 0.0
	for i, ln := range lines {
		w, err := s.width(ln)
		if err != nil {
			return "", err
		}
		widths[i], most = w, max(most, w)
	}
	c := &canvas{w: math.Ceil(most + 2), h: 26 + float64(len(lines)-1)*line, title: label}
	for i, ln := range lines {
		y := 18 + float64(i)*line
		if err := c.text(s, ln, 1, y, t.accent); err != nil {
			return "", err
		}
		c.add(`<rect x="1" y="%s" width="%s" height="1" fill="%s"/>`, num(y+0.18*16), num(widths[i]), t.accent)
	}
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
