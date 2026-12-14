package spellbook

import (
	"fmt"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestWizardResearchDraw(t *testing.T) {
	var all, known Spells
	for _, realm := range []data.MagicType{data.LifeMagic, data.NatureMagic} {
		for rarity := SpellRarityCommon; rarity <= SpellRarityVeryRare; rarity++ {
			for i := range 10 {
				sp := Spell{Name: fmt.Sprintf("%s %s %d", realm, rarity, i), Magic: realm, Rarity: rarity}
				all.AddSpell(sp)
				if i == 4 && rarity == SpellRarityCommon {
					known.AddSpell(sp)
				}
			}
		}
	}
	for n := 1; n <= 11; n++ {
		// Classic 1.31, MAGIC.EXE. Count the actual spells independently
		// of the lookup used to draw and validate a wizard's research.
		expected := [4]int{
			[...]int{0, 3, 5, 6, 7, 8, 9, 10, 10, 10, 10, 10}[n],
			[...]int{0, 1, 2, 3, 4, 5, 6, 8, 10, 10, 10, 10}[n],
			[...]int{0, 0, 1, 2, 3, 4, 5, 6, 7, 9, 10, 10}[n],
			[...]int{0, 0, 0, 1, 2, 3, 4, 5, 6, 7, 10, 10}[n],
		}
		books := []data.WizardBook{{Magic: data.LifeMagic, Count: n}, {Magic: data.NatureMagic, Count: 1}}
		var pool Spells
		pool.FillResearchPool(all, known, books)
		for _, s := range known.Spells {
			if pool.HasSpell(s) {
				t.Errorf("duplicate known spell %s", s.Name)
			}
		}
		for _, b := range books {
			spells := pool.GetSpellsByMagic(b.Magic)
			spells.AddAllSpells(known.GetSpellsByMagic(b.Magic))
			wantByRarity := expected
			if b.Magic == data.NatureMagic {
				wantByRarity = [4]int{3, 1, 0, 0}
			}
			for r, want := range wantByRarity {
				if got := len(spells.GetSpellsByRarity(SpellRarity(r)).Spells); got != want {
					t.Errorf("%s %d books %d: got %d, want %d", b.Magic, b.Count, r, got, want)
				}
			}
		}
		before := pool.Copy()
		pool.FillResearchPool(all, known, books)
		if !slices.Equal(before.Spells, pool.Spells) {
			t.Fatal("reinitializing changed a full pool")
		}
		pool.AddBookResearch(all, known, books[0].Magic, n)
		for _, s := range before.Spells {
			if !pool.HasSpell(s) {
				t.Errorf("lost %s after adding a book", s.Name)
			}
		}
	}
}

func TestResearchSlotsInSpellNumberOrder(t *testing.T) {
	pool := Spells{Spells: []Spell{
		{Name: "First in library", Index: 41, Magic: data.SorceryMagic},
		{Name: "Later band", Index: 12, Magic: data.NatureMagic, Rarity: SpellRarityUncommon},
		{Name: "Second slot", Index: 7, Magic: data.NatureMagic},
		{Name: "First slot", Index: 1, Magic: data.NatureMagic},
	}}
	got := pool.ResearchChoices()
	if len(got) != 3 || got[0].Index != 1 || got[1].Index != 7 || got[2].Index != 41 || pool.Spells[0].Index != 41 {
		t.Fatal(got, pool)
	}
}
