package ai

import (
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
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
	case "Floating Island":
		return island(p, world, roll)
	case "Enchant Road":
		return roadTown(p, world)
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
			if score <= best || m == nil || !p.KnowsTown(c) {
				continue
			}
			for range 25 {
				dx, dy := roll(5)-2, roll(5)-2
				// 1.31 checks contact with the town only. The random
				// offset neither wraps nor accepts row or column zero.
				x, y := c.X+dx, c.Y+dy
				if dx*dx+dy*dy == 8 || x <= 0 || x >= m.Width() || y <= 0 || y >= m.Height() || m.HasCorruption(x, y) {
					continue
				}
				t := m.GetTile(x, y).Tile
				if !t.IsLand() || t.TerrainType() == terrain.Volcano {
					continue
				}
				// Unlike the human picker, AI Corruption skips the node test.
				if name == "Raise Volcano" {
					if m.HasMagicNode(x, y) {
						continue
					}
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

// Begin at a random own city. Search straight out from it on the four
// cardinal rays. If that town is inland, try the remaining towns in order.
func island(p *player.Player, world player.AIServices, roll func(int) int) (data.PlanePoint, bool) {
	towns := p.GetCities()
	if len(towns) > 0 {
		start := roll(len(towns))
		for i := range towns {
			c := towns[(i+start)%len(towns)]
			m := world.GetMap(c.Plane)
			if m == nil {
				continue
			}
			for d := 1; d < 10; d++ {
				for _, dir := range []image.Point{{1, 0}, {0, 1}, {-1, 0}, {0, -1}} {
					x, y := m.WrapX(c.X+dir.X*d), c.Y+dir.Y*d
					if !p.CanSummonIsland(world, x, y, c.Plane) {
						continue
					}
					return data.PlanePoint{X: x, Y: y, Plane: c.Plane}, true
				}
			}
		}
	}
	return data.PlanePoint{}, false
}

func roadTown(p *player.Player, world player.AIServices) (data.PlanePoint, bool) {
	best := 0
	var pos data.PlanePoint
	for _, c := range p.GetCities() {
		m := world.GetMap(c.Plane)
		score := garrison(p, c)
		if m == nil || score <= best {
			continue
		}
		// The original picker repeats the center square test for
		// each offset. The actual spell still enchants the full area.
		road, _ := m.ExtraMap[image.Pt(c.X, c.Y)][maplib.ExtraKindRoad].(*maplib.ExtraRoad)
		if road != nil && !road.Enchanted {
			best, pos = score, data.PlanePoint{X: c.X, Y: c.Y, Plane: c.Plane}
		}
	}
	return pos, best > 0
}

// The DOS chooser looks for an Arcanus settler party outside a town.
// The game still checks stacking, wards, terrain and Planar Seal at arrival.
func ShiftTarget(p *player.Player, world player.AIServices) *player.UnitStack {
	dst := world.GetMap(data.PlaneMyrror)
	if dst == nil {
		return nil
	}
	var target *player.UnitStack
	best := 0
	// Plane Shift resolves at a square. An escort or ship can be under
	// separate orders from the settler at the same location.
	for _, army := range ownArmies(p) {
		at := army.at
		if at.Plane != data.PlaneArcanus || p.FindCity(at.X, at.Y, at.Plane) != nil {
			continue
		}
		settler, ship := false, false
		for _, u := range army.troops {
			settler = settler || u.HasAbility(data.AbilityCreateOutpost)
			ship = ship || u.IsTransport()
		}
		if !settler || ship != dst.IsWater(at.X, at.Y) {
			continue
		}
		if c, _ := world.FindCity(at.X, at.Y, data.PlaneMyrror); c != nil {
			continue
		}
		if v := ownStrength(army.troops); v > best {
			target, best = p.FindStackByUnit(army.troops[0]), v
		}
	}
	return target
}
