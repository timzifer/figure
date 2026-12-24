package stilus_test

import (
	"bytes"
	"image"
	"math"
	"os"
	"testing"

	stilusbackend "github.com/timzifer/figure/backend/stilus"
	"github.com/timzifer/figure/ir"
	"github.com/timzifer/forma/fonts/goregular"
	"github.com/timzifer/forma/fonts/notoemoji"
	"github.com/timzifer/forma/fonts/notosans"
	"github.com/timzifer/forma/fonts/notosansarabic"
)

// A label is shaped: pairs are kerned, Arabic letters join, and what runs from
// right to left is drawn that way.
func TestTextIsShaped(t *testing.T) {
	b, _ := open(t, 200, 60, 1, stilusbackend.WithFont(notosans.TTF, nil, nil), stilusbackend.WithFallbackFont(notosansarabic.TTF))
	advance := func(s string) float64 {
		return float64(b.Measure(ir.TextRun{Text: s, Font: ir.FontRef{Size: 20}}).Advance)
	}
	if a, z := advance("AV"), advance("A")+advance("V"); a >= z {
		t.Errorf("AV is %v wide, its letters %v", a, z)
	}
	if a, z := advance("ببب"), 3*advance("ب"); a >= z {
		t.Errorf("joined letters are %v wide, single ones %v", a, z)
	}
	if a, z := advance("e\u0301"), advance("é"); math.Abs(a-z) > 0.01 {
		t.Errorf("e with an accent is %v wide, é %v", a, z)
	}
	// Pieces of a label are measured with the spaces between them.
	if a, z := advance("a "), advance("a")+advance(" "); math.Abs(a-z) > 0.01 {
		t.Errorf("a trailing space: %v, want %v", a, z)
	}
	if a := advance("\u0628 "); a <= advance("\u0628") {
		t.Errorf("a trailing space in Arabic is not measured")
	}
}

// A label is one line, and a character without a glyph is one `?` whatever
// it is made of.
func TestWhatNoFontDrawsIsAQuestionMark(t *testing.T) {
	draw := func(text string, opts ...stilusbackend.Option) *image.RGBA {
		b, s := open(t, 160, 40, 1, opts...)
		b.Text(ir.TextRun{Text: text, Font: ir.FontRef{Size: 20}, At: ir.Point{X: 80, Y: 30}, H: ir.AlignCenter, Color: black})
		flush(t, b)
		return s.Image().(*image.RGBA)
	}
	for text, want := range map[string]string{
		"a\nb": "a?b", "a\tb": "a?b", "日本": "??", "x日y": "x?y", "⟨a⟩": "?a?", "": "",
		"\u200bab\u2060": "ab", // nothing to draw is not something missing
	} {
		if !bytes.Equal(draw(text).Pix, draw(want).Pix) {
			t.Errorf("%q is not drawn as %q", text, want)
		}
	}
	if bytes.Equal(draw("👋", stilusbackend.WithFallbackFont(notoemoji.TTF)).Pix, draw("?").Pix) {
		t.Error("an emoji in a fallback font is drawn as ?")
	}
}

// A font for the web draws what the font packed in it draws.
func TestWebFonts(t *testing.T) {
	draw := func(ttf []byte) []byte {
		b, s := open(t, 100, 40, 1, stilusbackend.WithFont(ttf, nil, nil))
		b.Text(ir.TextRun{Text: "abc", Font: ir.FontRef{Size: 20}, At: ir.Point{X: 10, Y: 30}, Color: black})
		flush(t, b)
		return s.Image().(*image.RGBA).Pix
	}
	want := draw(goregular.Bold)
	for _, name := range []string{"testdata/gobold-abc.woff", "testdata/gobold-abc.woff2"} {
		data, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(draw(data), want) {
			t.Errorf("%s draws something else", name)
		}
		if _, err := stilusbackend.NewSurface(stilusbackend.WithFont(data[:len(data)/2], nil, nil)).Open(ir.Surface{WidthPx: 9, HeightPx: 9, DPR: 1}); err == nil {
			t.Errorf("no error for half of %s", name)
		}
	}
}

// Text aligned to its end stops where text aligned to its start begins, also
// from right to left.
func TestRightToLeftIsAlignedAsAnyText(t *testing.T) {
	for _, h := range []ir.HAlign{ir.AlignStart, ir.AlignEnd} {
		b, s := open(t, 200, 60, 1, stilusbackend.WithFallbackFont(notosansarabic.TTF))
		run := ir.TextRun{Text: "السلام 12 ", Font: ir.FontRef{Size: 20}, At: ir.Point{X: 100, Y: 40}, H: h, Color: black}
		adv := int(math.Ceil(float64(b.Measure(run).Advance)))
		b.Text(run)
		flush(t, b)
		r, lo, hi := ink(s.Image()), 100, 100+adv
		if h == ir.AlignEnd {
			lo, hi = 100-adv, 100
		}
		if r.Empty() || r.Min.X < lo-2 || r.Max.X > hi+2 {
			t.Errorf("alignment %d: ink %v, want it from %d to %d", h, r, lo, hi)
		}
	}
}
