package combat

import (
	"slices"

	"github.com/kazzmir/master-of-magic/lib/fraction"
)

// Shift uses the same detection rules as the field. Filter before sizing
// either column so hidden troops don't leave gaps or shrink the rows.
func (combat *CombatScreen) overviewUnits(army *Army) []*ArmyUnit {
	visible := combat.makeIsUnitVisibleFunc()
	rows := make([]*ArmyUnit, 0, len(army.units))
	for _, unit := range army.units {
		if visible(unit) {
			rows = append(rows, unit)
		}
	}
	return rows
}

// This is also the skip condition for Wait. A positive movement balance
// alone doesn't grant orders after Done, sleep, a Web or a lost turn.
func (u *ArmyUnit) hasAction() bool {
	return u.MovesLeft.GreaterThan(fraction.Zero()) && !u.IsAsleep() && !u.IsWebbed() && u.ConfusionAction != ConfusionActionDoNothing
}

func (u *ArmyUnit) orderHint() string {
	m := u.Model
	if m == nil || m.CurrentTurn == 0 || m.Turn != u.controller() || m.IsAIControlled(u) {
		return ""
	}
	switch {
	case u.IsAsleep(), u.IsWebbed(), u.ConfusionAction == ConfusionActionDoNothing:
		return "Unable to act"
	case u.LastTurn >= m.CurrentTurn || !u.hasAction():
		return "Done this turn"
	case u.ConfusionAction == ConfusionActionMoveRandomly:
		return "Moves randomly"
	}
	return ""
}

// A first right click gives orders to a ready ally. Repeating the click,
// inspecting a spent ally or inspecting a visible enemy opens the card.
// Never expose a hidden enemy through the tile lookup.
func (s *CombatScreen) inspectOnRightClick(u *ArmyUnit) bool {
	if u == nil || !s.IsUnitVisible(u) {
		return false
	}
	m := s.Model
	active := m.SelectedUnit
	if u == active || active == nil || s.ButtonsDisabled || s.DoSelectTile || s.DoSelectUnit ||
		m.FinishState != CombatStateRunning || active.Moving || active.ConfusionAction == ConfusionActionMoveRandomly ||
		active.controller() != m.Turn || u.controller() != m.Turn || m.IsAIControlled(active) ||
		u.ConfusionAction == ConfusionActionMoveRandomly || u.LastTurn >= m.CurrentTurn || !u.hasAction() {
		return true
	}

	// Use the same round-robin cursor, path invalidation and network
	// events as Wait. Check membership and readiness BEFORE advancing so
	// clicking a spent or removed company can't end the side's turn.
	army := m.controlledUnits(m.GetArmyForTeam(m.Turn))
	if !slices.Contains(army, u) {
		return true
	}
	for range army {
		if m.RemoteNextUnit(m.SelectedUnit) != nil {
			return false
		}
		m.NextUnit()
		if m.SelectedUnit == u {
			return false
		}
	}
	return true
}
