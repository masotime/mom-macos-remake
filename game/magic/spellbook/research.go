package spellbook

import (
	"cmp"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// ResearchLimits gives the initial library, including chosen spells.
// Classic 1.31 MAGIC.EXE grants all four rarities at ten starting books.
// Columns are Common, Uncommon, Rare and Very Rare, in SpellRarity order.
func ResearchLimits(books int) [4]int {
	limits := [...][4]int{
		{},
		{3, 1, 0, 0},
		{5, 2, 1, 0},
		{6, 3, 2, 1},
		{7, 4, 3, 2},
		{8, 5, 4, 3},
		{9, 6, 5, 4},
		{10, 8, 6, 5},
		{10, 10, 7, 6},
		{10, 10, 9, 7},
		{10, 10, 10, 10},
		{10, 10, 10, 10},
	}
	return limits[min(max(0, books), len(limits)-1)]
}

// FillResearchPool initializes new wizards, keeping any preset draws.
func (pool *Spells) FillResearchPool(all, known Spells, books []data.WizardBook) {
	for _, book := range books {
		used := known.GetSpellsByMagic(book.Magic)
		used.AddAllSpells(pool.GetSpellsByMagic(book.Magic))
		missing := ResearchLimits(book.Count)
		for i := range missing {
			missing[i] -= len(used.GetSpellsByRarity(SpellRarity(i)).Spells)
		}
		pool.chooseResearchSpells(all.GetSpellsByMagic(book.Magic), used, missing)
	}
}

// AddBookResearch applies a single treasure award. Classic 1.31 WIZARDS.EXE
// grants additional spells by the number of books held before the find.
// In particular, finding book ten adds at most one very rare spell. Never
// refill other realms or let an unrelated find grant the new-game bonus.
func (pool *Spells) AddBookResearch(all, known Spells, magic data.MagicType, previous int) {
	grants := [...][4]int{
		{3, 1, 0, 0},
		{2, 1, 1, 1},
		{1, 1, 1, 1},
		{1, 1, 1, 1},
		{1, 1, 1, 1},
		{1, 1, 1, 1},
		{1, 2, 1, 1},
		{0, 2, 1, 1},
		{0, 0, 2, 1},
		{0, 0, 2, 1},
	}
	if previous < 0 || previous >= len(grants) {
		return
	}
	used := known.GetSpellsByMagic(magic)
	used.AddAllSpells(pool.GetSpellsByMagic(magic))
	pool.chooseResearchSpells(all.GetSpellsByMagic(magic), used, grants[previous])
}

func (pool *Spells) chooseResearchSpells(realm, used Spells, counts [4]int) {
	for i, count := range counts {
		if count <= 0 {
			continue
		}
		rarity := SpellRarity(i)
		available := realm.GetSpellsByRarity(rarity)
		available.RemoveSpells(used.GetSpellsByRarity(rarity))
		available.ShuffleSpells()
		for _, s := range available.Spells[:min(count, len(available.Spells))] {
			pool.AddSpell(s)
		}
	}
}

// ResearchChoices returns every spell in the lowest unopened rarity in
// each realm. Draw in spell-number order, rebuilding after each draw.
// Mastery is a fallback once no ordinary spell remains outside the offers.
func (pool Spells) ResearchChoices() []Spell {
	first := make(map[data.MagicType]SpellRarity)
	for _, sp := range pool.Spells {
		if sp.IsSpellOfMastery() || !sp.Valid() || sp.Name == "Spell of Return" {
			continue
		}
		if rank, ok := first[sp.Magic]; !ok || sp.Rarity < rank {
			first[sp.Magic] = sp.Rarity
		}
	}
	var choices []Spell
	for _, sp := range pool.Spells {
		if rank, ok := first[sp.Magic]; ok && sp.Rarity == rank && sp.Valid() && !sp.IsSpellOfMastery() && sp.Name != "Spell of Return" {
			choices = append(choices, sp)
		}
	}
	slices.SortStableFunc(choices, func(a, b Spell) int { return cmp.Compare(a.Index, b.Index) })
	return choices
}
