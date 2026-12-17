package spellbook

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

// Exclude the leather, brass corners and stack of stationary page edges.
var (
	studyPaper = image.Rect(8, 5, 312, 195)
	castPaper  = image.Rect(17, 10, 288, 170)
)

const (
	castTurnTicks = 28
	leafCols      = 64
	leafRows      = 16
	leafSize      = (leafCols + 1) * (leafRows + 1)
)

type pageCurl struct {
	spine, width, top, height, apex float64
	sin, cos, curvature, rate       float64
}

// Roll an inextensible sheet onto a cone whose apex lies on the extension
// of the spine below the book. The corner nearest the hand lifts first.
// At rest, curvature is zero and the mapping is a flat rotated page.
func curlAt(paper image.Rectangle, progress float64) pageCurl {
	t := progress * progress * (3 - 2*progress)
	width, height := float64(paper.Dx())/2, float64(paper.Dy())
	bend := math.Sin(math.Pi * t)
	s, c := math.Sincos(math.Pi*t - .69*bend)
	apexDistance := 1.25 * height
	k := 1.66 * bend / math.Atan(width/apexDistance)
	return pageCurl{
		spine: float64(paper.Min.X+paper.Max.X) / 2, width: width, top: float64(paper.Min.Y), height: height, apex: float64(paper.Max.Y) + apexDistance,
		sin: s, cos: c, curvature: k, rate: math.Hypot(1, k),
	}
}

type leafPoint struct{ x, y, z, nx, ny, nz float64 }

// Use polar distance from the apex and preserve arc length around each
// radius. The local normal also drives warm highlights along the bend.
func (c pageCurl) point(u, v float64) leafPoint {
	x, dy := u*c.width, c.apex-(c.top+v*c.height)
	radius := math.Hypot(x, dy)
	s, h := math.Sincos(c.rate * math.Atan(x/dy))
	a, b := s/c.rate, (1-h)/(c.rate*c.rate)
	dx, dz := a*c.cos-b*c.curvature*c.sin, a*c.sin+b*c.curvature*c.cos
	return leafPoint{
		c.spine + radius*dx, c.apex - radius*(1-b), radius * dz,
		-c.sin - c.curvature*dx, -c.curvature * b, c.cos - c.curvature*dz,
	}
}

func (c pageCurl) project(p leafPoint) (float64, float64) {
	// The research book leaves only five logical pixels at its top edge.
	// Keep its full sheet in view by increasing the viewing distance.
	eye := c.top + .36*c.height
	distance := 11 * c.height
	if c.top < 10 {
		distance = 22 * c.height
	}
	k := 1 / (1 - p.z/distance)
	return c.spine + (p.x-c.spine)*k, eye + (p.y-eye)*k
}

func turnLeaf(dst, book, next *ebiten.Image, progress float64) {
	turnPaper(dst, book, next, progress, studyPaper, 1)
}

func turnPaper(dst, book, next *ebiten.Image, progress float64, paper image.Rectangle, alpha float32) {
	var opts ebiten.DrawImageOptions
	opts.ColorScale.ScaleAlpha(alpha)
	if progress <= 0 {
		dst.DrawImage(book, &opts)
		return
	}
	if progress >= 1 {
		dst.DrawImage(next, &opts)
		return
	}
	curl := curlAt(paper, progress)
	hinge := int(scale.Scale(curl.spine))
	w, h := book.Bounds().Dx(), book.Bounds().Dy()
	dst.SubImage(image.Rect(hinge, 0, w, h)).(*ebiten.Image).DrawImage(next, &opts)
	dst.SubImage(image.Rect(0, 0, hinge, h)).(*ebiten.Image).DrawImage(book, &opts)

	// Soft contact near the spine and a widening penumbra at the free edge.
	shadow := math.Sin(progress * math.Pi)
	bed := dst.SubImage(scale.ScaleRect(paper)).(*ebiten.Image)
	strength := float64(alpha) * shadow
	skin.Mist(bed, curl.spine+6*shadow, curl.top+curl.height/2, 19, 2*curl.height, skin.Ink, .55*strength)
	for i := 0; i <= 8; i++ {
		x, y := curl.project(curl.point(1, float64(i)/8))
		skin.Mist(bed, x+8*shadow, y+6*shadow, 9+32*shadow, curl.height/4, skin.Ink, .48*strength)
	}

	var vertices [2][leafSize]ebiten.Vertex
	var indices [2][6 * leafCols * leafRows]uint16
	var counts [2]int
	for row := 0; row <= leafRows; row++ {
		v := float64(row) / leafRows
		for col := 0; col <= leafCols; col++ {
			u := float64(col) / leafCols
			p := curl.point(u, v)
			x, y := curl.project(p)
			i := row*(leafCols+1) + col
			for side, direction := range [...]float64{1, -1} {
				light := float32(.54 + .46*math.Abs(p.nz) - .24*direction*(p.nx+p.ny))
				vertices[side][i] = ebiten.Vertex{
					DstX: scale.Scale(float32(x)), DstY: scale.Scale(float32(y)),
					SrcX:   scale.Scale(float32(curl.spine + direction*u*curl.width)),
					SrcY:   scale.Scale(float32(curl.top + v*curl.height)),
					ColorR: light, ColorG: light, ColorB: light, ColorA: alpha,
				}
			}
			if col == 0 || row == 0 {
				continue
			}
			d := uint16(i)
			a := d - leafCols - 2
			for _, triangle := range [...][3]uint16{{a, a + 1, d}, {a, d, d - 1}} {
				// Winding after projection chooses the correct ink even
				// when both faces of a curl can be seen at once.
				l, m, r := vertices[0][triangle[0]], vertices[0][triangle[1]], vertices[0][triangle[2]]
				side := 0
				if (m.DstX-l.DstX)*(r.DstY-l.DstY) < (m.DstY-l.DstY)*(r.DstX-l.DstX) {
					side = 1
				}
				copy(indices[side][counts[side]:], triangle[:])
				counts[side] += 3
			}
		}
	}
	for i, sheet := range [...]*ebiten.Image{book, next} {
		if n := counts[i]; n > 0 {
			dst.DrawTriangles(vertices[i][:], indices[i][:n], sheet, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear})
		}
	}
}

// The casting and research books use the same two-sided leaf, in
// reverse when paging back. The UI owns these images for one turn only.
type bookTurn struct{ first, last *ebiten.Image }

func (t *bookTurn) draw(dst *ebiten.Image, u float64, reverse bool, paper image.Rectangle, alpha float32, render func(*ebiten.Image, int)) {
	if t.first == nil {
		t.first = ebiten.NewImage(scale.Scale(320), scale.Scale(200))
		t.last = ebiten.NewImage(scale.Scale(320), scale.Scale(200))
		render(t.first, 0)
		render(t.last, 2)
	}
	if reverse {
		u = 1 - u
	}
	turnPaper(dst, t.first, t.last, u, paper, alpha)
}

func (t *bookTurn) close() {
	if t.first != nil {
		t.first.Deallocate()
		t.last.Deallocate()
		*t = bookTurn{}
	}
}
