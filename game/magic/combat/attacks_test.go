package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestAttackAccuracy(t *testing.T) {
	m := strategicFixture(true, units.HighMenBowmen, units.HalflingSwordsmen)
	u, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	m.DefendingArmy.AddEnchantment(data.CombatEnchantmentPrayer)
	if u.GetToHitMelee(d) != 10 || u.attackChance(d, artifact.Missile, 2, false) != 30 {
		t.Fatal("Lucky and Prayer defend against melee")
	}
	u.Unit.SetWeaponBonus(data.WeaponMythril)
	u.Unit.AddEnchantment(data.UnitEnchantmentHolyWeapon)
	if u.GetToHitMelee(d) != 30 || u.attackChance(d, artifact.Missile, 2, false) != 50 {
		t.Fatal("physical weapons", u.GetToHitMelee(d), u.attackChance(d, artifact.Missile, 2, false))
	}
	for _, k := range []artifact.Attack{artifact.MagicShot, artifact.Breath, artifact.Thrown} {
		if u.attackChance(d, k, 6, false) != 30 {
			t.Fatalf("weapon bonus leaked into attack %d", k)
		}
	}
	for r, expected := range map[int]int{3: 40, 5: 40, 6: 30, 9: 20, 18: 10} {
		if u.attackChance(d, artifact.Missile, r, false) != expected {
			t.Fatalf("distance %d", r)
		}
	}
	m.DefendingArmy.AddEnchantment(data.CombatEnchantmentWarpReality)
	if u.attackChance(d, artifact.Missile, 1, false) != 30 {
		t.Fatal("warp reality")
	}
	u.AddCurse(data.UnitCurseVertigo)
	u.Attacked = 6
	if u.GetCounterAttackToHit(d) != 10 {
		t.Fatal("counterattack floor")
	}
	if blurHits(9, func(int) int { return 9 }) != 4 {
		t.Fatal("Blur rechecked the wrong number of hits")
	}
}

func TestGearAttackTypes(t *testing.T) {
	m := strategicFixture(true, units.HighMenBowmen, units.HighMenSpearmen)
	h := hero.MakeHeroSimple(hero.HeroZaldron)
	u, d := m.AttackingArmy.AddUnit(h), m.DefendingArmy.units[0]
	u.Model, u.Team = m, TeamAttacker
	starting := u.GetToHitMelee(d)
	sword := &artifact.Artifact{Type: artifact.ArtifactTypeSword, Powers: []artifact.Power{
		{Type: artifact.PowerTypeToHit, Amount: 2}, {Type: artifact.PowerTypeAbility1, Ability: data.ItemAbilityLightning},
		{Type: artifact.PowerTypeAbility2, Ability: data.ItemAbilityChaos},
	}}
	h.Equipment[0] = sword
	if u.GetToHitMelee(d) != starting+20 || u.attackChance(d, artifact.MagicShot, 9, false) != starting {
		t.Fatal("wrong weapon bonus")
	}
	if u.strikeModifiers(d, artifact.MagicShot).ArmorPiercing || !u.strikeModifiers(d, artifact.Melee).ArmorPiercing {
		t.Fatal("wrong slot")
	}
	if got := u.strikeRolls(d, artifact.Melee, 0, 1, 9, false)[0]; got != 4 {
		t.Fatal("Chaos attack", got)
	}
}

func TestDefensePools(t *testing.T) {
	m := strategicFixture(true, units.HighMenBowmen, units.HighMenSwordsmen)
	d := m.DefendingArmy.units[0]
	d.AddEnchantment(data.UnitEnchantmentWraithForm)
	base := d.GetDefense()
	if !d.HasAbility(data.AbilityLargeShield) {
		t.Fatal("fixture")
	}
	for _, kind := range []units.Damage{units.DamageRangedPhysical, units.DamageRangedBoulder, units.DamageMeleePhysical} {
		if defenseDice(d, kind, DamageSourceNormal, DamageModifiers{ArmorPiercing: true, WallDefense: 3}) != 13 {
			t.Fatal("weapon immunity after piercing", kind)
		}
	}
	if defenseDice(d, units.DamageThrown, DamageSourceNormal, DamageModifiers{}) != base+2 {
		t.Fatal("throw")
	}
	d.AddEnchantment(data.UnitEnchantmentBless)
	d.AddEnchantment(data.UnitEnchantmentElementalArmor)
	p := DamageModifiers{Magic: data.ChaosMagic}
	if defenseDice(d, units.DamageMeleePhysical, DamageSourceFantastic, p) != base+3 || defenseDice(d, units.DamageRangedMagical, DamageSourceFantastic, p) != base+15 {
		t.Fatal("melee and magical protection")
	}
	d.AddEnchantment(data.UnitEnchantmentMagicImmunity)
	if defenseDice(d, units.DamageRangedMagical, DamageSourceNormal, p) != 50 {
		t.Fatal("magic immunity")
	}
	p.Illusion = true
	if defenseDice(d, units.DamageRangedMagical, DamageSourceNormal, p) != 0 {
		t.Fatal("illusion")
	}
}

