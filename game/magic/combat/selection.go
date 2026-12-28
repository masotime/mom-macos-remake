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

	army := m.controlledUnits(m.GetArmyForTeam(m.Turn))
	if !slices.Contains(army, u) {
		return true
	}
	if m.Remote == nil {
		// A direct selection doesn't give Wait orders to intervening units.
		u.Paths = nil
		m.SelectedUnit = u
		return false
	}
	// The network protocol advances peers with individual Next events.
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

// A wizard's dispel can free the selected unit without changing its
// pointer. Give the acting side another selection without spending the
// freed unit's turn. The other peer follows the Next event.
func (m *CombatModel) advanceIfControlChanged() bool {
	u := m.SelectedUnit
	if u == nil || u.controller() == m.Turn {
		return false
	}
	if m.IsLocalTeam(m.Turn) {
		m.RemoteNextUnit(u)
		m.NextUnit()
	}
	return true
}

func (m *CombatModel) waitUnit() {
	if m.SelectedUnit == nil {
		return
	}
	if m.Remote == nil {
		m.SelectedUnit.waiting = true
	} else {
		m.RemoteNextUnit(m.SelectedUnit)
	}
	m.NextUnit()
}

// The human handoff takes the closest ready unit, breaking ties by slot.
// Once everyone left has waited, pick the closest and release all waits.
func (m *CombatModel) nearestReady(group []*ArmyUnit, previous *ArmyUnit) *ArmyUnit {
	var best *ArmyUnit
	bestDistance := 0
	for _, u := range group {
		if u.LastTurn >= m.CurrentTurn {
			continue
		}
		if !u.hasAction() {
			u.LastTurn = m.CurrentTurn
			continue
		}
		distance := 0
		if previous != nil {
			distance = max(abs(previous.X-u.X), abs(previous.Y-u.Y))
		}
		if best == nil || (best.waiting && !u.waiting) || (best.waiting == u.waiting && distance < bestDistance) {
			best, bestDistance = u, distance
		}
	}
	if best != nil {
		if best.waiting {
			for _, u := range group {
				u.waiting = false
			}
		}
		best.Paths = nil
	}
	return best
}
