package skin

import (
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var FirstLight = sync.OnceValue(func() *ebiten.Image { return sheet("firstlight") })
var StrangeDawn = sync.OnceValue(func() *ebiten.Image { return sheet("strangedawn") })
var Laboratory = sync.OnceValue(func() *ebiten.Image { return sheet("laboratory") })
var Lectern = sync.OnceValue(func() *ebiten.Image { return sheet("lectern") })
var Watcher = sync.OnceValue(func() *ebiten.Image { return sheet("watcher") })
var Merchant = sync.OnceValue(func() *ebiten.Image { return sheet("caravaneer") })
var Spire = sync.OnceValue(func() *ebiten.Image { return sheet("spire") })
var Firmament = sync.OnceValue(func() *ebiten.Image { return sheet("firmament") })
var Chamber = sync.OnceValue(func() *ebiten.Image { return sheet("chamber") })

// Visitor sheets have transparent gutters. Coordinates are measured at the
// row/divider lines because a few silhouettes extend past the nominal grid.
type visitorSheet struct {
	name                                string
	split, top1, top2, bottom1, bottom2 int
	slots                               [6]int
}

const (
	UnknownHero = -1 - iota
	UnknownHeroine
	UnknownChampion
	UnknownArtifact
)

// Positive slots are units2.lbx IDs. They do not depend on the announcement
// title, gendered spell names or localization.
var arrivals = []visitorSheet{
	{"visitors", 512, 512, 1024, 510, 1020, [6]int{59, 0, 0, 46, 45, 57}},
	{"wildlings", 509, 512, 1024, 507, 1024, [6]int{60, 61, 0, 55, 63, 67}},
	{"conjuring1", 492, 512, 1024, 512, 1024, [6]int{35, 36, 37, 38, 39, 40}},
	{"conjuring2", 512, 512, 1024, 512, 1024, [6]int{41, 42, 43, 44, 47, 48}},
	{"conjuring3", 512, 512, 1024, 512, 1024, [6]int{49, 50, 51, 52, 53, 54}},
	{"conjuring4", 512, 512, 1024, 512, 1024, [6]int{58, 64, 65, 66, 68, 69}},
	{"conjuring5", 512, 512, 1024, 512, 1024, [6]int{70, 71, 72, 73, 74, 75}},
	{"conjuring6", 512, 512, 1024, 512, 1024, [6]int{76, 77, UnknownHero, UnknownHeroine, UnknownChampion, UnknownArtifact}},
}

func (v visitorSheet) rect(n int) image.Rectangle {
	xs := [2][4]int{{0, v.top1, v.top2, 1536}, {0, v.bottom1, v.bottom2, 1536}}
	ys := [3]int{0, v.split, 1024}
	r, c := n/3, n%3
	return image.Rect(xs[r][c], ys[r], xs[r][c+1], ys[r+1])
}

var visitors = func() map[int]func() *ebiten.Image {
	// The old upper-right cell in wildlings cut off the rear toes.
	spirits := atlas("apparitions", 2, 1, 105)
	index := map[int]func() *ebiten.Image{
		62: sync.OnceValue(func() *ebiten.Image { return sheet("basilisk") }),
		34: func() *ebiten.Image { return spirits()[0] },
		56: func() *ebiten.Image { return spirits()[1] },
	}
	for _, v := range arrivals {
		page := sync.OnceValue(func() *ebiten.Image { return sheet(v.name) })
		for n, k := range v.slots {
			if k == 0 {
				continue
			}
			index[k] = sync.OnceValue(func() *ebiten.Image { return page().SubImage(v.rect(n)).(*ebiten.Image) })
		}
	}
	return index
}()

func Arrival(index int) *ebiten.Image {
	if load := visitors[index]; load != nil {
		return load()
	}
	return nil
}

// Draw the motes in output pixels so that the same effect can be placed
// around a 60 px tile or over a 1440p scene. Rising particles have a steady
// lifetime. No simulation RNG is consumed by the renderer.
func Motes(dst *ebiten.Image, center image.Point, width, height int, t float64, tint color.NRGBA, a float32) {
	if width <= 0 || height <= 0 || a <= 0 {
		return
	}
	for i := range 54 {
		k := float64(i)
		life := math.Mod(.618034*k+t*(.009+.003*math.Sin(k)), 1)
		theta := k*2.39996 + t*.045 + life*2.6
		rx := float64(width) * (.29 + .19*math.Cos(k*3.7))
		x := float32(float64(center.X) + math.Cos(theta)*rx*(1-.37*life))
		y := float32(float64(center.Y) + math.Sin(theta)*rx*.18 - life*float64(height))
		v := float32(math.Sin(life * math.Pi))
		size := max(.9, min(4, float32(width)*.008)) * (.6 + .5*v)
		vector.FillCircle(dst, x, y, 3.7*size, fade(tint, .1*a*v), true)
		vector.FillCircle(dst, x, y, 1.9*size, fade(tint, .32*a*v), true)
		vector.FillCircle(dst, x, y, size, fade(Cream, a*v), true)
	}
}
