package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

// Sample four times per tile. The inner samples represent the tile and the
// outer samples take the darker adjacent state. Linear filtering then softens
// borders into known land and keeps the whole of an unseen square opaque.
type hdFog struct {
	mask     *ebiten.Image
	pixels   []byte
	strength []byte
}

func (f *hdFog) draw(dst *ebiten.Image, world *Overworld, geom ebiten.GeoM) {
	x0, y0, x1, y1 := world.Camera.GetTileBounds()
	w, h := x1-x0+1, y1-y0+1
	f.paint(dst, world, geom, x0, y0, w, h)
}

// Pass the actual requested region. The inset, advisors and main camera can
// have different origins and extents simultaneously.
func (f *hdFog) paint(dst *ebiten.Image, world *Overworld, geom ebiten.GeoM, x0, y0, w, h int) {
	changed := f.mask == nil || f.mask.Bounds().Dx() != w*4 || f.mask.Bounds().Dy() != h*4
	if changed {
		if f.mask != nil {
			f.mask.Deallocate()
		}
		f.mask = ebiten.NewImage(4*w, 4*h)
		f.pixels = make([]byte, 64*w*h)
		f.strength = make([]byte, w*h)
	}
	dark := false
	for y := range h {
		for x := range w {
			a := byte(255)
			switch world.Fog.GetFog(world.Map.WrapX(x+x0), y+y0) {
			case data.FogTypeExplored:
				a = 121
			case data.FogTypeVisible:
				a = 0
			}
			i := y*w + x
			changed = changed || f.strength[i] != a
			f.strength[i] = a
			dark = dark || a > 0
		}
	}
	if changed {
		for y := range 4 * h {
			y0, y1 := y/4, min(h-1, (y+1)/4)
			if y > 0 {
				y0 = (y - 1) / 4
			}
			for x := range 4 * w {
				x0, x1 := max(0, x-1)/4, min(w-1, (x+1)/4)
				a := max(f.strength[y0*w+x0], f.strength[y1*w+x0], f.strength[y0*w+x1], f.strength[y1*w+x1])
				i := 4 * (y*4*w + x)
				f.pixels[i], f.pixels[i+1], f.pixels[i+2], f.pixels[i+3] = a/32, a/13, a/10, a
			}
		}
		f.mask.WritePixels(f.pixels)
	}
	if !dark {
		return
	}
	var op ebiten.DrawImageOptions
	tw, th := float64(world.Map.TileWidth()), float64(world.Map.TileHeight())
	op.GeoM.Scale(tw/4, th/4)
	op.GeoM.Translate(float64(x0)*tw, float64(y0)*th)
	op.GeoM.Concat(geom)
	op.GeoM.Concat(scale.ScaledGeom)
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(f.mask, &op)
}
