package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"slices"
	"strings"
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

func TestDeadRecallTargetStaysWithCasualties(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSwordsmen)
	u := m.DefendingArmy.units[0]
	m.DefendingArmy.RecalledUnits = append(m.DefendingArmy.RecalledUnits, u)
	u.TakeDamage(u.GetHealth(), DamageNormal)
	m.DefendingArmy.KillUnit(u)
	m.FinishCombat(CombatStateAttackerWin)
	if len(m.DefendingArmy.RecalledUnits) != 0 || m.DefeatedDefenders != 1 {
		t.Fatal("dead unit will be relocated before casualty removal")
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
		if m.DefeatedDefenders != 1 || (kind == DamageNormal) != (u.GetHealth() == u.GetMaxHealth()) || (kind == DamageNormal) != (len(m.ZombieSources) == 1 && m.ZombieSources[0] == v.Unit) || (kind == DamageUndead) != (len(m.UndeadUnits) == 1 && v.IsUndead() && v.GetHealth() == v.GetMaxHealth()) {
			t.Errorf("%v: allied %d, enemy %d, zombies %d, raised %d", kind, u.GetHealth(), v.GetHealth(), len(m.ZombieSources), len(m.UndeadUnits))
		}
	}
}
func TestAftermathCapacityAndSlotOrder(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSwordsmen)
	for range 7 {
		m.AttackingArmy.AddNoncombatant(units.MakeOverworldUnit(units.Trireme, 1, 1, data.PlaneArcanus))
	}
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
	for range 8 {
		m.AttackingArmy.AddNoncombatant(units.MakeOverworldUnit(units.Trireme, 1, 1, data.PlaneArcanus))
	}
	u, v := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	u.TakeDamage(u.GetHealth(), DamageNormal)
	v.TakeDamage(v.GetHealth(), DamageUndead)
	m.AttackingArmy.KillUnit(u)
	m.DefendingArmy.KillUnit(v)
	m.FinishCombat(CombatStateAttackerWin)
	if len(m.ZombieSources) != 1 || len(m.UndeadUnits) != 0 {
		t.Error("skipped first slot to raise a drained unit")
	}
}

func TestRecallReservesSpaceForReturningUnit(t *testing.T) {
	for _, regen := range []bool{false, true} {
		m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSwordsmen)
		army := m.AttackingArmy
		for range 8 {
			army.AddUnit(units.MakeOverworldUnit(units.HighMenSpearmen, 1, 1, data.PlaneArcanus)).Model = m
		}
		u, v := army.units[0], m.DefendingArmy.units[0]
		u.TakeDamage(1, DamageNormal)
		if regen {
			u.Enchantments = []data.UnitEnchantment{data.UnitEnchantmentRegeneration}
		}
		m.Tiles = [][]Tile{{{}}}
		m.CreateWordOfRecallProjectileEffect()(u)
		v.TakeDamage(v.GetHealth(), DamageUndead)
		m.DefendingArmy.KillUnit(v)
		m.FinishCombat(CombatStateAttackerWin)
		if len(m.UndeadUnits) != 0 || m.DefeatedAttackers != 0 || m.DefeatedDefenders != 1 {
			t.Errorf("recall freed a slot in a full army, raised %d, losses %d/%d", len(m.UndeadUnits), m.DefeatedAttackers, m.DefeatedDefenders)
		}
		if recipients := army.ExperienceRecipients(); len(recipients) != data.MaxUnitsInStack || !slices.Contains(recipients, u.Unit) {
			t.Errorf("winning recalled unit absent from %d experience recipients", len(recipients))
		}
		if (len(army.RecalledUnits) == 0) != regen || (u.GetDamage() == 0) != regen {
			t.Errorf("regeneration %v, recalled %d, damage %d", regen, len(army.RecalledUnits), u.GetDamage())
		}
	}
}

func TestNoncombatantsAtSettlement(t *testing.T) {
	for _, state := range []CombatState{CombatStateDefenderFlee, CombatStateAttackerWin, CombatStateStalemate} {
		m := strategicFixture(true, units.GreatDrake, units.Trireme)
		army := m.DefendingArmy
		passenger := units.MakeOverworldUnit(units.OrcSpearmen, 1, 1, data.PlaneArcanus)
		army.AddNoncombatant(passenger)
		if len(army.GetUnits()) != 1 || !strings.Contains(m.retreatPrompt(army), "Spearmen") {
			t.Fatal("passenger deployed or missing from retreat warning")
		}
		m.FinishCombat(state)
		if state == CombatStateStalemate {
			if passenger.GetHealth() == 0 || !slices.Equal(army.ExperienceRecipients(), []units.StackUnit{army.units[0].Unit, passenger}) || m.DefeatedDefenders != 0 {
				t.Error("surviving ship and passenger should remain eligible after a draw")
			}
		} else if passenger.GetHealth() > 0 || m.DefeatedDefenders != 1 || (m.DiedWhileFleeing == 1) != (state == CombatStateDefenderFlee) {
			t.Errorf("state %v, passenger health %d, casualties %d, fleeing %d", state, passenger.GetHealth(), m.DefeatedDefenders, m.DiedWhileFleeing)
		}
	}
}

