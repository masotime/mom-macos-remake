package font

import (
	"bytes"
	_ "embed"
	"image/color"
	"log"
	"math"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

//go:embed Alegreya.ttf
var alegreyaBytes []byte

var loadAlegreya = sync.OnceValue(func() *text.GoTextFaceSource {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(alegreyaBytes))
	if err != nil {
		log.Printf("Cannot load Alegreya, keeping classic text: %v", err)
	}
	return src
})

// Alegreya shares the packaged variable face with the widescreen HUD.
func Alegreya() *text.GoTextFaceSource { return loadAlegreya() }

var hdSource *text.GoTextFaceSource

// EnableHD opts into scalable text before starting the game loop. Tool and
// Classic builds continue drawing their indexed glyph atlases by default.
func EnableHD() { hdSource = Alegreya() }

// Index 2 is the primary ink in the body fonts. Decorative titles use the
// highlight of their gradient. Ignore spare palette entries and shadow ink.
func labelInk(height int, palette color.Palette) color.Color {
	i := 2
	switch height {
	case 10:
		if len(palette) > 4 {
			i = 4
		}
	case 16:
		if len(palette) > 3 {
			i = 3
		}
	}
	if i < len(palette) && palette[i] != nil {
		if _, _, _, a := palette[i].RGBA(); a != 0 {
			return palette[i]
		}
	}
	// Custom palettes can omit the normal ink slot. Prefer another
	// visible ink over a blank label or a return to bitmap glyphs.
	for j := len(palette) - 1; j >= 0; j-- {
		if v := palette[j]; v != nil {
			if _, _, _, a := v.RGBA(); a != 0 {
				return v
			}
		}
	}
	return color.White
}

// Keep the LBX line and advance boxes for wrapping, alignment, cursor
// position and hit testing. Shape a complete label so pairs keep their natural
// kerning. Only the drawing transform adapts to the available space.
func (font *Font) drawHD(dst *ebiten.Image, x, y, scale float64, tint ebiten.ColorScale, shadow bool, shadowColor color.Color, shadowDistance float64, value string) {
	height := float64(font.GlyphHeight) * scale
	face := &text.GoTextFace{Source: hdSource, Size: max(1, math.Round(height*1.13))}
	face.SetVariation(text.MustParseTag("wght"), 650)
	baseline := math.Round(y + height*.79 - face.Metrics().HAscent)
	for line := range strings.SplitSeq(value, "\n") {
		advance := font.MeasureTextWidth(line, scale)
		if advance > 0 {
			width, _ := text.Measure(line, face, 0)
			if width > 0 {
				var opts text.DrawOptions
				opts.Filter = ebiten.FilterLinear
				sx := min(1.22, advance/width)
				opts.GeoM.Scale(sx, 1)
				opts.GeoM.Translate(math.Round(x+(advance-sx*width)*.5), baseline)
				if shadow {
					behind := opts
					behind.ColorScale = tint
					behind.ColorScale.ScaleWithColor(shadowColor)
					delta := math.Round(scale * shadowDistance * .6)
					behind.GeoM.Translate(delta, delta)
					text.Draw(dst, line, face, &behind)
				}
				opts.ColorScale = tint
				if font.ink != nil {
					opts.ColorScale.ScaleWithColor(font.ink)
				}
				text.Draw(dst, line, face, &opts)
			}
		}
		baseline += float64(font.GlyphHeight+font.internalFont.VerticalSpacing) * scale
	}
}

func (font *Font) drawHDOutline(dst *ebiten.Image, x, y, scale float64, tint ebiten.ColorScale, value string) {
	edge := *font
	edge.ink = color.Black
	offset := max(1, math.Round(scale*.33))
	for _, v := range [][2]float64{{0, -offset}, {offset, 0}, {0, offset}, {-offset, 0}} {
		edge.drawHD(dst, x+v[0], y+v[1], scale, tint, false, nil, 0, value)
	}
	font.drawHD(dst, x, y, scale, tint, false, nil, 0, value)
}
