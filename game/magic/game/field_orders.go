package game

import (
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

var _ ai.CampaignWorld = (*GameModel)(nil)

func readyForFieldOrder(u units.StackUnit) bool {
	return !u.GetMovesLeft(true).IsZero() && (u.GetBusy() == units.BusyStatusNone || u.GetBusy() == units.BusyStatusPatrol) && len(u.GetBuildRoadPath()) == 0
}

// Check the whole order before splitting. Other decisions in this month
// may have consumed a unit, joined a tower garrison or detached a crew.
func (g *Game) fieldParty(p *player.Player, s *player.UnitStack, members []units.StackUnit, landing bool) *player.UnitStack {
	if s == nil || s.IsEmpty() || len(members) == 0 || len(members) > s.Size() {
		return nil
	}
	for i, u := range members {
		if u == nil || slices.Contains(members[:i], u) || p.FindStackByUnit(u) != s || !readyForFieldOrder(u) {
			return nil
		}
	}
	if len(members) < s.Size() && g.OnWaterTile(s) {
		var rest []units.StackUnit
		for _, u := range s.Units() {
			if !slices.Contains(members, u) {
				rest = append(rest, u)
			}
		}
		// A departing swimmer may leave a unit that was already stranded,
		// but must never strand a new passenger or take one to sea.
		left := player.MakeUnitStackFromUnits(rest).Stranded()
		if len(left) != 0 {
			before := s.Stranded()
			for _, u := range left {
				if !slices.Contains(before, u) {
					return nil
				}
			}
		}
		if !landing && len(player.MakeUnitStackFromUnits(members).Stranded()) != 0 {
			return nil
		}
	}
	party := p.SplitStack(s, members)
	for _, u := range members {
		u.SetBusy(units.BusyStatusNone)
	}
	party.EnableMovers()
	party.CurrentPath = nil
	return party
}

func (g *Game) applyFieldOrder(p *player.Player, o *ai.FieldOrder) {
	if len(o.Members) == 0 {
		return
	}
	s := p.FindStackByUnit(o.Members[0])
	x, y, z := o.From.X, o.From.Y, o.From.Plane
	if s == nil || s.X() != x || s.Y() != y || s.Plane() != z {
		return
	}
	var band []*player.UnitStack
	if p.IsNeutral() && (o.Action == ai.DisbandRaid || o.Action == ai.March) {
		band = p.RegisteredAt(x, y, z)
		if g.Model.ContainsCity(x, y, z) || !slices.Equal(player.CombinedArmy(band).Units(), o.Members) {
			return
		}
	}
	m := g.GetMap(z)
	switch o.Action {
	case ai.LostAtSea:
		// Orders, passengers or the crossing ability may have changed.
		if p.IsHuman() || p.IsNeutral() || !m.IsWater(x, y) {
			return
		}
		groups := p.RegisteredAt(x, y, z)
		for _, group := range groups {
			if len(group.CurrentPath) > 0 {
				return
			}
			for _, u := range group.Units() {
				if !readyForFieldOrder(u) {
					return
				}
			}
		}
		army := player.CombinedArmy(groups)
		if army != nil && slices.Equal(army.Units(), o.Members) && len(army.Stranded()) == army.Size() {
			g.Model.drown(p, x, y, z)
		}
		return
	case ai.DisbandRaid:
		if len(band) > 0 {
			for _, u := range o.Members {
				p.RemoveUnit(u)
			}
		}
		return
	case ai.March:
		if len(o.Route) == 0 || m.WrapDistance(image.Pt(x, y), o.Route[0]) != 1 {
			return
		}
		if len(band) > 1 {
			if len(o.Members) > data.MaxUnitsInStack || slices.ContainsFunc(o.Members, func(u units.StackUnit) bool { return !readyForFieldOrder(u) }) {
				return
			}
			for _, other := range band[1:] {
				p.MergeStacks(s, other)
			}
		}
	case ai.Disembark:
		dest := o.Target
		if len(o.Route) != 1 || o.Route[0] != dest || m.WrapDistance(image.Pt(x, y), dest) != 1 || !g.OnWaterTile(s) || len(o.Members) >= s.Size() || !slices.ContainsFunc(s.Units(), units.StackUnit.IsTransport) {
			return
		}
		if dest.X < 0 || dest.X >= m.Width() || dest.Y < 0 || dest.Y >= m.Height() || m.IsWater(dest.X, dest.Y) || m.GetEncounter(dest.X, dest.Y) != nil {
			return
		}
		if c, _ := g.Model.FindCity(dest.X, dest.Y, z); c != nil {
			return
		}
		if len(p.GetUnits(dest.X, dest.Y, z))+len(o.Members) > data.MaxUnitsInStack {
			return
		}
		for _, other := range g.Model.GetEnemies(p) {
			if other.FindStack(dest.X, dest.Y, z) != nil {
				return
			}
		}
		for _, u := range o.Members {
			if u == nil || u.IsTransport() || u.IsSailing() {
				return
			}
		}
	case ai.FoundTown:
		if len(o.Members) != 1 || !o.Members[0].HasAbility(data.AbilityCreateOutpost) || !g.Model.IsSettlableLocation(x, y, z) {
			return
		}
	case ai.ClaimNode:
		if len(o.Members) != 1 || !o.Members[0].HasAbility(data.AbilityMeld) {
			return
		}
	case ai.Cleanse:
		if !m.HasCorruption(x, y) {
			return
		}
		for _, u := range o.Members {
			if !u.HasAbility(data.AbilityPurify) {
				return
			}
		}
	case ai.LayRoad:
		for _, u := range o.Members {
			if !u.HasAbility(data.AbilityConstruction) {
				return
			}
		}
	default:
		return
	}
	party := g.fieldParty(p, s, o.Members, o.Action == ai.Disembark)
	if party == nil {
		return
	}
	switch o.Action {
	case ai.March, ai.Disembark:
		party.CurrentPath = o.Route
	case ai.FoundTown:
		g.settleStack(p, party)
	case ai.ClaimNode:
		g.tryMeldNode(party, p)
	case ai.Cleanse:
		for _, u := range o.Members {
			u.SetBusy(units.BusyStatusPurify)
			u.SetMovesLeft(true, fraction.Zero())
		}
		party.EnableMovers()
	case ai.LayRoad:
		path := g.FindRoadPath(x, y, o.Target.X, o.Target.Y, p, party, p.GetFog(z))
		if len(path) > 0 {
			party.SetBuildRoadPath(path)
			g.MaybeBuildRoads(party, p)
		}
	}
}
