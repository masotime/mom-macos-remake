package spellbook

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

const (
	inscriptionTicks = 120 // Two seconds at 60 updates per second.
	leafTicks        = 34
)

func inscribedRow(pages []Page, learned Spell) (int, image.Rectangle) {
	for n, page := range pages {
		if page.IsResearch {
			continue
		}
		for row, spell := range page.Spells.Spells {
			if spell.Name == learned.Name {
				return n - n%2, studyBox(n%2, row)
			}
		}
	}
	return -1, image.Rectangle{}
}

// The text, foreground and reverse of the turning leaf come from the same
// spreads as the live book. Freeze them once, then release both textures
// before handing the next research choice back to the normal input loop.
func showInscription(yield coroutine.YieldFunc, draw *func(*ebiten.Image), pages []Page, known Spells, learned Spell, choose bool, rate float64, skill int, descs []string, caster SpellCaster) bool {
	left, row := inscribedRow(pages, learned)
	choose = choose && len(pages) >= 2 && (len(pages[len(pages)-2].Spells.Spells) > 0 || len(pages[len(pages)-1].Spells.Spells) > 0)
	if left < 0 {
		return choose
	}
	spread := func(i int, pick bool, spell Spell) *ebiten.Image {
		dst := ebiten.NewImage(scale.Scale(320), scale.Scale(200))
		drawStudy(dst, pages, i, i+1, known, Spell{}, spell, 0, rate, skill, descs, caster, pick, -1, 1)
		return dst
	}
	book := spread(left, false, learned)
	defer book.Deallocate()
	tick := 0
	*draw = func(dst *ebiten.Image) {
		op := ebiten.DrawImageOptions{}
		alpha := min(1, float32(tick+1)/7)
		if !choose {
			alpha = min(alpha, float32(inscriptionTicks-tick)/8)
		}
		op.ColorScale.ScaleAlpha(alpha)
		dst.DrawImage(book, &op)
		inkHelix(dst, row, learned, tick, alpha)
	}
	for ; tick < inscriptionTicks; tick++ {
		if yield() != nil {
			return false
		}
		if inputmanager.DismissNotice() {
			break
		}
	}
	if !choose {
		return false
	}
	next := spread(len(pages)-2, true, Spell{})
	defer next.Deallocate()
	*draw = func(dst *ebiten.Image) { turnLeaf(dst, book, next, float64(tick+1)/leafTicks) }
	for tick = 0; tick < leafTicks; tick++ {
		if yield() != nil {
			return false
		}
		if inputmanager.DismissNotice() {
			break
		}
	}
	return true
}

// Uncover the ink directly behind two interwoven streams of sparks.
// Keep the moving front inside this entry, even on the last row.
func inkHelix(dst *ebiten.Image, row image.Rectangle, sp Spell, tick int, a float32) {
	if tick >= 94 {
		return
	}
	u := min(1, max(0, (float64(tick)-7)/65))
	front := float64(row.Min.X) + float64(row.Dx())*u
	clip := scale.ScaleRect(row)
	clip.Min.X = scale.Scale(int(math.Round(front)))
	if !clip.Empty() {
		parchment(dst.SubImage(clip).(*ebiten.Image), image.Rect(0, 0, 320, 200), a)
	}
	tint := skin.SpellLight(sp.Magic)
	cy := float64(row.Min.Y+row.Max.Y) / 2
	intensity := float64(a) * min(1, float64(94-tick)/22)
	skin.Glow(dst, front, cy, 18, 28, tint, .67*intensity)
	for strand := range 2 {
		for i := range 72 {
			trail := float64(i) / 71
			x := front - 40*trail
			if x < float64(row.Min.X) {
				continue
			}
			angle := u*math.Pi*8 - 7.45*trail + float64(strand)*math.Pi
			depth := math.Cos(angle)
			y := cy + 14*math.Sin(angle)
			shine := intensity * (1 - trail) * (.75 + .25*depth)
			r := 1.1 + .44*depth
			skin.Glow(dst, x, y, 3*r, 3*r, tint, .41*shine)
			skin.Glow(dst, x, y, r, r, skin.Cream, .92*shine)
			if i%13 == 0 {
				skin.Spark(dst, x, y, r*1.6, tint, shine)
				skin.Glow(dst, x, y, 6*r, .45*r, tint, shine)
				skin.Glow(dst, x, y, .45*r, 6*r, tint, shine)
			}
		}
	}
}

const leafStrips = 36

// Integrate the local angle of the paper out from the spine. The free
// edge leads, lifting toward the viewer before the sheet settles flat.
type leafEdge struct{ x, lift float64 }

func leafProfile(progress float64) [leafStrips + 1]leafEdge {
	var edges [leafStrips + 1]leafEdge
	t := progress * progress * (3 - 2*progress)
	edges[0].x = 160
	for i := range leafStrips {
		u := (float64(i) + .5) / leafStrips
		theta := math.Pi*t + .88*(u-.45)*math.Sin(t*math.Pi)
		edge := edges[i]
		edge.x += 152. * math.Cos(theta) / leafStrips
		edge.lift += 152. * math.Sin(theta) / leafStrips
		edges[i+1] = edge
	}
	return edges
}

func turnLeaf(dst, book, next *ebiten.Image, progress float64) {
	hinge := scale.Scale(160)
	dst.DrawImage(next, nil)
	dst.SubImage(image.Rect(0, 0, hinge, book.Bounds().Dy())).(*ebiten.Image).DrawImage(book, nil)
	edges := leafProfile(progress)
	// The stationary pages sit below a shadow that follows the raised edge.
	shadow := math.Sin(progress * math.Pi)
	for n := range 28 {
		x := edges[leafStrips].x + float64(n)*shadow
		skin.Fill(dst, image.Rect(int(x), 5, int(x)+1, 195), skin.Ink, float32(.28*shadow*(1-float64(n)/28)))
	}
	var vertices [2][4 * leafStrips]ebiten.Vertex
	var indices [2][6 * leafStrips]uint16
	var count [2]int
	for i := range leafStrips {
		dx := edges[i+1].x - edges[i].x
		side := 0
		if dx < 0 {
			side = 1
		}
		k := count[side]
		for j := range 4 {
			col := i + j/2
			e := edges[col]
			u := float64(col) / leafStrips
			v := float64(j % 2)
			fromX := 160 + float64(1-2*side)*152*u
			fromY := 5 + v*190
			y := fromY + e.lift*((v-.5)*.18-.024)
			light := float32(1 - .38*(1-math.Abs(dx)*leafStrips/152))
			vertices[side][4*k+j] = ebiten.Vertex{DstX: scale.Scale(float32(e.x)), DstY: scale.Scale(float32(y)), SrcX: scale.Scale(float32(fromX)), SrcY: scale.Scale(float32(fromY)), ColorR: light, ColorG: light, ColorB: light, ColorA: 1}
		}
		for j, v := range [...]uint16{0, 1, 2, 1, 2, 3} {
			indices[side][k*6+j] = uint16(k*4) + v
		}
		count[side]++
	}
	for i, sheet := range []*ebiten.Image{book, next} {
		if n := count[i]; n > 0 {
			dst.DrawTriangles(vertices[i][:4*n], indices[i][:6*n], sheet, &ebiten.DrawTrianglesOptions{Filter: ebiten.FilterLinear})
		}
	}
}
