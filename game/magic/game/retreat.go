package game

import (
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Overland movement tentatively puts the attackers on the battle square.
// If they failed to take it, surviving attackers return to their previous
// location, including on a turn-limit defense.
func withdrawAttackers(p *player.Player, s *player.UnitStack, x, y int, state combat.CombatState) {
	if state == combat.CombatStateNoCombat || state.IsWinner(combat.TeamAttacker) || s.IsEmpty() {
		return
	}
	fromX, fromY, plane := s.X(), s.Y(), s.Plane()
	s.SetX(x)
	s.SetY(y)
	s.CurrentPath = nil
	p.RefreshGarrison(fromX, fromY, plane)
	p.RefreshGarrison(x, y, plane)
}

type escapeMove struct {
	unit units.StackUnit
	to   image.Point
}

// Determine losses while the battle report can still include them. Move
// survivors only after the game has settled casualties and hero equipment.
func (m *GameModel) planRetreat(p *player.Player, s *player.UnitStack, recalled []units.StackUnit) ([]escapeMove, int) {
	x, y, plane := s.X(), s.Y(), s.Plane()
	world := m.GetMap(plane)
	var pending []units.StackUnit
	for _, u := range s.Units() {
		if u.GetHealth() > 0 && !slices.Contains(recalled, u) {
			pending = append(pending, u)
		}
	}
	var moves []escapeMove
	// The top row in 1.31 clamps the start, then scans three rows.
	for cy := max(0, y-1); cy < min(world.Height(), max(0, y-1)+3) && len(pending) > 0; cy++ {
		for dx := -1; dx <= 1 && len(pending) > 0; dx++ {
			cx := world.WrapX(x + dx)
			if cx == x && cy == y || world.HasOpenTower(cx, cy) || world.GetEncounter(cx, cy) != nil {
				continue
			}
			blocked := false
			for _, other := range m.Players {
				if other.FindCity(cx, cy, plane) != nil || other != p && other.FindStack(cx, cy, plane) != nil {
					blocked = true
					break
				}
			}
			if blocked {
				continue
			}
			var present []units.StackUnit
			for _, stack := range p.FindAllStacks(cx, cy, plane) {
				present = append(present, stack.Units()...)
			}
			if len(present) >= data.MaxUnitsInStack {
				continue
			}
			water := world.GetTile(cx, cy).Tile.IsWater()
			if !water && slices.ContainsFunc(pending, func(u units.StackUnit) bool { return u.IsSailing() }) {
				continue
			}
			// A waiting Wind Walker can help, but only ships retreating
			// to this square supply berths. Every land passenger uses one.
			berths, wind := 0, false
			if water {
				wind = slices.ContainsFunc(present, func(u units.StackUnit) bool {
					return u.HasAbility(data.AbilityWindWalking)
				})
				priority := func(u units.StackUnit) int {
					if u.HasAbility(data.AbilityWindWalking) {
						return 0
					}
					if u.HasAbility(data.AbilityTransport) {
						return 1
					}
					if !u.IsLandWalker() {
						return 2
					}
					return 3
				}
				slices.SortStableFunc(pending, func(a, b units.StackUnit) int { return priority(a) - priority(b) })
			}
			pending = slices.DeleteFunc(pending, func(u units.StackUnit) bool {
				if len(present) >= data.MaxUnitsInStack {
					return false
				}
				if water && !wind {
					switch {
					case u.HasAbility(data.AbilityWindWalking):
						wind = true
					case u.IsTransport():
						berths += int(u.GetAbilityValue(data.AbilityTransport))
					case u.IsLandWalker():
						if berths == 0 {
							return false
						}
						berths--
					}
				}
				moves = append(moves, escapeMove{u, image.Pt(cx, cy)})
				present = append(present, u)
				return true
			})
		}
	}
	for _, u := range pending {
		u.AdjustHealth(-u.GetHealth())
	}
	return moves, len(pending)
}

func (m *GameModel) completeRetreat(p *player.Player, s *player.UnitStack, moves []escapeMove) {
	var follow units.StackUnit
	// An ordinary Go To stores the destination. A construction route only
	// makes sense from the square where the crew started work.
	march := p.IsHuman() && len(s.CurrentPath) > 0 && !slices.ContainsFunc(s.Units(), buildingRoad)
	var parties [][]units.StackUnit
	for _, move := range moves {
		u := move.unit
		if u.GetHealth() <= 0 || p.FindStackByUnit(u) != s {
			continue
		}
		if !p.IsHuman() || buildingRoad(u) {
			interruptOrders(u)
		}
		plane := u.GetPlane()
		if follow == nil && p.SelectedStack == s {
			follow = u
		}
		p.UpdateUnitLocation(u, move.to.X, move.to.Y, plane)
		p.LiftFogSquare(move.to.X, move.to.Y, u.GetSightRange(), plane)
		landed := p.FindStackByUnit(u)
		if u.GetBusy() != units.BusyStatusNone {
			landed.SetActive(u, false)
		} else if march {
			// planRetreat emits all moves to one destination together.
			if len(parties) == 0 || !landed.ContainsUnit(parties[len(parties)-1][0]) {
				parties = append(parties, nil)
			}
			i := len(parties) - 1
			parties[i] = append(parties[i], u)
		}
	}
	for _, members := range parties {
		// Leave any waiting troops behind. Do not separate passengers
		// from a Wind Walker supporting them on the landing square.
		party := player.MakeUnitStackFromUnits(members)
		if m.GetMap(party.Plane()).GetTile(party.X(), party.Y()).Tile.IsWater() && len(party.Stranded()) > 0 {
			continue
		}
		party.CurrentPath = s.CurrentPath
		if m.replanMarch(p, party, 0) {
			landed := p.FindStackByUnit(members[0])
			group := p.SplitStack(landed, members)
			group.CurrentPath = party.CurrentPath
			group.EnableMovers()
		}
	}
	if follow != nil {
		p.SelectedStack = p.FindStackByUnit(follow)
	}
}

func buildingRoad(u units.StackUnit) bool {
	return u.GetBusy() == units.BusyStatusBuildRoad || len(u.GetBuildRoadPath()) > 0
}

func interruptOrders(u units.StackUnit) {
	if u.GetBusy() != units.BusyStatusStasis {
		u.SetBusy(units.BusyStatusNone)
	}
	u.SetBuildRoadPath(nil)
}
