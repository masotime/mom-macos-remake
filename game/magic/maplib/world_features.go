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
		for range 2000 {
			if m.tryRiver() {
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
			p := image.Pt(x+1+dice.IntN(2*step), y+1+dice.IntN(2*step))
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
			if b := rollDeposit(kind, myrror); b != data.BonusNone {
				m.SetBonus(p.X, p.Y, b)
			}
		}
	}
}

func rollDeposit(kind terrain.TerrainType, myrror bool) data.BonusType {
	switch kind {
	case terrain.Swamp:
		return data.BonusNightshade
	case terrain.Forest:
		return data.BonusWildGame
	case terrain.Desert:
		n := dice.IntN(9)
		if myrror {
			n = 5 + dice.IntN(5)
		}
		if n < 6 {
			return data.BonusGem
		}
		if n == 9 {
			return data.BonusCrysxCrystal
		}
		return data.BonusQuorkCrystal
	case terrain.Mountain, terrain.Hill:
		// Iron, silver, coal, gold, mithril, adamantium.
		weights := [6]int{6, 4, 3, 4, 1, 0}
		if kind == terrain.Mountain {
			weights = [6]int{4, 3, 5, 3, 3, 0}
		}
		total := 18
		if myrror {
			total = 10
			weights = [6]int{1, 1, 1, 4, 2, 1}
			if kind == terrain.Mountain {
				weights = [6]int{1, 1, 1, 2, 3, 2}
			}
		}
		n := dice.IntN(total)
		for i, b := range [...]data.BonusType{data.BonusIronOre, data.BonusSilverOre, data.BonusCoal, data.BonusGoldOre, data.BonusMithrilOre, data.BonusAdamantiumOre} {
			n -= weights[i]
			if n < 0 {
				return b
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

func (m *Map) connectTowns(a, b image.Point) {
	n := m.WrapDistance(a, b)
	if n == 0 || OverlandRange(a, b) >= 11 {
		return
	}
	dx, dy := m.XDistance(a.X, b.X), b.Y-a.Y
	var road []image.Point
	for i := 1; i < n; i++ {
		p := image.Pt(m.WrapX(((a.X+m.Width())*n+dx*i+n/2)/n), (a.Y*n+dy*i+n/2)/n)
		if terrain.GetTile(m.Map.Terrain[p.X][p.Y]).IsWater() {
			return
		}
		road = append(road, p)
	}
	for _, p := range road {
		m.SetRoad(p.X, p.Y, m.Plane == data.PlaneMyrror)
	}
}

func (m *Map) water(p image.Point) bool {
	return terrain.GetTile(m.Map.Terrain[p.X][p.Y]).IsWater()
}

func (m *Map) tryRiver() bool {
	p := image.Pt(5+dice.IntN(m.Width()-8), 5+dice.IntN(m.Height()-8))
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
	downstream := dice.IntN(4)
	path := []image.Point{p}
	for attempt := 0; attempt < 30 && len(path) < 28; attempt++ {
		d := downstream
		if attempt > 0 && dice.IntN(2) == 0 {
			d = (downstream + 3 + dice.IntN(3)) % 4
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
		if len(path) < 4 {
			return false
		}
		for _, square := range path {
			m.Map.Terrain[square.X][square.Y] = terrain.TileRiver0001.Index(m.Plane)
		}
		return true
	}
	return false
}
