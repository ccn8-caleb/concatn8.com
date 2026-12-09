package profile

import (
	"embed"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// The site's fonts, as static TTFs: GitHub shows README images without web
// fonts, so text is drawn as outlines. Licenses: static/fonts/OFL-*.txt.
//
//go:embed fonts/*.ttf
var fontFiles embed.FS

// face is one font file, measured and drawn in font units scaled to a size.
type face struct {
	name string
	f    *sfnt.Font
	buf  sfnt.Buffer
	ppem fixed.Int26_6 // one em in font units (26.6), so outlines come back unscaled
	upem float64
}

func loadFace(file string) (*face, error) {
	b, err := fontFiles.ReadFile("fonts/" + file)
	if err != nil {
		return nil, err
	}
	f, err := sfnt.Parse(b)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	upem := f.UnitsPerEm()
	return &face{name: file, f: f, ppem: fixed.Int26_6(upem) << 6, upem: float64(upem)}, nil
}

// fonts are the faces the images use, named after the site's CSS roles.
type fonts struct {
	display  *face // Unbounded Bold: names, headings, highlight values, the wordmark
	body     *face // Chivo Regular: taglines, summaries, labels
	strong   *face // Chivo SemiBold: buttons, pills
	mono     *face // Chivo Mono Medium: the eyebrow line
	fallback *face // for characters a face lacks
}

func loadFonts() (*fonts, error) {
	var fs fonts
	for _, x := range []struct {
		dst  **face
		file string
	}{
		{&fs.display, "Unbounded-Bold.ttf"},
		{&fs.body, "Chivo-Regular.ttf"},
		{&fs.strong, "Chivo-SemiBold.ttf"},
		{&fs.mono, "ChivoMono-Medium.ttf"},
	} {
		f, err := loadFace(x.file)
		if err != nil {
			return nil, err
		}
		*x.dst = f
	}
	fs.fallback = fs.body
	return &fs, nil
}

// style is a face at a size, with CSS-style letter-spacing in em.
type style struct {
	face     *face
	fallback *face
	size     float64
	track    float64
}

// glyph finds r in the style's face, or in the fallback face. A character
// neither has is an error, so missing text never disappears silently.
func (s style) glyph(r rune) (*face, sfnt.GlyphIndex, error) {
	for _, f := range []*face{s.face, s.fallback} {
		if f == nil {
			continue
		}
		gi, err := f.f.GlyphIndex(&f.buf, r)
		if err != nil {
			return nil, 0, err
		}
		if gi != 0 {
			return f, gi, nil
		}
	}
	return nil, 0, fmt.Errorf("no glyph for %q (U+%04X) in %s", r, r, s.face.name)
}

func (s style) scale(f *face) float64 { return s.size / f.upem }

// arrow is '→', which the body fonts lack (the site gets it from the
// browser's fallback font). It's drawn instead, as the site draws its plus.
const arrow = '→'

const arrowWidth = 0.9 // em

// arrowPath is the arrow as a filled outline, its baseline at (x, y).
func (s style) arrowPath(x, y float64) string {
	em := s.size
	mid := y - 0.33*em
	t := 0.075 * em // stroke half-width
	l, r := x+0.1*em, x+0.8*em
	h := 0.24 * em // half the head's height
	pts := [][2]float64{
		{l, mid - t/2}, {r - 0.06*em, mid - t/2}, {r - h, mid - h + t/2}, {r - h + t, mid - h},
		{r + 0.02*em, mid}, {r - h + t, mid + h}, {r - h, mid + h - t/2}, {r - 0.06*em, mid + t/2}, {l, mid + t/2},
	}
	var d strings.Builder
	for i, pt := range pts {
		if i == 0 {
			d.WriteString("M")
		} else {
			d.WriteString("L")
		}
		d.WriteString(num(pt[0]) + " " + num(pt[1]))
	}
	d.WriteString("Z")
	return d.String()
}

// advance is how far r moves the pen, with letter-spacing and kerning
// against the previous glyph (when both are in the same face).
func (s style) advance(prev *face, prevGI sfnt.GlyphIndex, r rune) (*face, sfnt.GlyphIndex, float64, error) {
	if r == arrow {
		return nil, 0, arrowWidth*s.size + s.track*s.size, nil
	}
	f, gi, err := s.glyph(r)
	if err != nil {
		return nil, 0, 0, err
	}
	adv, err := f.f.GlyphAdvance(&f.buf, gi, f.ppem, font.HintingNone)
	if err != nil {
		return nil, 0, 0, err
	}
	w := float64(adv)/64*s.scale(f) + s.track*s.size
	if prev == f && prevGI != 0 {
		k, err := f.f.Kern(&f.buf, prevGI, gi, f.ppem, font.HintingNone)
		if err != nil && !errors.Is(err, sfnt.ErrNotFound) {
			return nil, 0, 0, err
		}
		w += float64(k) / 64 * s.scale(f)
	}
	return f, gi, w, nil
}

// width measures text in px.
func (s style) width(text string) (float64, error) {
	var (
		w    float64
		prev *face
		pgi  sfnt.GlyphIndex
	)
	for _, r := range text {
		f, gi, a, err := s.advance(prev, pgi, r)
		if err != nil {
			return 0, err
		}
		w += a
		prev, pgi = f, gi
	}
	return w - s.track*s.size, nil // no spacing after the last letter
}

// placed is one glyph of a line of text: where its origin lands, and its
// outline relative to that origin. key names the outline, so an SVG can
// define it once and reuse it.
type placed struct {
	key  string
	x, y float64
	d    func() (string, error)
}

// place lays text out from its baseline at (x, y).
func (s style) place(text string, x, y float64) ([]placed, error) {
	var (
		out  []placed
		prev *face
		pgi  sfnt.GlyphIndex
	)
	for _, r := range text {
		f, gi, a, err := s.advance(prev, pgi, r)
		if err != nil {
			return nil, err
		}
		if r == arrow {
			out = append(out, placed{key: "arrow-" + num(s.size), x: x, y: y,
				d: func() (string, error) { return s.arrowPath(0, 0), nil }})
			x += a
			prev, pgi = nil, 0
			continue
		}
		// Kerning applies before the glyph is drawn.
		if prev == f && pgi != 0 {
			if k, err := f.f.Kern(&f.buf, pgi, gi, f.ppem, font.HintingNone); err == nil {
				kx := float64(k) / 64 * s.scale(f)
				x += kx
				a -= kx
			}
		}
		if !unicode.IsSpace(r) {
			f, gi := f, gi
			out = append(out, placed{key: fmt.Sprintf("%s-%d-%s", f.name, gi, num(s.size)), x: x, y: y,
				d: func() (string, error) { return s.outline(f, gi) }})
		}
		x += a
		prev, pgi = f, gi
	}
	return out, nil
}

// outline is one glyph's outline at the style's size, its origin at (0, 0).
func (s style) outline(f *face, gi sfnt.GlyphIndex) (string, error) {
	segs, err := f.f.LoadGlyph(&f.buf, gi, f.ppem, nil)
	if err != nil {
		return "", err
	}
	sc := s.scale(f) / 64
	pt := func(p fixed.Point26_6) string {
		return num(float64(p.X)*sc) + " " + num(float64(p.Y)*sc)
	}
	var d strings.Builder
	for _, seg := range segs {
		switch seg.Op {
		case sfnt.SegmentOpMoveTo:
			if d.Len() > 0 {
				d.WriteString("Z")
			}
			d.WriteString("M" + pt(seg.Args[0]))
		case sfnt.SegmentOpLineTo:
			d.WriteString("L" + pt(seg.Args[0]))
		case sfnt.SegmentOpQuadTo:
			d.WriteString("Q" + pt(seg.Args[0]) + " " + pt(seg.Args[1]))
		case sfnt.SegmentOpCubeTo:
			d.WriteString("C" + pt(seg.Args[0]) + " " + pt(seg.Args[1]) + " " + pt(seg.Args[2]))
		}
	}
	if d.Len() > 0 {
		d.WriteString("Z")
	}
	return d.String(), nil
}

// wrap breaks text into lines no wider than max px, at spaces.
func (s style) wrap(text string, max float64) ([]string, error) {
	var lines []string
	line := ""
	for _, word := range strings.Fields(text) {
		try := word
		if line != "" {
			try = line + " " + word
		}
		w, err := s.width(try)
		if err != nil {
			return nil, err
		}
		if w <= max || line == "" {
			line = try
			continue
		}
		lines = append(lines, line)
		line = word
	}
	if line != "" {
		lines = append(lines, line)
	}
	return lines, nil
}

// num formats a coordinate with one decimal, dropping a trailing ".0".
func num(v float64) string {
	s := strconv.FormatFloat(v, 'f', 1, 64)
	s = strings.TrimSuffix(s, ".0")
	if s == "-0" {
		return "0"
	}
	return s
}

// plain strips the Markdown the content uses inline (code spans, bold) for
// text drawn in an image.
func plain(md string) string {
	r := strings.NewReplacer("**", "", "`", "", "__", "")
	return strings.Join(strings.Fields(r.Replace(md)), " ")
}
