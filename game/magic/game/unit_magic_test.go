package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"testing"
)

func TestOverlandEnchantmentSources(t *testing.T) {
	h := hero.MakeHeroSimple(hero.HeroBrax)
	h.Equipment[2] = &artifact.Artifact{Type: artifact.ArtifactTypeMisc, Powers: []artifact.Power{{Type: artifact.PowerTypeAbility1, Ability: data.ItemAbilityFlight}}}
	flight := spellbook.Spell{Name: "Flight"}
	if !h.HasEnchantment(data.UnitEnchantmentFlight) || !units.AcceptsOverlandSpell(h, flight) {
		t.Fatal("borrowed Flight must allow a separate overland enchantment")
	}
	h.AddEnchantment(data.UnitEnchantmentFlight)
	if units.AcceptsOverlandSpell(h, flight) || len(h.GetEnchantments()) != 1 {
		t.Fatal("two sources should have one effect and reject a second cast")
	}
	h.Equipment[2] = nil
	if !h.IsFlying() || units.AcceptsOverlandSpell(h, flight) {
		t.Fatal("permanent Flight must survive removing the item")
	}
}

func TestHolyArmsAndPaidHolyWeapon(t *testing.T) {
	_, _, p, _ := conquestFixture()
	u := armyMember(p, units.OrcSpearmen, 6)
	p.AddEnchantment(data.EnchantmentHolyArms)
	weapon := spellbook.Spell{Name: "Holy Weapon"}
	if !units.AcceptsOverlandSpell(u, weapon) || len(u.GetEnchantments()) != 1 || len(u.GetUpkeepEnchantments()) != 0 {
		t.Fatal("global grant alone should allow a paid Holy Weapon")
	}
	u.AddEnchantment(data.UnitEnchantmentHolyWeapon)
	if units.AcceptsOverlandSpell(u, weapon) || len(u.GetEnchantments()) != 1 || len(u.GetUpkeepEnchantments()) != 1 {
		t.Fatal("Holy Arms and Holy Weapon should grant one effect with one unit upkeep")
	}
	p.RemoveEnchantment(data.EnchantmentHolyArms)
	if !u.HasEnchantment(data.UnitEnchantmentHolyWeapon) {
		t.Fatal("the paid spell should remain when Holy Arms ends")
	}
}

func TestRivalUnitSpells(t *testing.T) {
	g, _, p, _ := conquestFixture()
	conquestTown(p, 0, true)
	add := func(raw units.Unit, x int) units.StackUnit {
		return p.AddUnit(units.MakeOverworldUnitFromUnit(raw, x, 1, data.PlaneArcanus, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
	}
	guard := add(units.HighMenSwordsmen, 0)
	s := spellbook.Spell{Name: "Holy Armor"}
	if ai.UnitTarget(p, s) != guard {
		t.Fatal("capital fallback")
	}
	add(units.HighMenSettlers, 2)
	add(units.WarBear, 2)
	archer := add(units.HighMenBowmen, 2)
	if ai.UnitTarget(p, s) != archer {
		t.Fatal("eligible field unit")
	}
	g.doCastSpell(p, s)
	if !archer.HasEnchantment(data.UnitEnchantmentHolyArmor) || ai.UnitTarget(p, s) != nil {
		t.Fatal("duplicate")
	}
	g.doCastSpell(p, spellbook.Spell{Name: "Black Channels"})
	if !archer.IsUndead() || archer.GetUpkeepFood() != 0 {
		t.Fatal("undead effect")
	}
	if len(g.Events) != 0 {
		t.Fatal("rival spell requested human input")
	}
}
