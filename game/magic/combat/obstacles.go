package combat

import "github.com/kazzmir/master-of-magic/game/magic/dice"

// Generate the full field before projecting the playable diamond. Even
// scenery outside the playable area can affect later rolls on the map.
type battleGround [22][21]struct {
	kind               uint8
	road               bool
	obstacles, scenery int
}

const (
	rough uint8 = 1
	dirt  uint8 = 2
)

// The DOS terrain is a contiguous array. At the sides, checking a
// neighbor can read the end or start of the adjacent row. Keep those
// interactions within the field without indexing outside its storage.
func (land *battleGround) isDirt(x, y int) bool {
	i := 21*y + x
	return i >= 0 && i < 21*22 && land[i/21][i%21].kind == dirt
}

func (land *battleGround) finishRoads(seed *dice.Seed) {
	// A road with fewer than two connections has only its appearance
	// flag. Rolling the alternate artwork removes that last bit.
	var deadEnds [22][21]bool
	for y, row := range land {
		for x, t := range row {
			if !t.road || seed.IntN(2) != 0 {
				continue
			}
			links := 0
			for _, step := range headings {
				i, j := x+step.X, y+step.Y
				if i < 0 || j < 0 || i >= 21 || j >= 22 || land[j][i].road {
					links++
				}
			}
			deadEnds[y][x] = links < 2
		}
	}
	for y, row := range deadEnds {
		for x, remove := range row {
			if remove {
				land[y][x].road = false
			}
		}
	}
}

func (land *battleGround) prepare(seed *dice.Seed, m *CombatModel) {
	land.finishRoads(seed)
	site := m.Zone.City != nil || m.Zone.Encounter != ZoneNone
	for y, row := range land {
		for x, t := range row {
			if t.kind != rough {
				continue
			}
			clear := t.road || (site && x >= 5 && x <= 8 && y >= 10 && y <= 13)
			for j := y - 1; j <= y+1 && !clear; j++ {
				for i := x - 1; i <= x+1; i++ {
					if land.isDirt(i, j) {
						clear = true
						break
					}
				}
			}
			if clear {
				land[y][x].kind = 0
			}
		}
	}
	// Fill short gaps in the dirt patches. Scenery is placed only on
	// open ground. Keep the existing bounds checks around the field.
	for range 10 {
		changed := false
		for y := range land {
			for x, t := range land[y] {
				if t.kind != 0 {
					continue
				}
				if (land.isDirt(x-1, y) && land.isDirt(x+1, y)) ||
					(land.isDirt(x, y-1) && land.isDirt(x, y+1)) {
					land[y][x].kind = dirt
					changed = true
				}
			}
		}
		if !changed {
			break
		}
	}
	// Each non-rough square takes one roll for its ground tile.
	for _, row := range land {
		for _, t := range row {
			if t.kind != rough {
				seed.IntN(4)
			}
		}
	}
}

func (m *CombatModel) sceneryRolls() (clusterRoll, clusterBase, singleRoll, singleBase int) {
	switch {
	case m.Zone.Site.Forest:
		return 30, 31, 8, 1
	case m.Landscape == CombatLandscapeMountain:
		return 40, 1, 12, 1
	case m.Landscape == CombatLandscapeTundra:
		return 20, 1, 12, 5
	case m.Landscape == CombatLandscapeDesert:
		return 10, 1, 8, 0
	default:
		return 20, 1, 5, 0
	}
}

// Both groups of obstacles add half a move to walking cost up to two
// moves total. They leave the terrain open for Earth to Mud.
func (land *battleGround) obstacles(seed *dice.Seed, m *CombatModel) {
	city := m.Zone.City != nil && !m.Zone.City.Outpost
	where := m.Zone.Encounter
	site := m.Zone.City != nil || where != ZoneNone
	open := func(x, y int) bool {
		return x >= 0 && y >= 0 && x < 21 && y < 22 && !land[y][x].road && land[y][x].kind == 0
	}
	place := func(x, y, a, b int, single bool) bool {
		// A cluster can just reach (21,11). This aliases (0,12) in
		// the flat array and consumes a roll even outside the diamond.
		i := 21*y + x
		if i < 0 || !open(i%21, i/21) {
			return false
		}
		// Only props falling inside the classic isometric viewport count.
		sx, sy := 158+16*(x-y)+2*(a-b), 8*(x+y)-80+a+b
		if sx <= 0 || sx >= 320 || sy <= 0 || sy >= 180 {
			return false
		}
		if site && x >= 5 && x <= 7 {
			if where != ZoneTower && y >= 11 && y <= 13 || where != ZoneNatureNode && y >= 10 && y <= 12 {
				return false
			}
		}
		// The single-object pass reserves most wall squares on every map.
		if city && x == 8 && y == 10 || (city || single) && (x == 8 && y >= 11 && y <= 13 || y == 13 && x >= 5 && x <= 7) {
			return false
		}
		t := &land[i/21][i%21]
		t.obstacles = min(2, t.obstacles+1)
		t.scenery = 48 + seed.IntN(5)
		if single {
			t.scenery += 5
		}
		return true
	}
	cr, cb, sr, sb := m.sceneryRolls()
	want := cb + seed.IntN(cr)
	clusters := 1 + seed.IntN(4) + want/10
	misses := 0
	// Bound the original's open-ended retries if a custom map has no valid square.
	const limit = 4096
	for n, tries := 0, 0; n < clusters && misses <= 500 && clusters <= want && tries < limit; tries++ {
		x, y := seed.IntN(21), seed.IntN(22)
		if !open(x, y) {
			continue
		}
		n++
		for i := 0; i < want/clusters; i++ {
			if !place(x+seed.IntN(7)-3, y+seed.IntN(7)-3, 1+seed.IntN(6), 1+seed.IntN(6), false) {
				misses++
				if misses < 500 {
					i--
				}
			}
		}
	}
	for left, tries := sb+seed.IntN(sr), 0; left > 0 && tries < limit; tries++ {
		if place(seed.IntN(21), seed.IntN(22), 4+seed.IntN(2), 4+seed.IntN(2), true) {
			left--
		}
	}
}
