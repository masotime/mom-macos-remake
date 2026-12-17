package skin

import (
	_ "embed"
	"image/color"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed beads.kage
var beadSource []byte

var beadShader = sync.OnceValue(func() *ebiten.Shader {
	shader, err := ebiten.NewShader(beadSource)
	if err != nil {
		panic(err)
	}
	return shader
})

// Motes, the concentric wires and their inlaid stones share one coverage
// shader. Use output pixels so even the smallest moving highlights have a
// subpixel rim. Each of the 54 sparks has three layers.
const (
	moteCount      = 54
	lightsPerBatch = moteCount * 3
)

type beads struct {
	corners [4 * lightsPerBatch]ebiten.Vertex
	count   int
}

var beadTriangles = func() [6 * lightsPerBatch]uint16 {
	var indices [6 * lightsPerBatch]uint16
	for i := range lightsPerBatch {
		v := uint16(4 * i)
		copy(indices[6*i:], []uint16{v, v + 1, v + 2, v + 1, v + 2, v + 3})
	}
	return indices
}()

func (b *beads) add(x, y, r, inside float32, c color.NRGBA) {
	if c.A == 0 || r <= 0 {
		return
	}
	v := ebiten.Vertex{
		ColorR: float32(c.R) / 255, ColorG: float32(c.G) / 255,
		ColorB: float32(c.B) / 255, ColorA: float32(c.A) / 255,
		Custom0: r, Custom1: inside,
	}
	for n := range 4 {
		v.SrcX = float32(2*(n&1)-1) * (r + 1)
		v.SrcY = float32((n&2)-1) * (r + 1)
		v.DstX = x + v.SrcX
		v.DstY = y + v.SrcY
		b.corners[4*b.count+n] = v
	}
	b.count++
}

func (b *beads) fill(x, y, r float32, c color.NRGBA) {
	b.add(x, y, r, -1, c)
}

func (b *beads) ring(x, y, r, width float32, c color.NRGBA) {
	b.add(x, y, r+.5*width, r-.5*width, c)
}

func (b *beads) draw(dst *ebiten.Image) {
	if b.count == 0 {
		return
	}
	dst.DrawTrianglesShader(b.corners[:4*b.count], beadTriangles[:b.count*6], beadShader(), nil)
	b.count = 0
}

// SummoningRing keeps the same inclination and rotation as the inlaid floor.
func SummoningRing(dst *ebiten.Image, cx, cy int, radius, t float64, tint color.NRGBA) {
	var lights beads
	for i := range 48 {
		theta := math.Pi*float64(i)/24 + t*.032
		size := float32(1 + math.Pow(math.Cos(theta*4+t*.02), 4)*4)
		x, y := float32(float64(cx)+math.Cos(theta)*radius), float32(float64(cy)+math.Sin(theta)*radius*.259)
		lights.fill(x, y, size, tint)
	}
	lights.draw(dst)
}
