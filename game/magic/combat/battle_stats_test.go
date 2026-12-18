package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"slices"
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

func TestTorinFightsAsLife(t *testing.T) {
	fresh := hero.MakeHeroSimple(hero.HeroTorin)
	// The save contains a roster ID. Loading an existing campaign
	// must pick up the corrected affinity without changing the save.
	stored := hero.SerializeHero(fresh)
	restored := hero.ReconstructHero(&stored, spellbook.Spells{}, &units.NoEnchantments{}, &units.NoExperienceInfo{})
	t.Run("fresh against enemy spell", func(t *testing.T) { checkTorinLight(t, fresh, false) })
	t.Run("restored with own spell", func(t *testing.T) { checkTorinLight(t, restored, true) })
}

func checkTorinLight(t *testing.T, torin *hero.Hero, friendly bool) {
	t.Helper()
	m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSpearmen)
	u := m.AttackingArmy.AddUnit(torin)
	u.Model, u.Team = m, TeamAttacker
	caster := m.DefendingArmy
	if friendly {
		caster = m.AttackingArmy
	}
	if !u.Unit.IsHero() || u.GetRealm() != data.LifeMagic {
		t.Fatal("Torin needs both hero equipment and Life affinity")
	}
	start := [3]int{u.GetMeleeAttackPower(), u.GetDefense(), u.GetResistance()}
	for _, test := range []struct {
		spell data.CombatEnchantment
		delta int
	}{{data.CombatEnchantmentTrueLight, 1}, {data.CombatEnchantmentDarkness, -1}} {
		caster.AddEnchantment(test.spell)
		for i, k := range []units.Stat{units.Melee, units.Armor, units.Resist} {
			var changes units.StatTrace
			got := u.StatValue(k, &changes)
			if got != start[i]+test.delta || got != u.StatValue(k, nil) ||
				!slices.Contains(changes, units.Change{Source: test.spell.Name(), Amount: test.delta}) {
				t.Fatalf("%v stat %v was %d, now %d (%v)", test.spell, k, start[i], got, changes)
			}
		}
		if u.GetRangedAttackPower() != 0 {
			t.Fatal("a realm modifier granted a ranged attack")
		}
		caster.RemoveEnchantment(test.spell)
	}
}
