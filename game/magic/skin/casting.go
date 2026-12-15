package skin

import (
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

// Each quadrant holds one complete silhouette in WizardBase order.
var castingSheets = []func() *ebiten.Image{
	sync.OnceValue(func() *ebiten.Image { return sheet("caster0") }),
	sync.OnceValue(func() *ebiten.Image { return sheet("caster1") }),
	sync.OnceValue(func() *ebiten.Image { return sheet("caster2") }),
	sync.OnceValue(func() *ebiten.Image { return sheet("caster3") }),
}

func CastingWizard(base data.WizardBase) *ebiten.Image {
	if base < data.WizardMerlin || base > data.WizardKali {
		base = 14
	}
	sheet := castingSheets[base/4]()
	// The grid has a transparent seam at the exact midpoint of each axis.
	w, h := sheet.Bounds().Dx()/2, sheet.Bounds().Dy()/2
	x, y := int(base)%2*w, int(base)%4/2*h
	return sheet.SubImage(image.Rect(x, y, x+w, y+h)).(*ebiten.Image)
}

func SpellLight(school data.MagicType) color.NRGBA {
	switch school {
	case data.NatureMagic:
		return color.NRGBA{64, 245, 138, 255}
	case data.SorceryMagic:
		return color.NRGBA{71, 170, 255, 255}
	case data.ChaosMagic:
		return color.NRGBA{255, 87, 26, 255}
	case data.LifeMagic:
		return color.NRGBA{255, 200, 83, 255}
	case data.DeathMagic:
		return color.NRGBA{196, 86, 255, 255}
	}
	return color.NRGBA{151, 234, 255, 255}
}

// A single linearly filtered radial falloff batches both broad pools
// of reflected light and the pinpoint cores of moving sparks.
var falloff = sync.OnceValue(func() *ebiten.Image {
	p := image.NewRGBA(image.Rect(0, 0, 128, 128))
	for y := range 128 {
		for x := range 128 {
			f := max(0, 1-math.Hypot(float64(x)-63.5, float64(y)-63.5)/63.5)
			a := uint8(math.Round(255 * f * f))
			p.SetRGBA(x, y, color.RGBA{a, a, a, a})
		}
	}
	return ebiten.NewImageFromImage(p)
})

func Glow(dst *ebiten.Image, x, y, rx, ry float64, c color.NRGBA, strength float64) {
	softSpot(dst, x, y, rx, ry, c, strength, ebiten.BlendLighter)
}

// Mist uses the same falloff for soft shadows, drifting dust and smoke.
func Mist(dst *ebiten.Image, x, y, rx, ry float64, c color.NRGBA, opacity float64) {
	softSpot(dst, x, y, rx, ry, c, opacity, ebiten.BlendSourceOver)
}

func softSpot(dst *ebiten.Image, x, y, rx, ry float64, c color.NRGBA, strength float64, blend ebiten.Blend) {
	if strength <= 0 || rx <= 0 || ry <= 0 {
		return
	}
	op := ebiten.DrawImageOptions{Blend: blend, Filter: ebiten.FilterLinear}
	op.GeoM.Scale(rx/64, ry/64)
	op.GeoM.Translate(x-rx, y-ry)
	op.GeoM = scale.ScaleGeom(op.GeoM)
	k := float32(strength) / 255
	op.ColorScale.Scale(float32(c.R)*k, float32(c.G)*k, float32(c.B)*k, min(1, float32(strength)))
	dst.DrawImage(falloff(), &op)
}

func Spark(dst *ebiten.Image, x, y, r float64, tint color.NRGBA, strength float64) {
	Glow(dst, x, y, 4*r, 4*r, tint, strength*.42)
	Glow(dst, x, y, r, r, Cream, strength*1.55)
}

// Continuous scrim behind captions so moving light never washes out text.
var dusk = sync.OnceValue(func() *ebiten.Image {
	p := image.NewNRGBA(image.Rect(0, 0, 1, 256))
	for y := range 256 {
		t := min(1, float64(y)/165)
		p.SetNRGBA(0, y, color.NRGBA{3, 6, 17, uint8(245 * t * t * (3 - 2*t))})
	}
	return ebiten.NewImageFromImage(p)
})

func CaptionShade(dst *ebiten.Image, top int, a float32) {
	r := scale.ScaleRect(image.Rect(0, top, 320, 200))
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(float64(r.Dx()), float64(r.Dy())/256)
	op.GeoM.Translate(0, float64(r.Min.Y))
	op.ColorScale.ScaleAlpha(a)
	dst.DrawImage(dusk(), &op)
}
