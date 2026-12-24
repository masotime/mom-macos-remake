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
			u.SetBusy(units.BusyStatusNone)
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

func completeRetreat(p *player.Player, s *player.UnitStack, moves []escapeMove) {
	selected := s == p.SelectedStack
	for _, move := range moves {
		u := move.unit
		if u.GetHealth() <= 0 || p.FindStackByUnit(u) != s {
			continue
		}
		plane := u.GetPlane()
		p.UpdateUnitLocation(u, move.to.X, move.to.Y, plane)
		p.LiftFogSquare(move.to.X, move.to.Y, u.GetSightRange(), plane)
		if selected {
			p.SelectedStack = p.FindStackByUnit(u)
			selected = false
		}
	}
}
