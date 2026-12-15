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

func TestCreationRetortsForEveryBookAllocation(t *testing.T) {
	var books [data.ArcaneMagic]data.WizardBook
	visited := 0
	var allocate func(data.MagicType, int)
	allocate = func(realm data.MagicType, remaining int) {
		if realm < data.ArcaneMagic {
			for n := 0; n <= remaining; n++ {
				books[realm] = data.WizardBook{Magic: realm, Count: n}
				allocate(realm+1, remaining-n)
			}
			return
		}
		life, death := books[data.LifeMagic].Count, books[data.DeathMagic].Count
		if life > 0 && death > 0 {
			return
		}
		visited++
		nature, chaos, sorcery := books[data.NatureMagic].Count, books[data.ChaosMagic].Count, books[data.SorceryMagic].Count
		singles, pairs := 0, 0
		for _, b := range books {
			if b.Count >= 1 {
				singles++
			}
			if b.Count >= 2 {
				pairs++
			}
		}
		w := WizardCustom{Books: books[data.LifeMagic:]}
		for r := data.RetortAlchemy; r < data.RetortNone; r++ {
			want := true
			switch r {
			case data.RetortArchmage, data.RetortManaFocusing:
				want = max(life, death, chaos, sorcery, nature) >= 4
			case data.RetortSageMaster:
				want = singles >= 2
			case data.RetortRunemaster:
				want = pairs >= 3
			case data.RetortDivinePower:
				want = life >= 4
			case data.RetortInfernalPower:
				want = death >= 4
			case data.RetortChaosMastery:
				want = chaos >= 4
			case data.RetortSorceryMastery:
				want = sorcery >= 4
			case data.RetortNatureMastery:
				want = nature >= 4
			case data.RetortNodeMastery:
				want = min(chaos, nature, sorcery) > 0
			}
			if r.HasRequiredBooks(w.Books) != want || w.canSelectRetort(r, remaining) != (want && remaining >= r.PickCost()) {
				t.Fatalf("%v, %v, %d picks remaining, prerequisite should be %t", r, w.Books, remaining, want)
			}
		}
	}
	allocate(data.LifeMagic, 11)
	if visited != 2366 {
		t.Fatalf("checked %d legal book allocations", visited)
	}
	repeated := []data.WizardBook{{Magic: data.ChaosMagic, Count: 2}, {Magic: data.ChaosMagic, Count: 2}, {Magic: data.ArcaneMagic, Count: 2}}
	if data.RetortSageMaster.HasRequiredBooks(repeated) || data.RetortRunemaster.HasRequiredBooks(repeated) {
		t.Fatal("counted Arcane or duplicate records as distinct realms")
	}
}
