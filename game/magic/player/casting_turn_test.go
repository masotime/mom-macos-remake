package player

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestPaymentsAtTurnBoundary(t *testing.T) {
	for _, tc := range []struct{ cost, mana, paid, left int }{
		{275, 1000, 275, 140}, {207, 1000, 207, 199}, {415, 415, 415, 0},
		{416, 1000, 216, 199}, {275, 274, 216, 199}, {275, 0, 0, 199}, {100, 99, 99, 199},
	} {
		paid, left := CastingPayment(tc.cost, tc.mana, 179, 37, 199)
		if paid != tc.paid || left != tc.left {
			t.Fatalf("%+v paid %d left %d", tc, paid, left)
		}
	}
}

func TestMagicOrderAndCancellation(t *testing.T) {
	p := MakePlayer(setup.WizardCustom{}, true, 3, 3, nil, &NoGlobalEnchantments{})
	p.CastingSkillPower = 91
	p.Mana = 130
	p.RemainingCastingSkill = 7
	spell := spellbook.Spell{Name: "Test", OverrideCost: 40, Magic: data.ArcaneMagic}
	p.OrderSpell(spell)
	p.Wizard.Retorts = append(p.Wizard.Retorts, data.RetortRunemaster)
	if p.AdvanceCasting() || p.Mana != 123 || p.RemainingCastingSkill != 10 || p.RemainingSpellCost() != 33 {
		t.Errorf("first turn %d / %d / %d", p.Mana, p.RemainingCastingSkill, p.RemainingSpellCost())
	}
	s := SerializePlayer(p)
	q, _, _ := ReconstructPlayer(&s, nil, spellbook.Spells{Spells: []spellbook.Spell{spell}}, nil, nil)
	if q.RemainingSpellCost() != 33 {
		t.Fatal("discount applied to a pending order after loading")
	}
	p.OrderSpell(spellbook.Spell{Name: "Other", OverrideCost: 24, Magic: data.ArcaneMagic})
	if p.CastingSpellProgress != 0 || p.Mana != 123 || p.RemainingSpellCost() != 18 {
		t.Fatal("replaced order leaked progress or refunded mana")
	}
	if !p.AdvanceCasting() || p.Mana != 105 || p.RemainingCastingSkill != 2 {
		t.Fatal("completion failed to debit the new turn")
	}
	p.OrderSpell(spellbook.Spell{})
	if p.AdvanceCasting() || p.RemainingCastingSkill != 10 || p.CastingSpellProgress != 0 || p.CastingCost != 0 {
		t.Fatal("cancelled order persisted")
	}
}

func TestReturnAndStop(t *testing.T) {
	p := MakePlayer(setup.WizardCustom{}, false, 3, 3, nil, &NoGlobalEnchantments{})
	p.CastingSkillPower = 1561
	p.Mana = 10
	p.OrderSpell(spellbook.Spell{Name: "Spell of Return", OverrideCost: 1000, Magic: data.ArcaneMagic})
	if p.AdvanceCasting() || p.Mana != 0 || p.RemainingSpellCost() != 960 {
		t.Fatal("computer return must advance even when short of mana")
	}
	for i := 0; i < 2; i++ {
		if p.ManaFromPower(300) != 0 || p.SpellResearchPerTurn(300) != 0 || p.CastingSkillPerTurn(300) != 0 {
			t.Errorf("income continued at step %d", i)
		}
		p.InterruptCastingSpell()
		p.AddEnchantment(data.EnchantmentTimeStop)
	}
	p.RemoveEnchantment(data.EnchantmentTimeStop)
	if p.ManaFromPower(300) == 0 {
		t.Error("income should resume")
	}
}

func TestCastTargetReload(t *testing.T) {
	p := MakePlayer(setup.WizardCustom{}, false, 4, 4, nil, &NoGlobalEnchantments{})
	spell := spellbook.Spell{Name: "Test", OverrideCost: 150}
	p.OrderSpell(spell)
	p.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 0, 1, data.PlaneArcanus))
	p.AddUnit(units.MakeOverworldUnit(units.HighMenSpearmen, 1, 1, data.PlaneMyrror))
	p.CastingSpellTarget = p.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 1, 1, data.PlaneMyrror))
	saved := SerializePlayer(p)
	q, _, _ := ReconstructPlayer(&saved, &NoGlobalEnchantments{}, spellbook.Spells{Spells: []spellbook.Spell{spell}}, nil, nil)
	if q.CastingSpellTarget == nil || q.CastingSpellTarget != q.Stacks[1].Units()[1] {
		t.Fatal("lost the preselected unit")
	}
}
