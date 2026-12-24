package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"testing"
)

func TestRivalWizardAttacks(t *testing.T) {
	g, human, other, _ := conquestFixture()
	human.Mana = 300
	other.Mana = 100
	other.DeclareWar(human)
	if ai.WizardTarget(other, g.Model.Players, func(int) int { return 0 }) != nil {
		t.Fatal("no spell to interrupt")
	}
	s := spellbook.Spell{Name: "Fire", Magic: data.ChaosMagic, CastCost: 100, Eligibility: spellbook.EligibilityOverlandOnly}
	human.OrderSpell(s)
	human.CastingSpellProgress = 51
	if ai.WizardTarget(other, g.Model.Players, func(int) int { return 0 }) != nil {
		t.Fatal("50 mana reserve")
	}
	human.CastingSpellProgress = 50
	if ai.WizardTarget(other, g.Model.Players, func(int) int { return 0 }) != human {
		t.Fatal("affordable blast")
	}
	human.PlayerRelations[other].PeaceCounter = 1
	if ai.WizardTarget(other, g.Model.Players, func(int) int { return 0 }) != nil {
		t.Fatal("truce")
	}
	human.PlayerRelations[other].PeaceCounter = 0
	for _, tc := range []struct{ die, amount int }{{0, 10}, {19, 200}, {8, 90}, {13, 0}} {
		before := human.Mana
		ok, _ := g.attackWizard(other, human, "Drain Power", func(n int) int {
			if n != 20 {
				t.Fatal(n)
			}
			return tc.die
		})
		if !ok || before-human.Mana != tc.amount {
			t.Fatal(tc, human.Mana)
		}
	}
	g.doCastSpell(other, spellbook.Spell{Name: "Spell Blast", Magic: data.SorceryMagic})
	if other.Mana != 50 || human.CastingSpell.Valid() {
		t.Fatal("AI did not interrupt order")
	}
	if _, ok := (<-g.Events).(*GameEventNotice); !ok {
		t.Error("human should learn of disruption")
	}
}

func TestBlastPricesAndReturn(t *testing.T) {
	g, p, q, _ := conquestFixture()
	q.Wizard.Retorts = []data.Retort{data.RetortRunemaster}
	q.OrderSpell(spellbook.Spell{Name: "Disjunction", CastCost: 100, OverrideCost: 140, SpellType: 20, Magic: data.ArcaneMagic, Eligibility: spellbook.EligibilityOverlandOnly})
	q.CastingSpellProgress = 5
	if q.SpellBlastPrice(false) != 40 || q.SpellBlastPrice(true) != 0 {
		t.Fatal("original vs raw amount", q.CastingCost, q.SpellBlastPrice(false), q.SpellBlastPrice(true))
	}
	p.Mana = 39
	if ok, _ := g.attackWizard(p, q, "Spell Blast", nil); ok || p.Mana != 39 || q.CastingSpell.Invalid() {
		t.Error("insufficient funds")
	}
	p.Mana = 40
	if ok, _ := g.attackWizard(p, q, "Spell Blast", nil); !ok || p.Mana != 0 || q.CastingSpell.Valid() {
		t.Error("human blast")
	}
	p.OrderSpell(spellbook.Spell{Name: "Spell of Return", CastCost: 1000, Magic: data.ArcaneMagic, Eligibility: spellbook.EligibilityOverlandWhileBanished})
	p.Banished = true
	p.CastingSpellProgress = 125
	q.Mana = 200
	if ok, _ := g.attackWizard(q, p, "Spell Blast", nil); !ok || p.CastingSpell.Name != "Spell of Return" || p.CastingSpellProgress != 0 || q.Mana != 75 {
		t.Fatal("Return should reset, not vanish")
	}
}

func TestRivalGlobalTarget(t *testing.T) {
	g, p, q, _ := conquestFixture()
	p.AddEnchantment(data.EnchantmentSuppressMagic)
	p.AddEnchantment(data.EnchantmentCrusade)
	if r, e := ai.GlobalTarget(q, g.Model.Players, false); r != p || e != data.EnchantmentCrusade {
		t.Fatalf("disjunction choice %v", e)
	}
	if r, e := ai.GlobalTarget(q, g.Model.Players, true); r != p || e != data.EnchantmentSuppressMagic {
		t.Fatalf("binding choice %v", e)
	}
	p.RemoveEnchantment(data.EnchantmentSuppressMagic)
	g.Model.allSpells.AddSpell(spellbook.Spell{Name: "Crusade", Magic: data.LifeMagic})
	g.doCastSpell(q, spellbook.Spell{Name: "Spell Binding", CastCost: 500, Magic: data.SorceryMagic})
	if p.HasEnchantment(data.EnchantmentCrusade) || !q.HasEnchantment(data.EnchantmentCrusade) {
		t.Fatal("rival did not take the spell")
	}
}

