package maplib

import "github.com/kazzmir/master-of-magic/game/magic/data"

// TradeBonus uses all eight neighbors, even for a river. The picture of
// a river mouth still requires a cardinal connection to the shore.
func (tile FullTile) TradeBonus(m *Map, fog data.FogMap) int {
	if !tile.Tile.IsLand() || (fog != nil && fog.GetFog(tile.X, tile.Y) == data.FogTypeUnexplored) {
		return 0
	}
	total := 0
	if tile.Tile.IsRiver() {
		total += 20
	}
	if tile.adjacentWater(m, fog) {
		total += 10
	}
	return total
}

func (tile FullTile) adjacentWater(m *Map, fog data.FogMap) bool {
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			x, y := m.WrapX(tile.X+dx), tile.Y+dy
			if dx == 0 && dy == 0 || y < 0 || y >= m.Height() || fog != nil && fog.GetFog(x, y) == data.FogTypeUnexplored {
				continue
			}
			if m.IsWater(x, y) {
				return true
			}
		}
	}
	return false
}

type Site struct {
	Population, Production, Trade int
	Partial                       bool
	// Rival valuation keeps the old quarter-food estimate for game.
	rivalPopulation, savings, gold, power  int
	nightshade, mithril, adamantium, coast bool
}

// Survey estimates a town with no buildings. A nil fog map is for world
// generation and omniscient tools. In play each wizard supplies its own fog.
func (m *Map) Survey(x, y int, fog data.FogMap) Site {
	center := m.GetTile(x, y)
	if !center.Tile.IsLand() || fog != nil && fog.GetFog(x, y) == data.FogTypeUnexplored {
		return Site{Partial: true}
	}
	area, partial := m.catchment(x, y, fog)
	s := Site{Partial: partial, Trade: center.TradeBonus(m, fog), coast: center.adjacentWater(m, fog)}
	quarters, game := 0, 0
	for _, t := range area {
		divisor := 1
		if t.IsShared {
			divisor = 2
		}
		resource := t.GetBonus()
		quarters += int(t.FoodBonus().ToFloat()*4) / divisor
		game += resource.FoodBonus() / divisor
		s.Production += t.ProductionBonus(false) / divisor
		s.savings += resource.UnitReductionBonus() / divisor
		s.gold += resource.GoldBonus() / divisor
		s.power += resource.PowerBonus() / divisor
		switch resource {
		case data.BonusNightshade:
			s.nightshade = true
		case data.BonusMithrilOre:
			s.mithril = true
		case data.BonusAdamantiumOre:
			s.adamantium = true
		}
	}
	s.Population = min(25, quarters/4+game)
	s.rivalPopulation = min(25, (quarters+game)/4)
	return s
}

// RivalValue is the numerator used before dividing by travel range.
func (s Site) RivalValue() int {
	score := 10*s.rivalPopulation + s.Production + s.Trade + min(50, s.savings) + 3*s.gold + 5*s.power
	if s.nightshade {
		score += 10
	}
	if s.adamantium {
		score += 50
	} else if s.mithril {
		score += 20
	}
	if s.coast {
		score += 50
	}
	return score
}
