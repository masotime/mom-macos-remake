package combat

import (
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

const battleSlotLimit = 36
const unitRecordLimit = 1000

func (m *CombatModel) battleSlots() []*ArmyUnit {
	if m.deployment != nil {
		return m.deployment
	}
	return slices.Concat(m.AttackingArmy.deployed, m.DefendingArmy.deployed)
}

// At 36 slots the human may reuse the first fallen combat summon. A
// permanent unit's entry stays reserved even when revival is impossible.
func (m *CombatModel) freeBattleSlot() int {
	used := len(m.AttackingArmy.deployed) + len(m.DefendingArmy.deployed)
	if used < battleSlotLimit {
		return used
	}
	for i, u := range m.battleSlots() {
		if u.Summoned && !slices.Contains(m.AttackingArmy.units, u) && !slices.Contains(m.DefendingArmy.units, u) {
			return i
		}
	}
	return -1
}

func (m *CombatModel) canAddSummon(a *Army) bool {
	if m.UnitRecords >= unitRecordLimit {
		return false
	}
	if a.IsAI() {
		return len(m.AttackingArmy.deployed)+len(m.DefendingArmy.deployed) < battleSlotLimit
	}
	return m.freeBattleSlot() >= 0
}

func (m *CombatModel) summonRoom(a *Army, revive bool) bool {
	return len(m.controlledUnits(a)) < data.MaxUnitsInStack && (revive || m.canAddSummon(a))
}

func (m *CombatModel) recordSummon(army *Army, u *ArmyUnit, slot int) {
	slots := m.battleSlots()
	if slot == len(slots) {
		m.deployment = append(slots, u)
	} else {
		old := slots[slot]
		for _, a := range []*Army{m.AttackingArmy, m.DefendingArmy} {
			if i := slices.Index(a.deployed, old); i >= 0 {
				a.deployed = slices.Delete(a.deployed, i, i+1)
				break
			}
		}
		slots[slot] = u
		m.deployment = slots
	}
	army.deployed = append(army.deployed, u)
	m.UnitRecords++
}

// Automatic summons and revivals share a 3x3 area on their side of center.
// DOS keeps rolling a pair until it finds an opening. Detect a blocked
// area first so there is no endless loop and the charge can be kept.
func (m *CombatModel) summonSquare(side Team, roll func(int) int) (image.Point, bool) {
	square := func(col, row int) image.Point {
		x := 8 + col
		if side == TeamAttacker {
			x = 13 - col
		}
		return boardPoint(x, 9+row)
	}
	var open []image.Point
	for col := range 3 {
		for row := range 3 {
			p := square(col, row)
			if m.canOccupy(p.X, p.Y) {
				open = append(open, p)
			}
		}
	}
	if len(open) == 0 {
		return image.Point{}, false
	}
	// Planning is deterministic. An actual cast still rolls both dice
	// when all but one of the nine squares are occupied.
	if roll == nil {
		return open[0], true
	}
	// Rejection preserves the two separate, slightly biased d3 rolls.
	for range 600 {
		p := square(roll(3), roll(3))
		if m.canOccupy(p.X, p.Y) {
			return p, true
		}
	}
	return open[0], true
}

func (m *CombatModel) summonDemon(system SpellSystem, a *Army, cast func(bool)) {
	// In 1.31 the human ability bypasses the wizard's nine-unit
	// limit. The AI checks both limits before it chooses the ability.
	if !m.canAddSummon(a) || a.IsAI() && len(m.controlledUnits(a)) >= data.MaxUnitsInStack {
		if !a.IsAI() {
			m.Events <- &CombatEventMessage{Message: "There is no room for another unit."}
		}
		return
	}
	p, ok := m.summonSquare(m.GetTeamForArmy(a), dice.IntN)
	if !ok {
		if !a.IsAI() {
			m.Events <- &CombatEventMessage{Message: "The Demon needs a free square near the center of the battlefield."}
		}
		return
	}
	m.AddProjectile(system.CreateSummoningCircle(p.X, p.Y).asSpell("Summon Demons"))
	m.RemoteSummoningCircle(p.X, p.Y)
	m.summonUnit(a, p.X, p.Y, units.Demon, units.FacingDown, true)
	m.RemoteSummonUnit(a, p.X, p.Y, units.Demon)
	cast(true)
}
