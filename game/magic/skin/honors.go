package skin

import (
	"image/color"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Every improved skill keeps its own painted silhouette. A red enamel star
// in the upper corner is the same size on every card, offer and help page.
// Compose once in texture space, independent of zoom and screen scale.
var honors = func() map[string]iconSource {
	out := make(map[string]iconSource)
	for _, key := range []string{
		"agility", "arcane power", "armsmaster", "blademaster", "constitution",
		"leadership", "legendary", "might", "prayermaster", "sage",
	} {
		out[key] = sync.OnceValue(func() *ebiten.Image {
			image := ebiten.NewImage(384, 384)
			fit := func(src *ebiten.Image, x, y, size float64) {
				op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
				op.GeoM.Scale(size/float64(src.Bounds().Dx()), size/float64(src.Bounds().Dy()))
				op.GeoM.Translate(x, y)
				image.DrawImage(src, &op)
			}
			fit(insignia[key](), 0, 28, 356)
			vector.FillCircle(image, 302, 82, 81, color.NRGBA{38, 17, 7, 255}, true)
			vector.FillCircle(image, 302, 82, 75, Gold, true)
			vector.FillCircle(image, 302, 82, 64, color.NRGBA{118, 22, 15, 255}, true)
			fit(Badge(Ward), 240, 20, 124)
			return image
		})
	}
	return out
}()
