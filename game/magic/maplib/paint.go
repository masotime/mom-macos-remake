package maplib

import (
	"errors"
	"image"
	"math/rand/v2"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

type MapLayer int

const (
	PaintTerrain MapLayer = iota
	PaintResource
	PaintSite
	PaintStart
	EraseFeature
)

type MapBrush struct {
	Layer  MapLayer
	Ground terrain.TerrainType
	Bonus  data.BonusType
	Site   EncounterType
}

// Re-evaluate water from scratch in the affected neighborhood. ResolveTile
// turns ocean into shore or a lake but cannot reverse an obsolete coast.
func paintGround(m *Map, p image.Point, ground terrain.TerrainType) {
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			q := image.Pt(m.WrapX(p.X+dx), p.Y+dy)
			if q.In(worldBounds) && m.water(q) {
				m.Map.Terrain[q.X][q.Y] = terrain.TileOcean.Index(m.Plane)
			}
		}
	}
	m.Map.SetTerrainAt(p.X, p.Y, ground, m.Data, m.Plane)
}

// Studio nodes may be placed much closer to edges and neighbors than the
// generator allows. Bound the search even on a completely painted map.
func paintZone(m *Map, p image.Point) []image.Point {
	occupied := make(map[image.Point]bool)
	for _, at := range m.GetMagicNodeLocations() {
		for _, delta := range m.GetMagicNode(at.X, at.Y).Zone {
			occupied[at.Add(delta)] = true
		}
	}
	if occupied[p] {
		return nil
	}
	minimum := 5
	if m.Plane == data.PlaneMyrror {
		minimum = 10
	}
	target := minimum + rand.IntN(minimum+1)
	out := []image.Point{{}}
	for radius := 1; radius <= 2; radius++ {
		var ring []image.Point
		for x := -radius; x <= radius; x++ {
			for y := -radius; y <= radius; y++ {
				delta := image.Pt(x, y)
				q := p.Add(delta)
				if max(x, -x, y, -y) == radius && q.In(worldBounds) && !occupied[q] {
					ring = append(ring, delta)
				}
			}
		}
		rand.Shuffle(len(ring), func(i, j int) { ring[i], ring[j] = ring[j], ring[i] })
		out = append(out, ring[:min(len(ring), target-len(out))]...)
	}
	if len(out) < minimum {
		return nil
	}
	return out
}

func (d *MapDraft) clear(plane data.Plane, p image.Point) bool {
	m := d.Maps[plane]
	if e := m.GetEncounter(p.X, p.Y); e != nil && e.Type == EncounterTypePlaneTower {
		delete(d.Maps[plane.Opposite()].ExtraMap[p], ExtraKindEncounter)
	}
	if i := slices.Index(d.Starts[plane], p); i >= 0 {
		d.Starts[plane] = slices.Delete(d.Starts[plane], i, i+1)
		return true
	}
	if len(m.ExtraMap[p]) == 0 {
		return false
	}
	if m.GetMagicNode(p.X, p.Y) != nil {
		paintGround(m, p, terrain.Grass)
	}
	clear(m.ExtraMap[p])
	return true
}

// CheckStart lets the editor explain an invalid capital before a click.
// Deliberately poor or closely spaced starts are legal for custom scenarios.
func (d *MapDraft) CheckStart(plane data.Plane, p image.Point) error {
	if !startInside(p) {
		return errors.New("move farther from the edge")
	}
	if plane != data.PlaneArcanus && plane != data.PlaneMyrror {
		return errors.New("unknown plane")
	}
	m := d.Maps[plane]
	if m.water(p) || len(m.ExtraMap[p]) != 0 {
		return errors.New("choose empty land")
	}
	return nil
}

// Paint edits a single tile atomically. Terrain brushes leave compatible
// objects in place. Object brushes replace one another on the same tile.
func (d *MapDraft) Paint(plane data.Plane, p image.Point, brush MapBrush) (bool, error) {
	if !p.In(worldBounds) || (plane != data.PlaneArcanus && plane != data.PlaneMyrror) {
		return false, errors.New("outside the map")
	}
	m := d.Maps[plane]
	e := m.GetEncounter(p.X, p.Y)
	extras := m.ExtraMap[p]
	switch brush.Layer {
	case EraseFeature:
		return d.clear(plane, p), nil
	case PaintTerrain:
		g := brush.Ground
		if g < terrain.Ocean || g > terrain.Volcano || g == terrain.Shore {
			return false, errors.New("use Water to make shores and lakes")
		}
		if m.baseType(p) == g || (g == terrain.Ocean && m.water(p)) {
			return false, nil
		}
		if g == terrain.Ocean || m.GetMagicNode(p.X, p.Y) != nil {
			d.clear(plane, p)
		}
		paintGround(m, p, g)
	case PaintResource:
		if brush.Bonus <= data.BonusNone || brush.Bonus > data.BonusCrysxCrystal {
			return false, errors.New("unknown resource")
		}
		if m.water(p) {
			return false, errors.New("paint land before adding a resource")
		}
		if m.GetBonusTile(p.X, p.Y) == brush.Bonus {
			return false, nil
		}
		d.clear(plane, p)
		m.SetBonus(p.X, p.Y, brush.Bonus)
	case PaintSite:
		if brush.Site < EncounterTypeLair || brush.Site > EncounterTypeSorceryNode {
			return false, errors.New("unknown site")
		}
		if e != nil && e.Type == brush.Site {
			return false, nil
		}
		ground, node := nodeTerrain(brush.Site)
		var zone []image.Point
		switch {
		case node != MagicNodeNone:
			if previous := m.GetMagicNode(p.X, p.Y); previous != nil {
				zone = previous.Zone
			} else if zone = paintZone(m, p); zone == nil {
				return false, errors.New("leave room for the node's aura")
			}
		case m.water(p):
			return false, errors.New("paint land before placing a site")
		case brush.Site == EncounterTypePlaneTower:
			twin := d.Maps[plane.Opposite()]
			if len(twin.ExtraMap[p]) != 0 || slices.Contains(d.Starts[twin.Plane], p) {
				return false, errors.New("clear the matching square on " + twin.Plane.String())
			}
			if twin.water(p) {
				paintGround(twin, p, terrain.Grass)
			}
			twin.ExtraMap[p][ExtraKindEncounter] = &ExtraEncounter{Type: brush.Site}
		}
		d.clear(plane, p)
		extras[ExtraKindEncounter] = &ExtraEncounter{Type: brush.Site}
		if node != MagicNodeNone {
			paintGround(m, p, ground)
			extras[ExtraKindMagicNode] = &ExtraMagicNode{Kind: node, Zone: zone}
		}
	case PaintStart:
		if err := d.CheckStart(plane, p); err != nil {
			return false, err
		}
		if slices.Contains(d.Starts[plane], p) {
			return false, nil
		}
		d.Starts[plane] = append(d.Starts[plane], p)
	default:
		return false, errors.New("unknown brush")
	}
	return true, nil
}
