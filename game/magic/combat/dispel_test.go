package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/set"
)

func dispelFixture() (*CombatModel, *ArmyUnit, battleDispel) {
	p, q := makeTestCombatPlayer(false), makeTestCombatPlayer(true)
	p.Wizard.Banner = data.BannerBlue
	q.Wizard.Banner = data.BannerRed
	m := &CombatModel{AttackingArmy: &Army{Player: p}, DefendingArmy: &Army{Player: q}}
	u := m.DefendingArmy.AddUnit(units.MakeOverworldUnitFromUnit(units.Warlocks, 0, 0, data.PlaneArcanus, data.BannerRed, &units.NoExperienceInfo{}, &units.NoEnchantments{}))
	u.Model = m
	u.Team = TeamDefender
	d := battleDispel{power: 20, roll: func(int) int { return 100 }}
	for _, name := range []string{"Giant Strength", "Holy Armor", "Invulnerability", "Magic Vortex", "Warp Node", "Cloud of Shadow", "Wall of Fire", "Chaos Channels", "Spell Lock", "Wall of Darkness"} {
		d.spells.Spells = append(d.spells.Spells, spellbook.Spell{Name: name, CastCost: 20})
	}
	return m, u, d
}

func TestDispelBenefits(t *testing.T) {
	m, u, d := dispelFixture()
	u.Unit.AddEnchantment(data.UnitEnchantmentGiantStrength)
	u.Unit.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonWings)
	u.AddEnchantment(data.UnitEnchantmentInvulnerability)
	u.AddEnchantment(data.UnitEnchantmentHolyArmor)
	u.AddEnchantment(data.UnitEnchantmentSpellLock)
	m.dispelBenefits(u, m.DefendingArmy.Player, d)
	if !u.Unit.HasEnchantment(data.UnitEnchantmentGiantStrength) || u.HasEnchantment(data.UnitEnchantmentHolyArmor) || u.HasEnchantment(data.UnitEnchantmentSpellLock) {
		t.Fatal("100 out of 250 should strip combat spells only")
	}
	u.Unit.AddEnchantment(data.UnitEnchantmentSpellLock)
	u.AddEnchantment(data.UnitEnchantmentHolyArmor)
	d.roll = func(int) int { return 29 }
	m.dispelBenefits(u, m.DefendingArmy.Player, d)
	if !u.HasEnchantment(data.UnitEnchantmentSpellLock) {
		t.Fatal("Spell Lock must resist at 150")
	}
	d.roll = func(int) int { return 28 }
	m.dispelBenefits(u, m.DefendingArmy.Player, d)
	if u.HasEnchantment(data.UnitEnchantmentSpellLock) || !u.HasEnchantment(data.UnitEnchantmentHolyArmor) {
		t.Fatal("permanent lock must protect through its own dispel")
	}
	m.dispelBenefits(u, m.DefendingArmy.Player, d)
	if u.Unit.HasEnchantment(data.UnitEnchantmentGiantStrength) || u.HasEnchantment(data.UnitEnchantmentHolyArmor) || !u.HasEnchantment(data.UnitEnchantmentInvulnerability) || !u.HasEnchantment(data.UnitEnchantmentChaosChannelsDemonWings) {
		t.Fatal("permanent and temporary bits")
	}
}

