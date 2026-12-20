package hdart

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// Size relief by its painted silhouette. The empty margins in the original
// sheets vary enough to leave visible channels between consecutive ridges.
func (p plate) prepareRelief() [12]*ebiten.Image {
	im := p.pixels()
	var cells [12]image.Rectangle
	count := 3 * p.columns()
	for i := range count {
		box := p.box(i, im.Bounds())
		if !p.three || i < 7 { // the last two cells of relief are marsh and volcano
			box = softenFoot(im, box, i < p.columns())
		}
		cells[i] = box
	}
	src := p.upload(im)
	var out [12]*ebiten.Image
	for i := range count {
		out[i] = src.SubImage(cells[i]).(*ebiten.Image)
	}
	return out
}

// Leave treetops and skylines sharp. Blend only the flanks and the foot
// into the terrain underneath. Follow the lower silhouette so that a high
// saddle fades just as gradually as the longer slope beside it.
func softenFoot(im *image.NRGBA, box image.Rectangle, trees bool) image.Rectangle {
	bottom := make([]int, box.Dx())
	left, top, right, base := box.Max.X, box.Max.Y, box.Min.X, box.Min.Y
	for y := box.Min.Y; y < box.Max.Y; y++ {
		for x := box.Min.X; x < box.Max.X; x++ {
			if im.NRGBAAt(x, y).A >= 108 {
				left, top = min(left, x), min(top, y)
				right, base = max(right, x+1), y+1
				bottom[x-box.Min.X] = y + 1
			}
		}
	}
	if left >= right {
		return box
	}
	b := image.Rect(left, top, right, base).Inset(-4).Intersect(box)
	fade := func(t float64) float64 {
		t = max(0., min(1., t))
		return t * t * (3 - 2*t)
	}
	side, foot := .18, .34
	if trees {
		side, foot = .09, .16
	}
	// Average across small gaps in the brushwork so individual leaves or
	// flecks of snow cannot leave vertical streaks through the whole slope.
	radius := max(1, b.Dx()/26)
	for x := b.Min.X; x < b.Max.X; x++ {
		sum, count := 0, 0
		for i := max(x-radius, left); i <= min(x+radius, right-1); i++ {
			if v := bottom[i-box.Min.X]; v > 0 {
				sum += v
				count++
			}
		}
		floor := float64(base)
		if count > 0 {
			floor = float64(sum) / float64(count)
		}
		flank := fade(float64(min(x-b.Min.X, b.Max.X-1-x)) / (float64(b.Dx()) * side))
		for y := b.Min.Y; y < b.Max.Y; y++ {
			p := im.PixOffset(x, y) + 3
			if im.Pix[p] == 0 {
				continue
			}
			weight := flank * fade((floor-float64(y))/(float64(b.Dy())*foot))
			im.Pix[p] = uint8(float64(im.Pix[p])*weight + .5)
		}
	}
	return b
}