func TestBindingTransfersWithoutRecastingHolyArms(t *testing.T) {
	g, caster, owner, _ := conquestFixture()
	u := units.MakeOverworldUnit(units.HighMenSwordsmen, 1, 1, data.PlaneArcanus)
	caster.AddUnit(u)
	u.AddEnchantment(data.UnitEnchantmentHolyWeapon)
	owner.AddEnchantment(data.EnchantmentHolyArms)
	// A zero resistance cost guarantees the transfer.
	g.Model.allSpells.AddSpell(spellbook.Spell{Name: "Holy Arms", Magic: data.LifeMagic})
	bind := spellbook.Spell{Name: "Spell Binding", Magic: data.SorceryMagic}
	if !g.dispelGlobal(caster, bind, 500, owner, data.EnchantmentHolyArms) ||
		owner.HasEnchantment(data.EnchantmentHolyArms) || !caster.HasEnchantment(data.EnchantmentHolyArms) {
		t.Fatal("Holy Arms did not transfer")
	}
	caster.RemoveEnchantment(data.EnchantmentHolyArms)
	if !u.HasEnchantment(data.UnitEnchantmentHolyWeapon) {
		t.Error("stealing Holy Arms stripped an existing Holy Weapon")
	}
	caster.AddEnchantment(data.EnchantmentHolyArms)
	g.ApplyGlobalEnchantment(data.EnchantmentHolyArms, caster)
	caster.RemoveEnchantment(data.EnchantmentHolyArms)
	if u.HasEnchantment(data.UnitEnchantmentHolyWeapon) {
		t.Error("casting Holy Arms should still replace Holy Weapon")
	}
}

func TestEnchantmentRoundTrip(t *testing.T) {
	for e := data.UnitEnchantmentGiantStrength; e <= data.UnitEnchantmentWraithForm; e++ {
		s := spellbook.Spell{Name: e.SpellName()}
		if s.Name != "Chaos Channels" && s.GetUnitEnchantment() != e {
			t.Errorf("%v maps to %v", s.Name, s.GetUnitEnchantment())
		}
	}
}

func TestSubversionReport(t *testing.T) {
	g, p, q, _ := conquestFixture()
	p.Wizard.Name = "Keeper"
	q.Wizard.Name = "Nettle"
	spell := spellbook.Spell{Name: "Subversion", Magic: data.DeathMagic}
	q.AwarePlayer(p)
	if ok, msg := g.strikeWizard(q, p, spell); !ok || msg != "Your known relations were unaffected." {
		t.Fatal(ok, msg)
	}
	p.AwarePlayer(q)
	r := q.PlayerRelations[p]
	r.VisibleRelation, r.PeaceCounter = -92, 4
	if ok, msg := g.strikeWizard(q, p, spell); !ok || msg != "Your diplomatic standing\nNettle   -92 to -100  ·  Truce ended" {
		t.Fatal(ok, msg)
	}
	if ok, msg := g.strikeWizard(p, q, spell); !ok || msg != "Subversion cast on Nettle." || p.PlayerRelations[q].VisibleRelation != -100 {
		t.Fatal(ok, msg)
	}
}

func TestUnmindingReadsTrainingAfterLifeDrain(t *testing.T) {
	g, victim, caster, _ := conquestFixture()
	victim.CastingSkillPower = 21
	victim.RemainingCastingSkill = 3
	victim.TrainFromLifeDrain(12)
	if victim.ComputeCastingSkill() != 6 || victim.ComputeCombatCastingSkill() != 5 {
		t.Errorf("live skill %d, battle budget %d", victim.ComputeCastingSkill(), victim.ComputeCombatCastingSkill())
	}
	for _, power := range []int{21, 13} {
		ok, _ := g.attackWizard(caster, victim, "Cruel Unminding", func(int) int { return 0 })
		if !ok || victim.CastingSkillPower != power || victim.ComputeCombatCastingSkill() != 5 || victim.RemainingCastingSkill != 3 {
			t.Errorf("want %d training, 5 nominal and 3 left, got %d/%d/%d", power, victim.CastingSkillPower, victim.ComputeCombatCastingSkill(), victim.RemainingCastingSkill)
		}
	}
	victim.AdvanceCasting()
	if victim.ComputeCombatCastingSkill() != 4 || victim.RemainingCastingSkill != 4 {
		t.Error("next turn failed to refresh skill")
	}
}
