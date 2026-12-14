package combat

import (
	"image"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

var ramparts = sync.OnceValue(func() [4]*ebiten.Image {
	im, err := readMeadow("ramparts.png")
	if err != nil {
		panic(err)
	}
	src := ebiten.NewImageFromImage(im)
	var cells [4]*ebiten.Image
	for i := range cells {
		cells[i] = src.SubImage(image.Rect(0, 0, 512, 512).Add(image.Pt(512*(i%2), 512*(i/2)))).(*ebiten.Image)
	}
	return cells
})

type parapet struct {
	ax, ay, bx, by                  float64 // coordinates on the movement grid
	stone, gate, rubble, fire, dark bool
	front                           bool
	phase                           float64
}

// Grid x increases towards the NE and y towards the SE. The gate occupies
// an eastern edge by itself. Sorting the two sides of a corner independently
// lets a unit on that tile pass in front of one face and behind the other.
func wallFaces(t TilePoint, emit func(parapet)) {
	x, y, b := float64(t.X), float64(t.Y), t.Tile
	for _, d := range [...]struct {
		x, y float64
		wall WallKind
		fire FireSide
		dark DarknessSide
	}{
		{0, -.5, WallKindWest, FireSideWest, DarknessSideWest},
		{.5, 0, WallKindNorth, FireSideNorth, DarknessSideNorth},
		{0, .5, WallKindEast, FireSideEast, DarknessSideEast},
		{-.5, 0, WallKindSouth, FireSideSouth, DarknessSideSouth},
	} {
		gate := b.Wall != nil && d.wall == WallKindEast && b.Wall.Contains(WallKindGate)
		stone := gate || (b.Wall != nil && b.Wall.Contains(d.wall))
		fire := b.Fire != nil && b.Fire.Contains(d.fire)
		dark := b.Darkness != nil && b.Darkness.Contains(d.dark)
		if !stone && !fire && !dark {
			continue
		}
		cx, cy := x+d.x, y+d.y
		dx, dy := math.Abs(d.y), math.Abs(d.x)
		emit(parapet{cx - dx, cy - dy, cx + dx, cy + dy, stone, gate, b.WallDestroyed, fire, dark, d.y > d.x, cx + cy})
	}
}

func (combat *CombatScreen) drawParapet(dst *ebiten.Image, point TilePoint, edge parapet, cam ebiten.GeoM) {
	ax, ay := cam.Apply(edge.ax, edge.ay)
	bx, by := cam.Apply(edge.bx, edge.by)
	z := combat.CameraScale
	stone := func() {
		if !edge.stone {
			return
		}
		i := 0
		if edge.gate {
			i = 1
		}
		if edge.rubble {
			i = 2
		}
		wall := dst
		if edge.front && (edge.fire || edge.dark) {
			// The end caps extend into the adjoining face. A later stone
			// would cut a vertical stripe through its neighbour's fire.
			r := dst.Bounds()
			r.Min.X = int(math.Ceil(scale.Scale(ax) - .5))
			r.Max.X = int(math.Ceil(scale.Scale(bx) - .5))
			if !r.Overlaps(dst.Bounds()) {
				return
			}
			wall = dst.SubImage(r).(*ebiten.Image)
		}
		drawMasonry(wall, i, (ax+bx)*.5, (ay+by)*.5, ax, ay, bx, by)
	}
	rise := func(kind skin.Phenomenon, active uint64, height, offset float64) {
		h := 1.
		if active > 0 {
			h = math.Min(1, (float64(combat.Counter-min(active, combat.Counter))+1)/36)
		}
		dy := offset * z
		if !edge.front {
			dy = -dy
		}
		opacity := float32(.89)
		if edge.front && edge.stone {
			opacity = .68
			if edge.gate || edge.rubble {
				opacity = .48
			}
		}
		skin.Atmosphere(dst, kind, ax, ay+dy, bx, by+dy, height*z*h, edge.phase, combat.Counter, opacity)
	}
	if edge.front {
		stone()
	}
	if edge.fire && !edge.front {
		rise(skin.Firewall, point.Tile.FireActive, 21, 2)
	}
	if edge.dark {
		rise(skin.ShadowWall, point.Tile.DarknessActive, 26, 1)
	}
	if edge.fire && edge.front {
		rise(skin.Firewall, point.Tile.FireActive, 21, 2)
	}
	if !edge.front {
		stone()
	}
}

func (combat *CombatScreen) drawFlyingTown(dst *ebiten.Image, cam ebiten.GeoM) {
	x, y := cam.Apply(TownCenterX-.5, TownCenterY-.5)
	z := combat.CameraScale
	skin.Atmosphere(dst, skin.CloudBank, x-91*z, y+43*z, x+91*z, y+43*z, 86*z, 0, combat.Counter, 1)
}

// Ground origin and 2-unit footprint match the model in ramparts.py.
func drawMasonry(dst *ebiten.Image, id int, x, y, ax, ay, bx, by float64) {
	k := (bx - ax) / (128 * math.Sqrt2)
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-256, -352)
	op.GeoM.Scale(math.Copysign(k, ay-by), k)
	op.GeoM.Translate(x, y)
	scale.DrawScaled(dst, ramparts()[id], &op)
}

func drawBastion(dst *ebiten.Image, t TilePoint, cam ebiten.GeoM) {
	x, y := float64(t.X)-.5, float64(t.Y)-.5
	if t.Tile.Wall.Contains(WallKindNorth) {
		x++
	}
	if t.Tile.Wall.Contains(WallKindEast) {
		y++
	}
	ax, ay := cam.Apply(x, y)
	bx, by := cam.Apply(x+1, y)
	drawMasonry(dst, 3, ax, ay, ax, ay, bx, by)
}
