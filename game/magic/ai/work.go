package ai

import (
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func (f *fieldPlan) specialists() {
	// A second spirit cannot make another attempt on the same node until
	// the first challenge is resolved. Prefer a Guardian where both can go.
	for _, guardian := range []bool{true, false} {
		for _, s := range f.p.Stacks {
			for _, u := range f.free(s) {
				if u.HasAbility(data.AbilityMeld) && units.GuardianSpirit.Equals(u.GetRawUnit()) == guardian {
					f.meld(s, u)
				}
			}
		}
	}
	for _, s := range f.p.Stacks {
		for _, u := range f.free(s) {
			if u.HasAbility(data.AbilityCreateOutpost) {
				f.settle(s, u)
			}
		}
	}
	for _, s := range f.p.Stacks {
		if s.IsEmpty() || f.land.at(s.X(), s.Y(), s.Plane()) == nil {
			continue
		}
		var workers, priests []units.StackUnit
		for _, u := range f.free(s) {
			if u.HasAbility(data.AbilityConstruction) {
				workers = append(workers, u)
			} else if u.HasAbility(data.AbilityPurify) {
				priests = append(priests, u)
			}
		}
		if len(priests) > 0 {
			f.purify(s, priests)
		}
		if len(workers) > 0 {
			f.connect(s, workers)
			for _, u := range workers {
				f.assigned[u] = true
			}
		}
	}
}

func (f *fieldPlan) meld(s *player.UnitStack, u units.StackUnit) {
	defer func() { f.assigned[u] = true }()
	z, here := s.Plane(), at(s)
	m := f.w.GetMap(z)
	nodes := m.GetMagicNodeLocations()
	slices.SortFunc(nodes, func(a, b image.Point) int { return nearestFirst(m, here, a, b) })
	for _, pt := range nodes {
		loc := square(pt, z)
		if f.claimed[loc] || !f.eligible(pt, z) {
			continue
		}
		n := m.GetMagicNode(pt.X, pt.Y)
		if !n.CanMeld(f.p, u.GetRawUnit()) {
			continue
		}
		party := []units.StackUnit{u}
		if here == pt {
			f.order(s, party, ClaimNode, pt, nil, "Meld")
		} else if !f.send(s, party, pt, "Reach node") {
			continue
		}
		f.claimed[loc] = true
		return
	}
}

func (f *fieldPlan) purify(s *player.UnitStack, party []units.StackUnit) {
	z, here := s.Plane(), at(s)
	m := f.w.GetMap(z)
	if m.HasCorruption(here.X, here.Y) {
		f.order(s, party, Cleanse, here, nil, "Purify")
		return
	}
	if f.p.FindCity(here.X, here.Y, z) != nil {
		return
	}
	land := f.land.at(here.X, here.Y, z)
	if land == nil {
		return
	}
	// Search the original five-by-five neighborhood, including corners.
	// Prefer corruption around the first affected friendly settlement.
	for _, c := range f.p.GetCities() {
		if c.Plane != z {
			continue
		}
		for dy := -2; dy <= 2; dy++ {
			for dx := -2; dx <= 2; dx++ {
				pt := image.Pt(m.WrapX(c.X+dx), c.Y+dy)
				if f.land.at(pt.X, pt.Y, z) != land || !m.HasCorruption(pt.X, pt.Y) || !f.eligible(pt, z) {
					continue
				}
				if f.send(s, party, pt, "Reach corruption") {
					return
				}
			}
		}
	}
}

func (f *fieldPlan) connect(s *player.UnitStack, party []units.StackUnit) {
	z, here := s.Plane(), at(s)
	m := f.w.GetMap(z)
	land := f.land.at(here.X, here.Y, z)
	if land == nil {
		return
	}
	point := func(c *city.City) image.Point { return image.Pt(c.X, c.Y) }
	var cities []*city.City
	for _, c := range f.w.AllCities() {
		if c.Plane == z && f.land.at(c.X, c.Y, z) == land && f.p.IsExplored(c.X, c.Y, c.Plane) {
			cities = append(cities, c)
		}
	}
	slices.SortStableFunc(cities, func(a, b *city.City) int {
		return m.WrapDistance(here, point(a)) - m.WrapDistance(here, point(b))
	})
	if len(cities) < 2 {
		return
	}
	source := cities[0]
	start := point(source)
	if m.WrapDistance(here, start) > 1 {
		if source.GetBanner() == f.p.GetBanner() {
			f.send(s, party, start, "Reach road origin")
		}
		return
	}
	if start != here && !m.ContainsRoad(here.X, here.Y) && source.GetBanner() == f.p.GetBanner() {
		f.send(s, party, start, "Reach road origin")
		return
	}
	cities = cities[1:]
	slices.SortStableFunc(cities, func(a, b *city.City) int {
		return m.WrapDistance(start, point(a)) - m.WrapDistance(start, point(b))
	})
	for _, c := range cities {
		if f.w.IsCityRoadConnected(source, c) {
			continue
		}
		f.order(s, party, LayRoad, point(c), nil, "Connect town")
		return
	}
}
