package ai

import (
	"cmp"
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func (f *fieldPlan) crossings() [2]*crossingPlan {
	var plans [2]*crossingPlan
	for _, s := range f.p.Stacks {
		if s.IsEmpty() {
			continue
		}
		z := s.Plane()
		ocean := f.land.at(s.X(), s.Y(), z) == nil
		free := f.free(s)
		if ocean && len(free) != s.Size() {
			continue
		}
		var ships []units.StackUnit
		// A field army can designate a staging coast even before
		// the fleet is built.
		need := ocean || len(free) >= stagingSize
		for _, u := range free {
			if ocean || u.IsTransport() || u.IsSailing() {
				ships = append(ships, u)
			}
			if !u.IsLandWalker() || u.HasAbility(data.AbilityWindWalking) {
				need = true
			}
		}
		if !need && len(ships) == 0 {
			continue
		}
		if plans[z] == nil {
			n := &crossingPlan{fieldPlan: f, m: f.w.GetMap(z), z: z}
			n.coastlines()
			n.chooseTheater()
			plans[z] = n
		}
		if len(ships) > 0 {
			plans[z].boats = append(plans[z].boats, force{s: s, party: ships})
		}
	}
	return plans
}

// Launch before assigning ferry work. At a port, crossings lists only
// ships. Troops sharing the square keep their own orders.
func (n *crossingPlan) launchTransports() {
	for _, v := range n.boats {
		if n.land.at(v.s.X(), v.s.Y(), n.z) == nil || !slices.ContainsFunc(v.party, units.StackUnit.IsTransport) {
			continue
		}
		if to, ok := portExit(n.m, at(v.s)); ok && n.eligible(to, n.z) && n.send(v.s, v.party, to, "Leave port") {
			n.claimed[square(to, n.z)] = true
		}
	}
}

func (n *crossingPlan) hold(party []units.StackUnit) {
	for _, u := range party {
		n.assigned[u] = true
	}
}

func independentCrosser(u units.StackUnit) bool {
	return u.IsFlying() || u.IsSwimmer() || u.IsSailing() || u.HasEnchantment(data.UnitEnchantmentWindWalking)
}

// After local attacks, the rival checks each field troop for a direct
// crossing. Only book berths for the soldiers left on the beach.
func (n *crossingPlan) embark(a force) []units.StackUnit {
	if n.target == nil || n.province(at(a.s)) == n.target {
		return a.party
	}
	if !a.garrison {
		var direct, walkers []units.StackUnit
		for _, u := range a.party {
			if independentCrosser(u) {
				direct = append(direct, u)
			} else {
				walkers = append(walkers, u)
			}
		}
		if len(direct) > 0 && len(walkers) > 0 && n.ferry(force{s: a.s, party: direct}, n.target) {
			a.party = walkers
		}
	}
	if n.ferry(a, n.target) {
		return nil
	}
	return a.party
}

// A carrier never sails out from under a boarding party in the same
// orders pass. After the normal step and merge, it can sail next month.
func (n *crossingPlan) ferry(a force, dest *coastPlan) bool {
	if dest == nil || len(dest.shores) == 0 {
		return false
	}
	here := at(a.s)
	origin := n.province(here)
	if origin == dest {
		return false
	}
	mode := player.MakeUnitStackFromUnits(a.party).Travel()
	if mode.Swimming || mode.Flying {
		for _, s := range n.approach(dest, here) {
			if !n.claimed[square(s.beach, n.z)] && n.send(a.s, a.party, s.beach, "Reach island") {
				n.claimed[square(s.beach, n.z)] = true
				return true
			}
		}
		return false
	}
	if origin == nil || len(n.boats) == 0 {
		return false
	}
	type transfer struct {
		f            force
		dock         shore
		seats, score int
	}
	var choices []transfer
	for _, v := range n.boats {
		if n.assigned[v.party[0]] || slices.ContainsFunc(v.party, func(u units.StackUnit) bool { return !u.IsTransport() }) {
			continue
		}
		ship := player.MakeUnitStackFromUnits(v.party).Travel()
		seats := min(len(a.party), data.MaxUnitsInStack-ship.Count)
		for seats > 0 && !player.MakeUnitStackFromUnits(a.party[:seats]).Travel().CanBoard(ship) {
			seats--
		}
		if seats == 0 {
			continue
		}
		for _, dock := range origin.shores {
			if n.claimed[square(dock.water, n.z)] {
				continue
			}
			walk := n.m.WrapDistance(here, dock.beach)
			sail := n.m.WrapDistance(at(v.s), dock.water)
			if n.p.FindStack(dock.water.X, dock.water.Y, n.z) != nil && sail != 0 {
				continue
			}
			choices = append(choices, transfer{v, dock, seats, walk + sail})
		}
	}
	slices.SortStableFunc(choices, func(a, b transfer) int { return cmp.Compare(a.score, b.score) })
	for _, c := range choices[:min(18, len(choices))] {
		v, dock, party := c.f, c.dock, a.party[:c.seats]
		var walk, sail pathfinding.Path
		if at(v.s) != dock.water {
			sail = n.route(v.s, v.party, dock.water)
			if len(sail) == 0 {
				continue
			}
		}
		if here != dock.beach {
			walk = n.route(a.s, party, dock.beach)
			if len(walk) == 0 {
				continue
			}
		}
		if len(sail) == 0 && len(walk) == 0 {
			if !n.send(a.s, party, dock.water, "Board") {
				continue
			}
		} else if len(walk) > 0 {
			n.order(a.s, party, March, dock.beach, walk, "Reach ferry")
		} else {
			n.hold(party)
		}
		if len(sail) > 0 {
			n.order(v.s, v.party, March, dock.water, sail, "Collect passengers")
		} else {
			n.hold(v.party)
		}
		n.claimed[square(dock.water, n.z)] = true
		return true
	}
	return false
}

func (n *crossingPlan) unload(v force, dest *coastPlan) bool {
	if dest == nil {
		return false
	}
	var passengers []units.StackUnit
	for _, u := range v.party {
		if !u.IsTransport() && !u.IsSailing() {
			passengers = append(passengers, u)
		}
	}
	if len(passengers) == 0 {
		return false
	}
	here := at(v.s)
	for _, s := range n.approach(dest, here) {
		loc := square(s.beach, n.z)
		if n.claimed[loc] {
			continue
		}
		if present := n.p.ArmyAt(s.beach.X, s.beach.Y, n.z); present != nil && present.Size()+len(passengers) > data.MaxUnitsInStack {
			continue
		}
		if here == s.water {
			path := n.route(v.s, passengers, s.beach)
			if len(path) != 1 || !n.order(v.s, passengers, Disembark, s.beach, path, "Land") {
				continue
			}
		} else if !n.send(v.s, v.party, s.water, "Sail to landing") {
			continue
		}
		n.claimed[loc] = true
		return true
	}
	return false
}

// The rival sea pass runs only with an overseas objective. A single
// crosser or existing order protects the entire square, even across
// multiple parties. Upkeep and combat use separate passenger rules.
func (n *crossingPlan) lostAtSea(s *player.UnitStack) bool {
	if n.target == nil || !n.m.IsWater(s.X(), s.Y()) || len(s.Stranded()) != s.Size() {
		return false
	}
	groups := n.p.RegisteredAt(s.X(), s.Y(), n.z)
	for _, other := range groups {
		if len(other.CurrentPath) > 0 || len(other.Stranded()) != other.Size() {
			return false
		}
	}
	return n.order(s, player.CombinedArmy(groups).Units(), LostAtSea, at(s), nil, "Lost at sea")
}

func (n *crossingPlan) sail(targets []fieldTarget) {
	var options []fieldTarget
	for _, t := range targets {
		if t.land == nil && t.plane == n.z {
			options = append(options, t)
		}
	}
	for _, v := range n.boats {
		if n.assigned[v.party[0]] || n.lostAtSea(v.s) {
			continue
		}
		carrier := slices.ContainsFunc(v.party, units.StackUnit.IsTransport)
		// The sea review orders mobile escorts individually. A swimmer
		// cannot carry a newly stranded companion ashore. Keep actual
		// passengers and Wind Walking parties together.
		if !carrier && n.target != nil && len(v.s.Stranded()) > 0 {
			var mobile []units.StackUnit
			for _, u := range v.party {
				if !u.IsLandWalker() && !u.HasAbility(data.AbilityMeld) {
					mobile = append(mobile, u)
				}
			}
			if len(mobile) > 0 {
				n.ferry(force{s: v.s, party: mobile}, n.target)
			}
			continue
		}
		if !carrier && n.ferry(v, n.target) {
			continue
		}
		loaded := carrier && slices.ContainsFunc(v.party, func(u units.StackUnit) bool { return !u.IsSailing() && !u.IsTransport() })
		if loaded {
			dest := n.target
			if slices.ContainsFunc(v.party, func(u units.StackUnit) bool { return u.HasAbility(data.AbilityCreateOutpost) }) {
				dest = n.colony(at(v.s))
			}
			if n.unload(v, dest) {
				continue
			}
			// If a treaty or a conquest invalidates the target while afloat,
			// the passengers can still return to a friendly coast.
			returned := false
			for _, b := range n.islands {
				if b.own && n.unload(v, b) {
					returned = true
					break
				}
			}
			if returned {
				continue
			}
		}
		if n.attack(v.s, v.party, options) {
			continue
		}
		n.exploreSea(v)
	}
}

func (n *crossingPlan) exploreSea(v force) {
	here := at(v.s)
	var edges []image.Point
	for y := 0; y < n.m.Height(); y++ {
		for x := 0; x < n.m.Width(); x++ {
			pt := image.Pt(x, y)
			if pt == here || !n.eligible(pt, n.z) || !n.m.IsWater(x, y) || n.claimed[square(pt, n.z)] {
				continue
			}
			for _, next := range pathfinding.NeighborsWrapX(x, y, n.m.Height(), n.m.WrapX) {
				if !n.p.IsExplored(next.X, next.Y, n.z) {
					edges = append(edges, pt)
					break
				}
			}
		}
	}
	slices.SortFunc(edges, func(a, b image.Point) int { return nearestFirst(n.m, here, a, b) })
	for _, pt := range edges[:min(14, len(edges))] {
		if n.send(v.s, v.party, pt, "Explore sea") {
			n.claimed[square(pt, n.z)] = true
			return
		}
	}
}
