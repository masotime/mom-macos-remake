package skin

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"image"
	"math"
	"sync"
)

var Exile = sync.OnceValue(func() *ebiten.Image { return sheet("exile") })

// Cover preserves the composition and clips to the logical destination box.
// For full-screen cinematics use CoverPixels with the actual viewport.
func Cover(dst, src *ebiten.Image, box image.Rectangle, alpha float32) {
	CoverPixels(dst, src, scale.ScaleRect(box), alpha)
}

func CoverPixels(dst, src *ebiten.Image, r image.Rectangle, alpha float32) {
	if src == nil || r.Empty() || alpha <= 0 || !dst.Bounds().Overlaps(r) {
		return
	}
	w, h := float64(src.Bounds().Dx()), float64(src.Bounds().Dy())
	k := max(float64(r.Dx())/w, float64(r.Dy())/h)
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(math.Round((float64(r.Min.X+r.Max.X)-w*k)*.5), math.Round((float64(r.Min.Y+r.Max.Y)-h*k)*.5))
	op.ColorScale.ScaleAlpha(alpha)
	dst.SubImage(r).(*ebiten.Image).DrawImage(src, &op)
}
