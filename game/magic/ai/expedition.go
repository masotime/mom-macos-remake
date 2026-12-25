package ai

import (
	"cmp"
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

const stagingSize = 8

type force struct {
	s        *player.UnitStack
	party    []units.StackUnit
	garrison bool
}

type post struct {
	point    image.Point
	shortage int
	node     bool
}

type expedition struct {
	*fieldPlan
	z         data.Plane
	m         *maplib.Map
	landmass  *landBalance
	forces    []force
	targets   []fieldTarget
	towns     []*city.City
	contested bool
}

func (f *fieldPlan) issueOrders(navy [2]*crossingPlan) {
	targets := f.targets()
	for _, t := range targets {
		if t.land != nil {
			t.land.hasTargets = true
		}
	}
	for _, n := range navy {
		if n != nil {
			n.launchTransports()
		}
	}
	f.specialists()

	var list []*expedition
	provinces := make(map[*landBalance]*expedition)
	for _, s := range f.p.Stacks {
		if s.IsEmpty() {
			continue
		}
		b := f.land.at(s.X(), s.Y(), s.Plane())
		if b == nil {
			continue
		}
		var party []units.StackUnit
		for _, u := range f.free(s) {
			if !u.IsSailing() && !u.IsTransport() && !u.HasAbility(data.AbilityMeld) && militaryValue(u) > 0 {
				party = append(party, u)
			}
		}
		if len(party) == 0 {
			continue
		}
		e := provinces[b]
		if e == nil {
			e = &expedition{fieldPlan: f, z: s.Plane(), m: f.w.GetMap(s.Plane()), landmass: b}
			provinces[b] = e
			list = append(list, e)
		}
		town := f.p.FindCity(s.X(), s.Y(), s.Plane())
		post := town != nil || e.m.GetMagicNode(s.X(), s.Y()) != nil
		if post {
			// Specialists leaving this month cannot also hold the garrison.
			if len(party) <= 5 || town != nil && town.HasFortress() && f.w.GetTurnNumber() >= 100 {
				continue
			}
			slices.SortStableFunc(party, func(a, b units.StackUnit) int { return cmp.Compare(combat.FieldStrength(b), combat.FieldStrength(a)) })
			party = party[:len(party)-5]
		}
		e.forces = append(e.forces, force{s, party, post})
	}
	for _, c := range f.p.GetCities() {
		if e := provinces[f.land.at(c.X, c.Y, c.Plane)]; e != nil {
			e.towns = append(e.towns, c)
		}
	}
	for _, t := range targets {
		if e := provinces[t.land]; e != nil {
			e.targets = append(e.targets, t)
			e.contested = e.contested || t.town
		}
	}
	for _, settler := range f.colonists {
		n := navy[settler.s.Plane()]
		if n != nil {
			n.ferry(settler, n.colony(at(settler.s)))
		}
	}
	for _, e := range list {
		e.deploy(navy[e.z])
	}
	for _, spirit := range f.spirits {
		u := spirit.party[0]
		delete(f.assigned, u)
		f.meld(spirit.s, u)
	}
	for _, n := range navy {
		if n != nil {
			n.sail(targets)
			n.recordIslands()
		}
	}
}

func (e *expedition) shortfalls() []*post {
	// On settled islands, a strict ten-to-one cost lead is required
	// for the smaller town guards and larger node guards. Overseas
	// expeditions without a town still use their local target list.
	contested := e.contested
	if len(e.towns) > 0 {
		contested = !e.landmass.dominant()
	}
	var posts []*post
	add := func(pt image.Point, want int, node bool) {
		if s := e.p.ArmyAt(pt.X, pt.Y, e.z); s != nil {
			want -= s.Size()
		}
		if want > 0 {
			posts = append(posts, &post{pt, want, node})
		}
	}
	for _, c := range e.towns {
		rate := 3
		if !contested || c.Race == data.RaceDwarf || c.Race == data.RaceDraconian || c.Race == data.RaceTroll {
			rate = 4
		}
		want := min(data.MaxUnitsInStack, 2+c.Citizens()/rate)
		if c.HasFortress() {
			want = data.MaxUnitsInStack
		}
		add(image.Pt(c.X, c.Y), want, false)
	}
	for _, pt := range e.m.GetMagicNodeLocations() {
		if !e.eligible(pt, e.z) || e.land.at(pt.X, pt.Y, e.z) != e.landmass || e.m.GetMagicNode(pt.X, pt.Y).MeldingWizard != e.p {
			continue
		}
		want := 8
		if contested && e.p.FindStack(pt.X, pt.Y, e.z) != nil {
			want = 4
		}
		add(pt, want, true)
	}
	return posts
}

func (e *expedition) reinforce(a force, posts []*post) bool {
	here := at(a.s)
	cost := func(b *post) int { return e.m.WrapDistance(here, b.point) - b.shortage }
	slices.SortStableFunc(posts, func(x, y *post) int {
		if x.node != y.node {
			if x.node {
				return 1
			}
			return -1
		}
		return cmp.Or(cmp.Compare(cost(x), cost(y)), nearestFirst(e.m, here, x.point, y.point))
	})
	moved := false
	for _, b := range posts {
		if b.shortage <= 0 || here == b.point {
			continue
		}
		n := min(b.shortage, len(a.party))
		if e.send(a.s, a.party[:n], b.point, "Reinforce") {
			b.shortage -= n
			a.party = a.party[n:]
			moved = true
			if len(a.party) == 0 {
				break
			}
		}
	}
	return moved
}

// Pick a reachable rendezvous close to the towns, using wrapped X
// offsets from the first town so the seam does not divide an island.
func (e *expedition) rendezvous(drafts []force) (image.Point, bool) {
	if len(e.towns) == 0 {
		return image.Point{}, false
	}
	origin := e.towns[0].X
	x, y := 0, 0
	for _, c := range e.towns {
		x += e.m.WrapX(c.X-origin+e.m.Width()/2) - e.m.Width()/2
		y += c.Y
	}
	center := image.Pt(e.m.WrapX(origin+x/len(e.towns)), y/len(e.towns))
	best, found := image.Point{}, false
	for _, a := range drafts {
		if !a.garrison && (!found || nearestFirst(e.m, center, at(a.s), best) < 0) {
			best, found = at(a.s), true
		}
	}
	if found {
		return best, true
	}
	for loc, b := range e.land {
		if b != e.landmass {
			continue
		}
		pt := image.Pt(loc.X, loc.Y)
		// An empty rendezvous remains usable while troops approach it.
		// Skipping it would start a second draft on the next square.
		reserved := e.claimed[loc] && (e.inbound[loc] == 0 || slices.Contains(e.sites, loc))
		if !e.eligible(pt, e.z) || reserved || e.m.GetMagicNode(pt.X, pt.Y) != nil || e.m.HasOpenTower(pt.X, pt.Y) {
			continue
		}
		if c, _ := e.w.FindCity(pt.X, pt.Y, e.z); c != nil {
			continue
		}
		if !found || nearestFirst(e.m, center, pt, best) < 0 {
			best, found = pt, true
		}
	}
	return best, found
}

// Reaching the target prevents another draft. A draft can send more
// than the minimum, with room for troops present and on the way.
func rallyDraft(turn uint64, present, inbound, available int, staging bool) int {
	target := min(data.MaxUnitsInStack, 2+int(turn/30))
	committed := present + inbound
	if committed >= target || !staging && committed+available < target {
		return 0
	}
	return min(available, data.MaxUnitsInStack-committed)
}

func (e *expedition) assemble(pt image.Point, drafts []force) []force {
	available := 0
	for _, a := range drafts {
		if at(a.s) != pt {
			available += len(a.party)
		}
	}
	inbound := e.inbound[square(pt, e.z)]
	present := len(e.p.GetUnits(pt.X, pt.Y, e.z))
	spaces := rallyDraft(e.w.GetTurnNumber(), present, inbound, available, e.landmass.staging)
	for _, a := range drafts {
		if spaces == 0 {
			break
		}
		if at(a.s) == pt {
			continue
		}
		n := min(len(a.party), spaces)
		if e.send(a.s, a.party[:n], pt, "Assemble") {
			spaces -= n
			inbound += n
		}
	}
	if inbound > 0 {
		// Keep the waiting party here until its reinforcements arrive.
		drafts = slices.DeleteFunc(drafts, func(a force) bool {
			return at(a.s) == pt || e.assigned[a.party[0]]
		})
	}
	return drafts
}

func (e *expedition) deploy(n *crossingPlan) {
	var drafts []force
	large, attacked := false, false
	for _, a := range e.forces {
		if !a.garrison {
			large = large || len(a.party) >= stagingSize
			if len(a.party) >= 2 && e.attack(a.s, a.party, e.targets) {
				attacked = true
				continue
			}
		}
		if n != nil && (!a.garrison || len(a.party) >= 2) && !e.contested {
			a.party = n.embark(a)
			if len(a.party) == 0 {
				continue
			}
		}
		drafts = append(drafts, a)
	}
	if large && !attacked && n != nil && n.target != nil && n.target.land != e.landmass {
		if coast := n.byLand[e.landmass]; coast != nil && len(coast.shores) > 0 {
			e.landmass.staging = true
		}
	}
	if len(drafts) == 0 {
		return
	}
	if len(e.targets) > 0 {
		if pt, ok := e.rendezvous(drafts); ok {
			drafts = e.assemble(pt, drafts)
		}
	}
	posts := e.shortfalls()
	for _, a := range drafts {
		if !a.garrison && len(a.party) == 1 && e.reinforce(a, posts) {
			continue
		}
		if e.scout(a) {
			continue
		}
		if !a.garrison {
			e.reinforce(a, posts)
		}
	}
}

// Seek the closest explored land square with fog in sight. Do not
// sample hidden terrain or infer that an unseen enemy is a safe target.
func (e *expedition) scout(a force) bool {
	here := at(a.s)
	sight := player.MakeUnitStackFromUnits(a.party).GetSightRange()
	var options []image.Point
	for loc, b := range e.land {
		if b != e.landmass || e.claimed[loc] {
			continue
		}
		pt := image.Pt(loc.X, loc.Y)
		if pt == here || !e.eligible(pt, e.z) {
			continue
		}
		if c, _ := e.w.FindCity(pt.X, pt.Y, e.z); c != nil {
			continue
		}
		edge := false
		for dy := -sight; dy <= sight && !edge; dy++ {
			y := pt.Y + dy
			if y < 0 || y >= e.m.Height() {
				continue
			}
			for dx := -sight; dx <= sight; dx++ {
				if !e.p.IsExplored(pt.X+dx, y, e.z) {
					edge = true
					break
				}
			}
		}
		if edge {
			options = append(options, pt)
		}
	}
	slices.SortFunc(options, func(a, b image.Point) int { return nearestFirst(e.m, here, a, b) })
	for _, pt := range options[:min(12, len(options))] {
		if e.send(a.s, a.party, pt, "Explore") {
			e.claimed[square(pt, e.z)] = true
			return true
		}
	}
	return false
}