func TestBattleDispelArea(t *testing.T) {
	m, u, d := dispelFixture()
	p := m.AttackingArmy.Player
	town := &city.City{Enchantments: set.NewSet(
		city.Enchantment{Owner: data.BannerRed, Enchantment: data.CityEnchantmentWallOfFire},
		city.Enchantment{Owner: data.BannerRed, Enchantment: data.CityEnchantmentCloudOfShadow},
		city.Enchantment{Owner: data.BannerBlue, Enchantment: data.CityEnchantmentWallOfDarkness})}
	n := &maplib.ExtraMagicNode{Warped: true, Kind: maplib.MagicNodeNature, MeldingWizard: p.(maplib.Wizard)}
	m.Zone = ZoneType{City: town, Node: n}.forBattle()
	m.Tiles = [][]Tile{{{InsideFire: true, InsideDarkness: true}}}
	m.MagicVortexes = []*MagicVortex{{Team: TeamAttacker, Id: 1}, {Team: TeamDefender, Id: 2, X: 3}, {Team: TeamAttacker, Id: 3, X: 3}}
	u.X, u.Y = 0, 0
	if !m.IsEnchantmentActive(data.CombatEnchantmentDarkness, TeamEither) || m.Zone.GetMagic() != data.NatureMagic {
		t.Fatal("battlefield effects missing")
	}
	m.disenchantArea(p, d)
	if !town.HasWallOfFire() || m.InsideWallOfFire(0, 0) || !m.InsideWallOfDarkness(0, 0) || m.IsEnchantmentActive(data.CombatEnchantmentDarkness, TeamEither) || n.Warped {
		t.Fatal("battlefield copy or permanent node effect")
	}
	if len(m.MagicVortexes) != 1 || m.MagicVortexes[0].Id != 3 {
		t.Fatal("vortex over a unit and enemy vortex should be removed")
	}
}

func TestCombatCurseDispel(t *testing.T) {
	m, u, d := dispelFixture()
	u.AddCurse(data.UnitCurseWeb)
	u.WebHealth = 12
	u.AddCurse(data.UnitCurseWeakness)
	u.AddCurse(data.UnitCurseConfusion)
	u.ConfusionAction = ConfusionActionEnemyControl
	m.DoDisenchantUnitCurses(d.spells, u, m.AttackingArmy.Player, 1)
	if u.WebHealth != 0 || len(u.Curses) != 1 || !u.HasCurse(data.UnitCurseConfusion) {
		t.Fatal("curse dispel exemptions")
	}
	u.ConfusionAction = ConfusionActionDoNothing
	m.clearCurses(u)
	if len(u.Curses) != 0 || u.ConfusionAction != ConfusionActionNone {
		t.Fatal("residual confusion")
	}
}

func TestDispelLeavesOnlyBattleFlags(t *testing.T) {
	m, _, d := dispelFixture()
	u := m.DefendingArmy.AddUnit(units.MakeOverworldUnit(units.HighMenSpearmen, 0, 0, data.PlaneArcanus))
	u.Model, u.Team = m, TeamDefender
	u.Unit.SetUndead()
	before := u.GetDefense()
	u.Unit.AddEnchantment(data.UnitEnchantmentBlackChannels)
	if u.GetDefense() <= before {
		t.Fatal("no initial Black Channels bonus")
	}
	for _, e := range []data.UnitEnchantment{
		data.UnitEnchantmentBlackChannels, data.UnitEnchantmentGuardianWind, data.UnitEnchantmentWraithForm,
		data.UnitEnchantmentEldritchWeapon, data.UnitEnchantmentMagicImmunity, data.UnitEnchantmentImmolation,
		data.UnitEnchantmentInvisibility,
	} {
		d.spells.Spells = append(d.spells.Spells, spellbook.Spell{Name: e.SpellName(), CastCost: 10})
		if e != data.UnitEnchantmentBlackChannels {
			u.AddEnchantment(e)
		}
	}
	d.roll = func(int) int { return 0 }
	m.dispelBenefits(u, m.DefendingArmy.Player, d)
	if len(u.GetEnchantments()) != 0 || u.GetDefense() != before || u.IsInvisible() {
		t.Fatalf("surviving effects %v, defense %d vs %d", u.GetEnchantments(), u.GetDefense(), before)
	}
	for _, a := range []data.AbilityType{data.AbilityColdImmunity, data.AbilityIllusionsImmunity, data.AbilityPoisonImmunity,
		data.AbilityMissileImmunity, data.AbilityMagicImmunity, data.AbilityNonCorporeal, data.AbilityWeaponImmunity, data.AbilityImmolation} {
		if !u.HasAbility(a) || !hasTrait(u.GetAbilities(), a) || u.Unit.HasAbility(a) {
			t.Errorf("battle-only flag %v, battle %v, overland %v", a, u.HasAbility(a), u.Unit.HasAbility(a))
		}
	}
	if !u.IsSwimmer() || !u.CanNegateWeaponImmunity() || !u.retained.eldritch || !u.Unit.HasAbility(data.AbilityDeathImmunity) {
		t.Fatal("lost a movement, weapon or undead property")
	}
	next := (&Army{}).AddUnit(u.Unit)
	next.Model, next.Team = m, TeamDefender
	if next.HasAbility(data.AbilityColdImmunity) || next.IsSwimmer() || next.CanNegateWeaponImmunity() {
		t.Fatal("dispelled flags survived into another battle")
	}
}

