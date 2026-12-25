package maplib

import (
	"image"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

// FinishWorld runs after the starting towns are placed. Resources avoid towns
// and encounter sites. Rivers can pass under cities but avoid deposits.
func (m *Map) FinishWorld(neutrals []image.Point) {
	m.placeDeposits()
	m.ConnectTowns(neutrals)
	m.Map.ResolveTiles(m.Data, m.Plane)
	for range 10 {
		// The condition tries the river once more on the final check.
		for range 2001 {
			if m.tryRiver(dice.IntN) {
				break
			}
		}
	}
	m.Map.ResolveTiles(m.Data, m.Plane)
}

// ConnectTowns is also used on finished layouts, where rolling deposits
// and rivers a second time would change the author's terrain.
func (m *Map) ConnectTowns(neutrals []image.Point) {
	for i, from := range neutrals {
		for _, to := range neutrals[i+1:] {
			m.connectTowns(from, to)
		}
	}
}

func (m *Map) placeDeposits() {
	step := 4
	myrror := m.Plane == data.PlaneMyrror
	if myrror {
		step = 3
	}
	for y := 0; y < m.Height(); y += step {
		for x := 0; x < m.Width(); x += step {
			row := y + 1 + dice.IntN(2*step)
			p := image.Pt(x+1+dice.IntN(2*step), row)
			if !p.In(image.Rect(0, 0, m.Width(), m.Height())) || m.GetBonusTile(p.X, p.Y) != data.BonusNone ||
				m.GetEncounter(p.X, p.Y) != nil || (m.CityProvider != nil && m.CityProvider.ContainsCity(p.X, p.Y, m.Plane)) {
				continue
			}
			kind := m.baseType(p)
			if kind == terrain.Grass || (kind == terrain.Forest && dice.IntN(2) == 0) {
				tile := terrain.TileMountain1
				switch dice.IntN(7) {
				case 3, 4, 5:
					tile = terrain.TileHills1
				case 6:
					tile = terrain.TileSwamp1
				}
				m.Map.Terrain[p.X][p.Y] = tile.Index(m.Plane)
				kind = tile.TerrainType()
			}
			if b := rollDeposit(kind, myrror, dice.IntN); b != data.BonusNone {
				m.SetBonus(p.X, p.Y, b)
			}
		}
	}
}

// Keep the original numbered faces. Each die is a nine-bit value
// reduced modulo its size, so grouping ore by total weight changes odds.
func rollDeposit(kind terrain.TerrainType, myrror bool, roll func(int) int) data.BonusType {
	switch kind {
	case terrain.Swamp:
		return data.BonusNightshade
	case terrain.Forest:
		return data.BonusWildGame
	case terrain.Desert:
		n, offset := 9, 0
		if myrror {
			n, offset = 5, 5
		}
		switch roll(n) + 1 + offset {
		case 7, 8, 9:
			return data.BonusQuorkCrystal
		case 10:
			return data.BonusCrysxCrystal
		default:
			return data.BonusGem
		}
	case terrain.Mountain, terrain.Hill:
		n, offset := 18, 0
		if myrror {
			n, offset = 10, 10
		}
		face := roll(n) + 1 + offset
		if kind == terrain.Hill {
			switch face {
			case 1, 2, 3, 4, 5, 11:
				return data.BonusIronOre
			case 6, 7, 8, 13:
				return data.BonusSilverOre
			case 9, 10, 12:
				return data.BonusCoal
			case 14, 15, 16, 17:
				return data.BonusGoldOre
			case 18, 19:
				return data.BonusMithrilOre
			case 20:
				return data.BonusAdamantiumOre
			}
		} else {
			switch face {
			case 1, 2, 3, 11:
				return data.BonusIronOre
			case 4, 5, 12:
				return data.BonusSilverOre
			case 6, 7, 8, 9, 13:
				return data.BonusCoal
			case 10, 14, 15:
				return data.BonusGoldOre
			case 16, 17, 18:
				return data.BonusMithrilOre
			case 19, 20:
				return data.BonusAdamantiumOre
			}
		}
	}
	return data.BonusNone
}

// OverlandRange is the non-wrapping DOS Range for roads and town spacing.
func OverlandRange(a, b image.Point) int {
	dx, dy := max(a.X, b.X)-min(a.X, b.X), max(a.Y, b.Y)-min(a.Y, b.Y)
	return max(dx, dy) + min(dx, dy)/2
}

// RoadLine includes both endpoints. DOS advances by the truncated 16-bit
// fraction of a square, rounding distance traveled before applying the
// direction. At slope 1/6, for instance, the first rise is on step four.
func (m *Map) RoadLine(a, b image.Point) []image.Point {
	a.X, b.X = m.WrapX(a.X), m.WrapX(b.X)
	n := m.WrapDistance(a, b)
	if n == 0 {
		return []image.Point{a}
	}
	const unit = 1 << 16
	dx, dy := m.XDistance(a.X, b.X)*unit/n, (b.Y-a.Y)*unit/n
	nearest := func(distance int) int {
		if distance < 0 {
			return (distance - unit/2) / unit
		}
		return (distance + unit/2) / unit
	}
	road := make([]image.Point, n+1)
	for i := range road {
		road[i] = image.Pt(m.WrapX(a.X+nearest(dx*i)), a.Y+nearest(dy*i))
	}
	return road
}

func (m *Map) connectTowns(a, b image.Point) {
	if OverlandRange(a, b) >= 11 {
		return
	}
	line := m.RoadLine(a, b)
	if len(line) <= 2 {
		return
	}
	road := line[1 : len(line)-1]
	for _, p := range road {
		if m.water(p) {
			return
		}
	}
	for _, p := range road {
		m.SetRoad(p.X, p.Y, m.Plane == data.PlaneMyrror)
	}
}

func (m *Map) water(p image.Point) bool {
	return terrain.GetTile(m.Map.Terrain[p.X][p.Y]).IsWater()
}

func (m *Map) tryRiver(roll func(int) int) bool {
	p := image.Pt(5+roll(m.Width()-8), 5+roll(m.Height()-8))
	if m.GetBonusTile(p.X, p.Y) != data.BonusNone {
		return false
	}
	switch m.baseType(p) {
	case terrain.Mountain, terrain.Hill, terrain.River, terrain.ChaosNode, terrain.NatureNode, terrain.SorceryNode:
		return false
	}
	for x := -1; x <= 1; x++ {
		for y := -1; y <= 1; y++ {
			if m.water(p.Add(image.Pt(x, y))) {
				return false
			}
		}
	}
	downstream := roll(4)
	path := []image.Point{p}
	for attempt := 0; attempt < 30 && len(path) < 28; attempt++ {
		d := downstream
		if roll(2) == 0 && attempt > 0 {
			// Re-roll the opposite direction on the four-sided die.
			for d = roll(4); d == (downstream+2)%4; d = roll(4) {
			}
		}
		q := p.Add(compass[d])
		if !q.In(image.Rect(1, 1, m.Width()-1, m.Height()-1)) || m.GetBonusTile(q.X, q.Y) != data.BonusNone {
			continue
		}
		kind := m.baseType(q)
		switch kind {
		case terrain.Mountain, terrain.Hill, terrain.Desert, terrain.NatureNode, terrain.SorceryNode, terrain.ChaosNode:
			continue
		}
		p = q
		path = append(path, p)
		mouth := kind == terrain.River || m.water(p)
		for _, adj := range compass {
			if m.water(p.Add(adj)) {
				mouth = true
			}
		}
		if !mouth {
			continue
		}
		if len(path) < 4 || !m.supportsRiverMouth(p) {
			return false
		}
		for _, square := range path {
			m.Map.Terrain[square.X][square.Y] = terrain.TileRiver0001.Index(m.Plane)
		}
		return true
	}
	return false
}

// A river cannot end on or beside the second band of shore variants.
// Check the end and its four direct neighbors before writing any tiles.
func (m *Map) supportsRiverMouth(p image.Point) bool {
	for _, offset := range starts {
		q := p.Add(offset)
		id := m.Map.Terrain[q.X][q.Y] % terrain.MyrrorStart
		if id >= 0x62 && id <= 0xa1 {
			return false
		}
	}
	return true
}
