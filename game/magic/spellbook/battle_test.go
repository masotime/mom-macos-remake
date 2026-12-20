package spellbook

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

type bookWizard struct {
	testCaster
	*testWizard
}

func (w bookWizard) ComputeEffectiveSpellCost(s Spell, world bool) int {
	return ComputeSpellCost(w, s, world, false)
}

func TestWizardBattlePrice(t *testing.T) {
	w := bookWizard{testWizard: &testWizard{Books: []data.WizardBook{{Magic: data.NatureMagic, Count: 10}}, Retorts: []data.Retort{data.RetortNatureMastery}}}
	book := BattleBook{Wizard: w, SpellCaster: w, Skill: 20, Reserve: 19, Range: fraction.Make(3, 2)}
	fixed := Spell{SpellType: 1, Magic: data.NatureMagic, CastCost: 10}
	if price, skill := book.quote(fixed, book.required(fixed)); price != "9 MP" || skill != "6 skill" {
		t.Fatal(price, skill)
	}
	book.Range = fraction.Make(1, 2)
	if price, skill := book.quote(fixed, book.required(fixed)); price != "3 MP" || skill != "6 skill" {
		t.Fatal(price, skill)
	}
	if CombatMana(5, book.Range) != 2 {
		t.Fatal("fractional debit rounded up")
	}
	// Spellbook admission divides the reserve first. The actual debit
	// truncates in the other direction.
	book.Range = fraction.Make(3, 2)
	book.Reserve = 7
	if book.AvailableSkill() != 4 || CombatMana(5, book.Range) != 7 {
		t.Fatal("inverse range rounding")
	}
}

func TestWizardPowerSlider(t *testing.T) {
	w := bookWizard{testWizard: &testWizard{Retorts: []data.Retort{data.RetortNatureMastery}, Books: []data.WizardBook{{Magic: data.NatureMagic, Count: 10}}}}
	b := BattleBook{Wizard: w, SpellCaster: w, Skill: 20, Reserve: 19, Range: fraction.Make(3, 2)}
	s := Spell{CastCost: 10, Magic: data.NatureMagic, SpellType: 18}
	// 12 reserve-equivalent skill less six entry cost -> six raw extra.
	if b.extraPower(s) != 6 {
		t.Fatal(b.extraPower(s))
	}
	if price, skill := b.quote(s, 6); price != "9+ MP" || skill != "6+ skill" {
		t.Fatal(price, skill)
	}
	b.EvilOmens = true
	if b.required(s) != 9 || b.extraPower(s) != 3 || b.ComputeEffectiveSpellCost(chargedSpell(s, false, 3), false) != 8 {
		t.Fatal("Omens entry vs payment")
	}
	b.Reserve = 200
	if b.extraPower(s) != 26 {
		t.Fatal("skill limit", b.extraPower(s))
	}
	b.Skill = 50
	if b.extraPower(s) != 40 {
		t.Fatal("four times base")
	}
	b.Skill = 20
	w.Books[0].Count = 11
	// 55% discount, nominal maximum 31, actual cap 20 / 0.45 permits 34.
	if b.extraPower(s) != 31 {
		t.Fatal("nominal ceiling", b.extraPower(s))
	}
	b.Reserve = 0
	if b.extraPower(s) != 0 {
		t.Fatal("empty reserve")
	}
}

func TestUpkeepRiskIsOnlyAnEstimate(t *testing.T) {
	w := bookWizard{testWizard: &testWizard{}}
	book := BattleBook{Wizard: w, SpellCaster: w, Skill: 30, Reserve: 19, Range: fraction.Make(3, 2), UpkeepReserve: 12}
	s := Spell{SpellType: 1, Magic: data.NatureMagic, CastCost: 6}
	// Five skill uses seven mana at this range. Six uses nine.
	if book.upkeepShortfall(5) != 0 || book.upkeepShortfall(6) != 2 || !book.CanAfford(s) || book.AvailableSkill() != 12 {
		t.Fatalf("range or payment changed: %+v", book)
	}
	book.Reserve = 10
	if book.upkeepShortfall(0) != 2 || book.upkeepShortfall(6) != 11 || !book.CanAfford(s) {
		t.Fatal("second cast ignored existing shortfall or blocked spending")
	}
	book.UpkeepReserve = 0
	if book.upkeepShortfall(6) != 0 {
		t.Fatal("warning without upkeep")
	}
}

func TestBattleEntryShortfall(t *testing.T) {
	w := bookWizard{testWizard: &testWizard{}}
	b := BattleBook{Wizard: w, SpellCaster: w, Range: fraction.Make(3, 2)}
	s := Spell{SpellType: 1, Magic: data.NatureMagic, CastCost: 5}
	for _, c := range []struct {
		skill, reserve int
		banished       bool
		want           string
	}{
		{5, 8, false, ""}, {4, 8, false, "Short 1 skill"}, {5, 7, false, "Short 1 mana"},
		{1, 6, false, "Short 2 mana and 4 skill"}, {260, 0, false, "Short 8 mana"},
		{5, 8, true, "Banished"}, {0, 0, true, "Banished"},
	} {
		b.Skill, b.Reserve, b.Exiled = c.skill, c.reserve, c.banished
		if got := b.blockedBy(s); got != c.want || b.CanAfford(s) != (c.want == "") {
			t.Errorf("%+v got %q", c, got)
		}
	}
}