func TestStalemateSettlesConfusionAndRegeneration(t *testing.T) {
	m := strategicFixture(true, units.OrcSpearmen, units.HighMenSwordsmen)
	a, b := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	for _, u := range []*ArmyUnit{a, b} {
		u.Curses = []data.UnitEnchantment{data.UnitCurseConfusion}
	}
	troll := m.AttackingArmy.AddUnit(units.MakeOverworldUnit(units.TrollSpearmen, 1, 1, data.PlaneArcanus))
	troll.Model = m
	troll.TakeDamage(1, DamageNormal)
	m.FinishCombat(CombatStateStalemate)
	if a.GetHealth() != 0 || b.GetHealth() == 0 || troll.GetDamage() != 0 || m.DefeatedAttackers != 1 || m.DefeatedDefenders != 0 {
		t.Fatalf("confused units %d/%d HP, troll damage %d", a.GetHealth(), b.GetHealth(), troll.GetDamage())
	}
}

func TestActiveSummonAtSettlement(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSwordsmen)
	a := m.AttackingArmy
	live, dead := a.units[0], a.AddUnit(units.MakeOverworldUnit(units.HighMenSpearmen, 1, 1, data.PlaneArcanus))
	dead.Model, dead.Team = m, TeamAttacker
	live.Summoned, dead.Summoned = true, true
	dead.TakeDamage(dead.GetHealth(), DamageNormal)
	a.KillUnit(dead)
	m.FinishCombat(CombatStateAttackerWin)
	if m.SurvivingSummons != 1 || live.GetHealth() != 0 || dead.GetHealth() != 0 {
		t.Fatal("summons must count only the living for settlement and leave no overland survivors")
	}
}

func TestAnimateDeadBattleCredit(t *testing.T) {
	for _, castOnEnemy := range []bool{true, false} {
		for _, diesAgain := range []bool{false, true} {
			m := strategicFixture(true, units.HighMenSpearmen, units.GreatDrake)
			body := m.DefendingArmy.units[0]
			caster := m.AttackingArmy
			if !castOnEnemy {
				caster = m.DefendingArmy
			}
			body.TakeDamage(body.GetHealth(), DamageNormal)
			m.DefendingArmy.KillUnit(body)
			m.doAnimateDeadUnit(caster, body, 1, 1)
			if diesAgain {
				body.TakeDamage(body.GetHealth(), DamageNormal)
				caster.KillUnit(body)
			}
			m.FinishCombat(CombatStateAttackerWin)
			if m.DefendingArmy.Uncredited[body.Unit] != castOnEnemy {
				t.Errorf("enemy %t, killed again %t, charged the wrong side", castOnEnemy, diesAgain)
			}
			if (len(m.Captured) == 1) != (castOnEnemy && !diesAgain) {
				t.Error("wrong number of surviving transfers", len(m.Captured))
			}
		}
	}
}

func TestAnimatedEnemyLeavesBattle(t *testing.T) {
	battle := func() (*CombatModel, *ArmyUnit) {
		m := strategicFixture(true, units.HighMenSpearmen, units.GreatDrake)
		u := m.DefendingArmy.units[0]
		u.TakeDamage(u.GetHealth(), DamageNormal)
		m.DefendingArmy.KillUnit(u)
		m.doAnimateDeadUnit(m.AttackingArmy, u, 1, 1)
		return m, u
	}

	m, u := battle()
	m.FinishCombat(CombatStateAttackerFlee)
	if !slices.Equal(m.AttackingArmy.EscapedUndead, []units.StackUnit{u.Unit}) || len(m.Captured) != 0 {
		t.Fatal("surviving recruit did not leave with the retreating animator")
	}

	m, u = battle()
	for range data.MaxUnitsInStack - 1 {
		m.AttackingArmy.AddNoncombatant(units.MakeOverworldUnit(units.Trireme, 1, 1, data.PlaneArcanus))
	}
	m.RecallUnit(u)
	m.FinishCombat(CombatStateAttackerWin)
	if u.GetHealth() > 0 || len(m.AttackingArmy.RecalledUnits) != 0 || len(m.Captured) != 0 {
		t.Fatal("a recruit lost to the stack limit was still scheduled for transfer")
	}
}

