package game

import (
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Wait and Patrol replace a march for the selected units without spending
// movement. A ship at sea keeps its passengers aboard if it leaves a route.
func (g *Game) deferSelection(p *player.Player, patrol bool) {
	s := p.SelectedStack
	if s == nil {
		return
	}
	chosen := s.ActiveUnits()
	chosen = slices.DeleteFunc(chosen, func(u units.StackUnit) bool {
		return u.GetBusy() != units.BusyStatusNone || u.GetMovesLeft(true).IsZero()
	})
	if len(chosen) > 0 && len(s.CurrentPath) > 0 {
		party := player.MakeUnitStackFromUnits(chosen)
		if g.OnWaterTile(s) {
			if party.HasSailingUnits(false) {
				for _, u := range s.Units() {
					if !u.IsTransport() && !party.ContainsUnit(u) {
						party.AddUnit(u)
					}
				}
			}
			if len(party.Stranded()) > 0 || len(leftBehind(s, party).Stranded()) > 0 {
				select {
				case g.Events <- &GameEventNotice{Message: "Some units would be left at sea without a transport."}:
				default:
				}
				return
			}
		}
		p.SelectedStack = p.SplitStack(s, party.Units())
		if p.SelectedStack != s {
			s.EnableMovers()
			s.DisableNonTransport()
		}
		stopMarch(p, p.SelectedStack)
	}
	for _, u := range chosen {
		u.SetBuildRoadPath(nil)
		if patrol {
			u.SetBusy(units.BusyStatusPatrol)
		} else {
			u.SetWaiting(true)
		}
		p.SelectedStack.SetActive(u, false)
	}
	g.DoNextUnit(p)
}

func (g *Game) nextOrderParty(p *player.Player) (*player.UnitStack, data.Plane) {
	// AI fieldwork has its own order of operations.
	if !p.IsHuman() {
		start := slices.Index(p.Stacks, p.SelectedStack) + 1
		for i := range p.Stacks {
			s := p.Stacks[(start+i)%len(p.Stacks)]
			if s.HasMoves() {
				return s, s.Plane()
			}
		}
		return nil, g.Model.Plane
	}

	z := g.Model.Plane
	if s := p.SelectedStack; s != nil && !s.IsEmpty() {
		focus := image.Pt(s.X(), s.Y())
		g.orderFocus = &focus
		if !p.PresentOn(s, z) {
			z = s.Plane()
		}
	} else if g.orderFocus == nil {
		focus := image.Pt(g.Camera.GetX(), g.Camera.GetY())
		if c := p.FindFortressCity(); c != nil {
			focus = image.Pt(c.X, c.Y)
		}
		g.orderFocus = &focus
	}
	next, plane := g.nearestArmy(p, *g.orderFocus, z)
	if next != nil {
		*g.orderFocus = image.Pt(next.X(), next.Y())
	}
	return next, plane
}

// Ready armies precede waiting ones on each plane. Equal distances use
// roster order, which survives splitting and rejoining an army.
func (g *Game) nearestArmy(p *player.Player, focus image.Point, plane data.Plane) (*player.UnitStack, data.Plane) {
	var best *player.UnitStack
	bestGroup, bestDistance := 4, 0
	var first uint64
	for _, s := range p.Stacks {
		if s.IsEmpty() || !s.HasMoves() {
			continue
		}
		group := 0
		if !p.PresentOn(s, plane) {
			group = 2
		}
		if group > bestGroup {
			continue
		}
		distance := 0
		if m := g.Model.GetMap(s.Plane()); m != nil && m.Map != nil {
			distance = m.WrapDistance(focus, image.Pt(s.X(), s.Y()))
		}
		for _, u := range s.Units() {
			if u.GetBusy() != units.BusyStatusNone || u.GetMovesLeft(true).IsZero() {
				continue
			}
			priority := group
			if u.Waiting() {
				priority++
			}
			if priority < bestGroup || priority == bestGroup && (distance < bestDistance || distance == bestDistance && u.RecruitmentOrder() < first) {
				best, bestGroup, bestDistance, first = s, priority, distance, u.RecruitmentOrder()
			}
		}
	}
	if best == nil {
		return nil, plane
	}
	if bestGroup >= 2 {
		plane = plane.Opposite()
	}
	if bestGroup%2 == 1 {
		// Calling a waiting unit releases the entire waiting list, even across planes.
		for u := range p.Units() {
			u.SetWaiting(false)
		}
	} else {
		for _, u := range best.Units() {
			u.SetWaiting(false)
		}
	}
	return best, plane
}