func TestInvulnerabilityAtFigureBoundary(t *testing.T) {
	m := strategicFixture(true, units.HighMenBowmen, units.HighMenSpearmen)
	u, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	d.AddEnchantment(data.UnitEnchantmentInvulnerability)
	p := DamageModifiers{Illusion: true}
	if n, lost := ApplyDamage(d, []int{7}, units.DamageRangedPhysical, DamageSourceNormal, p); n != 2 || lost != 2 {
		t.Fatal("expected two figures", n, lost)
	}
	d.AddCurse(data.UnitCurseBlackSleep)
	rolls := u.strikeRolls(d, artifact.Missile, 9, 1, 4, false)
	if n, _ := ApplyDamage(d, rolls, units.DamageRangedPhysical, DamageSourceNormal, u.strikeModifiers(d, artifact.Missile)); n != 4 {
		t.Fatal("sleep", n)
	}
}

func TestHolyWeaponSource(t *testing.T) {
	m := strategicFixture(true, units.HighMenBowmen, units.HighMenSpearmen)
	u, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	check := func(accuracy int, magic bool) {
		t.Helper()
		if u.GetToHitMelee(d) != accuracy || u.attackChance(d, artifact.Missile, 2, false) != accuracy || u.attackChance(d, artifact.Thrown, 1, false) != 30 || u.CanNegateWeaponImmunity() != magic {
			t.Fatalf("melee %d, missile %d, thrown %d, enchanted %v", u.GetToHitMelee(d), u.attackChance(d, artifact.Missile, 2, false), u.attackChance(d, artifact.Thrown, 1, false), u.CanNegateWeaponImmunity())
		}
	}
	check(30, false)
	m.CreateHolyWeaponProjectileEffect()(u)
	if !u.HasEnchantment(data.UnitEnchantmentHolyWeapon) {
		t.Fatal("missing combat enchantment")
	}
	check(40, true)
	if got := u.attackChance(d, artifact.MagicShot, 2, false); got != 30 {
		t.Fatalf("magic shot received the weapon bonus: %d", got)
	}
	if len(u.Unit.GetUpkeepEnchantments()) != 0 {
		t.Fatal("battlefield cast added permanent upkeep")
	}
	u.dispelEnchantment(data.UnitEnchantmentHolyWeapon)
	check(30, false)
	u.Unit.AddEnchantment(data.UnitEnchantmentHolyWeapon)
	check(40, true)
	u.dispelEnchantment(data.UnitEnchantmentHolyWeapon)
	check(30, true)
	p := makeTestCombatPlayer(true)
	p.AddEnchantment(data.EnchantmentHolyArms)
	u.Unit.SetGlobalEnchantmentProvider(p.MakeUnitEnchantmentProvider())
	check(40, true)
	// A duplicate cast cannot stack with Holy Arms.
	u.AddEnchantment(data.UnitEnchantmentHolyWeapon)
	check(40, true)
	if len(u.Enchantments) != 0 {
		t.Fatal("Holy Arms allowed a duplicate cast")
	}
}

func TestHolyWeaponBattleEnds(t *testing.T) {
	m := strategicFixture(true, units.HighMenBowmen, units.HighMenSpearmen)
	u := m.AttackingArmy.units[0]
	m.CreateHolyWeaponProjectileEffect()(u)
	m.AttackingArmy.Cleanup()
	if u.Unit.HasEnchantment(data.UnitEnchantmentHolyWeapon) || u.Unit.GetToHitMelee() != 30 {
		t.Fatal("temporary Holy Weapon survived the battle")
	}
}

