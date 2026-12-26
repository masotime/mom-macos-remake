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

// Independent cities and armies share a captain. They have no wizard.
var RaiderCaptain = sync.OnceValue(func() *ebiten.Image { return sheet("freecaptain") })

var Audience = sync.OnceValue(func() *ebiten.Image { return sheet("audience") })

// Both sheets follow the enchantment table. The first has a shorter first
// row, so use measured cell centers to keep the adjacent illustrations out.
var visions = sync.OnceValue(func() [24]*ebiten.Image {
	var out [24]*ebiten.Image
	for n, name := range []string{"visions1", "visions2"} {
		art := sheet(name)
		for i := range 12 {
			x := 181 + 362*(i%4)
			y := [2][3]int{{172, 516, 886}, {181, 543, 905}}[n][i/4]
			out[n*12+i] = art.SubImage(image.Rect(x-164, y-164, x+164, y+164)).(*ebiten.Image)
		}
	}
	return out
})

var portents = atlas("portents", 2, 1, 3)

func Vision(spell data.Enchantment) *ebiten.Image {
	if spell == data.GreatUnsummoning || spell == data.DeathWish {
		return portents()[spell-data.GreatUnsummoning]
	}
	if spell < data.EnchantmentAwareness || spell > data.EnchantmentZombieMastery {
		return Emblem(4)
	}
	return visions()[spell-data.EnchantmentAwareness]
}

const segments = 160

var disk = func() [segments * 3]uint16 {
	var index [segments * 3]uint16
	for i := range segments {
		index[i*3+1] = uint16(i + 1)
		index[i*3+2] = uint16(1 + (i+1)%segments)
	}
	return index
}()

// Circle samples a painting or a rendered performance. Account for atlas subimages
// whose texture coordinates start at the upper left of the parent image.
func Circle(dst, src *ebiten.Image, center image.Point, radius int, a float32) {
	circleAt(dst, src, float64(center.X), float64(center.Y), float64(radius), a)
}

func circleAt(dst, src *ebiten.Image, x, y, radius float64, a float32) {
	if src == nil || a <= 0 || radius <= 0 {
		return
	}
	cx, cy := scale.Scale2(float32(x), float32(y))
	r := scale.Scale(float32(radius))
	b := src.Bounds()
	u, v, s := float32(b.Min.X+b.Max.X)*.5, float32(b.Min.Y+b.Max.Y)*.5, float32(min(b.Dx(), b.Dy()))*.5-1
	vertex := func(x, y float32) ebiten.Vertex {
		return ebiten.Vertex{DstX: cx + x*r, DstY: cy + y*r, SrcX: u + x*s, SrcY: v + y*s, ColorR: 1, ColorG: 1, ColorB: 1, ColorA: a}
	}
	var vertices [segments + 1]ebiten.Vertex
	vertices[0] = vertex(0, 0)
	for i := range segments {
		y, x := math.Sincos(float64(i) * 2 * math.Pi / segments)
		vertices[i+1] = vertex(float32(x), float32(y))
	}
	dst.DrawTriangles(vertices[:], disk[:], src, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear})
}

// The illuminated rim is animated independently of the portrait. All
// geometry is drawn at output resolution, including the fine bead work.
func Orb(dst, src *ebiten.Image, center image.Point, radius int, tick uint64, a float32) {
	OrbAt(dst, src, float64(center.X), float64(center.Y), float64(radius), tick, a)
}

// OrbAt preserves fractional positions and rim size during a slow spiral.
func OrbAt(dst, src *ebiten.Image, x, y, radius float64, tick uint64, a float32) {
	if radius <= 0 || a <= 0 {
		return
	}
	cx, cy := scale.Scale2(float32(x), float32(y))
	r, u := scale.Scale(float32(radius)), scale.Scale(float32(1))
	var lights beads
	lights.fill(cx, cy, r+3.5*u, fade(Field, a))
	lights.draw(dst)
	circleAt(dst, src, x, y, radius, a)
	lights.ring(cx, cy, r, .53*u, fade(Gold, a))
	lights.ring(cx, cy, r+1.3*u, .25*u, fade(Brass, a))
	lights.ring(cx, cy, r+3*u, .36*u, fade(Brass, a))
	for i := range 48 {
		t := float64(i) * math.Pi / 24
		sy, sx := math.Sincos(t)
		x, y := cx+float32(sx)*(r+2*u), cy+float32(sy)*(r+2*u)
		k := float32(.62 + .38*math.Cos(3*t-float64(tick)*.065))
		bead := .33 * u
		if i%6 == 0 {
			bead = 1.16 * u
			lights.fill(x, y, bead+.4*u, fade(Brass, a))
			lights.fill(x, y, bead, fade(color.NRGBA{4, 55, 74, 255}, a))
			x -= .18 * u
			y -= .26 * u
			bead = .65 * u
		}
		lights.fill(x, y, bead*(1+4*k), fade(Gold, a*k*k*.11))
		lights.fill(x, y, bead, fade(Cream, k*a))
	}
	lights.draw(dst)
}

var familiars = atlas("familiars", 3, 2, 2)

func Familiar(realm data.MagicType) *ebiten.Image {
	i := 0
	switch realm {
	case data.DeathMagic:
		i = 1
	case data.LifeMagic:
		i = 2
	case data.NatureMagic:
		i = 3
	case data.SorceryMagic:
		i = 4
	}
	return familiars()[i]
}

func BrokenWand() *ebiten.Image { return familiars()[5] }
