package ai

import (
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

// A square must still be useful at completion. A deposit can be exhausted,
// a node captured, or an enchantment lifted while the order is in progress.
func TileTarget(p *player.Player, world player.AIServices, s spellbook.Spell, roll func(int) int) (data.PlanePoint, bool) {
	switch s.Name {
	case "Transmute", "Change Terrain":
		return improveTerrain(p, world, s.Name)
	case "Corruption", "Raise Volcano":
		return ruinTerrain(p, world, s.Name, roll)
	case "Warp Node":
		return nodeTarget(p, world, hostileWizards(p, world.GetEnemies(p)), false)
	case "Disenchant True", "Disenchant Area":
		return dispelTarget(p, world, roll)
	}
	return data.PlanePoint{}, false
}

func improveTerrain(p *player.Player, world player.AIServices, name string) (data.PlanePoint, bool) {
	var target data.PlanePoint
	best := 0
towns:
	for _, c := range p.GetCities() {
		score := townValue(c, 2*int(world.GetTurnNumber()))
		m := world.GetMap(c.Plane)
		if score <= best || m == nil {
			continue
		}
		// Both searches include the corners outside the workable catchment.
		for y := max(0, c.Y-2); y <= min(m.Height()-1, c.Y+2); y++ {
			for dx := -2; dx <= 2; dx++ {
				x := m.WrapX(c.X + dx)
				if !p.IsTileExplored(x, y, c.Plane) {
					continue
				}
				if name == "Transmute" {
					switch m.GetBonusTile(x, y) {
					case data.BonusCoal, data.BonusIronOre, data.BonusSilverOre:
					default:
						continue
					}
				} else {
					t := m.GetTile(x, y).Tile.TerrainType()
					if t != terrain.Desert && t != terrain.Swamp {
						continue
					}
				}
				best, target = score, data.PlanePoint{X: x, Y: y, Plane: c.Plane}
				continue towns
			}
		}
	}
	return target, best > 0
}

func ruinTerrain(p *player.Player, world player.AIServices, name string, roll func(int) int) (data.PlanePoint, bool) {
	var target data.PlanePoint
	best := 0
	for _, v := range hostileWizards(p, world.GetEnemies(p)) {
		for _, c := range v.GetCities() {
			score := townValue(c, 200)
			if v.IsHuman() {
				score *= 2
			}
			m := world.GetMap(c.Plane)
			if score <= best || m == nil || !p.IsTileExplored(c.X, c.Y, c.Plane) {
				continue
			}
			for range 25 {
				dx, dy := roll(5)-2, roll(5)-2
				x, y := m.WrapX(c.X+dx), c.Y+dy
				if dx*dx+dy*dy == 8 || y < 0 || y >= m.Height() || !p.IsTileExplored(x, y, c.Plane) || m.HasCorruption(x, y) || m.HasMagicNode(x, y) {
					continue
				}
				t := m.GetTile(x, y).Tile
				if !t.IsLand() || t.TerrainType() == terrain.Volcano {
					continue
				}
				if name == "Raise Volcano" {
					switch t.TerrainType() {
					case terrain.Hill, terrain.Mountain, terrain.River:
						continue
					}
				}
				best, target = score, data.PlanePoint{X: x, Y: y, Plane: c.Plane}
				break
			}
		}
	}
	return target, best > 0
}

func nodeTarget(p *player.Player, world player.AIServices, foes []*player.Player, repair bool) (data.PlanePoint, bool) {
	best := 0
	var target data.PlanePoint
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m := world.GetMap(plane)
		if m == nil {
			continue
		}
		for _, pos := range m.GetMagicNodeLocations() {
			n := m.GetMagicNode(pos.X, pos.Y)
			if n == nil || n.Warped != repair || len(n.Zone) < best {
				continue
			}
			if repair {
				if n.MeldingWizard != p {
					continue
				}
			} else {
				owner, _ := n.MeldingWizard.(*player.Player)
				if !slices.Contains(foes, owner) || !p.IsTileExplored(pos.X, pos.Y, plane) {
					continue
				}
			}
			if len(n.Zone) == best && (plane != target.Plane || pos.Y > target.Y || pos.Y == target.Y && pos.X >= target.X) {
				continue
			}
			best, target = len(n.Zone), data.PlanePoint{X: pos.X, Y: pos.Y, Plane: plane}
		}
	}
	return target, best > 0
}

func dispelTarget(p *player.Player, world player.AIServices, roll func(int) int) (data.PlanePoint, bool) {
	var human *player.Player
	for _, v := range hostileWizards(p, world.GetEnemies(p)) {
		if !v.IsHuman() {
			continue
		}
		human = v
		for _, c := range v.GetCities() {
			if c.HasEnchantment(data.CityEnchantmentFlyingFortress) && p.IsTileExplored(c.X, c.Y, c.Plane) && roll(2) == 0 {
				return data.PlanePoint{X: c.X, Y: c.Y, Plane: c.Plane}, true
			}
		}
	}
	if pos, found := nodeTarget(p, world, nil, true); found {
		return pos, true
	}
	best := 0
	var target data.PlanePoint
	for _, c := range p.GetCities() {
		if c.HasEnchantment(data.CityEnchantmentCursedLands) || c.HasEnchantment(data.CityEnchantmentChaosRift) || c.HasEnchantment(data.CityEnchantmentFamine) || c.HasEnchantment(data.CityEnchantmentEvilPresence) {
			if score := townValue(c, 2*int(world.GetTurnNumber())); score > best {
				best, target = score, data.PlanePoint{X: c.X, Y: c.Y, Plane: c.Plane}
			}
		}
	}
	fort := p.FindFortressCity()
	if best > 0 || human == nil || fort == nil {
		return target, best > 0
	}
	m := world.GetMap(fort.Plane)
	if m == nil {
		return target, false
	}
	var land terrain.Continent
	for _, stack := range human.Stacks {
		if stack.Plane() != fort.Plane {
			continue
		}
		visible := p.ObserveEnemy(stack)
		if visible == nil {
			continue
		}
		for _, u := range visible.Units() {
			cost := u.GetRawUnit().StrategicCost()
			if cost <= best || len(u.GetEnchantments()) == 0 {
				continue
			}
			if land == nil {
				land = m.Map.FindContinent(fort.X, fort.Y)
			}
			if land.Contains(image.Pt(stack.X(), stack.Y())) {
				best, target = cost, data.PlanePoint{X: stack.X(), Y: stack.Y(), Plane: fort.Plane}
			}
		}
	}
	return target, best > 0
}
