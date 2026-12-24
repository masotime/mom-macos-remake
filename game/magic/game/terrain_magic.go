package game

import (
	"image"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// Only Earth Lore can be aimed at an unexplored center. Enchant Road
// may still affect unknown squares within its footprint.
func (w *Overworld) canAimArea(name string, x, y int) bool {
	return y >= 0 && y < w.Map.Height() &&
		(name == "Earth Lore" || w.Fog.GetFog(w.Map.WrapX(x), y) != data.FogTypeUnexplored)
}

// Keep the footprint continuous across the seam. Wrap only the squares
// being read or changed. Earth Lore shifts at a pole like the DOS viewport.
// Enchant Road stays on the selected square and clips the outer rows.
func terrainSpellArea(name string, x, y, height int) image.Rectangle {
	switch name {
	case "Earth Lore":
		top := max(0, min(y-6, height-12))
		return image.Rect(x-7, top, x+7, min(height, top+12))
	case "Enchant Road":
		return image.Rect(x-2, max(0, y-2), x+3, min(height, y+3))
	}
	return image.Rectangle{}
}

type terrainRitual struct {
	kind             LocationType
	animation, frame int
}

var terrainRituals = map[string]terrainRitual{
	"Earth Lore":      {LocationTypeAny, 45, -1},
	"Change Terrain":  {LocationTypeChangeTerrain, 8, 7},
	"Transmute":       {LocationTypeTransmute, 0, 6},
	"Raise Volcano":   {LocationTypeRaiseVolcano, 11, 8},
	"Enchant Road":    {LocationTypeAny, 46, -1},
	"Corruption":      {LocationTypeLand, 7, 6},
	"Warp Node":       {LocationTypeEnemyMeldedNode, 13, -1},
	"Disenchant Area": {LocationTypeDisenchant, 9, -1},
	"Disenchant True": {LocationTypeDisenchant, 9, -1},
}

// Nearby towns see the same changed terrain, but only the first two
// can react diplomatically. The 1.31 volcano search ends as soon as a
// nearby human town is found, even before reaching the target itself.
type terrainTarget struct {
	data.PlanePoint
	direct    *city.City
	nearby    []*city.City
	reactions int
}

func (m *GameModel) terrainTarget(s spellbook.Spell, pos data.PlanePoint) terrainTarget {
	t := terrainTarget{PlanePoint: pos}
	volcano := s.Name == "Raise Volcano"
	if !volcano && s.Name != "Corruption" {
		return t
	}
	world := m.GetMap(pos.Plane)
	if world == nil {
		return t
	}
	t.X = world.WrapX(pos.X)
	done := false
	for _, c := range m.AllCities() {
		if c.Plane != t.Plane || world.WrapDistance(image.Pt(c.X, c.Y), image.Pt(t.X, t.Y)) > 2 {
			continue
		}
		t.nearby = append(t.nearby, c)
		if done {
			continue
		}
		t.reactions = min(len(t.nearby), 2)
		if c.X == t.X && c.Y == t.Y {
			t.direct = c
		}
		done = volcano && c.GetBanner() == m.GetHumanPlayer().GetBanner()
	}
	return t
}

func (g *Game) castTerrain(p *player.Player, s spellbook.Spell, blocked func(*city.City) bool) {
	ritual := terrainRituals[s.Name]
	cast := func(yield coroutine.YieldFunc, pos data.PlanePoint) {
		target := g.Model.terrainTarget(s, pos)
		if target.direct != nil && blocked(target.direct) {
			return
		}
		if p.IsAI() {
			g.reportMapSpell(p, s, pos)
		}
		applied := false
		if yield != nil {
			g.doCastOnMap(yield, pos.X, pos.Y, ritual.animation, s.Sound, s.Name, func(_, _, frame int) {
				if frame == ritual.frame {
					g.applyTerrainMagic(p, s, target)
					applied = true
				}
			})
		}
		// Even a missing or abbreviated animation must resolve the order once.
		if !applied {
			g.applyTerrainMagic(p, s, target)
		}
		g.completedMagic(p, s)
		g.RefreshUI()
	}
	if p.IsAI() {
		if pos, ok := ai.TileTarget(p, g.Model, s, dice.IntN); ok {
			cast(nil, pos)
		}
		return
	}
	g.Events <- &GameEventSelectLocationForSpell{Spell: s, Player: p, LocationType: ritual.kind, SelectedFunc: func(yield coroutine.YieldFunc, x, y int) {
		cast(yield, data.PlanePoint{X: x, Y: y, Plane: g.Model.Plane})
	}}
}

func (g *Game) applyTerrainMagic(p *player.Player, s spellbook.Spell, pos terrainTarget) {
	x, y, plane := pos.X, pos.Y, pos.Plane
	m := g.Model.GetMap(plane)
	if m == nil || y < 0 || y >= m.Height() {
		return
	}
	x = m.WrapX(x)
	switch s.Name {
	case "Earth Lore", "Enchant Road":
		area := terrainSpellArea(s.Name, x, y, m.Height())
		for col := area.Min.X; col < min(area.Max.X, area.Min.X+m.Width()); col++ {
			tx := m.WrapX(col)
			for ty := area.Min.Y; ty < area.Max.Y; ty++ {
				if s.Name == "Earth Lore" {
					p.ExploreFogSquare(tx, ty, 0, plane)
				} else if m.ContainsRoad(tx, ty) {
					m.SetRoad(tx, ty, true)
				}
			}
		}
	case "Change Terrain":
		switch m.GetTile(x, y).Tile.TerrainType() {
		case terrain.Desert, terrain.Forest, terrain.Hill, terrain.Swamp:
			m.Map.SetTerrainAt(x, y, terrain.Grass, m.Data, plane)
		case terrain.Grass:
			m.Map.SetTerrainAt(x, y, terrain.Forest, m.Data, plane)
		case terrain.Volcano:
			m.RemoveVolcano(x, y)
		case terrain.Mountain:
			m.Map.SetTerrainAt(x, y, terrain.Hill, m.Data, plane)
		}
	case "Transmute":
		for _, pair := range [][2]data.BonusType{{data.BonusCoal, data.BonusGem}, {data.BonusIronOre, data.BonusGoldOre}, {data.BonusSilverOre, data.BonusMithrilOre}} {
			switch m.GetBonusTile(x, y) {
			case pair[0]:
				m.SetBonus(x, y, pair[1])
				return
			case pair[1]:
				m.SetBonus(x, y, pair[0])
				return
			}
		}
	case "Raise Volcano", "Corruption":
		if s.Name == "Raise Volcano" {
			m.SetVolcano(x, y, p)
			if c := pos.direct; c != nil {
				var lost []string
				g.stormBuildings(c, 15, dice.IntN, c.GetBanner() == g.Model.GetHumanPlayer().GetBanner(), &lost)
				g.reportSpellEvents(s.DisplayName(), lost)
			}
		} else {
			m.SetCorruption(x, y)
		}
		for i, c := range pos.nearby {
			if i < pos.reactions && c.GetBanner() != p.GetBanner() {
				g.townReaction(p, c, s)
			}
			c.ResetCitizens()
		}
	case "Warp Node":
		if n := m.GetMagicNode(x, y); n != nil && !n.Warped && n.MeldingWizard != nil && n.MeldingWizard != p {
			n.Warped, n.WarpedOwner = true, p
		}
	case "Disenchant Area", "Disenchant True":
		g.cancelArea(p, s, x, y, plane)
	}
}
