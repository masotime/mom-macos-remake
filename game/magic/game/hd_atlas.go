package game

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

type atlasMark int

const (
	atlasGround atlasMark = iota
	atlasSite
	atlasTower
	atlasArmy
	atlasTown
	atlasFortress
)

// Collect the marks once per plane when the player opens the map. A
// garrison never eclipses its town. Don't query units for site tooltips.
type atlasEntry struct {
	mark   atlasMark
	banner data.BannerType
	name   string
}

func atlasSiteAt(m *maplib.Map, p image.Point) atlasEntry {
	if n := m.GetMagicNode(p.X, p.Y); n != nil {
		return atlasEntry{mark: atlasSite, name: n.Kind.Name()}
	}
	if e := m.GetEncounter(p.X, p.Y); e != nil {
		if e.Type == maplib.EncounterTypePlaneTower {
			return atlasEntry{mark: atlasTower, name: "Tower"}
		}
		return atlasEntry{mark: atlasSite, name: e.Type.Name()}
	}
	if m.HasOpenTower(p.X, p.Y) {
		return atlasEntry{mark: atlasTower, name: "Open Tower"}
	}
	return atlasEntry{}
}

func (game *Game) atlasEntries(plane data.Plane, world *Overworld) (map[image.Point]atlasEntry, int) {
	entries := make(map[image.Point]atlasEntry)
	m := game.GetMap(plane)
	explored := 0
	for x := range m.Width() {
		for y := range m.Height() {
			if world.Fog.GetFog(x, y) == data.FogTypeUnexplored {
				continue
			}
			explored++
			pt := image.Pt(x, y)
			if e := atlasSiteAt(m, pt); e.mark != atlasGround {
				entries[pt] = e
			}
		}
	}
	viewer := game.Model.GetHumanPlayer()
	for _, other := range game.Model.Players {
		if other.Defeated {
			continue
		}
		for _, stack := range other.Stacks {
			if !other.PresentOn(stack, plane) || (other != viewer && viewer.ObserveEnemyOn(stack, plane) == nil) {
				continue
			}
			pt := image.Pt(stack.X(), stack.Y())
			e := entries[pt]
			e.mark, e.banner = atlasArmy, stack.GetBanner()
			entries[pt] = e
		}
	}
	for _, c := range game.Model.AllCities() {
		if c.Plane == plane && world.knowsCity(c) {
			// Size alone never identifies the seat of a wizard. A rival
			// can change fortresses after our scouts leave the tile.
			mark := atlasTown
			if world.Fog.GetFog(c.X, c.Y) == data.FogTypeVisible && c.HasFortress() {
				mark = atlasFortress
			}
			entries[image.Pt(c.X, c.Y)] = atlasEntry{mark, c.GetBanner(), c.Name}
		}
	}
	return entries, explored
}

func atlasGlyph(dst *ebiten.Image, r image.Rectangle, mark atlasMark, banner color.Color) {
	d := min(r.Dx(), r.Dy())
	p := r.Min.Add(r.Max).Div(2)
	x, y := float32(p.X), float32(p.Y)
	radius := float32(d) * .35
	switch mark {
	case atlasFortress:
		// Three gold battlements above a larger banner. Stay inside
		// the cell even on the first and last rows.
		w := d / 2
		top := p.Y - w
		box := image.Rect(p.X-w, top+d/6, p.X+w, p.Y+w)
		fill(dst, box, ink)
		fill(dst, box.Inset(2), gold)
		fill(dst, box.Inset(4), banner)
		for _, x := range []int{box.Min.X, p.X - d/8, box.Max.X - d/4} {
			r := image.Rect(x, top, x+d/4, box.Min.Y+3)
			fill(dst, r, ink)
			fill(dst, r.Inset(1).Add(image.Pt(0, 1)), gold)
		}
	case atlasTown:
		edge := d * 2 / 5
		box := image.Rect(p.X-edge, p.Y-edge, p.X+edge, p.Y+edge)
		fill(dst, box, ink)
		fill(dst, box.Inset(2), cream)
		fill(dst, box.Inset(4), banner)
	case atlasArmy:
		vector.FillCircle(dst, x, y, radius, ink, true)
		vector.StrokeCircle(dst, x, y, radius*.66, radius*.4, banner, true)
	case atlasTower:
		w := max(2, d/9)
		for _, v := range []struct {
			width int
			tone  color.Color
		}{{w + 2, ink}, {w, cream}} {
			fill(dst, image.Rect(p.X-v.width, p.Y-d/3, p.X+v.width, p.Y+d/3), v.tone)
			fill(dst, image.Rect(p.X-v.width-2, p.Y-d/3, p.X+v.width+2, p.Y-d/6), v.tone)
		}
	case atlasSite:
		vector.FillCircle(dst, x, y, radius*.7, ink, true)
		vector.FillCircle(dst, x, y, radius*.49, gold, true)
	}
}

func atlasLegend(dst *ebiten.Image) {
	for i, item := range []struct {
		mark atlasMark
		name string
	}{{atlasTown, "City"}, {atlasArmy, "Army"}, {atlasSite, "Site"}, {atlasTower, "Tower"}, {atlasFortress, "Fortress"}} {
		x, y := 245+i%2*32, 99+i/2*9
		tone, width := color.Color(gold), 31
		if item.mark == atlasFortress {
			tone, width = chartColor(data.BannerBlue), 63
		}
		atlasGlyph(dst, scale.ScaleRect(image.Rect(x, y+2, x+5, y+7)), item.mark, tone)
		skin.Text(dst, item.name, image.Rect(x+7, y, x+width, y+9), 6.8, skin.Cream, 1)
	}
}
