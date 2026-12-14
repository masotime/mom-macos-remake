package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"testing"
)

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
