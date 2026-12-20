package maplib

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

// An open edge ends inside the tile. Equal terrain interlocks across the
// whole edge. A hill runs only halfway up the shoulder of a mountain.
type reliefEdges struct {
	west, east, north, south float64
	interior                 bool // all four tiles around the northeast corner match
}

func (m *Map) reliefEdges(x, y int, kind terrain.TerrainType, fog data.FogMap) reliefEdges {
	link := func(x, y int) float64 {
		if y < 0 || y >= m.Height() || fog != nil && fog.GetFog(m.WrapX(x), y) == data.FogTypeUnexplored {
			return 0
		}
		neighbor := m.landform(x, y)
		if neighbor == kind {
			return 1
		}
		if kind == terrain.Hill && neighbor == terrain.Mountain || kind == terrain.Mountain && neighbor == terrain.Hill {
			return .5
		}
		return 0
	}
	e := reliefEdges{west: link(x-1, y), east: link(x+1, y), north: link(x, y-1), south: link(x, y+1)}
	e.interior = e.east == 1 && e.north == 1 && link(x+1, y-1) == 1
	return e
}

// Paint in tile space. Each shared edge has one owner, the tile to its
// west or south. Camera position and zoom have no part in the variation.
type reliefPatch struct {
	dst  *ebiten.Image
	geo  ebiten.GeoM
	art  *hdart.Region
	x, y int
	seed uint32
	f, g float64
	reliefEdges
}

func (p *reliefPatch) paint(pic *ebiten.Image, x, y, w, h, light float64) {
	paintFeature(p.dst, p.geo, pic, float64(p.x)+x, float64(p.y)+y+h/2, w, h, light)
}

// The continuous slope carries the shape of the range. Keep the
// distinctive rock faces on isolated hills and at the ends of spurs.
// Inside a range, vary their strength instead of stacking more crests
// on every border between two hills.
func (p *reliefPatch) hill(m *Map) {
	opacity := .96
	switch links := p.north + p.south + p.west + p.east; {
	case links >= 1.5:
		opacity = .28 + .45*p.g
	case links > 0:
		opacity = .62 + .21*p.g
	}
	x := float64(p.x) + .49 + .081*(p.east-p.west) + .18*(p.f-.5)
	y := float64(p.y) + .47 + .056*(p.south-p.north) + .15*(p.g-.5)
	w, h := .87+.28*p.g, .58+.19*p.f
	pic := m.brush(p.x, p.y, p.art.Hills)
	op := placeFeature(p.geo, pic, x, y+h/2, w, h)
	op.ColorScale.ScaleAlpha(float32(opacity))
	p.dst.DrawImage(pic, &op)
}

func (p *reliefPatch) ridge(m *Map) {
	pics := p.art.Peaks
	w, h := 1.12, .99+.15*p.g
	center := m.brush(p.x, p.y, pics)
	if p.interior {
		p.paint(pics[int(p.seed>>3)%len(pics)], 1+.13*(p.f-.5), .02, 1.11, .94*h, .80)
	}
	// Break up straight rows with a lower saddle. Don't repeat the
	// silhouette of either summit in the gap between them.
	saddle := func(dx, dy int, n uint32) *ebiten.Image {
		other := m.brush(p.x+dx, p.y+dy, pics)
		i := int(n) % len(pics)
		for pics[i] == center || pics[i] == other {
			i = (i + 1) % len(pics)
		}
		return pics[i]
	}
	// The eastward saddle sits behind both summits. A northward
	// saddle overlaps the previous row, covering its grassy foot.
	if p.north == 1 {
		p.paint(saddle(0, -1, p.seed>>11), .5+.25*(p.f-.5), .11*(p.g-.5), .89+.16*p.g, .81+.10*p.g, .81+.11*p.f)
	}
	if p.east == 1 {
		p.paint(saddle(1, 0, p.seed>>7), 1+.09*(p.g-.5), .47+.13*p.g, 1.16, .72+.18*p.f, .85+.10*p.g)
	}
	cx := .5 + .075*(p.east-p.west) + .115*(p.f-.5)
	cy := .5 + .07*(p.south-p.north) + .11*(p.g-.5) - .068
	w += .17 * (p.west + p.east)
	h += .14 * (p.north + p.south)
	p.paint(center, cx, cy, w, h, .95+.075*p.f)
}

// Grade the mixture of trees over several tiles. Integer cycles around
// the world keep the same continuous canopy across the wrapping meridian.
func (p *reliefPatch) canopy(m *Map) {
	t := 2 * math.Pi * float64(m.WrapX(p.x)) / float64(m.Width())
	y := float64(p.y)
	zone := .57*math.Sin(t*5+y*.47) + .43*math.Sin(t*3-y*.6)
	// Each group shares species with its neighbors, from stands of
	// conifers through mixed woods to open deciduous groves.
	woods := [4]int{6, 3, 4, 0}
	switch {
	case m.Plane == data.PlaneMyrror:
		woods = [4]int{0, 3, 2, 0}
		if zone < -.28 {
			woods = [4]int{1, 3, 1, 0}
		} else if zone < .25 {
			woods = [4]int{1, 0, 3, 2}
		}
	case zone < -.5:
		woods = [4]int{5, 1, 6, 5}
	case zone < -.15:
		woods = [4]int{1, 6, 5, 3}
	case zone > .42:
		woods = [4]int{2, 0, 4, 3}
	}
	trees := func(i uint32) *ebiten.Image { return p.art.Woods[woods[i%4]] }
	f, g := p.f, p.g
	if p.interior {
		p.paint(trees(p.seed>>2), 1+.18*(g-.5), 0, 1.02, .87, .84)
	}
	if p.north > 0 {
		p.paint(trees(p.seed>>6), .50+.21*(g-.5), .16*(f-.5), .87+.15*f, .72+.23*g, .86+.08*f)
	}
	if p.east > 0 {
		p.paint(trees(p.seed>>10), 1+.12*(g-.5), .5+.18*(f-.5), .68+.27*g, .69+.24*f, .86+.12*g)
	}
	// Stagger the near and far crowns to avoid a straight edge along
	// the tree line. Keep the tallest trees in the rear of the stand.
	i := p.seed >> 14
	j := (p.seed>>18)%3 + 1
	side := 1.
	if f < .5 {
		side = -1
	}
	p.paint(trees(i), .50-side*.073, .425+.105*(g-.5), .86+.09*g+.08*(p.west+p.east), .79+.17*f+.06*p.north, .90+.09*f)
	p.paint(trees(i+j), .5+side*(.14+.095*g), .57+.10*(f-.5), .55+.19*f, .55+.17*g, .94+.1*g)
	if p.south == 0 {
		p.paint(trees(p.seed>>22), .50-side*(.09+.13*g), .72+.1*(g-.5), .46+.16*g, .40+.11*f, .91+.08*f)
	}
}
