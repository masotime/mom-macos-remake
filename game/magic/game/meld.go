package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

// Preview and execute the same action even when specialists share a stack.
func (g *Game) buildAction(p *player.Player) (UnitBuildPowers, bool) {
	s := p.SelectedStack
	if s == nil || s.IsEmpty() || g.OnWaterTile(s) {
		return UnitBuildPowers{}, false
	}
	// DOS overwrites the same button in road, outpost, purify, meld order.
	powers := computeUnitBuildPowers(s)
	if powers.Meld {
		if _, u := g.melder(s, p); u != nil {
			return UnitBuildPowers{Meld: true}, true
		}
	}
	if powers.Purify && g.GetMap(s.Plane()).HasCorruption(s.X(), s.Y()) {
		return UnitBuildPowers{Purify: true}, true
	}
	if powers.CreateOutpost && g.Model.IsSettlableLocation(s.X(), s.Y(), s.Plane()) {
		return UnitBuildPowers{CreateOutpost: true}, true
	}
	if powers.BuildRoad {
		return UnitBuildPowers{BuildRoad: true}, true
	}
	if powers.CreateOutpost {
		return UnitBuildPowers{CreateOutpost: true}, false
	}
	return powers, false
}

func (g *Game) melder(s *player.UnitStack, p *player.Player) (*maplib.ExtraMagicNode, units.StackUnit) {
	if s == nil || s.IsEmpty() {
		return nil, nil
	}
	m := g.GetMap(s.Plane())
	if m == nil || m.GetEncounter(s.X(), s.Y()) != nil {
		return nil, nil
	}
	n := m.GetMagicNode(s.X(), s.Y())
	if n == nil || n.Warped {
		return nil, nil
	}
	var chosen units.StackUnit
	for _, u := range s.ActiveUnits() {
		if u.GetBusy() != units.BusyStatusNone || !u.GetMovesLeft(true).GreaterThan(fraction.Zero()) || !n.CanMeld(p, u.GetRawUnit()) {
			continue
		}
		chosen = u
		if units.GuardianSpirit.Equals(u.GetRawUnit()) {
			break
		}
	}
	return n, chosen
}

// Both a successful meld and a failed challenge use the selected spirit.
// An invalid order, including a repeated click, never consumes a unit.
func (g *Game) tryMeldNode(s *player.UnitStack, p *player.Player) bool {
	n, u := g.melder(s, p)
	if u == nil || p.FindStackByUnit(u) != s {
		return false
	}
	ok := n.Meld(p, u.GetRawUnit())
	p.RemoveUnit(u)
	if !ok && p.IsHuman() {
		select {
		case g.Events <- &GameEventNotice{Message: "The defending Guardian Spirit destroyed your spirit. The node remains under its master's control."}:
		default:
		}
	}
	return ok
}

// Consuming the last unit can clear the selection. Give any escort
// still able to act first choice, then resume the usual order cycle.
func (g *Game) afterFieldAction(p *player.Player) {
	if s := p.SelectedStack; s != nil && s.HasMoves() {
		s.EnableMovers()
		s.DisableNonTransport()
		g.RefreshUI()
		return
	}
	g.DoNextUnit(p)
}
