package spellbook

import (
	"cmp"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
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
	pool.fillResearchPool(all, known, books, dice.IntN)
}

func (pool *Spells) fillResearchPool(all, known Spells, books []data.WizardBook, roll func(int) int) {
	// The order of a custom bookshelf can differ from the spell file.
	ordered := slices.Clone(books)
	slices.SortStableFunc(ordered, func(a, b data.WizardBook) int {
		return cmp.Compare(slices.Index(schoolOrder[:], a.Magic), slices.Index(schoolOrder[:], b.Magic))
	})
	for _, book := range ordered {
		used := known.GetSpellsByMagic(book.Magic)
		used.AddAllSpells(pool.GetSpellsByMagic(book.Magic))
		missing := ResearchLimits(book.Count)
		for i := range missing {
			missing[i] -= len(used.GetSpellsByRarity(SpellRarity(i)).Spells)
		}
		realm := all.GetSpellsByMagic(book.Magic)
		for i, count := range missing {
			if count > 0 {
				pool.rollInitialSpells(orderedBand(realm, SpellRarity(i)), used, count, roll)
			}
		}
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
	realm := all.GetSpellsByMagic(magic)
	for i, count := range grants[previous] {
		if count > 0 {
			pool.rollBookSpells(orderedBand(realm, SpellRarity(i)), used, count, dice.IntN)
		}
	}
}

func orderedBand(realm Spells, rarity SpellRarity) Spells {
	var band Spells
	band.AddAllSpells(realm.GetSpellsByRarity(rarity))
	slices.SortStableFunc(band.Spells, func(a, b Spell) int { return cmp.Compare(a.Index, b.Index) })
	return band
}

// MAGIC.EXE rolls the same ten slots on every draw. A hit on an
// already chosen spell wastes a roll. Keep known spells in their slots
// because the classic die favors the lowest two positions slightly.
func (pool *Spells) rollInitialSpells(band, used Spells, count int, roll func(int) int) {
	free := band.Copy()
	free.RemoveSpells(used)
	// Seven through ten books still roll for every remaining common.
	// Only higher rarities get the shortcut when their whole band opens.
	// Retain the safe bulk fill for undersized catalogs and missing picks.
	drawCommons := len(band.Spells) == 10 && band.Spells[0].Rarity == SpellRarityCommon && count < 10
	if count > len(free.Spells) || count == len(free.Spells) && !drawCommons {
		pool.AddAllSpells(free)
		return
	}
	for count > 0 {
		sp := band.Spells[roll(len(band.Spells))]
		if !used.HasSpell(sp) && pool.AddSpell(sp) {
			count--
		}
	}
}

// WIZARDS.EXE rolls only the unknown spells and closes the gap after
// each award. The next roll uses the reduced list in spell-number order.
func (pool *Spells) rollBookSpells(band, used Spells, count int, roll func(int) int) {
	band.RemoveSpells(used)
	for count > 0 && len(band.Spells) > 0 {
		sp := band.Spells[roll(len(band.Spells))]
		pool.AddSpell(sp)
		band.RemoveSpell(sp)
		count--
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
