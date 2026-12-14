package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"testing"
)

func TestBattleDisappearanceAndRecall(t *testing.T) {
	for _, spell := range []string{"Disintegrate", "Cracks Call", "Word of Recall"} {
		m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSwordsmen)
		m.Tiles = make([][]Tile, 1)
		m.Tiles[0] = make([]Tile, 1)
		u := m.DefendingArmy.units[0]
		m.CracksCallChance = 100
		switch spell {
		case "Disintegrate":
			m.CreateDisintegrateProjectileEffect(20)(u)
		case "Cracks Call":
			m.CreateCracksCallProjectileEffect()(u)
		default:
			m.CreateWordOfRecallProjectileEffect()(u)
		}
		m.FinishCombat(CombatStateAttackerWin)
		recalled := spell == "Word of Recall"
		if (u.GetHealth() > 0) != recalled || m.Erased[u.Unit] == recalled || (m.DefeatedDefenders == 0) != recalled || len(m.DefendingArmy.KilledUnits) != 0 || (len(m.DefendingArmy.RecalledUnits) > 0) != recalled {
			t.Errorf("%s: %d hp, %d defeated, erased %t", spell, u.GetHealth(), m.DefeatedDefenders, m.Erased[u.Unit])
		}
	}
}
func TestAftermathReanimation(t *testing.T) {
	for _, kind := range []DamageType{DamageNormal, DamageUndead, DamageIrreversable} {
		m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSwordsmen)
		m.AttackingArmy.Player.(*player.Player).AddEnchantment(data.EnchantmentZombieMastery)
		u, v := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
		u.Enchantments = []data.UnitEnchantment{data.UnitEnchantmentRegeneration}
		for _, a := range []*ArmyUnit{u, v} {
			a.TakeDamage(a.GetHealth(), kind)
			m.GetArmy(a).KillUnit(a)
		}
		m.FinishCombat(CombatStateAttackerWin)
		if m.DefeatedDefenders != 1 || (kind == DamageNormal) != (u.GetHealth() == u.GetMaxHealth()) || (kind == DamageNormal) != (m.Zombies == 1) || (kind == DamageUndead) != (len(m.UndeadUnits) == 1 && v.IsUndead() && v.GetHealth() == v.GetMaxHealth()) {
			t.Errorf("%v: allied %d, enemy %d, zombies %d, raised %d", kind, u.GetHealth(), v.GetHealth(), m.Zombies, len(m.UndeadUnits))
		}
	}
}
func TestAftermathCapacityAndSlotOrder(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSwordsmen)
	m.AttackingArmy.Reserved = 7
	first := m.DefendingArmy.units[0]
	second := m.DefendingArmy.AddUnit(units.MakeOverworldUnit(units.HighMenSpearmen, 1, 1, data.PlaneArcanus))
	second.Team, second.Model = TeamDefender, m
	for _, u := range []*ArmyUnit{second, first} {
		u.TakeDamage(u.GetHealth(), DamageUndead)
		m.DefendingArmy.KillUnit(u)
	}
	m.FinishCombat(CombatStateAttackerWin)
	if len(m.UndeadUnits) != 1 || m.UndeadUnits[0] != first || second.GetHealth() != 0 || m.DefeatedDefenders != 2 {
		t.Fatal("wrong priority for last berth")
	}
}
func TestRaiseDeadReplacesWounds(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSwordsmen)
	u := m.DefendingArmy.units[0]
	u.Unit.AddEnchantment(data.UnitEnchantmentLionHeart)
	u.TakeDamage(1, DamageIrreversable)
	u.TakeDamage(u.GetHealth(), DamageUndead)
	m.DefendingArmy.KillUnit(u)
	m.DefendingArmy.RaiseDeadUnit(u, 2, 3)
	if u.GetHealth() != u.Unit.GetCount()/2*u.Unit.GetFullHitPoints() || u.Unit.HasEnchantment(data.UnitEnchantmentLionHeart) || u.DeathReason() != DamageNormal || u.GetDamage() != u.NormalDamage {
		t.Error("raise left temporary wounds or abilities")
	}
	m.FinishCombat(CombatStateDefenderWin)
	if m.DefeatedDefenders != 0 {
		t.Error("charged for revived unit")
	}
}
func TestControlSpellsEndWithBattle(t *testing.T) {
	for _, outcome := range []CombatState{CombatStateDefenderWin, CombatStateAttackerWin} {
		m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSwordsmen)
		u := m.DefendingArmy.units[0]
		u.Curses = []data.UnitEnchantment{data.UnitCursePossession}
		m.SwitchTeams(u)
		m.FinishCombat(outcome)
		if (u.GetHealth() > 0) != (outcome == CombatStateDefenderWin) || (m.Erased[u.Unit]) != (outcome == CombatStateAttackerWin) || len(m.Captured) > 0 {
			t.Error("control lasted past the battle")
		}
	}
}
func TestLastSlotForZombieOrDrained(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSwordsmen)
	m.AttackingArmy.Player.(*player.Player).AddEnchantment(data.EnchantmentZombieMastery)
	m.AttackingArmy.Reserved = 8
	u, v := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	u.TakeDamage(u.GetHealth(), DamageNormal)
	v.TakeDamage(v.GetHealth(), DamageUndead)
	m.AttackingArmy.KillUnit(u)
	m.DefendingArmy.KillUnit(v)
	m.FinishCombat(CombatStateAttackerWin)
	if m.Zombies != 1 || len(m.UndeadUnits) != 0 {
		t.Error("skipped first slot to raise a drained unit")
	}
}
