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

	// Leave a garrison before sending another settler out on this island.
	land := f.land.army(u)
	for _, c := range f.p.Cities {
		if c.Plane == z && land != nil && f.land.at(c.X, c.Y, z) == land && f.p.FindStack(c.X, c.Y, z) == nil {
			f.assigned[u] = true
			return
		}
	}
	eligible := func(pt image.Point) bool {
		if f.blocked[square(pt, z)] {
			return false
		}
		for loc := range f.claimed {
			if loc.Plane == z && m.GetMagicNode(loc.X, loc.Y) == nil && m.WrapDistance(pt, image.Pt(loc.X, loc.Y)) <= 3 {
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
		f.claimed[square(here, z)] = true
		f.order(s, party, FoundTown, here, nil, "Found outpost")
		return
	}

	// A staffed open tower is the HD map's evidence of current control.
	home := f.p.FindFortressCity()
	if home != nil && z == home.Plane && !f.w.HasEnchantment(data.EnchantmentPlanarSeal) {
		towers := m.GetOpenTowerLocations()
		slices.SortFunc(towers, func(a, b image.Point) int { return nearestFirst(m, here, a, b) })
		for _, pt := range towers {
			if f.p.FindStack(pt.X, pt.Y, z) == nil || f.land.at(pt.X, pt.Y, z) != land || f.blocked[square(pt, z.Opposite())] {
				continue
			}
			dst := f.land.at(pt.X, pt.Y, z.Opposite())
			if dst == nil {
				continue
			}
			hostile := false
			for _, c := range f.w.AllCities() {
				if c.Plane == z.Opposite() && c.GetBanner() != f.p.GetBanner() && f.land.at(c.X, c.Y, c.Plane) == dst && f.p.IsExplored(c.X, c.Y, c.Plane) {
					hostile = true
					break
				}
			}
			if hostile {
				continue
			}
			if here == pt {
				f.order(s, party, EnterTower, pt, nil, "Cross tower")
				return
			}
			if f.send(s, party, pt, "Reach tower") {
				return
			}
		}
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
			f.claimed[square(site.pt, z)] = true
			return
		}
	}
	if canStay {
		f.claimed[square(here, z)] = true
		f.order(s, party, FoundTown, here, nil, "Found last reachable site")
	}
}
