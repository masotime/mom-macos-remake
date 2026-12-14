package cityview

import (
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

// Smoothly interpolate a fixed lattice. Sampling independent random values
// per output pixel made the banks sparkle even at rest and left a moiré
// pattern in a reduced city preview.
func groundNoise(x, y float64) float64 {
	a, b := math.Floor(x), math.Floor(y)
	fx, fy := x-a, y-b
	fx, fy = fx*fx*(3-2*fx), fy*fy*(3-2*fy)
	point := func(u, v int) float64 {
		h := uint32(u)*0x9e3779b1 + uint32(v)*0x85ebca77 + 0x1f123bb5
		h = (h ^ (h >> 16)) * 0x7feb352d
		h = (h ^ (h >> 15)) * 0x846ca68b
		h ^= h >> 16
		return float64(h)/2147483648 - 1
	}
	i, j := int(a), int(b)
	top := (1-fx)*point(i, j) + fx*point(i+1, j)
	bottom := (1-fx)*point(i, j+1) + fx*point(i+1, j+1)
	return (1-fy)*top + fy*bottom
}

// The road center lines follow the original city slots. Generate worn paths
// once in render pixels with a repeatable, broken grass edge.
func cityPaths() image.Image {
	const density = 7
	surface := image.NewNRGBA(image.Rect(0, 0, 206*density, 78*density))

	for row := range surface.Rect.Dy() {
		y := float64(row) / density
		for col := range surface.Rect.Dx() {
			x := float64(col) / density
			var dist = 100.0
			for i, axis := range []float64{5.5, 28.5, 46.5, 69.5} {
				start := []float64{32, 18, 20, 3}[i]
				end := []float64{198, 198, 200, 186}[i]
				dist = min(dist, math.Abs(y-axis+.45*math.Sin(x*.21+axis))+max(0, start+6-x, x-end+6)*.23)
			}
			for _, axis := range []float64{79, 127, 165, 215} {
				dist = min(dist, math.Abs(x+y-axis+.55*math.Sin(y*.26+axis))*.54+max(0, 6-y, y-69)*.25)
			}
			if dist > 3 {
				continue
			}
			coarse := groundNoise(x*.8, y*.9)
			fine := groundNoise(x*2.8, y*3.2)
			edge := min(1, max(0, 1.83-dist*.86+coarse*.26+fine*.13))
			edge *= edge * (3 - 2*edge)
			variation := int(11 + 7*coarse + 8*fine + edge*32 + 5*groundNoise(.28*x, .22*y))
			surface.SetNRGBA(col, row, color.NRGBA{uint8(160 + variation), uint8(112 + variation), uint8(62 + variation), uint8(edge * 209)})
		}
	}
	return surface
}

// The dock and shipyard slots sit on a 16-unit crescent along the left
// edge. Sample a curved bank and animate the reflections in a short loop.
func waterFrames(coast, myrror bool) []*ebiten.Image {
	const density = 7
	frames := make([]*ebiten.Image, 12)
	for frame := range frames {
		phase := float64(frame) * 2 * math.Pi / float64(len(frames))
		surface := image.NewNRGBA(image.Rect(0, 0, 20*density, 56*density))
		for row := range surface.Rect.Dy() {
			y := float64(row) / density
			outer := 16 - .019*(y-19)*(y-19) - .005*math.Pow(max(0, 19-y), 3)/3
			outer += .55*math.Sin(y*.41) + .23*math.Sin(y*1.45)
			for col := range surface.Rect.Dx() {
				x := float64(col) / density
				d := min(outer-x, (y-4)*1.1, 51-y)
				if !coast {
					d = min(d, x-8+.085*(y-18)*(y-18))
				}
				earth := groundNoise(x*1.7, y*2.05)
				d += earth*.12 + .25*groundNoise(x*.77, y*.73)
				if d < -1.45 {
					continue
				}
				bank := groundNoise(x*3+82, y*3)
				// Reflections travel along the water with a periodic phase.
				// Keep the banks stationary and move the ripples only.
				cx, sy := math.Cos(phase), math.Sin(phase)
				waves := groundNoise(x*.7+.52*cx, y*2.12+.67*sy)
				sky := groundNoise(x*.46+sy*.67, y*.69-cx*.51)
				depth := min(1, max(0, d*.29))
				shimmer := math.Pow(max(0, waves+.29*sky), 4)
				foam := math.Max(0, 1-math.Abs(d-.38-.23*waves+.11*sky)*1.8)
				light := 11*waves + 14*sky + 90*shimmer + foam*(27+22*sky)
				mix := min(1, max(0, (d+.14)*2.65))
				mix *= mix * (3 - 2*mix)
				shadow := 9*earth + 12*bank - 28*max(0, 1-math.Abs(d+.29)*2)
				channel := func(shore, water float64) uint8 {
					return uint8(max(0, min(255, (shore+shadow)*(1-mix)+(water+light)*mix)))
				}
				if myrror {
					surface.SetNRGBA(col, row, color.NRGBA{
						channel(162, 156-83*depth), channel(139, 116-72*depth),
						channel(173, 198-61*depth), uint8(255 * min(1, (d+1.45)*1.18))})
					continue
				}
				surface.SetNRGBA(col, row, color.NRGBA{
					channel(194, 62-42*depth), channel(151, 160-67*depth),
					channel(84, 164-29*depth), uint8(255 * min(1, (d+1.45)*1.18))})
			}
		}
		frames[frame] = ebiten.NewImageFromImage(surface)
	}
	return frames
}

var riverFrames = sync.OnceValue(func() []*ebiten.Image { return waterFrames(false, false) })
var coastFrames = sync.OnceValue(func() []*ebiten.Image { return waterFrames(true, false) })

var myrrorRiverFrames = sync.OnceValue(func() []*ebiten.Image { return waterFrames(false, true) })
var myrrorCoastFrames = sync.OnceValue(func() []*ebiten.Image { return waterFrames(true, true) })

func cityWater(coast, myrror bool) []*ebiten.Image {
	switch {
	case coast && myrror:
		return myrrorCoastFrames()
	case myrror:
		return myrrorRiverFrames()
	case coast:
		return coastFrames()
	default:
		return riverFrames()
	}
}
