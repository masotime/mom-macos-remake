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

func earthLoreY(y, height int) int {
	if height < 12 {
		return height / 2
	}
	return max(6, min(height-6, y))
}

// Keep this rectangle unwrapped so it projects to a continuous frame
// across the seam. Wrap individual squares only when reading or exploring.
func earthLoreTiles(x, y, height int) image.Rectangle {
	center := earthLoreY(y, height)
	return image.Rect(x-7, max(0, center-6), x+7, min(height, center+6))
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

func (g *Game) castTerrain(p *player.Player, s spellbook.Spell, blocked func(*city.City) bool) {
	ritual := terrainRituals[s.Name]
	cast := func(yield coroutine.YieldFunc, pos data.PlanePoint) {
		if s.Name == "Raise Volcano" || s.Name == "Corruption" {
			c, _ := g.Model.FindCity(pos.X, pos.Y, pos.Plane)
			if blocked(c) {
				g.ShowFizzleSpell(s, p)
				return
			}
		}
		if p.IsAI() {
			g.reportMapSpell(p, s, pos)
		}
		applied := false
		if yield != nil {
			g.doCastOnMap(yield, pos.X, pos.Y, ritual.animation, s.Sound, s.Name, func(_, _, frame int) {
				if frame == ritual.frame {
					g.applyTerrainMagic(p, s, pos)
					applied = true
				}
			})
		}
		// Even a missing or abbreviated animation must resolve the order once.
		if !applied {
			g.applyTerrainMagic(p, s, pos)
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

func (g *Game) applyTerrainMagic(p *player.Player, s spellbook.Spell, pos data.PlanePoint) {
	x, y, plane := pos.X, pos.Y, pos.Plane
	m := g.Model.GetMap(plane)
	if m == nil || y < 0 || y >= m.Height() {
		return
	}
	x = m.WrapX(x)
	switch s.Name {
	case "Earth Lore":
		area := earthLoreTiles(x, y, m.Height())
		for tx := area.Min.X; tx < area.Max.X; tx++ {
			for ty := area.Min.Y; ty < area.Max.Y; ty++ {
				p.ExploreFogSquare(tx, ty, 0, plane)
			}
		}
	case "Enchant Road":
		for dx := -2; dx <= 2; dx++ {
			tx := m.WrapX(x + dx)
			for ty := max(0, y-2); ty <= min(m.Height()-1, y+2); ty++ {
				if m.ContainsRoad(tx, ty) {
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
			if c, owner := g.Model.FindCity(x, y, plane); c != nil {
				var lost []string
				g.stormBuildings(c, 15, dice.IntN, owner.IsHuman(), &lost)
				g.reportSpellEvents(s.DisplayName(), lost)
			}
		} else {
			m.SetCorruption(x, y)
		}
		// The original keeps two nearby city indices, including corner squares.
		reactions := 0
		for _, owner := range g.Model.Players {
			for _, c := range owner.GetCities() {
				if c.Plane == plane && m.WrapDistance(image.Pt(c.X, c.Y), image.Pt(x, y)) <= 2 {
					if owner != p {
						g.townReaction(p, c, s)
					}
					c.ResetCitizens()
					reactions++
					if reactions == 2 {
						return
					}
				}
			}
		}
	case "Warp Node":
		if n := m.GetMagicNode(x, y); n != nil && !n.Warped && n.MeldingWizard != nil && n.MeldingWizard != p {
			n.Warped, n.WarpedOwner = true, p
		}
	case "Disenchant Area", "Disenchant True":
		g.cancelArea(p, s, x, y, plane)
	}
}
