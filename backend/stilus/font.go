package stilus

import (
	"encoding/binary"
	"fmt"
	"math"
	"sync"

	"github.com/go-opentype/fonts/goregular"
	"github.com/timzifer/forma/font"
	"github.com/timzifer/forma/woff"
)

// face is one parsed font and the font box its labels are placed by.
type face struct {
	font *font.Font
	upem float64

	// asc and desc are the font box in design units, both positive — see
	// fontBox for which table they come from.
	asc, desc float64
}

func parseFace(data []byte, what string) (*face, error) {
	ttf, err := woff.Decode(data) // which leaves a font that is not packed alone
	var f *font.Font
	if err == nil {
		f, err = font.Parse(ttf)
	}
	if err != nil {
		return nil, fmt.Errorf("figure/backend/stilus: parsing the %s font: %w", what, err)
	}
	asc, desc := fontBox(f)
	return &face{font: f, upem: float64(f.UnitsPerEm()), asc: asc, desc: desc}, nil
}

// fontBox is the ascent and descent the font box is measured with, in design
// units and both positive.
//
// It is gg's rule: OS/2 sTypoAscender and sTypoDescender, and hhea only when
// both are zero. The two disagree by about 15 % on the Go fonts (1579/395
// against 1935/432), which is the font-box drift backend/gg's parity test
// pins against the vector emitters — they read hhea. Taking gg's side keeps a
// chart laid out on the same rectangle by both raster backends.
func fontBox(f *font.Font) (asc, desc float64) {
	be16 := func(table string, at int) float64 {
		t := f.Table(table)
		if len(t) < at+2 {
			return 0
		}
		return float64(int16(binary.BigEndian.Uint16(t[at:])))
	}
	asc, desc = be16("OS/2", 68), be16("OS/2", 70)
	if asc == 0 && desc == 0 {
		asc, desc = be16("hhea", 4), be16("hhea", 6)
	}
	return math.Abs(asc), math.Abs(desc)
}

// fontSet is regular, bold and italic plus the fallbacks behind them: the
// same shape as backend/gg's, so the two are compared on the same fonts.
type fontSet struct {
	regular, bold, italic *face
	fallback              []*font.Font
}

var (
	defaultOnce sync.Once
	defaultSet  *fontSet
	defaultErr  error
)

// defaultFonts are the Go fonts, which are what backend/gg embeds.
func defaultFonts() (*fontSet, error) {
	defaultOnce.Do(func() {
		var s fontSet
		if s.regular, defaultErr = parseFace(goregular.TTF, "embedded regular"); defaultErr != nil {
			return
		}
		if s.bold, defaultErr = parseFace(goregular.BoldTTF, "embedded bold"); defaultErr != nil {
			return
		}
		if s.italic, defaultErr = parseFace(goregular.ItalicTTF, "embedded italic"); defaultErr != nil {
			return
		}
		defaultSet = &s
	})
	return defaultSet, defaultErr
}

// pick is the face a run's font asks for. Bold wins over italic, as in gg.
func (s *fontSet) pick(weight int, italic bool) *face {
	switch {
	case weight >= 600:
		return s.bold
	case italic:
		return s.italic
	}
	return s.regular
}
