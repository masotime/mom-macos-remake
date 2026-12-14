package spellbook

import (
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestRealmBonuses(t *testing.T) {
	for m := data.LifeMagic; m <= data.ChaosMagic; m++ {
		for n := 0; n <= 13; n++ {
			w := &testWizard{Books: []data.WizardBook{{Magic: m, Count: n}}}
			spell := Spell{Magic: m, CastCost: 100}
			bonus := max(0, n-7) * 10
			if ComputeSpellCost(w, spell, false, false) != 100-bonus || ResearchIncome(w, spell, 100) != 100+bonus {
				t.Fatalf("realm %v books %d", m, n)
			}
		}
	}
	w := &testWizard{Books: []data.WizardBook{{Magic: data.NatureMagic, Count: 9}}, Retorts: []data.Retort{data.RetortConjurer, data.RetortNatureMastery}}
	s := Spell{Magic: data.NatureMagic, CastCost: 7, Section: SectionSummoning}
	if got := ComputeSpellCost(w, s, true, true); got != 20 {
		t.Fatalf("7 -> 10 -> 50 less 60%%, got %d", got)
	}
	if got := ResearchIncome(w, s, 17); got != 27 {
		t.Fatal(got)
	}
	s.SpellType = 5
	if got := ComputeSpellCost(w, s, true, false); got != 23 {
		t.Fatal(got)
	}
	w.Retorts = []data.Retort{data.RetortArtificer, data.RetortRunemaster, data.RetortSageMaster}
	item := Spell{Name: "Enchant Item", Magic: data.ArcaneMagic, OverrideCost: 503}
	if got := ComputeSpellCost(w, item, true, false); got != 126 {
		t.Fatalf("artificer plus runemaster %d", got)
	}
	if got := ResearchIncome(w, item, 99); got != 148 {
		t.Fatal(got)
	}
}

func TestRetailSpellClasses(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA for Classic spells")
	}
	all, err := ReadSpellsFromCache(lbx.CacheFromPath(path))
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range all.Spells {
		if s.IsSummoning() != (s.SpellType == 0) {
			t.Fatal(s.Name)
		}
	}
	for _, name := range []string{"Summon Hero", "Summon Champion", "Incarnation", "Animate Dead"} {
		if s := all.FindByName(name); s.Invalid() || s.IsSummoning() {
			t.Fatal(name)
		}
	}
	for name, rank := range map[string]SpellRarity{"Spell of Return": SpellRarityCommon, "Disenchant Area": SpellRarityUncommon, "Awareness": SpellRarityRare, "Spell of Mastery": SpellRarityVeryRare} {
		if s := all.FindByName(name); s.Invalid() || s.Rarity != rank {
			t.Fatal(name, s.Rarity)
		}
	}
}
