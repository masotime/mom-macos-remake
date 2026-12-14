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
