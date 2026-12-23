# 0096 — The raster backend's labels are shaped by forma

**Status:** Accepted · **Date:** 2026-12-23 · **Revisits:** [ADR 0094](0094-the-raster-backend-is-stilus.md)

## Context

[ADR 0094](0094-the-raster-backend-is-stilus.md) left the raster backend drawing
one glyph per rune, from left to right, at the width `hmtx` gives it, and named
shaping as its own change. Until then an Arabic label is a row of isolated
letters in the wrong order, a combining accent stands beside its letter, and a
kerned font is set loose.

`timzifer/forma` is a text layout library written for this family of projects:
fonts, shaping, bidirectional text and lines, with no dependencies, compared
with HarfBuzz glyph for glyph and with Chromium for layouts and pixels. Its
module `forma/raster` draws with stilus, which is what this backend draws with.

## Decision

**`backend/stilus` sets its labels with `forma` and draws them with
`forma/raster`.** The face cache, the outline conversion and the walk over runes
that this backend had are gone.

- A `Surface` owns one typesetter: forma's engine, which keeps shaped runs, and
  the renderer, which keeps rasterised glyphs. A label is measured and then
  drawn; the second pass finds its glyphs in the cache.
- `Measure` is the advance of the shaped run, spaces at its end included,
  because `mathtext` sets a label in pieces.
- What ADR 0094 decided stays: the font box is OS/2's, advances are unrounded,
  and a character no face has is drawn as `?`. It is now one `?` for a whole
  character, and a control character is one too, since a run is a single line.
- The direction of a label is that of its first letter. `ir.TextRun` says
  nothing about it, and an alignment stays what it is: start is left.

## Consequences

- The Go fonts have no kerning, so **no figure in `docs/images` moves**: every
  label of the 63 gallery figures is the same to the pixel, and advances still
  agree with the SVG backend's. A font that kerns, given to `WithFont`, is
  narrower here than `backend/svg` and `backend/pdf` measure it. A browser
  kerns the SVG's text as well; the PDF does not.
- A frame costs what it did, in time and in allocations. A label that is
  measured and drawn takes 8 µs rather than 6.
- Colour fonts work as fallbacks: an emoji is drawn in its colours.
- go-opentype/opentype and brotli leave the build; the fonts still come from
  `go-opentype/fonts`, whose `go.mod` keeps the Go 1.27.1 floor. WOFF and
  WOFF2 files, which opentype read as well, are unpacked by `forma/woff`; that
  costs the binary the 120 KB of Brotli's dictionary, as opentype did.
- forma is private for now, so building this module needs access to it and
  `GOPRIVATE=github.com/timzifer/*`. **`backend/stilus` must not be released
  before forma is public.** The core does not depend on it.

## Revisit if

The vector emitters should agree with a kerned font. They would have to shape in
the core, which has no dependencies, or ask a caller for a measurer.