func TestRaiseDeadCarriesBattleFlags(t *testing.T) {
	_, u, _ := dispelFixture()
	u.Unit.AddEnchantment(data.UnitEnchantmentTrueSight)
	u.AddEnchantment(data.UnitEnchantmentWaterWalking)
	u.AddEnchantment(data.UnitEnchantmentRegeneration)
	u.RaiseFromDead()
	if len(u.GetEnchantments()) != 0 || !u.IsSwimmer() || !u.HasAbility(data.AbilityIllusionsImmunity) || u.HasAbility(data.AbilityRegeneration) {
		t.Fatal("wrong spell residue on revived unit")
	}
}

func TestTownLightAndEternalNight(t *testing.T) {
	m, _, _ := dispelFixture()
	ward := data.CityEnchantmentHeavenlyLight
	m.Zone.City = &city.City{Enchantments: set.NewSet(city.Enchantment{Owner: data.BannerRed, Enchantment: ward})}
	m.AddGlobalEnchantment(data.CombatEnchantmentDarkness)
	day, night := data.CombatEnchantmentTrueLight, data.CombatEnchantmentDarkness
	if m.IsEnchantmentActive(night, TeamEither) || !m.IsEnchantmentActive(day, TeamDefender) || m.IsEnchantmentActive(day, TeamAttacker) {
		t.Error("Heavenly Light must supply the defender's True Light and block Eternal Night")
	}
	if m.AddEnchantment(m.DefendingArmy.Player, day) || !m.AddEnchantment(m.AttackingArmy.Player, day) {
		t.Error("duplicate check ignored which side supplied True Light")
	}
	if !m.AddEnchantment(m.AttackingArmy.Player, night) || !m.IsEnchantmentActive(night, TeamEither) {
		t.Error("Heavenly Light blocked a separately cast Darkness")
	}
}

func TestDispelInheritedLight(t *testing.T) {
	m, _, d := dispelFixture()
	town := &city.City{Enchantments: set.NewSet(city.Enchantment{Owner: data.BannerRed, Enchantment: data.CityEnchantmentHeavenlyLight})}
	m.Zone = ZoneType{City: town}.forBattle()
	d.spells.Spells = append(d.spells.Spells,
		spellbook.Spell{Name: "True Light", CastCost: 20},
		spellbook.Spell{Name: "Heavenly Light", CastCost: 20})
	day := data.CombatEnchantmentTrueLight
	rolls := 0
	d.roll = func(int) int {
		rolls++
		if rolls == 1 {
			return 0
		}
		return 249
	}
	m.disenchantArea(m.AttackingArmy.Player, d)
	if rolls != 2 || m.IsEnchantmentActive(day, TeamEither) || !m.townLight(day) {
		t.Fatalf("expected a suppressed battle spell and surviving ward after two contests, got %d rolls", rolls)
	}
	m.refreshBonuses()
	if !m.IsEnchantmentActive(day, TeamDefender) {
		t.Fatal("surviving Heavenly Light failed to restore its battle spell")
	}
	d.roll = func(int) int { return 0 }
	m.disenchantArea(m.AttackingArmy.Player, d)
	m.refreshBonuses()
	if m.IsEnchantmentActive(day, TeamEither) || !town.HasEnchantment(data.CityEnchantmentHeavenlyLight) {
		t.Error("battle dispel failed to clear the copy or stripped the real town")
	}
}

