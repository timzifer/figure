package stilus

import (
	"strings"

	"github.com/timzifer/figure/ir"
	"github.com/timzifer/forma"
	"github.com/timzifer/forma/raster"
	st "github.com/timzifer/stilus"
)

const defaultSize = 12 // gg's default when a run names no size

func sizeOf(run ir.TextRun) float64 {
	if run.Font.Size <= 0 {
		return defaultSize
	}
	return run.Font.Size
}

// typesetter shapes and draws text, and keeps what it has shaped and drawn. It
// belongs to a surface rather than to a frame.
type typesetter struct {
	engine forma.Engine
	glyphs raster.Renderer
	layout forma.Layout
}

// line shapes run into t.layout and returns its left edge and its advance. A
// tick label is measured and then drawn, and the second time the glyphs come
// out of the engine's cache.
func (t *typesetter) line(run ir.TextRun, fonts *fontSet, primary *face) (left, advance float32) {
	style := forma.Style{Font: primary.font, Fallback: fonts.fallback, Size: float32(sizeOf(run))}
	text := strings.Map(printable, run.Text)
	t.engine.Into(&t.layout, text, style, nil, forma.Paragraph{Wrap: forma.None})
	if s := withoutMissing(&t.layout, text); s != text {
		t.engine.Into(&t.layout, s, style, nil, forma.Paragraph{Wrap: forma.None})
	}
	// Not the width of the layout, which leaves out the spaces at the end: a
	// caller that sets a label in pieces needs them.
	runs := t.layout.Runs()
	for i := range runs {
		if i == 0 || runs[i].X < left {
			left = runs[i].X
		}
		advance += runs[i].Width
	}
	return left, advance
}

// missing is what a rune no face has a glyph for is drawn as — backend/gg's
// and backend/pdf's rule.
const missing = '?'

// printable replaces control characters, which no font draws. A line feed is
// one of them: a run is a single line.
func printable(r rune) rune {
	if r < 0x20 || r >= 0x7f && r < 0xa0 || r == 0x2028 || r == 0x2029 {
		return missing
	}
	return r
}

// withoutMissing returns text with [missing] in place of what l shows with a
// font's glyph for characters it lacks. That is text itself if there is none.
func withoutMissing(l *forma.Layout, text string) string {
	var b strings.Builder
	at := 0
	for { // the runs are in the order they are shown
		next := len(text)
		for i := range l.Runs() {
			for _, g := range l.Runs()[i].Glyphs {
				if c := int(g.Cluster); g.GID == 0 && c >= at {
					next = min(next, c)
				}
			}
		}
		if next == len(text) {
			break
		}
		b.WriteString(text[at:next])
		b.WriteByte(missing)
		at = l.Next(next)
	}
	if at == 0 {
		return text
	}
	b.WriteString(text[at:])
	return b.String()
}

func (b *backend) Measure(run ir.TextRun) ir.TextMetrics {
	primary := b.fonts.pick(run.Font.Weight, run.Font.Italic)
	s := sizeOf(run) / primary.upem
	_, adv := b.text.line(run, b.fonts, primary)
	asc, desc := primary.asc*s, primary.desc*s
	return ir.TextMetrics{
		Advance: adv,
		Ascent:  float32(asc),
		Descent: float32(desc),
		Ink:     ir.R(0, float32(-asc), adv, float32(desc)),
	}
}

func (b *backend) Text(run ir.TextRun) {
	if run.Text == "" || run.Color.A == 0 {
		return
	}
	primary := b.fonts.pick(run.Font.Weight, run.Font.Italic)
	s := sizeOf(run) / primary.upem
	left, adv := b.text.line(run, b.fonts, primary)

	// Anchored on the font box rather than the ink, as in backend/gg, so a
	// column of numbers shares a baseline.
	x, y := float64(run.At.X), float64(run.At.Y)
	switch run.H {
	case ir.AlignCenter:
		x -= float64(adv) / 2
	case ir.AlignEnd:
		x -= float64(adv)
	}
	asc, desc := primary.asc*s, primary.desc*s
	switch run.V {
	case ir.AlignTop:
		y += asc
	case ir.AlignMiddle:
		y += (asc - desc) / 2
	case ir.AlignBottom:
		y -= desc
	}

	base := b.top()
	if run.Rotation != 0 {
		ax, ay := float64(run.At.X), float64(run.At.Y)
		base = st.Translate(-ax, -ay).Mul(st.Rotate(run.Rotation)).Mul(st.Translate(ax, ay)).Mul(base)
	}
	b.drew = true
	// The layout has its own baseline, the one its fonts ask for.
	y -= float64(b.text.layout.Metrics().Baseline)
	m := st.Translate(x-float64(left), y).Mul(base)
	b.text.glyphs.Draw(b.c, &b.text.layout, m, &st.Paint{Color: premul(run.Color)})
}