func TestMetalFiresWeaponFlag(t *testing.T) {
	m := strategicFixture(true, units.HighMenBowmen, units.HighMenSpearmen)
	u := m.AttackingArmy.units[0]
	before := u.GetRangedAttackPower()
	m.AttackingArmy.AddEnchantment(data.CombatEnchantmentMetalFires)
	m.refreshBattleStats()
	if u.GetRangedAttackPower() != before+1 || !u.CanNegateWeaponImmunity() {
		t.Fatal("Metal Fires not applied")
	}
	m.AttackingArmy.RemoveEnchantment(data.CombatEnchantmentMetalFires)
	m.refreshBattleStats()
	if u.GetRangedAttackPower() != before || !u.CanNegateWeaponImmunity() {
		t.Fatal("only the weapon flag should persist")
	}
}

func TestArmyWeaponsAfterChaosChannels(t *testing.T) {
	for _, tc := range []struct {
		raw              units.Unit
		mutation         data.UnitEnchantment
		undead, eligible bool
	}{
		{units.HighMenBowmen, data.UnitEnchantmentChaosChannelsDemonWings, false, true},
		{units.HighMenSwordsmen, data.UnitEnchantmentChaosChannelsDemonSkin, false, true},
		{units.HighMenSwordsmen, data.UnitEnchantmentChaosChannelsFireBreath, false, true},
		{units.HighMenBowmen, data.UnitEnchantmentChaosChannelsDemonWings, true, false},
		{units.HellHounds, data.UnitEnchantmentNone, false, false},
	} {
		m := strategicFixture(true, tc.raw, units.HighMenSpearmen)
		u := m.AttackingArmy.units[0]
		if tc.mutation != data.UnitEnchantmentNone {
			u.Unit.AddEnchantment(tc.mutation)
		}
		if tc.undead {
			u.Unit.SetUndead()
		}
		if u.GetRace() != data.RaceFantastic {
			t.Fatal("expected a changed battle race or a fantastic creature")
		}
		melee, ranged, hit := u.GetMeleeAttackPower(), u.GetRangedAttackPower(), u.Accuracy(artifact.Melee, nil)
		p := makeTestCombatPlayer(true)
		p.AddEnchantment(data.EnchantmentHolyArms)
		u.Unit.SetGlobalEnchantmentProvider(p.MakeUnitEnchantmentProvider())
		m.AttackingArmy.AddEnchantment(data.CombatEnchantmentMetalFires)
		m.refreshBattleStats()
		if tc.eligible {
			melee++
			if ranged > 0 {
				ranged++
			}
			hit += 10
		}
		if u.GetMeleeAttackPower() != melee || u.GetRangedAttackPower() != ranged || u.Accuracy(artifact.Melee, nil) != hit || u.HasEnchantment(data.UnitEnchantmentHolyWeapon) != tc.eligible {
			t.Errorf("%s mutation %v undead %t got %d/%d at %d, want %d/%d at %d", tc.raw.Name, tc.mutation, tc.undead, u.GetMeleeAttackPower(), u.GetRangedAttackPower(), u.Accuracy(artifact.Melee, nil), melee, ranged, hit)
		}
	}
}

func TestFangJewelryStrengthensFireBreath(t *testing.T) {
	m := strategicFixture(true, units.HeroFang, units.HighMenSwordsmen)
	u, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	h := hero.MakeHeroSimple(hero.HeroFang)
	u.Unit = h
	fire := data.AbilityFireBreath
	base := h.GetAbilityValue(fire)
	h.Equipment[0] = &artifact.Artifact{Type: artifact.ArtifactTypeSword, Powers: []artifact.Power{
		{Type: artifact.PowerTypeAttack, Amount: 4},
	}}
	h.Equipment[2] = &artifact.Artifact{Type: artifact.ArtifactTypeMisc, Powers: []artifact.Power{
		{Type: artifact.PowerTypeAttack, Amount: 2},
	}}
	d.AddCurse(data.UnitCurseBlackSleep)
	// Sleep removes the hit roll. Only the jewelry should add dice.
	rolls := u.strikeRolls(d, artifact.Breath, 0, u.Figures(), int(u.GetAbilityValue(fire)), false)
	if base != 5 || h.GetFireBreathValue() != 7 || len(rolls) != 1 || rolls[0] != 7 {
		t.Fatalf("base %v, card %d, breath rolls %v", base, h.GetFireBreathValue(), rolls)
	}
	h.AddEnchantment(data.UnitEnchantmentChaosChannelsFireBreath)
	if got := u.GetAbilityValue(fire); got != 2 {
		t.Fatalf("mutation should replace natural breath, got %v", got)
	}
}
