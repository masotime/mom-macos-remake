package combat

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

// Confusion changes who gives orders, without moving a unit into another
// deployment, graveyard or overland stack. The DOS winner check counts a
// unit on action 2 opposite its current controller (Combat.c:7045).
func (u *ArmyUnit) fieldTeam() Team {
	if u.confusionReversed {
		return oppositeTeam(u.Team)
	}
	return u.Team
}

func (u *ArmyUnit) controller() Team {
	team := u.fieldTeam()
	if u.ConfusionAction == ConfusionActionEnemyControl {
		return oppositeTeam(team)
	}
	return team
}

// In 1.31 exhausting movement in the human loop hands control back, but
// leaves action 2 set for the winner check. Done and the AI skip this step.
// Resetting the next round's roll keeps the previous controller. Network
// games exchange only an action per round, without the DOS carry-over.
func (m *CombatModel) exhaustControl(u *ArmyUnit) {
	if m.Remote == nil && u.ConfusionAction == ConfusionActionEnemyControl && u.HasCurse(data.UnitCurseConfusion) && !u.MovesLeft.GreaterThan(fraction.Zero()) && !m.IsAIControlled(u) {
		u.confusionReversed = !u.confusionReversed
	}
}

func (u *ArmyUnit) rollConfusion(m *CombatModel, roll func(int) int) {
	cursed := u.HasCurse(data.UnitCurseConfusion)
	u.confusionReversed = m.Remote == nil && u.controller() != u.Team
	u.ConfusionAction = ConfusionActionNone
	if cursed && m.IsLocalUnit(u) {
		actions := [...]ConfusionAction{ConfusionActionDoNothing, ConfusionActionMoveRandomly, ConfusionActionEnemyControl, ConfusionActionNone}
		u.setConfusionAction(actions[roll(len(actions))])
		m.RemoteConfusionAction(u, u.ConfusionAction)
	}
}

func (u *ArmyUnit) setConfusionAction(action ConfusionAction) {
	u.ConfusionAction = action
	if action == ConfusionActionDoNothing {
		u.MovesLeft = fraction.Zero()
	}
}

// Keep the usual order and append temporarily controlled enemies. In the
// common case there is no allocation. Callers must not mutate the slice.
func (m *CombatModel) controlledUnits(army *Army) []*ArmyUnit {
	team := m.GetTeamForArmy(army)
	other := m.GetOppositeArmyForTeam(team)
	list := slices.Clip(army.units)
	missing := func(u *ArmyUnit) bool { return u.controller() != team }
	if slices.ContainsFunc(list, missing) {
		list = slices.DeleteFunc(slices.Clone(list), missing)
	}
	if other != nil {
		for _, u := range other.units {
			if u.controller() == team {
				list = append(list, u)
			}
		}
	}
	return list
}

// Send the same path (or instant move) for a click and a confused unit.
func (m *CombatModel) orderMove(actions CombatActionsInterface, u *ArmyUnit, x, y int, unrestricted bool) {
	if u.CanTeleport() {
		m.RemoteTeleport(u, x, y)
		actions.Teleport(u, x, y, u.HasAbility(data.AbilityMerging))
		return
	}
	if path, ok := m.FindPath(u, x, y, unrestricted); ok && len(path) > 1 {
		m.RemoteMove(u, path[1:])
		actions.MoveUnit(u, path[1:])
	}
}

// Combat.c:6776 samples up to 600 pairs on the unrotated 21x22 grid,
// picking one reachable empty square. Unspent steps are forfeited.
func (m *CombatModel) moveConfused(actions CombatActionsInterface, roll func(int) int) {
	u := m.SelectedUnit
	if u == nil || m.IsRemoteUnit(u) {
		return
	}
	if u.MovesLeft.GreaterThan(fraction.Zero()) && len(m.Tiles) > 0 && m.MaxWidth() > 0 {
		// Even roads cost one half point per square.
		reach := int(2 * u.MovesLeft.ToFloat())
		teleport := u.CanTeleport()
		for range 600 {
			var x, y int
			if m.Zone.Site != nil {
				p := boardPoint(roll(21), roll(22))
				x, y = p.X, p.Y
			} else {
				x, y = roll(m.MaxWidth()), roll(m.MaxHeight())
			}
			if !teleport && max(abs(x-u.X), abs(y-u.Y)) > reach {
				continue
			}
			if m.TileIsEmpty(x, y) && m.CanMoveTo(u, x, y, false) {
				m.orderMove(actions, u, x, y, false)
				break
			}
		}
	}
	// Wall of Fire can kill a unit mid-path and advance selection.
	if m.SelectedUnit == u && u.GetHealth() > 0 {
		u.MovesLeft = fraction.Zero()
		m.RemoteDoneTurn(u)
		m.DoneTurn()
	}
}