func TestEternalNightSources(t *testing.T) {
	const night = data.CombatEnchantmentDarkness
	for _, side := range []Team{TeamAttacker, TeamDefender, TeamEither} {
		m, _, d := dispelFixture()
		var owner ArmyPlayer = makeTestCombatPlayer(false)
		if side != TeamEither {
			owner = m.GetArmyForTeam(side).Player
		}
		m.AddEternalNight(owner)
		check := func(attacker, defender bool) {
			t.Helper()
			if m.IsEnchantmentActive(night, TeamAttacker) != attacker ||
				m.IsEnchantmentActive(night, TeamDefender) != defender ||
				m.IsEnchantmentActive(night, TeamEither) != (attacker || defender) {
				t.Errorf("Eternal Night from %v, expected attacker %v defender %v", side, attacker, defender)
			}
		}
		check(side != TeamDefender, side != TeamAttacker)
		d.spells.Spells = append(d.spells.Spells, spellbook.Spell{Name: "Darkness", CastCost: 20})
		m.disenchantArea(m.AttackingArmy.Player, d)
		check(side != TeamDefender, false)
		m.refreshBonuses()
		check(side != TeamDefender, side != TeamAttacker)
	}
}

func TestAreaDispelOrder(t *testing.T) {
	m, _, d := dispelFixture()
	foe := m.DefendingArmy
	// Reverse cast order. True Light still gets the only successful roll.
	foe.AddEnchantment(data.CombatEnchantmentBlur)
	foe.AddEnchantment(data.CombatEnchantmentTrueLight)
	d.spells.Spells = append(d.spells.Spells, spellbook.Spell{Name: "Blur", CastCost: 20}, spellbook.Spell{Name: "True Light", CastCost: 20})
	calls := 0
	d.roll = func(int) int {
		calls++
		if calls == 1 {
			return 0
		}
		return 249
	}
	m.disenchantArea(m.AttackingArmy.Player, d)
	if calls != 2 || !foe.HasEnchantment(data.CombatEnchantmentBlur) || foe.HasEnchantment(data.CombatEnchantmentTrueLight) {
		t.Fatal("combat dispels ran in cast order")
	}
}

func TestUnitDispelOrder(t *testing.T) {
	m, u, d := dispelFixture()
	d.spells.Spells = append(d.spells.Spells, spellbook.Spell{Name: "Immolation", CastCost: 20}, spellbook.Spell{Name: "Flight", CastCost: 20})
	u.Unit.AddEnchantment(data.UnitEnchantmentGiantStrength)
	u.Unit.AddEnchantment(data.UnitEnchantmentImmolation)
	u.AddEnchantment(data.UnitEnchantmentHolyArmor)
	u.AddEnchantment(data.UnitEnchantmentFlight)
	rolls := 0
	d.roll = func(int) int {
		rolls++
		if rolls == 1 || rolls == 3 {
			return 0
		}
		return 249
	}
	m.dispelBenefits(u, m.DefendingArmy.Player, d)
	if rolls != 4 || u.HasEnchantment(data.UnitEnchantmentImmolation) || !u.HasEnchantment(data.UnitEnchantmentGiantStrength) ||
		u.HasEnchantment(data.UnitEnchantmentFlight) || !u.HasEnchantment(data.UnitEnchantmentHolyArmor) {
		t.Errorf("expected Immolation then Flight removed, %d rolls", rolls)
	}
}