func TestAnimatedRegenerationFollowsCaster(t *testing.T) {
	for _, result := range []CombatState{CombatStateAttackerWin, CombatStateDefenderWin} {
		m := strategicFixture(true, units.HighMenSpearmen, units.TrollSpearmen)
		body := m.DefendingArmy.units[0]
		body.TakeDamage(body.GetHealth(), DamageNormal)
		m.DefendingArmy.KillUnit(body)
		m.doAnimateDeadUnit(m.AttackingArmy, body, 1, 1)
		body.TakeDamage(body.GetHealth(), DamageNormal)
		m.AttackingArmy.KillUnit(body)
		m.FinishCombat(result)
		if result == CombatStateAttackerWin {
			if body.GetHealth() != body.GetMaxHealth() || !slices.Equal(m.Captured, []*ArmyUnit{body}) {
				t.Error("regenerating enemy did not return to the winning animator")
			}
		} else if body.GetHealth() > 0 || !slices.Equal(m.AttackingArmy.RaisedLosses, []units.StackUnit{body.Unit}) || len(m.DefendingArmy.RaisedLosses) != 0 {
			t.Error("lost reanimated enemy missing from caster's casualties")
		}
	}
}

func TestSummonReservesRoomUntilRaisingIsOver(t *testing.T) {
	for _, damage := range []DamageType{DamageNormal, DamageUndead} {
		for _, tc := range []struct{ fallen, regeneration bool }{{}, {true, false}, {true, true}} {
			m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSwordsmen)
			a := m.DefendingArmy
			a.Player.(*player.Player).AddEnchantment(data.EnchantmentZombieMastery)
			for range 7 {
				a.AddNoncombatant(units.MakeOverworldUnit(units.Trireme, 1, 1, data.PlaneArcanus))
			}
			temporary := a.AddUnit(units.MakeOverworldUnit(units.FireElemental, 1, 1, data.PlaneArcanus))
			temporary.Team, temporary.Model, temporary.Summoned = TeamDefender, m, true
			if tc.regeneration {
				temporary.Enchantments = []data.UnitEnchantment{data.UnitEnchantmentRegeneration}
			}
			if tc.fallen {
				temporary.TakeDamage(temporary.GetHealth(), DamageNormal)
				a.KillUnit(temporary)
			}
			body := m.AttackingArmy.units[0]
			body.TakeDamage(body.GetHealth(), damage)
			m.AttackingArmy.KillUnit(body)
			m.FinishCombat(CombatStateDefenderWin)
			room := tc.fallen && !tc.regeneration
			if (len(m.ZombieSources) == 1) != (room && damage == DamageNormal) ||
				(len(m.UndeadUnits) == 1) != (room && damage == DamageUndead) ||
				temporary.GetHealth() != 0 || m.DefeatedAttackers != 1 {
				t.Errorf("damage %v, summon %+v, zombies %d, drained %d", damage, tc, len(m.ZombieSources), len(m.UndeadUnits))
			}
		}
	}
}

func TestLastCasualtyReaction(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  units.Unit
		want int
	}{
		{"soldier", units.HighMenSwordsmen, 11},
		{"engineer", units.HighMenEngineer, 17},
		{"settler", units.HighMenSettlers, 17},
		{"hero", units.HighMenSpearmen, 20},
		{"survivor", units.HighMenSpearmen, 0},
		{"summon", units.HighMenSpearmen, 0},
		{"raised", units.HighMenSpearmen, 0},
		{"zombie", units.HighMenSpearmen, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSwordsmen)
			a := m.DefendingArmy
			first := a.units[0]
			first.TakeDamage(first.GetHealth(), DamageNormal)
			a.KillUnit(first)
			var last units.StackUnit = units.MakeOverworldUnit(tc.raw, 1, 1, data.PlaneArcanus)
			if tc.name == "hero" {
				last = hero.MakeHeroSimple(hero.HeroBrax)
			}
			u := a.AddUnit(last)
			u.Team, u.Model = TeamDefender, m
			if tc.name == "summon" {
				u.Summoned = true
			}
			if tc.name == "zombie" {
				m.AttackingArmy.Player.(*player.Player).AddEnchantment(data.EnchantmentZombieMastery)
			}
			if tc.name != "survivor" {
				kind := DamageNormal
				if tc.name == "raised" {
					kind = DamageUndead
				}
				u.TakeDamage(u.GetHealth(), kind)
				a.KillUnit(u)
			}
			m.FinishCombat(CombatStateAttackerWin)
			if got := m.TacticalRelationLoss(func(d int) int { return d / 2 }); got != tc.want {
				t.Errorf("loss %d, want %d", got, tc.want)
			}
		})
	}
}
