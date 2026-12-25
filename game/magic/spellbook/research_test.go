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

func TestBookDrawsPreserveSpellPositions(t *testing.T) {
	var all Spells
	for i := 10; i >= 1; i-- {
		all.AddSpell(Spell{Index: i, Name: fmt.Sprintf("Common %d", i), Magic: data.LifeMagic})
	}
	band := orderedBand(all, SpellRarityCommon)
	if all.Spells[0].Index != 10 {
		t.Fatal("changed catalog order")
	}
	var known Spells
	known.AddSpell(all.FindById(1))
	known.AddSpell(all.FindById(4))
	// Two known spells and one repeated draw. All five rolls are on ten.
	var initial Spells
	rolls := []int{0, 3, 5, 5, 1}
	initial.rollInitialSpells(band, known, 2, func(n int) int {
		if n != 10 || len(rolls) == 0 {
			t.Fatalf("initial d%d, %v remaining", n, rolls)
		}
		face := rolls[0]
		rolls = rolls[1:]
		return face
	})
	if len(rolls) != 0 || !slices.Equal(initial.Spells, []Spell{all.FindById(6), all.FindById(2)}) {
		t.Fatalf("starting draw %v", initial)
	}

	var treasure Spells
	var sizes []int
	treasure.rollBookSpells(band, known, 3, func(n int) int {
		sizes = append(sizes, n)
		return 1
	})
	if !slices.Equal(sizes, []int{8, 7, 6}) || !slices.Equal(treasure.Spells, []Spell{all.FindById(3), all.FindById(5), all.FindById(6)}) {
		t.Fatalf("treasure rolled %v, chose %v", sizes, treasure)
	}
	var hits [10]int
	for raw := range 512 {
		var pool Spells
		pool.rollInitialSpells(band, Spells{}, 1, func(n int) int { return raw % n })
		hits[pool.Spells[0].Index-1]++
	}
	if hits != [10]int{52, 52, 51, 51, 51, 51, 51, 51, 51, 51} {
		t.Fatalf("starting frequencies %v", hits)
	}
}

func TestCompleteCommonBandRolls(t *testing.T) {
	var known, common, uncommon, pool Spells
	for i := range 10 {
		sp := Spell{Index: i + 1, Name: fmt.Sprint(i + 1), Magic: data.NatureMagic}
		common.AddSpell(sp)
		if i < 6 {
			known.AddSpell(sp)
		}
		uncommon.AddSpell(Spell{Index: i + 11, Name: fmt.Sprint(i + 11), Magic: data.NatureMagic, Rarity: SpellRarityUncommon})
	}
	// Seven books. Two wasted rolls hit a known spell and a previous draw.
	rolls := []int{0, 6, 7, 7, 9, 8, 2}
	roll := func(n int) int {
		if n != 10 || len(rolls) == 0 {
			t.Fatalf("unexpected d%d with %v left", n, rolls)
		}
		x := rolls[0]
		rolls = rolls[1:]
		return x
	}
	pool.rollInitialSpells(common, known, 4, roll)
	pool.rollInitialSpells(uncommon, known, 1, roll)
	if len(rolls) != 0 || !pool.HasSpell(uncommon.FindById(13)) || len(pool.Spells) != 5 {
		t.Fatalf("wrong first uncommon after filling the common band, %v left", rolls)
	}
	// Complete higher rarities are granted without drawing.
	pool = Spells{}
	pool.rollInitialSpells(uncommon, known, 10, roll)
	if len(pool.Spells) != 10 {
		t.Fatal("incomplete uncommon band")
	}
}

func TestStartingResearchUsesSpellFileOrder(t *testing.T) {
	books := []data.WizardBook{{Magic: data.LifeMagic, Count: 1}, {Magic: data.NatureMagic, Count: 1}}
	var all, pool Spells
	for _, book := range books {
		base := 40 * slices.Index(schoolOrder[:], book.Magic)
		for i := range 20 {
			index := base + i + 1
			all.AddSpell(Spell{Index: index, Name: fmt.Sprint(index), Magic: book.Magic, Rarity: SpellRarity(i / 10)})
		}
	}
	n := 0
	pool.fillResearchPool(all, Spells{}, books, func(int) int {
		n++
		return n - 1
	})
	if n != 8 || !pool.HasSpell(all.FindById(1)) || !pool.HasSpell(all.FindById(125)) || books[0].Magic != data.LifeMagic {
		t.Fatal("expected Nature before Life without rearranging the wizard's books")
	}
	pool.fillResearchPool(all, Spells{}, books, func(int) int {
		t.Fatal("rerolled a complete preset")
		return 0
	})
}
