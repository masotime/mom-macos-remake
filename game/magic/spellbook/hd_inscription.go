package spellbook

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// The first high bell after the book opens swells into the second.
// Light the spiral just before it and finish the line on the next note.
const (
	SpiralStart      = 25
	decodeStart      = 30
	decodeEnd        = 55
	SpiralEnd        = 67
	inscriptionTicks = 96
	rewardTicks      = 120 // Leave a little longer to read before returning to the map.
	leafTicks        = 22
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

const leafStrips = 72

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
	if progress <= 0 {
		dst.DrawImage(book, nil)
		return
	}
	if progress >= 1 {
		dst.DrawImage(next, nil)
		return
	}
	hinge := scale.Scale(160)
	dst.DrawImage(next, nil)
	dst.SubImage(image.Rect(0, 0, hinge, book.Bounds().Dy())).(*ebiten.Image).DrawImage(book, nil)
	edges := leafProfile(progress)
	// The stationary pages sit below a shadow that follows the raised edge.
	shadow := math.Sin(progress * math.Pi)
	tip := edges[leafStrips].x
	skin.Mist(dst, tip+9*shadow, 103, 30*shadow, 270, skin.Ink, .52*shadow)
	skin.Mist(dst, 160+6*shadow, 104, 15, 240, skin.Ink, .47*shadow)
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
			// The bent parchment extends toward the eye. Both the paper edge
			// and the printed baselines follow the same arched surface.
			bend := math.Sin(math.Pi*u) * shadow
			y := fromY + e.lift*((v-.5)*.11-.129) - (14+4*v)*bend
			light := float32(1 - .38*(1-math.Abs(dx)*leafStrips/152) + .185*bend)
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

// Inscription is a seekable sequence of real spellbook spreads. There are
// at most two page turns: first one leaf, then directly to research.
type Inscription struct {
	row    image.Rectangle
	spell  Spell
	pages  []int
	images []*ebiten.Image
	render func(*ebiten.Image, int)
}

func pageRoute(left int, pages []Page, choose bool) []int {
	if left < 0 || left+1 >= len(pages) {
		return nil
	}
	result := []int{left}
	end := len(pages) - 2
	if !choose || end <= left || !pages[end].IsResearch ||
		len(pages[end].Spells.Spells)+len(pages[end+1].Spells.Spells) == 0 {
		return result
	}
	if left+2 < end {
		result = append(result, left+2)
	}
	return append(result, end)
}

// NewInscription shares its ink, timing, prices and page curl with the studio.
func NewInscription(pages []Page, known Spells, learned Spell, choose bool, rate float64, skill int, descs []string, caster SpellCaster) *Inscription {
	left, row := inscribedRow(pages, learned)
	route := pageRoute(left, pages, choose)
	seq := &Inscription{row: row, spell: learned, pages: route, images: make([]*ebiten.Image, len(route))}
	seq.render = func(dst *ebiten.Image, i int) {
		mark := learned
		picking := pages[i].IsResearch
		if picking {
			mark = Spell{}
		}
		drawStudy(dst, pages, i, i+1, known, Spell{}, mark, 0, rate, skill, descs, caster, picking, -1, 1)
	}
	return seq
}

func (b *Inscription) Turns() int { return max(0, len(b.pages)-1) }

func (b *Inscription) Duration() int {
	if len(b.pages) == 0 {
		return 0
	}
	if b.Turns() == 0 {
		return rewardTicks
	}
	return inscriptionTicks + b.Turns()*leafTicks
}

func (b *Inscription) Phase(tick int) string {
	switch {
	case tick < SpiralStart:
		return "Runes"
	case tick < SpiralEnd:
		return "Revelation"
	case b.Turns() == 0 || tick < inscriptionTicks:
		return "Inscription"
	case tick >= b.Duration():
		return "Research"
	}
	return "Page turn"
}

func (b *Inscription) spread(i int) *ebiten.Image {
	if b.images[i] == nil {
		b.images[i] = ebiten.NewImage(scale.Scale(320), scale.Scale(200))
		b.render(b.images[i], b.pages[i])
	}
	return b.images[i]
}

func (b *Inscription) Close() {
	for i, s := range b.images {
		if s != nil {
			s.Deallocate()
			b.images[i] = nil
		}
	}
}

func (b *Inscription) Draw(dst *ebiten.Image, tick int) {
	if len(b.pages) == 0 {
		return
	}
	if b.Turns() > 0 && tick >= inscriptionTicks {
		i := (tick - inscriptionTicks) / leafTicks
		if i >= b.Turns() {
			dst.DrawImage(b.spread(b.Turns()), nil)
			studyFooter(dst, nil, 0, true, 1)
			return
		}
		u := float64((tick-inscriptionTicks)%leafTicks+1) / leafTicks
		turnLeaf(dst, b.spread(i), b.spread(i+1), u)
		return
	}
	book := b.spread(0)
	dst.DrawImage(book, nil)
	inkHelix(dst, book, b.row, b.spell, tick)
	dark := max(0, .6-float32(tick)*.12)
	if b.Turns() == 0 {
		dark = max(dark, min(1, 1-float32(rewardTicks-tick)/9))
	}
	if dark > 0 {
		skin.Fill(dst, image.Rect(0, 0, 320, 200), color.NRGBA{A: 255}, dark)
	}
}

// InscriptionClock advances the book from the playback position of the
// same cue used for the laboratory. Silent and frame-stepped runs use nil.
type InscriptionClock func(tick int) int

func showInscription(yield coroutine.YieldFunc, draw *func(*ebiten.Image), pages []Page, known Spells, learned Spell, choose bool, rate float64, skill int, descs []string, caster SpellCaster, next InscriptionClock) bool {
	seq := NewInscription(pages, known, learned, choose, rate, skill, descs, caster)
	defer seq.Close()
	if seq.Duration() == 0 {
		return choose
	}
	tick := 0
	if next != nil {
		// If the last laboratory frame overran the beat, carry its
		// position through to the first displayed book frame.
		tick = next(0)
	}
	*draw = func(dst *ebiten.Image) { seq.Draw(dst, tick) }
	for tick < seq.Duration() {
		if yield() != nil {
			return false
		}
		if inputmanager.DismissNotice() {
			if tick >= inscriptionTicks || seq.Turns() == 0 {
				break
			}
			// A second, distinct press can fast-forward to the page
			// turn. From here the paper runs ahead of the score.
			next = nil
			tick = inscriptionTicks
		} else if next != nil {
			tick = next(tick)
		} else {
			tick++
		}
	}
	return seq.Turns() > 0
}

// The paired blue-white comets start at the middle of the line. The rune
// layer disappears between their tips, leaving the printed entry behind.
func decodeFraction(tick int) float64 {
	u := min(1, max(0, float64(tick-decodeStart)/(decodeEnd-decodeStart)))
	return u * u * (3 - 2*u)
}

func inkHelix(dst, book *ebiten.Image, row image.Rectangle, sp Spell, tick int) {
	if tick >= SpiralEnd {
		return
	}
	u := decodeFraction(tick)
	clip := scale.ScaleRect(row)
	if u < 1 {
		mask := dst.SubImage(clip).(*ebiten.Image)
		parchment(mask, image.Rect(0, 0, 320, 200), 1)
		pulse := .5 - .5*math.Cos(math.Pi*min(1, float64(tick)/decodeStart))
		color := color.NRGBA{uint8(95 + 12*pulse), uint8(62 + 72*pulse), uint8(35 + 162*pulse), 255}
		drawRunes(mask, row, sp.Index, color, .79)
		if u > 0 {
			margin := int(float64(clip.Dx()) * (1 - u) / 2)
			clip.Min.X += margin
			clip.Max.X -= margin
			dst.SubImage(clip).(*ebiten.Image).DrawImage(book, nil)
		}
	}
	if tick < SpiralStart {
		return
	}
	t := float64(tick - SpiralStart)
	strength := min(1, t/(decodeStart-SpiralStart), float64(SpiralEnd-tick)/10)
	cx, cy := float64(row.Min.X+row.Max.X)/2, float64(row.Min.Y+row.Max.Y)/2
	tint := color.NRGBA{40, 112, 255, 255}
	cobalt := color.NRGBA{29, 68, 180, 255}
	edge := skin.SpellLight(sp.Magic)
	for _, sign := range []float64{-1, 1} {
		x := cx + sign*u*float64(row.Dx()-14)/2
		skin.Mist(dst, x, cy, 17, 24, tint, strength*.6)
		for i := range 48 {
			tail := float64(i) / 47
			angle := t*.31 - tail*3.75
			depth := math.Sin(angle)
			radius := 1.85 + .57*depth - 1.0*tail
			px := x + sign*6*math.Sin(angle)
			py := cy + sign*15.7*math.Cos(angle)
			alpha := strength * (1 - tail*.78)
			skin.Mist(dst, px, py, 3.3*radius, 2.7*radius, cobalt, .56*alpha)
		}
		// On pale parchment a purely additive trail washes out to white.
		// Lay the cool shadow down first, then draw a narrow incandescent core.
		for i := range 48 {
			tail := float64(i) / 47
			angle := t*.31 - tail*3.75
			radius := 1.68 + .45*math.Sin(angle) - 1.13*tail
			px := x + sign*6*math.Sin(angle)
			py := cy + sign*15.7*math.Cos(angle)
			alpha := strength * (1 - tail*.78)
			skin.Glow(dst, px, py, radius*2, radius*2, color.NRGBA{80, 166, 255, 255}, .49*alpha)
			skin.Glow(dst, px, py, radius, radius, skin.Cream, alpha*.84)
		}
		for i := range 21 {
			a := float64(i) * 47.13
			age := math.Mod(t*.042+float64(i)*.381, 1)
			px := cx + (x-cx)*(1-age*.85) + 4*math.Sin(a+t*.15)
			py := cy + sign*(math.Sin(a*3+t*.29)*11*(1-age)+3*math.Cos(a))
			skin.Mist(dst, px, py, 2.8, 2.8, cobalt, .88*strength*(1-age))
			skin.Spark(dst, px, py, .89+.42*math.Sin(a), edge, strength*(1-age))
		}
	}
}

// A manually opened reference book uses the same two-sided leaf, in
// reverse when paging back. The UI owns these images for one turn only.
type studyTurn struct{ first, last *ebiten.Image }

func (t *studyTurn) draw(dst *ebiten.Image, u float64, reverse bool, render func(*ebiten.Image, int)) {
	if t.first == nil {
		t.first = ebiten.NewImage(scale.Scale(320), scale.Scale(200))
		t.last = ebiten.NewImage(scale.Scale(320), scale.Scale(200))
		render(t.first, 0)
		render(t.last, 2)
	}
	if reverse {
		u = 1 - u
	}
	turnLeaf(dst, t.first, t.last, u)
}

func (t *studyTurn) close() {
	if t.first != nil {
		t.first.Deallocate()
		t.last.Deallocate()
		*t = studyTurn{}
	}
}
