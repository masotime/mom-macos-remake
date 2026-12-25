package ai

import (
	"cmp"
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func fastExpansion(o player.Objective, turn uint64, near bool, roll func(int) int) bool {
	if near && turn >= 100 && roll(5) != 0 {
		return false
	}
	chance := 1
	switch o {
	case player.Expansionist:
		chance = 4
	case player.Theurgist:
		chance = 3
	case player.Pragmatist, player.Militarist:
		chance = 2
	}
	return roll(5) < chance
}

func (f *fieldPlan) reserveSite(loc data.PlanePoint) {
	f.sites = append(f.sites, loc)
	f.claimed[loc] = true
}

func (f *fieldPlan) settle(s *player.UnitStack, u units.StackUnit) {
	z, here := s.Plane(), at(s)
	m, fog := f.w.GetMap(z), f.p.GetFog(z)
	party := []units.StackUnit{u}
	defer func() {
		// An unassigned settler may still need a ship. Do not reserve it
		// against its own voyage or try to found a town on the ocean.
		if !f.assigned[u] && f.land.army(u) != nil {
			f.colonists = append(f.colonists, force{s: s, party: party})
		}
	}()
	if !m.GetTile(here.X, here.Y).Tile.IsLand() {
		return
	}

	// DOS checks the sizes of existing groups only. An undefended
	// city creates no group and cannot block expansion on the island.
	eligible := func(pt image.Point) bool {
		if f.blocked[square(pt, z)] {
			return false
		}
		for _, loc := range f.sites {
			if loc.Plane == z && m.WrapDistance(pt, image.Pt(loc.X, loc.Y)) <= 3 {
				return false
			}
		}
		return true
	}
	near := false
	for pt := range f.blocked {
		if pt.Plane == z && pt.X >= here.X-3 && pt.X <= here.X+3 && pt.Y >= here.Y-3 && pt.Y <= here.Y+3 {
			near = true
			break
		}
	}
	canStay := eligible(here) && f.w.IsSettlableLocation(s.X(), s.Y(), z)
	if canStay && fastExpansion(f.p.Objective, f.w.GetTurnNumber(), near, f.roll) {
		f.reserveSite(square(here, z))
		f.order(s, party, FoundTown, here, nil, "Found outpost")
		return
	}

	if pt, ok := f.settlerTower(m, here); ok && f.send(s, party, pt, "Reach tower") {
		return
	}

	type site struct {
		pt    image.Point
		score int
	}
	var ranked []site
	for _, pt := range f.w.FindSettlableLocations(s.X(), s.Y(), z, fog) {
		distance := maplib.OverlandRange(here, pt)
		if distance == 0 || !eligible(pt) {
			continue
		}
		ranked = append(ranked, site{pt, m.Survey(pt.X, pt.Y, fog).RivalValue() / distance})
	}
	slices.SortFunc(ranked, func(a, b site) int {
		return cmp.Or(cmp.Compare(b.score, a.score), cmp.Compare(a.pt.Y, b.pt.Y), cmp.Compare(a.pt.X, b.pt.X))
	})
	for _, site := range ranked {
		if f.send(s, party, site.pt, "Settle") {
			f.reserveSite(square(site.pt, z))
			return
		}
	}
	if canStay {
		f.reserveSite(square(here, z))
		f.order(s, party, FoundTown, here, nil, "Found last reachable site")
	}
}

// Choose a single controlled tower on this island before looking across.
// If that crossing is unsuitable, look for a site here instead.
func (f *fieldPlan) settlerTower(m *maplib.Map, here image.Point) (image.Point, bool) {
	z := m.Plane
	home := f.p.FindFortressCity()
	if home == nil || home.Plane != z || m.HasOpenTower(here.X, here.Y) || f.w.HasEnchantment(data.EnchantmentPlanarSeal) {
		return image.Point{}, false
	}
	from := f.land.at(here.X, here.Y, z)
	var best image.Point
	found := false
	for _, pt := range m.GetOpenTowerLocations() {
		if f.p.ControlsTower(m, pt.X, pt.Y) && f.land.at(pt.X, pt.Y, z) == from && (!found || nearestFirst(m, here, pt, best) < 0) {
			best, found = pt, true
		}
	}
	if !found || f.blocked[square(best, z.Opposite())] {
		return image.Point{}, false
	}
	dst := f.land.at(best.X, best.Y, z.Opposite())
	if dst == nil {
		return image.Point{}, false
	}
	// Arcanus is processed first. By the time a Myrran settler
	// considers it, a targetless island has its own status.
	if z == data.PlaneMyrror && !dst.hasTargets {
		return best, true
	}
	if dst.settled {
		return best, dst.dominant()
	}
	for _, v := range f.w.GetEnemies(f.p) {
		if r := f.p.PlayerRelations[v]; r != nil && r.Treaty == data.TreatyAlliance {
			for _, c := range v.Cities {
				if f.land[c.GetPlanePoint()] == dst && f.p.IsExplored(c.X, c.Y, c.Plane) {
					return image.Point{}, false
				}
			}
		}
	}
	return best, true
}
