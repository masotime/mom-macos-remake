package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func contribution(trace units.StatTrace, name string) int {
	for _, v := range trace {
		if v.Source == name {
			return v.Amount
		}
	}
	return 0
}

func checkCardTotals(t *testing.T, u *ArmyUnit) {
	t.Helper()
	base := [...]int{u.GetBaseMeleeAttackPower(), u.GetBaseRangedAttackPower(), u.GetBaseDefense(), u.GetBaseResistance(), u.GetBaseHitPoints()}
	actual := [...]int{u.GetMeleeAttackPower(), u.GetRangedAttackPower(), u.GetDefense(), u.GetResistance(), u.GetFullHitPoints()}
	for k, n := range base {
		var trace units.StatTrace
		got := u.StatValue(units.Stat(k), &trace)
		for _, c := range trace {
			n += c.Amount
		}
		if n != got || got != actual[k] {
			t.Errorf("stat %d base %d %+v sums to %d, traced %d, actual %d", k, base[k], trace, n, got, actual[k])
		}
	}
	for _, kind := range []artifact.Attack{artifact.Melee, artifact.Missile, artifact.MagicShot, artifact.OtherRanged, artifact.Thrown, artifact.Breath, artifact.Gaze} {
		var trace units.StatTrace
		got := u.Accuracy(kind, &trace)
		n := 30
		for _, c := range trace {
			n += c.Amount
		}
		if n != got || got != u.Accuracy(kind, nil) {
			t.Errorf("accuracy %d %+v sums to %d, got %d", kind, trace, n, got)
		}
	}
}

func TestLongbowMaterials(t *testing.T) {
	m := strategicFixture(true, units.Longbowmen, units.HighMenSpearmen)
	u, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	u.Unit.AddExperience(62)
	melee, ranged, defense := u.GetMeleeAttackPower(), u.GetRangedAttackPower(), u.GetDefense()
	for _, kind := range []artifact.Attack{artifact.Melee, artifact.Missile, artifact.OtherRanged, artifact.MagicShot, artifact.Thrown, artifact.Breath, artifact.Gaze} {
		u.Unit.SetWeaponBonus(data.WeaponNone)
		base := u.attackChance(d, kind, 2, false)
		for _, w := range []struct {
			bonus    data.WeaponBonus
			strength int
		}{{data.WeaponMagic, 0}, {data.WeaponMythril, 1}, {data.WeaponAdamantium, 2}} {
			u.Unit.SetWeaponBonus(w.bonus)
			if u.GetMeleeAttackPower() != melee+w.strength || u.GetRangedAttackPower() != ranged+w.strength || u.GetDefense() != defense+w.strength {
				t.Errorf("wrong strength for %s", w.bonus)
			}
			want := 0
			if kind == artifact.Melee || kind == artifact.Missile || kind == artifact.OtherRanged {
				want = 10
			}
			var trace units.StatTrace
			u.Accuracy(kind, &trace)
			if u.attackChance(d, kind, 2, false) != base+want || contribution(trace, units.WeaponName(w.bonus)) != want {
				t.Errorf("attack %d with %s: %+v", kind, w.bonus, trace)
			}
			checkCardTotals(t, u)
		}
	}
	u.AddEnchantment(data.UnitEnchantmentFlameBlade)
	u.AddEnchantment(data.UnitEnchantmentLionHeart)
	u.AddCurse(data.UnitCurseWarpCreatureMelee)
	u.AddCurse(data.UnitCurseWarpCreatureDefense)
	u.AddCurse(data.UnitCurseWarpCreatureResistance)
	m.AttackingArmy.AddEnchantment(data.CombatEnchantmentHighPrayer)
	checkCardTotals(t, u)
	u.AddCurse(data.UnitCurseShatter)
	u.AddEnchantment(data.UnitEnchantmentBerserk)
	checkCardTotals(t, u)
}

func TestArtifactContributions(t *testing.T) {
	m := strategicFixture(true, units.HighMenBowmen, units.HighMenSpearmen)
	h := hero.MakeHeroSimple(hero.HeroMarcus)
	h.Equipment[0] = &artifact.Artifact{Name: "Ember Bow", Type: artifact.ArtifactTypeBow, Powers: []artifact.Power{
		{Type: artifact.PowerTypeAttack, Amount: 3}, {Type: artifact.PowerTypeDefense, Amount: 2}, {Type: artifact.PowerTypeToHit, Amount: 1},
	}}
	u := m.AttackingArmy.AddUnit(h)
	u.Model, u.Team = m, TeamAttacker
	for k, expected := range []int{0, 3, 2, 0, 0} {
		var trace units.StatTrace
		u.StatValue(units.Stat(k), &trace)
		if got := contribution(trace, "Ember Bow"); got != expected {
			t.Errorf("stat %d bow %d, want %d in %+v", k, got, expected, trace)
		}
	}
	for kind, want := range map[artifact.Attack]int{artifact.Melee: 0, artifact.Missile: 10, artifact.MagicShot: 0} {
		var trace units.StatTrace
		u.Accuracy(kind, &trace)
		if contribution(trace, "Ember Bow") != want {
			t.Errorf("bow accuracy for %d: %+v", kind, trace)
		}
	}
	checkCardTotals(t, u)
}
