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
					// Reserve their slots until the status of earlier islands is known.
					f.assigned[u] = true
					f.spirits = append(f.spirits, force{s: s, party: []units.StackUnit{u}})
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
	origin := f.land.army(u)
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
		if n.MeldingWizard != f.p && !f.land[loc].openToSpirits(origin) && len(f.p.RegisteredAt(pt.X, pt.Y, z)) == 0 {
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
	// Only single idle field units leave for a new assignment. Keep
	// the HD ability to work in place without breaking up a garrison.
	land := f.land.at(here.X, here.Y, z)
	standing := m.HasCorruption(here.X, here.Y)
	if land == nil || (!standing && (s.Size() != 1 || f.unguardedSite(here, z))) {
		return
	}
	// The continent list is in map order. Scan the sparse extras and
	// sort valid jobs instead of depending on city or map iteration order.
	var jobs []image.Point
	for pt := range m.ExtraMap {
		if !m.HasCorruption(pt.X, pt.Y) || f.land.at(pt.X, pt.Y, z) != land || !f.eligible(pt, z) {
			continue
		}
		if _, owner := f.w.FindCity(pt.X, pt.Y, z); owner != nil && owner != f.p {
			continue
		}
		if f.nearUnguardedSite(pt, z) {
			jobs = append(jobs, pt)
		}
	}
	if len(jobs) > 0 && standing {
		f.order(s, party, Cleanse, here, nil, "Purify")
		return
	}
	slices.SortFunc(jobs, func(a, b image.Point) int {
		if a.Y != b.Y {
			return a.Y - b.Y
		}
		return a.X - b.X
	})
	for _, pt := range jobs {
		if f.send(s, party, pt, "Reach corruption") {
			return
		}
	}
}

// A site without enemy strength is a friendly town, unguarded node
// or empty encounter. Use only the wizard's explored map.
func (f *fieldPlan) unguardedSite(pt image.Point, z data.Plane) bool {
	if !f.p.IsExplored(pt.X, pt.Y, z) || f.blocked[square(pt, z)] {
		return false
	}
	if _, owner := f.w.FindCity(pt.X, pt.Y, z); owner != nil {
		return owner == f.p
	}
	m := f.w.GetMap(z)
	if e := m.GetEncounter(pt.X, pt.Y); e != nil {
		return len(e.Units) == 0
	}
	return m.HasMagicNode(pt.X, pt.Y)
}

func (f *fieldPlan) nearUnguardedSite(pt image.Point, z data.Plane) bool {
	m := f.w.GetMap(z)
	for y := max(0, pt.Y-2); y <= min(pt.Y+2, m.Height()-1); y++ {
		for x := pt.X - 2; x <= pt.X+2; x++ {
			if f.unguardedSite(image.Pt(m.WrapX(x), y), z) {
				return true
			}
		}
	}
	return false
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
