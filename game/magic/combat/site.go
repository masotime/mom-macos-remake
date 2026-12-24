package combat

import (
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Campaign battles get a battlefield tied to a world square. Editor and
// multiplayer scenarios can still lay out custom maps on the full canvas.
type BattleSite struct {
	Hills, Forest bool
	Location      string
	Roads         [9]bool // NW through SE, centered on the combat square
}

// Retain the settlement name even if the outcome destroys it. Standalone
// battle scenarios need not supply a campaign location.
func (z ZoneType) Location() string {
	if z.City != nil && z.City.Name != "" {
		return z.City.Name
	}
	if z.Site != nil {
		return z.Site.Location
	}
	return ""
}

// Rotate the original battle grid to the HD camera. (8, 12) is the gate.
// The remaining landscape fills the margins when the camera is panned.
func boardPoint(x, y int) image.Point { return image.Pt(22-y, x+3) }
func inBattle(x, y int) bool {
	a, b := y-3, 22-x
	return a >= 0 && a < 21 && b >= 0 && b < 22 && a+b >= 11 && a+b < 32 && abs(a-b) < 10
}

var headings = [4]image.Point{{0, 1}, {-1, 0}, {0, -1}, {1, 0}}

func (m *CombatModel) prepareSite(x, y int) {
	seed := dice.Seed(10039 + x*y*(5+int(m.Plane)))
	if m.Zone.City == nil && m.Zone.Encounter != ZoneNone && m.Zone.Encounter != ZoneChaosNode {
		old := &m.Tiles[TownCenterY][TownCenterX].ExtraObject
		m.Tiles[TownCenterY-1][TownCenterX].ExtraObject = *old
		*old = TileTop{Index: -1}
	}
	if m.Zone.City != nil && !m.Zone.ordinaryCity() {
		p := boardPoint(6, 11)
		pic := 17
		if m.Zone.City.Outpost {
			pic = 2
		}
		m.Tiles[p.Y][p.X].ExtraObject = TileTop{Lbx: "cmbtcity.lbx", Index: pic, Alignment: TileAlignBottom}
	}
	if m.Landscape == CombatLandscapeWater {
		m.islandDecks()
		return
	}
	count := 5
	switch m.Landscape {
	case CombatLandscapeMountain:
		count = 30
	case CombatLandscapeTundra, CombatLandscapeDesert:
		count = 10
	default:
		if m.Zone.Site.Hills {
			count = 20
		}
	}
	var land battleGround
	scatter := func(n, base, span int, kind uint8) {
		for range n {
			p := image.Pt(seed.IntN(21), seed.IntN(22))
			p.X += headings[seed.IntN(4)].X
			p.Y += headings[seed.IntN(4)].Y
			for range base + 1 + seed.IntN(span) {
				p = p.Add(headings[seed.IntN(4)])
				p.X = min(20, max(0, p.X))
				p.Y = min(21, max(0, p.Y))
				land[p.Y][p.X].kind = kind
			}
		}
	}
	scatter(count, 3, 8, rough)
	scatter(8, 0, 4, dirt)
	m.buildApproaches(&seed, &land)
	land.prepare(&seed, m)
	land.obstacles(&seed, m)
	for y, row := range land {
		for x, cell := range row {
			pt := boardPoint(x, y)
			tile := m.GetTile(pt.X, pt.Y)
			if tile == nil {
				continue
			}
			tile.Rough, tile.Road, tile.Obstacles = cell.kind == rough, cell.road, cell.obstacles
			// Preserve towns and encounters. On the playable grid, a
			// landscape prop should always mean higher walking cost.
			if tile.ExtraObject.Lbx == "cmbtcity.lbx" || m.structureAt(pt.X, pt.Y) {
				continue
			}
			tile.ExtraObject = TileTop{Index: -1}
			switch {
			case tile.Rough:
				tile.ExtraObject = TileTop{Index: 53 + (3*x+y)%5, Lbx: tile.Lbx, Alignment: TileAlignMiddle}
			case tile.Obstacles > 0:
				tile.ExtraObject = TileTop{Index: cell.scenery, Lbx: tile.Lbx, Alignment: TileAlignMiddle}
			}
		}
	}
}

func (m *CombatModel) buildApproaches(seed *dice.Seed, land *battleGround) {
	r := m.Zone.Site.Roads
	if !r[4] {
		return
	}
	// Neighboring roads in each pair feed a common approach.
	for i, dirs := range [][2]int{{5, 2}, {1, 0}, {3, 6}, {7, 8}} {
		if !r[dirs[0]] && !r[dirs[1]] {
			continue
		}
		p := image.Pt(10, 10)
		if m.Zone.City != nil && !m.Zone.City.Outpost {
			p = [4]image.Point{{7, 12}, {7, 11}, {6, 12}, {7, 12}}[i]
		}
		straight := 3 - i
		previous, run := straight, 0
		for p.In(image.Rect(0, 0, 21, 22)) {
			land[p.Y][p.X].road = true
			if !p.Add(headings[straight]).In(image.Rect(0, 0, 21, 22)) {
				break
			}
			if run >= 2 {
				bias := 4
				if straight == 2 {
					bias = 3
				}
				dir := straight
				for seed.IntN(bias) == 0 {
					dir = seed.IntN(4)
					if dir != (straight+2)%4 {
						break
					}
					dir = straight
				}
				if dir != previous || straight != 2 {
					run = 0
				}
				previous = dir
			}
			run++
			if next := p.Add(headings[previous]); next.In(image.Rect(0, 0, 21, 22)) {
				p = next
			}
		}
	}
}

func (m *CombatModel) deploy(team Team) {
	army := m.GetArmyForTeam(team)
	var front, shooters []*ArmyUnit
	for _, u := range army.units {
		if u.Unit.GetRangedAttackPower() > 0 {
			shooters = append(shooters, u)
		} else {
			front = append(front, u)
		}
	}
	if len(shooters) > 5 {
		for len(shooters) > 4 && len(front) < 4 {
			best := 0
			for i, u := range shooters {
				if u.Unit.GetMeleeAttackPower() > shooters[best].Unit.GetMeleeAttackPower() {
					best = i
				}
			}
			front = append(front, shooters[best])
			shooters = slices.Delete(shooters, best, best+1)
		}
	}
	slot := 0
	for _, u := range append(front, shooters...) {
		row, step := 14, 1
		u.Facing = units.FacingUpLeft
		if team == TeamDefender {
			if slot == 2 && m.IsCityWallGate(10, 11) {
				slot = 4
			}
			if slot == 9 && !m.Zone.ordinaryCity() {
				slot++
			}
			row, step = 8, -1
			u.Facing = units.FacingDownRight
		}
		pt := boardPoint(row+step*(slot/4), [4]int{12, 11, 13, 10}[slot%4])
		u.X, u.Y = pt.X, pt.Y
		// Some original deck anchors miss their own front row. Keep walkers
		// visibly supported, with swimmers and ships in the water.
		if m.Landscape == CombatLandscapeWater && army.Island {
			m.Tiles[u.Y][u.X].Island = u.OnFloatingIsland
		}
		slot++
	}
}

// The island is scenery, never a unit target. Its passengers are still
// bound to it, but the deck is land for surrounding swimmers and ships.
func (m *CombatModel) islandDecks() {
	mark := func(x, y int) {
		pt := boardPoint(x, y)
		if t := m.GetTile(pt.X, pt.Y); t != nil {
			t.Island = true
		}
	}
	deck := func(x, y int) {
		for i := range 3 {
			for j := range 3 {
				mark(x+i, y+j)
			}
		}
	}
	if m.DefendingArmy.Island {
		deck(5, 11)
	}
	if m.AttackingArmy.Island {
		if m.DefendingArmy.Island {
			deck(9, 11)
			mark(8, 12)
		} else {
			deck(16, 10)
		}
	}
}
