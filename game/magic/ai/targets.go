package ai

import (
	"cmp"
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// The evaluation map stores tenths per unit. Truncating after summing
// changes the outcome of close decisions, particularly for large stacks.
func fieldRating(party []units.StackUnit) int {
	total := 0
	for _, u := range party {
		total += combat.FieldStrength(u) / 10
	}
	return total
}

func defenderRating(e *maplib.ExtraEncounter) int {
	total := 0
	for _, raw := range e.Units {
		total += combat.FieldStrength(units.MakeOverworldUnit(raw, 0, 0, data.PlaneArcanus)) / 10
	}
	return total
}

func enoughForce(own, defense int) bool { return own > defense*3/4 }

// MayMarch also applies when a previously unseen party blocks an order.
func MayMarch(p, other *player.Player, town bool) bool {
	if other == nil || p == other || other.Defeated {
		return false
	}
	if other.IsNeutral() {
		return true
	}
	r := p.PlayerRelations[other]
	if r == nil || other.ProtectedFrom(p) || p.ProtectedFrom(other) {
		return false
	}
	if town {
		return r.Hostility >= player.HostilityWarlike
	}
	return r.Hostility >= player.HostilityAnnoyed
}

type fieldTarget struct {
	point          image.Point
	plane          data.Plane
	land           *landBalance
	defense, value int
	town           bool
}

func (t fieldTarget) weight(m *maplib.Map, from image.Point) int {
	return max(1, t.value/(4*max(1, m.WrapDistance(from, t.point))))
}

func (f *fieldPlan) targets() []fieldTarget {
	var out []fieldTarget
	home := f.p.FindFortressCity()
	var base *landBalance
	if home != nil {
		base = f.land.at(home.X, home.Y, home.Plane)
	}
	enemies := f.w.GetEnemies(f.p)
	power := map[data.PlanePoint]int{}
	protected := map[data.PlanePoint]bool{}
	var roaming []data.PlanePoint
	for _, v := range enemies {
		for s, z := range f.p.ObservedPositions(v) {
			loc := square(at(s), z)
			if !MayMarch(f.p, v, false) {
				protected[loc] = true
				continue
			}
			if _, seen := power[loc]; !seen {
				roaming = append(roaming, loc)
			}
			power[loc] += fieldRating(s.Units())
		}
	}
	add := func(pt image.Point, z data.Plane, strength, value int, town bool) {
		if value > 0 && !protected[square(pt, z)] {
			land := f.land.at(pt.X, pt.Y, z)
			if land != nil {
				land.hasTargets = true
			}
			out = append(out, fieldTarget{pt, z, land, strength, value, town})
		}
	}
	for _, v := range enemies {
		if !MayMarch(f.p, v, true) {
			continue
		}
		for _, c := range v.GetCities() {
			if !f.p.IsExplored(c.X, c.Y, c.Plane) {
				continue
			}
			pt := image.Pt(c.X, c.Y)
			defense := 1 + power[square(pt, c.Plane)]
			value := 100 + 10*(c.Citizens()+townProjects(c))
			if c.HasFortress() {
				value = max(500, value)
				if v.IsHuman() {
					defense = defense * 5 / 4
				}
			}
			if r := f.p.PlayerRelations[v]; r != nil && r.Treaty == data.TreatyWar && !v.IsNeutral() {
				value *= 10
			}
			add(pt, c.Plane, defense, value, true)
		}
	}
	for _, loc := range roaming {
		m := f.w.GetMap(loc.Plane)
		if town, _ := f.w.FindCity(loc.X, loc.Y, loc.Plane); town != nil || m.GetMagicNode(loc.X, loc.Y) != nil || m.GetEncounter(loc.X, loc.Y) != nil {
			continue
		}
		value := power[loc]
		if base == nil || f.land[loc] != base {
			value /= 3
		}
		add(image.Pt(loc.X, loc.Y), loc.Plane, power[loc], value, false)
	}
	for _, z := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m := f.w.GetMap(z)
		if m == nil {
			continue
		}
		sites := append(m.GetEncounterLocations(), m.GetMagicNodeLocations()...)
		fromHome := home != nil && home.Plane == z && !f.w.HasEnchantment(data.EnchantmentPlanarSeal)
		if fromHome {
			sites = append(sites, m.GetOpenTowerLocations()...)
		}
		slices.SortFunc(sites, func(a, b image.Point) int { return cmp.Or(cmp.Compare(a.Y, b.Y), cmp.Compare(a.X, b.X)) })
		for _, pt := range slices.Compact(sites) {
			if !f.p.IsExplored(pt.X, pt.Y, z) {
				continue
			}
			defense, value := power[square(pt, z)], 0
			if e := m.GetEncounter(pt.X, pt.Y); e != nil {
				defense += defenderRating(e)
				value = 50
				if e.Type == maplib.EncounterTypePlaneTower && fromHome && f.towerDestination(pt, z.Opposite(), enemies) {
					value = 150
				}
			} else if tower := m.OpenTower(pt.X, pt.Y); tower != nil && fromHome && f.towerDestination(pt, z.Opposite(), enemies) {
				if f.p.ControlsTower(m, pt.X, pt.Y) {
					value = 1
				} else if tower.Owner != nil {
					for _, v := range enemies {
						if v.GetBanner() == *tower.Owner && MayMarch(f.p, v, true) {
							value = 10
						}
					}
				}
			}
			if n := m.GetMagicNode(pt.X, pt.Y); n != nil {
				if n.MeldingWizard != nil {
					if v, ok := n.MeldingWizard.(*player.Player); !ok || !MayMarch(f.p, v, false) {
						continue
					}
					value = 10*len(n.Zone) + 50
				} else if defense > 0 {
					value = max(value, 5*len(n.Zone)+25)
				}
			}
			add(pt, z, defense, value, false)
		}
	}
	return out
}

