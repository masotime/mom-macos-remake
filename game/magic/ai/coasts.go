package ai

import (
	"cmp"
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

type shore struct{ beach, water image.Point }

// In 1.31 a launch scans the eight in-bounds neighbors in map order
// and keeps the last sea tile. Unlike a voyage it never wraps west/east.
// An enclosed lake is navigable but isn't a sea outlet.
func portExit(m *maplib.Map, from image.Point) (image.Point, bool) {
	var to image.Point
	found := false
	for y := max(0, from.Y-1); y <= min(m.Height()-1, from.Y+1); y++ {
		for x := max(0, from.X-1); x <= min(m.Width()-1, from.X+1); x++ {
			if (x != from.X || y != from.Y) && m.GetTile(x, y).Tile.IsSea() {
				to, found = image.Pt(x, y), true
			}
		}
	}
	return to, found
}

type coastPlan struct {
	land                         *landBalance
	shores                       []shore
	area, value                  int
	own, ally, foreign, priority bool
	prior                        player.IslandStatus
	objective                    bool
}

type crossingPlan struct {
	*fieldPlan
	m       *maplib.Map
	z       data.Plane
	islands []*coastPlan
	byLand  map[*landBalance]*coastPlan
	target  *coastPlan
	boats   []force
}

func (n *crossingPlan) province(pt image.Point) *coastPlan {
	return n.byLand[n.land.at(pt.X, pt.Y, n.z)]
}

// Both sides of a rendezvous must be known. Neither the threat map nor
// an invitation to load troops is permission to cross an occupied beach.
func (n *crossingPlan) coastlines() {
	m, z := n.m, n.z
	n.byLand = map[*landBalance]*coastPlan{}
	for y := 0; y < m.Height(); y++ {
		for x := 0; x < m.Width(); x++ {
			if !n.p.IsExplored(x, y, z) {
				continue
			}
			b := n.land.at(x, y, z)
			if b == nil {
				continue
			}
			dst := n.byLand[b]
			if dst == nil {
				dst = &coastPlan{land: b}
				n.byLand[b] = dst
				n.islands = append(n.islands, dst)
			}
			dst.area++
			pt := image.Pt(x, y)
			if !n.eligible(pt, z) || m.GetMagicNode(x, y) != nil || m.HasOpenTower(x, y) {
				continue
			}
			if c, _ := n.w.FindCity(x, y, z); c != nil {
				continue
			}
			for _, sea := range pathfinding.NeighborsWrapX(x, y, m.Height(), m.WrapX) {
				if n.eligible(sea, z) && m.IsWater(sea.X, sea.Y) {
					dst.shores = append(dst.shores, shore{pt, sea})
				}
			}
		}
	}
}

func warWeight(value, distance int, war, priority bool) int {
	if value <= 0 {
		return 0
	}
	w := value * 1000
	if war {
		w = 2000 - 10*value
	}
	w = max(10, w/max(1, distance))
	if priority {
		w += 1000
	}
	return w
}

func (b *coastPlan) status(targetsReviewed bool) player.IslandStatus {
	switch {
	case b.land.staging:
		return player.IslandStaging
	case targetsReviewed && !b.land.hasTargets:
		return player.IslandNoTargets
	case b.own && b.land.dominant():
		return player.IslandHeld
	case b.own:
		return player.IslandContested
	case b.ally:
		return player.IslandAvoid
	default:
		return player.IslandUnsettled
	}
}

func (n *crossingPlan) recordIslands() {
	var reports []player.IslandReport
	for _, b := range n.islands {
		if len(b.shores) > 0 {
			reports = append(reports, player.IslandReport{Point: b.shores[0].beach, Status: b.status(true)})
		}
	}
	n.p.IslandReports[n.z] = reports
}

// Retention and drawing a new target use different tests. In particular,
// neutral cities can attract a fresh attack even in wartime, but cannot
// keep an expedition on a held island after the war enemy leaves.
func (b *coastPlan) retain() bool {
	if b == nil || len(b.shores) == 0 {
		return false
	}
	switch b.prior {
	case player.IslandNoTargets:
		return false
	case player.IslandHeld, player.IslandAvoid, player.IslandStaging:
		return b.objective
	default:
		return true
	}
}

func (n *crossingPlan) chooseTheater() {
	enemies := n.w.GetEnemies(n.p)
	var foe *player.Player
	for _, v := range enemies {
		if v.IsNeutral() {
			continue
		}
		r := n.p.PlayerRelations[v]
		if r != nil && (r.Treaty == data.TreatyWar || v.CastingSpell.Name == "Fire Elemental") {
			foe = v
			break
		}
	}
	center := image.Point{}
	count := 0
	for _, c := range n.p.GetCities() {
		if c.Plane != n.z {
			continue
		}
		pt := image.Pt(c.X, c.Y)
		if b := n.province(pt); b != nil {
			b.own = true
		}
		center = center.Add(pt)
		count++
	}
	if count > 0 {
		center = center.Div(count)
	} else if home := n.p.FindFortressCity(); home != nil {
		center = image.Pt(home.X, home.Y)
	}
	for _, v := range enemies {
		r := n.p.PlayerRelations[v]
		for _, c := range v.GetCities() {
			if c.Plane != n.z {
				continue
			}
			b := n.province(image.Pt(c.X, c.Y))
			if b == nil || !n.p.IsExplored(c.X, c.Y, n.z) {
				continue
			}
			b.foreign = true
			if v == foe || foe == nil && (v.IsNeutral() || r != nil && r.Hostility >= player.HostilityAnnoyed) {
				b.objective = true
			}
			if r != nil && r.Treaty == data.TreatyAlliance {
				b.ally = true
			}
			if v.IsNeutral() {
				b.value++
			} else if foe == v {
				b.value += 10
				if c.HasFortress() && r.Hostility == player.HostilityJihad {
					b.priority = true
				}
			}
		}
	}
	for _, report := range n.p.IslandReports[n.z] {
		if b := n.province(report.Point); b != nil {
			b.prior = report.Status
		}
	}
	if old := n.p.WarCoast[n.z]; old != nil {
		if b := n.province(*old); b.retain() {
			n.target = b
			return
		}
		n.p.WarCoast[n.z] = nil
	}
	weights := make([]int, len(n.islands))
	valued := false
	for i, b := range n.islands {
		if len(b.shores) == 0 {
			continue
		}
		distance := 1000
		for _, s := range b.shores {
			distance = min(distance, n.m.WrapDistance(center, s.beach))
		}
		weights[i] = warWeight(b.value, distance, foe != nil, b.priority)
		valued = valued || weights[i] > 0
	}
	if !valued {
		var home *coastPlan
		if c := n.p.FindFortressCity(); c != nil && c.Plane == n.z {
			home = n.province(image.Pt(c.X, c.Y))
		}
		for i, b := range n.islands {
			if b != home && b.prior != player.IslandHeld && b.prior != player.IslandNoTargets &&
				!b.ally && b.area >= 10 && len(b.shores) > 0 {
				weights[i] = b.area
			}
		}
	}
	if idx := classicDraw(weights, n.roll); idx >= 0 {
		n.target = n.islands[idx]
		point := n.target.shores[0].beach
		n.p.WarCoast[n.z] = &point
	}
}

func (b *coastPlan) openToSettlers() bool {
	return b != nil && !b.own && !b.foreign && b.land.opposing == 0
}

// Check the destination before giving any orders, even if the first
// settler is on the other plane. A threatened landing advances the review
// for both planes. Islands with no known safe beach wait for exploration.
func (f *fieldPlan) reviewColonies(navy [2]*crossingPlan) bool {
	plan := &f.p.Colonies
	plan.Review--
	for i, pt := range plan.Beaches {
		if pt == nil {
			continue
		}
		if f.blocked[square(*pt, data.Plane(i))] {
			plan.Review = 0
			break
		}
		if n := navy[i]; n != nil {
			b := n.province(*pt)
			if !b.openToSettlers() || !slices.ContainsFunc(b.shores, func(s shore) bool { return s.beach == *pt }) ||
				!f.w.IsSettlableLocation(pt.X, pt.Y, n.z) {
				plan.Review = 0
				break
			}
		}
	}
	if plan.Review <= 0 {
		*plan = player.ColonyPlan{Review: 27 + f.roll(10) + f.roll(10)}
		return true
	}
	return false
}

func (n *crossingPlan) colony(from image.Point) *coastPlan {
	home := n.province(from)
	if pt := n.p.Colonies.Beaches[n.z]; pt != nil {
		if dst := n.province(*pt); dst != home {
			return dst
		}
		return nil
	}
	best := int(^uint(0) >> 1)
	var dest *coastPlan
	for _, b := range n.islands {
		if !b.openToSettlers() || b == home {
			continue
		}
		var last *image.Point
		for _, s := range b.shores {
			if last != nil && *last == s.beach {
				continue
			}
			last = &s.beach
			if !n.w.IsSettlableLocation(s.beach.X, s.beach.Y, n.z) {
				continue
			}
			cost := n.m.WrapDistance(from, s.beach) + n.roll(20)
			if cost < best {
				best, dest = cost, b
				beach := s.beach
				n.p.Colonies.Beaches[n.z] = &beach
			}
		}
	}
	return dest
}

func (n *crossingPlan) approach(dest *coastPlan, from image.Point) []shore {
	out := slices.Clone(dest.shores)
	slices.SortFunc(out, func(a, b shore) int {
		return cmp.Or(nearestFirst(n.m, from, a.water, b.water), nearestFirst(n.m, from, a.beach, b.beach))
	})
	return out
}
