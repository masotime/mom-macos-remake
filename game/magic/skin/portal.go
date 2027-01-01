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

// WizardMedallion frames a painted portrait for the circular audience and
// spell targets. Raven's horns occupy the two corners of his square card.
func WizardMedallion(base int) *ebiten.Image {
	if base == int(data.WizardRaven) {
		return ravenMedallion()
	}
	return Wizard(base)
}

// Map the top of the round opening back to the painting. Leave everything
// from the eyebrows down in place. Above them, bend the top edge of the
// sky along the rim and bring the horns a little closer together.
func ravenCap(x, y float64) (float64, float64) {
	t := min(1., max(0., (-y-.238)/.477))
	t = t * t * (3 - 2*t)
	halfHeight := math.Sqrt(max(.001, 1-x*x))
	return min(1., max(-1., x*(1+.217*t))), max(-.998, y+t*(y/halfHeight-y-.034))
}

var ravenMedallion = sync.OnceValue(func() *ebiten.Image {
	src := Wizard(int(data.WizardRaven))
	size := src.Bounds().Dx()
	dst := ebiten.NewImage(size, size)
	// Sample the curved cap once at painting resolution. The whole lower
	// part is a single row of flat quads, including the pendant.
	const cols, rows = 64, 20
	vertices := make([]ebiten.Vertex, 0, (cols+1)*(rows+2))
	indices := make([]uint16, 0, cols*(rows+1)*6)
	pixel := func(u float64) float32 { return float32((1 + u) * float64(size) / 2) }
	for j := 0; j <= rows+1; j++ {
		y := -1 + .762*float64(j)/rows
		if j > rows {
			y = 1
		}
		for i := 0; i <= cols; i++ {
			x := -1 + 2*float64(i)/cols
			u, v := ravenCap(x, y)
			vertices = append(vertices, ebiten.Vertex{DstX: pixel(x), DstY: pixel(y), SrcX: pixel(u), SrcY: pixel(v), ColorR: 1, ColorG: 1, ColorB: 1, ColorA: 1})
			if i > 0 && j > 0 {
				d := uint16(len(vertices) - 1)
				b := d - cols - 1
				indices = append(indices, b-1, b, d, b-1, d, d-1)
			}
		}
	}
	dst.DrawTriangles(vertices, indices, src, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear})
	return dst
})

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

// OrbMotes draws sparks behind a wizard's orb, using the same coordinates
// as OrbAt. They rise on either side and dip behind the rim, leaving the
// eyes and mouth visible even while the apparition is fading in.
func OrbMotes(dst *ebiten.Image, x, y, radius, t float64, a float32) {
	if radius <= 0 || a <= 0 {
		return
	}
	cx, cy := scale.Scale2(x, y)
	r := scale.Scale(radius)
	var lights beads
	for i := range moteCount {
		life := moteLife(float64(i), t)
		u, v := orbMote(i, life, t)
		lights.mote(float32(cx+r*u), float32(cy+r*v), float32(3*r), life, Gold, .8*a)
	}
	lights.draw(dst)
}

func orbMote(i int, life, t float64) (float64, float64) {
	k := float64(i)
	theta := math.Pi*(.5-.93*life) - .16*math.Sin(.05*t+k*3)
	if i%2 == 0 {
		theta = math.Pi - theta
	}
	d := .86 + .49*(.5+.5*math.Cos(k*3.7+.034*t))
	s, c := math.Sincos(theta)
	return c * d, s * d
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
