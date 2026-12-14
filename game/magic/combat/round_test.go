package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func TestRoundWebAndSelection(t *testing.T) {
	m := strategicFixture(true, units.Pegasai, units.Pegasai)
	u := m.AttackingArmy.units[0]
	for _, side := range []*Army{m.AttackingArmy, m.DefendingArmy} {
		m.ApplyCurse(side.units[0], data.UnitCurseWeb)
	}
	m.NextTurn()
	if u.IsFlying() || u.WebHealth != 7 {
		t.Fatal("Web should lose melee once", u.WebHealth)
	}
	for range 5 {
		m.ChooseNextUnit(TeamAttacker)
	}
	if u.WebHealth != 7 {
		t.Fatal("selection affected Web")
	}
	m.NextTurn()
	m.NextTurn()
	if u.IsWebbed() || u.IsFlying() || statusText(u) != "Grounded by Web" || !u.MovesLeft.Equals(fraction.Zero()) {
		t.Fatal("breakout", u.MovesLeft)
	}
	m.NextUnit()
	if m.CurrentTurn != 4 || m.SelectedUnit != m.DefendingArmy.units[0] {
		t.Fatal("next free round", m.CurrentTurn)
	}
	if u.MovesLeft.IsZero() || u.IsFlying() {
		t.Fatal("should be walking")
	}
	u.RemoveCurse(data.UnitCurseWeb)
	if !u.IsFlying() || statusText(u) != "" {
		t.Fatal("dispelling the residue should restore flight")
	}
	for _, side := range []*Army{m.AttackingArmy, m.DefendingArmy} {
		m.ApplyCurse(side.units[0], data.UnitCurseBlackSleep)
	}
	m.NextUnit()
	if m.CurrentTurn != MAX_TURNS+1 || m.SelectedUnit != nil {
		t.Fatal("both armies disabled", m.CurrentTurn)
	}
}

func TestMagicAmmunition(t *testing.T) {
	m := strategicFixture(true, units.Warlocks, units.Pegasai)
	for _, a := range []*Army{m.AttackingArmy, m.DefendingArmy} {
		a.AddEnchantment(data.CombatEnchantmentManaLeak)
		a.units[0].RangedAttacks = 3
	}
	m.NextTurn()
	if m.AttackingArmy.units[0].RangedAttacks != 2 || m.DefendingArmy.units[0].RangedAttacks != 3 {
		t.Fatal("magic projectiles only")
	}
}

func TestLightningCommitsBeforeAnimation(t *testing.T) {
	m := strategicFixture(true, units.Pegasai, units.GreatDrake)
	m.Events = make(chan CombatEvent, 5)
	target := m.DefendingArmy.units[0]
	start := target.GetHealth()
	m.callLightning(m.DefendingArmy, func(int) int { return 0 })
	if len(m.Events) != 3 {
		t.Fatal("bolts", len(m.Events))
	}
	for range 3 {
		e := (<-m.Events).(*CombatEventCreateLightningBolt)
		if e.Target != target {
			t.Fatal("wrong target")
		}
		start -= e.Damage
	}
	if target.GetHealth() != start {
		t.Fatal("model and animation disagree")
	}
	target.Enchantments = []data.UnitEnchantment{data.UnitEnchantmentWraithForm}
	m.callLightning(m.DefendingArmy, func(int) int { return 0 })
	if len(m.Events) != 0 {
		t.Fatal("invalid lightning target")
	}
}