// The two incentives are independent. A dominant island or one reserved
// for an ally can still be worth reinforcing on size alone.
func towerWorthCrossing(status player.IslandStatus, hostileCity bool, size int) bool {
	return hostileCity && status != player.IslandHeld && status != player.IslandAvoid ||
		size > 10 && status != player.IslandUnsettled
}

func (f *fieldPlan) towerDestination(pt image.Point, dst data.Plane, enemies []*player.Player) bool {
	land := f.land.at(pt.X, pt.Y, dst)
	if land == nil {
		return false
	}
	plan := coastPlan{land: land, own: land.settled}
	rival := false
	for _, v := range enemies {
		for _, c := range v.Cities {
			if f.land.at(c.X, c.Y, c.Plane) != land {
				continue
			}
			if r := f.p.PlayerRelations[v]; r != nil && r.Treaty == data.TreatyAlliance {
				plan.ally = true
			}
			rival = rival || MayMarch(f.p, v, false)
		}
	}
	// A Myrran wizard sees the result of the earlier Arcanus target
	// search. An Arcanian wizard sees Myrror's initial plan.
	return towerWorthCrossing(plan.status(dst == data.PlaneArcanus), rival, land.size)
}

func (f *fieldPlan) attack(s *player.UnitStack, party []units.StackUnit, choices []fieldTarget) bool {
	if len(choices) == 0 || len(party) == 0 {
		return false
	}
	m, here := f.w.GetMap(s.Plane()), at(s)
	strength := fieldRating(party)
	var targets []fieldTarget
	for _, t := range choices {
		if s.Plane() != t.plane || here == t.point || f.claimed[square(t.point, t.plane)] || !enoughForce(strength, t.defense) {
			continue
		}
		if t.town {
			c, _ := f.w.FindCity(t.point.X, t.point.Y, t.plane)
			if c == nil || slices.ContainsFunc(party, func(u units.StackUnit) bool { return !c.CanEnter(u) }) {
				continue
			}
		}
		targets = append(targets, t)
	}
	slices.SortStableFunc(targets, func(a, b fieldTarget) int { return cmp.Compare(b.weight(m, here), a.weight(m, here)) })
	for _, t := range targets {
		if f.send(s, party, t.point, "Attack") {
			f.claimed[square(t.point, t.plane)] = true
			return true
		}
	}
	return false
}
