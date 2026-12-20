package maplib

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// One transparent layer of relief and static landmarks per plane.
// Animated water runs behind it. Roads and corruption draw over it,
// followed by the caller's fog, settlement markers and viewport.
type minimapLayer struct {
	layer      *ebiten.Image
	valid      bool
	projection ebiten.GeoM
	plane      data.Plane
	known      []bool
	markers    map[image.Point]minimapMarker
	positions  []image.Point // live squares, including copies at the world seam
}

// Store values rather than pointers so in-place changes are visible.
// A road can run under a mineral, and corruption covers everything on
// its tile. Keep that whole stack live and in its original draw order.
type minimapMarker struct {
	live, guarded, tower bool
	bonus                data.BonusType
	site                 EncounterType
}

func markerAt(extras map[ExtraKind]ExtraTile) minimapMarker {
	enc := getExtra[*ExtraEncounter](extras, ExtraKindEncounter)
	mark := minimapMarker{guarded: enc != nil}
	if extras[ExtraKindRoad] != nil || extras[ExtraKindCorruption] != nil {
		mark.live = true
		return mark
	}
	if enc != nil {
		mark.site = enc.Type
	}
	if deposit := getExtra[*ExtraBonus](extras, ExtraKindBonus); deposit != nil {
		mark.bonus = deposit.Bonus
	}
	mark.tower = extras[ExtraKindOpenTower] != nil
	return mark
}

// Only compare occupied, explored squares. The count detects removals.
func (c *minimapLayer) sameMarkers(m *Map, fog data.FogMap) bool {
	count := 0
	for p, extras := range m.ExtraMap {
		if len(extras) == 0 || fog != nil && fog.GetFog(p.X, p.Y) == data.FogTypeUnexplored {
			continue
		}
		if previous, ok := c.markers[p]; !ok || previous != markerAt(extras) {
			return false
		}
		count++
	}
	return count == len(c.markers)
}

// refresh reports whether the caller needs to repaint the transparent layer.
// The landscape grid owns the layer and invalidates it on terrain edits.
func (c *minimapLayer) refresh(m *Map, bounds image.Rectangle, projection ebiten.GeoM, fog data.FogMap) bool {
	if c.layer == nil || c.layer.Bounds() != bounds {
		if c.layer != nil {
			c.layer.Deallocate()
		}
		c.layer = ebiten.NewImageWithOptions(bounds, nil)
		c.known = make([]bool, m.Width()*m.Height())
		c.markers = make(map[image.Point]minimapMarker)
		c.valid = false
	}
	changed := !c.valid || c.projection != projection || c.plane != m.Plane
	// Only a change in what has been explored affects the edges of the
	// relief. Moving sight over known tiles only changes the fog overlay.
	for x := range m.Width() {
		for y := range m.Height() {
			i := x*m.Height() + y
			seen := fog == nil || fog.GetFog(x, y) != data.FogTypeUnexplored
			if c.known[i] != seen {
				c.known[i] = seen
				changed = true
			}
		}
	}
	if !changed && c.sameMarkers(m, fog) {
		return false
	}
	clear(c.markers)
	for p, extras := range m.ExtraMap {
		if len(extras) > 0 && (fog == nil || fog.GetFog(p.X, p.Y) != data.FogTypeUnexplored) {
			c.markers[p] = markerAt(extras)
		}
	}
	c.layer.Clear()
	c.positions = c.positions[:0]
	c.valid, c.projection, c.plane = true, projection, m.Plane
	return true
}
