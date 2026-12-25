package maplib

import (
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

// Land Size changes how much of each plane is dry, not its dimensions.
const (
	classicWidth  = 60
	classicHeight = 40
	arcanusNodes  = 16
	myrrorNodes   = 14
)

var compass = [...]image.Point{{0, 1}, {-1, 0}, {0, -1}, {1, 0}}
var starts = [...]image.Point{{0, 1}, {-1, 0}, {0, -1}, {1, 0}, {0, 0}}

type landHeights [classicWidth][classicHeight]int

func landRelief(size int, roll func(int) int) landHeights {
	var height landHeights
	var sections [4][4]bool
	if size < 0 || size > 2 {
		size = 1
	}
	goal := [...]int{360, 480, 720}[size]
	steps := [...]int{6, 11, 21}[size]
	regions, land := 0, 0
	for land <= goal {
		home := image.Pt(7+roll(46), 7+roll(26))
		if regions < 8 {
			x, y := home.X/16, home.Y/11
			if sections[x][y] {
				continue
			}
			sections[x][y] = true
			regions++
		}
		last, run := -1, 1
		for _, offset := range starts[:3+roll(3)] {
			p := home.Add(offset)
			// The last visit still rolls its direction, and the remaining
			// arms still roll their length before the other plane starts.
			for left := steps + roll(10); left > 0 && land <= goal; left-- {
				if height[p.X][p.Y] == 0 {
					land++
				}
				height[p.X][p.Y]++
				for {
					d := roll(4)
					if d == last && roll(2*run) != 0 {
						continue
					}
					if d == last {
						run++
					} else {
						run = 1
					}
					q := p.Add(compass[d])
					if !q.In(image.Rect(2, 4, classicWidth-2, classicHeight-4)) {
						last = -1
						continue
					}
					last, p = d, q
					break
				}
			}
		}
	}
	return height
}

func blankPlane(td *terrain.TerrainData, plane data.Plane, cities CityProvider) *Map {
	m := &Map{Map: terrain.MakeMap(classicHeight, classicWidth), Plane: plane, Data: td, CityProvider: cities, TileCache: make(map[int]*ebiten.Image), ExtraMap: make(map[image.Point]map[ExtraKind]ExtraTile)}
	for x := range classicWidth {
		for y := range classicHeight {
			m.ExtraMap[image.Pt(x, y)] = make(map[ExtraKind]ExtraTile)
			m.Map.Terrain[x][y] = terrain.TileOcean.Index(plane)
		}
	}
	return m
}

// Both planes pass through each stage before the next one starts.
// Reordering these rolls changes the continents as well as the climate.
func worldTerrain(td *terrain.TerrainData, size int, cities CityProvider, roll func(int) int) (*Map, *Map) {
	a := blankPlane(td, data.PlaneArcanus, cities)
	b := blankPlane(td, data.PlaneMyrror, cities)
	first := landRelief(size, roll)
	second := landRelief(size, roll)
	a.applyRelief(&first, roll)
	b.applyRelief(&second, roll)
	a.applyClimate(roll)
	b.applyClimate(roll)
	return a, b
}

func (m *Map) applyRelief(relief *landHeights, roll func(int) int) {
	for y := range classicHeight {
		for x := range classicWidth {
			v := relief[x][y]
			tile := terrain.TileOcean
			switch {
			case v >= 6:
				tile = terrain.TileMountain1
			case v >= 4:
				tile = terrain.TileHills1
			case v >= 2:
				tile = terrain.TileForest1
			case v == 1:
				tile = terrain.TileGrasslands1
				if roll(4) == 0 {
					tile = terrain.TileForest1
				}
			}
			m.Map.Terrain[x][y] = tile.Index(m.Plane)
		}
	}
	for x := range classicWidth {
		for _, y := range [...]int{0, classicHeight - 1} {
			m.Map.Terrain[x][y] = terrain.TileTundra.Index(m.Plane)
			if roll(4) == 0 {
				row := max(1, min(y, classicHeight-2))
				for dx := range min(1+roll(4), classicWidth-x) {
					m.Map.Terrain[x+dx][row] = terrain.TileTundra.Index(m.Plane)
				}
			}
		}
	}
}

func (m *Map) applyClimate(roll func(int) int) {
	for step := 2; step < 8; step++ {
		for x := range classicWidth {
			for _, y := range [...]int{step, classicHeight - 1 - step} {
				typ := m.baseType(image.Pt(x, y))
				if (typ == terrain.Grass || typ == terrain.Forest) && 3+roll(8) >= step {
					m.Map.Terrain[x][y] = terrain.TileTundra.Index(m.Plane)
				}
			}
		}
	}

	for _, swamp := range []bool{false, true} {
		kind, minSteps, span := terrain.TileAllDesert1, 5, 6
		if swamp {
			kind, minSteps, span = terrain.TileSwamp1, 3, 3
		}
		for range 8 {
			var home image.Point
			if swamp {
				home = image.Pt(2+roll(56), 11+roll(20))
			} else {
				home = image.Pt(3+roll(54), 9+roll(24))
			}
			if m.baseType(home) == terrain.Forest {
				m.Map.Terrain[home.X][home.Y] = kind.Index(m.Plane)
			}
			for _, offset := range starts {
				p := home.Add(offset)
				for range minSteps + roll(span) {
					p = p.Add(compass[roll(4)]).Mod(image.Rect(0, 0, classicWidth, classicHeight))
					tile := m.baseType(p)
					if tile == terrain.Forest || (!swamp && tile != terrain.Ocean) {
						m.Map.Terrain[p.X][p.Y] = kind.Index(m.Plane)
					}
				}
			}
		}
	}
}

func (m *Map) baseType(p image.Point) terrain.TerrainType {
	return terrain.GetTile(m.Map.Terrain[p.X][p.Y]).TerrainType()
}

// WrapDistance is the square radius used for world generation.
func (m *Map) WrapDistance(a, b image.Point) int {
	dx := m.XDistance(a.X, b.X)
	return max(dx, -dx, max(a.Y, b.Y)-min(a.Y, b.Y))
}

func (m *Map) separated(p image.Point, others []image.Point, distance int) bool {
	for _, other := range others {
		if m.WrapDistance(p, other) < distance {
			return false
		}
	}
	return true
}

type nodeSite struct {
	point image.Point
	kind  MagicNode
	zone  []image.Point
}

func rollNodeRealm(roll func(int) int) MagicNode {
	blue, red, green := roll(25), roll(15), roll(15)
	if red > blue && red > green {
		return MagicNodeChaos
	}
	if blue > green {
		return MagicNodeSorcery
	}
	return MagicNodeNature
}

func nodeZone(p image.Point, plane data.Plane, roll func(int) int) []image.Point {
	base, span := 5, 6
	if plane == data.PlaneMyrror {
		base, span = 10, 11
	}
	power := base + roll(span)
	out := []image.Point{{}}
	for len(out) < power {
		// Axes are sampled independently. Cardinals occur more often than diagonals.
		delta := image.Pt(compass[roll(4)].X, compass[roll(4)].Y)
		if len(out) >= 9 {
			delta.X *= 1 + roll(2)
			delta.Y *= 1 + roll(2)
		}
		if !slices.Contains(out, delta) && p.Add(delta).In(image.Rect(1, 1, classicWidth-1, classicHeight-1)) {
			out = append(out, delta)
		}
	}
	return out
}

func nodePositions(m, arcanus *Map, occupied map[image.Point]bool, roll func(int) int) []nodeSite {
	count, waterChance := arcanusNodes, 40
	if m.Plane == data.PlaneMyrror {
		count, waterChance = myrrorNodes, 25
	}
	var sites []nodeSite
	var points []image.Point
	for i := range count {
		grid, height, span := i, 10, 20
		if m.Plane == data.PlaneMyrror {
			// The first four Myrran cells start west of column zero.
			grid, height, span = i-4, 20, 40
		}
		for attempt := 0; ; attempt++ {
			var p image.Point
			if attempt > 2000 {
				p = randomSite(roll)
			} else {
				p = image.Pt(12*(grid%5)+roll(24), height*(grid/5)+roll(span))
				p = p.Mod(image.Rect(0, 0, classicWidth, classicHeight))
			}
			// Shipped 1.31 checks Arcanus even for Myrran candidates and tests
			// aura overlap across both planes.
			if !p.In(image.Rect(3, 2, 57, 37)) {
				continue
			}
			if arcanus.baseType(p) == terrain.Ocean && roll(waterChance) != 0 {
				continue
			}
			if !m.separated(p, points, 3) {
				continue
			}
			// Even an occupied center spends its aura rolls before
			// the two-plane overlap check rejects the candidate.
			zone := nodeZone(p, m.Plane, roll)
			if slices.ContainsFunc(zone, func(d image.Point) bool { return occupied[p.Add(d)] }) {
				continue
			}
			for _, d := range zone {
				occupied[p.Add(d)] = true
			}
			site := nodeSite{p, rollNodeRealm(roll), zone}
			m.paintNode(site)
			sites = append(sites, site)
			points = append(points, p)
			break
		}
	}
	return sites
}

func (m *Map) paintNode(site nodeSite) {
	tile := [...]terrain.Tile{terrain.TileNatureForest, terrain.TileSorceryLake, terrain.TileChaosVolcano}[site.kind]
	m.Map.Terrain[site.point.X][site.point.Y] = tile.Index(m.Plane)
}

// 1.31 rolls against the entire two-plane table. Rejected slots matter:
// the nine-bit die gives the first two Arcanus sites an extra chance.
func balanceNodeRealms(sites []nodeSite, plane data.Plane, roll func(int) int) {
	offset, threshold, minimum := 0, 9, 6
	if plane == data.PlaneMyrror {
		offset, threshold, minimum = arcanusNodes, 4, 3
	}
	counts := make(map[MagicNode]int)
	for _, site := range sites {
		counts[site.kind]++
	}
	// The original checks the excess once and never decrements it.
	if counts[MagicNodeSorcery] <= threshold {
		return
	}
	for _, realm := range []MagicNode{MagicNodeChaos, MagicNodeNature} {
		for counts[realm] < minimum && counts[MagicNodeSorcery] > 0 {
			i := roll(arcanusNodes+myrrorNodes) - offset
			if i < 0 || i >= len(sites) || sites[i].kind != MagicNodeSorcery {
				continue
			}
			sites[i].kind = realm
			counts[realm]++
			counts[MagicNodeSorcery]--
		}
	}
}

func randomSite(roll func(int) int) image.Point { return image.Pt(3+roll(54), 3+roll(34)) }

// Pick both sets of nodes before balancing either. Guard and hoard
// generation must wait until the paired towers and islands are in place.
func placeWorldSites(a, b *Map, roll func(int) int) ([2][]nodeSite, []image.Point) {
	occupied := make(map[image.Point]bool)
	planes := [2]*Map{a, b}
	var nodes [2][]nodeSite
	for z, m := range planes {
		nodes[z] = nodePositions(m, a, occupied, roll)
	}
	var centers []image.Point
	for z, m := range planes {
		balanceNodeRealms(nodes[z], m.Plane, roll)
		for _, site := range nodes[z] {
			m.paintNode(site)
			centers = append(centers, site.point)
		}
	}
	var towers []image.Point
	for tries := 1; len(towers) < 6; tries++ {
		p := randomSite(roll)
		if a.baseType(p) == terrain.Ocean && b.baseType(p) == terrain.Ocean && roll(40) != 0 {
			continue
		}
		if !a.separated(p, centers, 4) || !a.separated(p, towers, max(1, 10-max(0, tries-451)/50)) {
			continue
		}
		towers = append(towers, p)
		for _, m := range planes {
			m.Map.Terrain[p.X][p.Y] = terrain.TileGrasslands1.Index(m.Plane)
		}
	}
	for z, m := range planes {
		m.extendIslands(nodes[z], towers, roll)
	}
	return nodes, towers
}

// GenerateWorlds produces the two linked campaign planes. The standalone map
// editor still supports its arbitrary-size cellular maps.
func GenerateWorlds(td *terrain.TerrainData, size int, magic data.MagicSetting, difficulty data.DifficultySetting, cities CityProvider) (*Map, *Map) {
	a, b := worldTerrain(td, size, cities, dice.IntN)
	nodes, towers := placeWorldSites(a, b, dice.IntN)
	for i, p := range towers {
		enc := makeEncounter(EncounterTypePlaneTower, difficulty, false, data.PlaneArcanus)
		enc.Slot = i + 1
		a.ExtraMap[p][ExtraKindEncounter] = enc
		twin := *enc
		twin.Slot += len(towers)
		twin.Units = slices.Clone(enc.Units)
		twin.ExploredBy = enc.ExploredBy.Clone()
		b.ExtraMap[p][ExtraKindEncounter] = &twin
	}
	points := slices.Clone(towers)
	nextSlot := 2*len(towers) + 1
	for z, m := range [...]*Map{a, b} {
		for _, site := range nodes[z] {
			p := site.point
			node, enc := guardedNode(site.kind, site.zone, magic, difficulty, m.Plane)
			enc.Slot = nextSlot
			nextSlot++
			m.ExtraMap[p][ExtraKindMagicNode] = node
			m.ExtraMap[p][ExtraKindEncounter] = enc
			points = append(points, p)
		}
	}
	// All lair coordinates participate in spacing, including the other plane.
	for i := range 57 {
		for {
			m := a
			if dice.IntN(2) == 1 {
				m = b
			}
			p := randomSite(dice.IntN)
			if m.baseType(p) != terrain.Ocean && m.separated(p, points, 2) {
				enc := makeEncounter(randomEncounterType(), difficulty, i >= 25, m.Plane)
				enc.Slot = nextSlot
				nextSlot++
				m.ExtraMap[p][ExtraKindEncounter] = enc
				points = append(points, p)
				break
			}
		}
	}
	for _, m := range []*Map{a, b} {
		m.Map.ResolveTiles(td, m.Plane)
	}
	return a, b
}

func (m *Map) extendIslands(nodes []nodeSite, towers []image.Point, roll func(int) int) {
	// A non-isolated site spends no die. Always inspect sites in map
	// order so the same coast receives the same draws.
	sites := slices.Clone(towers)
	for _, node := range nodes {
		sites = append(sites, node.point)
	}
	slices.SortFunc(sites, func(a, b image.Point) int {
		return (a.Y-b.Y)*classicWidth + a.X - b.X
	})
	for _, p := range sites {
		if slices.ContainsFunc(compass[:], func(d image.Point) bool { return m.baseType(p.Add(d)) != terrain.Ocean }) || roll(3) == 0 {
			continue
		}
		for range 2 + roll(8) {
			d := image.Pt(roll(3)-1, roll(3)-1)
			q := p.Add(d)
			if m.baseType(q) != terrain.Ocean {
				continue
			}
			// Preserve the original asymmetric directions (B360).
			switch d {
			case image.Pt(1, 0), image.Pt(0, 1):
			case image.Pt(-1, 1):
				if m.baseType(q.Add(compass[0])) == terrain.Ocean && m.baseType(q.Add(compass[1])) == terrain.Ocean {
					continue
				}
			default:
				continue
			}
			m.Map.Terrain[q.X][q.Y] = terrain.TileGrasslands1.Index(m.Plane)
		}
	}
}
