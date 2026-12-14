package font

import (
	"image/color"
	"testing"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

func TestAlegreya(t *testing.T) {
	if Alegreya() == nil {
		t.Fatal("failed to load the embedded font")
	}
	face := &text.GoTextFace{Source: Alegreya(), Size: 48}
	for _, label := range []string{"Smithy", "Barracks", "Summoning Circle", "Population: 10,000 (+120)", "Alderkeep"} {
		width, height := text.Measure(label, face, 0)
		if width <= 0 || height <= 0 {
			t.Errorf("unusable metrics for %q", label)
		}
	}
}

func TestLabelInk(t *testing.T) {
	palette := color.Palette{color.Transparent, color.Black, color.White, color.Gray{Y: 203}, color.Gray{Y: 214}}
	for h, i := range map[int]int{5: 2, 6: 2, 9: 2, 10: 4, 16: 3} {
		if got := labelInk(h, palette); got != palette[i] {
			t.Errorf("height %d uses wrong color %v", h, got)
		}
	}
	if got := labelInk(16, palette[:3]); got != palette[2] {
		t.Error("short palette fallback failed")
	}
}

func TestHDTypeKeepsMetricsWithoutAtlas(t *testing.T) {
	old := hdSource
	defer func() { hdSource = old }()
	raw := &LbxFont{Height: 9, HorizontalSpacing: 1, Glyphs: []Glyph{{Width: 3, Height: 9}, {Width: 4, Height: 9}, {Width: 2, Height: 9}}}
	hdSource = nil
	before := MakeOptimizedFontWithPalette(raw, color.Palette{color.Transparent, color.White})
	if before.Image == nil {
		t.Fatal("classic font lost its atlas")
	}
	EnableHD()
	after := MakeOptimizedFontWithPalette(raw, color.Palette{color.Transparent, color.White})
	if after.Image != nil || after.ink == nil || after.GlyphWidth != before.GlyphWidth || after.Height() != before.Height() || after.Rows != before.Rows || after.Columns != before.Columns {
		t.Fatal("HD fonts should keep line and advance boxes with scalable ink")
	}
	for _, scale := range []float64{1, 1.35, 2, 7} {
		if after.MeasureTextWidth(" !", scale) != before.MeasureTextWidth(" !", scale) {
			t.Errorf("advance changed at scale %v", scale)
		}
	}
	if labelInk(8, nil) != color.White {
		t.Fatal("missing ink made a label invisible")
	}
}
