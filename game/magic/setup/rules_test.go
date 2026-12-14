package setup

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func TestClassicRetortPicks(t *testing.T) {
	// Minimum examples. Remove each required book in turn to exercise
	// boundary cases, including the multi-realm tests.
	minimum := map[data.Retort][]data.WizardBook{
		data.RetortArchmage:       {{Magic: data.SorceryMagic, Count: 4}},
		data.RetortManaFocusing:   {{Magic: data.LifeMagic, Count: 4}},
		data.RetortNatureMastery:  {{Magic: data.NatureMagic, Count: 4}},
		data.RetortChaosMastery:   {{Magic: data.ChaosMagic, Count: 4}},
		data.RetortSorceryMastery: {{Magic: data.SorceryMagic, Count: 4}},
		data.RetortInfernalPower:  {{Magic: data.DeathMagic, Count: 4}},
		data.RetortDivinePower:    {{Magic: data.LifeMagic, Count: 4}},
		data.RetortSageMaster:     {{Magic: data.LifeMagic, Count: 1}, {Magic: data.NatureMagic, Count: 1}},
		data.RetortRunemaster:     {{Magic: data.ChaosMagic, Count: 2}, {Magic: data.SorceryMagic, Count: 2}, {Magic: data.DeathMagic, Count: 2}},
		data.RetortNodeMastery:    {{Magic: data.ChaosMagic, Count: 1}, {Magic: data.NatureMagic, Count: 1}, {Magic: data.SorceryMagic, Count: 1}},
	}
	for r := data.RetortAlchemy; r < data.RetortNone; r++ {
		cost := 1
		switch r {
		case data.RetortMyrran:
			cost = 3
		case data.RetortChanneler, data.RetortWarlord, data.RetortDivinePower, data.RetortInfernalPower, data.RetortFamous:
			cost = 2
		}
		w := WizardCustom{Books: minimum[r]}
		if r.PickCost() != cost || w.canSelectRetort(r, cost-1) || !w.canSelectRetort(r, cost) {
			t.Fatalf("%v cost or minimum", r)
		}
		for i := range w.Books {
			w.Books[i].Count--
			w.ToggleRetort(r, cost)
			if w.RetortEnabled(r) {
				t.Fatalf("%v accepted too few %v books", r, w.Books[i].Magic)
			}
			w.Books[i].Count++
		}
		before := w.remainingPicks()
		w.ToggleRetort(r, before)
		if w.remainingPicks() != before-cost {
			t.Fatalf("%v deducted wrong cost", r)
		}
		w.ToggleRetort(r, 0)
		if w.remainingPicks() != before {
			t.Fatalf("%v did not refund the picks", r)
		}
	}
	w := WizardCustom{Name: "Test", Base: data.WizardMerlin}
	for _, r := range []data.Retort{data.RetortAlchemy, data.RetortConjurer, data.RetortCharismatic, data.RetortWarlord, data.RetortFamous, data.RetortArtificer, data.RetortMyrran} {
		w.ToggleRetort(r, w.remainingPicks())
	}
	if len(w.Retorts) != 6 || w.remainingPicks() != 3 || w.RetortEnabled(data.RetortMyrran) {
		t.Fatal("seventh retort with picks available")
	}
	w.Retorts = append(w.Retorts, data.RetortMyrran)
	if _, err := recordWizard(w).wizard(spellbook.Spells{}); err == nil {
		t.Fatal("accepted seven-retort preset")
	}
}

func TestClassicStockPicks(t *testing.T) {
	slots := DefaultWizardSlots()
	if len(slots) != 15 {
		t.Fatal(len(slots))
	}
	for _, slot := range slots[:14] {
		w := WizardCustom{Books: slot.Books}
		if slot.ExtraRetort != data.RetortNone {
			w.EnableRetort(slot.ExtraRetort)
		}
		want := 0
		if slot.Base == data.WizardLoPan {
			want = -1
		} // the original stock exception
		if w.remainingPicks() != want || !SatisifiedDependencies(slot.ExtraRetort, &w) {
			t.Fatal(slot.Name)
		}
	}
}

func TestExternalSpellRequirements(t *testing.T) {
	for n := 0; n <= 3; n++ {
		w := WizardCustom{Books: []data.WizardBook{{Magic: data.LifeMagic, Count: n}}}
		for rarity, minBooks := range []int{1, 1, 2, 3} {
			spell := spellbook.Spell{Name: "Test", Magic: data.LifeMagic, Rarity: spellbook.SpellRarity(rarity)}
			if w.CanAcquireSpell(spell) != (n >= minBooks) {
				t.Fatal(n, rarity)
			}
			spell.Magic = data.NatureMagic
			if w.CanAcquireSpell(spell) {
				t.Fatal("wrong realm")
			}
			spell.Magic = data.ArcaneMagic
			if !w.CanAcquireSpell(spell) || w.CanAcquireSpell(spellbook.SpellOfMastery) {
				t.Fatal("arcane")
			}
		}
	}
}
