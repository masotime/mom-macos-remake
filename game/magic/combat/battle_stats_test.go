package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"testing"
)

func TestSharedBattleAbilities(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSpearmen)
	u := m.AttackingArmy.units[0]
	base := u.GetResistance()
	h := hero.MakeHeroSimple(hero.HeroRoland)
	h.AddExperience(60)
	p := m.AttackingArmy.AddUnit(h)
	p.Model, p.Team = m, TeamAttacker
	if h.GetAbilityResistance() != 3 {
		t.Fatal("fixture", h.GetAbilityResistance())
	}
	for _, kind := range []units.Unit{units.GuardianSpirit, units.Unicorn, units.ArchAngel, units.ArchAngel} {
		a := m.AttackingArmy.AddUnit(units.MakeOverworldUnit(kind, 1, 1, data.PlaneArcanus))
		a.Model, a.Team = m, TeamAttacker
	}
	m.refreshBonuses()
	if u.GetResistance() != base+5 || p.GetResistance() != h.GetResistance()+2 {
		t.Fatalf("best aura plus holy, got %d/%d", u.GetResistance()-base, p.GetResistance()-h.GetResistance())
	}
	m.AttackingArmy.RemoveUnit(p)
	if u.GetResistance() != base+5 {
		t.Fatal("aura dropped mid-turn")
	}
	m.refreshBonuses()
	if u.GetResistance() != base+4 {
		t.Fatal("stale bonus", u.GetResistance()-base)
	}
}

func TestBattleStats(t *testing.T) {
	m := strategicFixture(true, units.HighMenBowmen, units.HighMenSpearmen)
	a := m.AttackingArmy
	u := a.units[0]
	s := func() [4]int {
		return [4]int{u.GetMeleeAttackPower(), u.GetRangedAttackPower(), u.GetDefense(), u.GetResistance()}
	}
	b := s()
	expect := func(melee, ranged, armor, resist int) {
		t.Helper()
		want := [4]int{b[0] + melee, b[1] + ranged, b[2] + armor, b[3] + resist}
		if got := s(); got != want {
			t.Fatalf("got %v, want %v", got, want)
		}
	}
	a.AddEnchantment(data.CombatEnchantmentPrayer)
	expect(0, 0, 0, 1)
	a.AddEnchantment(data.CombatEnchantmentHighPrayer)
	expect(2, 0, 2, 3)
	u.Enchantments = []data.UnitEnchantment{data.UnitEnchantmentLionHeart, data.UnitEnchantmentFlameBlade}
	expect(7, 5, 2, 6)
	u.Unit.AddEnchantment(data.UnitEnchantmentLionHeart)
	expect(7, 5, 2, 6)
	m.DefendingArmy.AddEnchantment(data.CombatEnchantmentBlackPrayer)
	expect(6, 4, 1, 4)
	u.AddCurse(data.UnitCurseMindStorm)
	expect(-b[0], -1, -b[2], -1)
	u.AddCurse(data.UnitCurseWarpCreatureResistance)
	if u.GetResistance() != 0 {
		t.Fatal("warped resistance")
	}
}
func TestBattleRealmStats(t *testing.T) {
	m := strategicFixture(true, units.Skeleton, units.HighMenSpearmen)
	u := m.AttackingArmy.units[0]
	r := u.GetResistance()
	m.DefendingArmy.AddEnchantment(data.CombatEnchantmentTrueLight)
	m.DefendingArmy.AddEnchantment(data.CombatEnchantmentBlackPrayer)
	u.AddCurse(data.UnitCurseMindStorm)
	if u.GetResistance() != r-8 || u.GetResistance() >= 0 {
		t.Fatal("resistance should remain signed", r, u.GetResistance())
	}
	if u.GetRangedAttackPower() != 0 {
		t.Fatal("created a shot")
	}
}
