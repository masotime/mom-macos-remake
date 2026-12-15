package data

import (
	"fmt"
	"slices"
)

// An empty list of schools allows any distinct non-Arcane realms.
type bookRule struct {
	books, realms int
	schools       []MagicType
}

var creationBooks = [RetortNone]bookRule{
	RetortArchmage:       {books: 4, realms: 1},
	RetortSageMaster:     {books: 1, realms: 2},
	RetortDivinePower:    {4, 1, []MagicType{LifeMagic}},
	RetortRunemaster:     {books: 2, realms: 3},
	RetortChaosMastery:   {4, 1, []MagicType{ChaosMagic}},
	RetortNatureMastery:  {4, 1, []MagicType{NatureMagic}},
	RetortSorceryMastery: {4, 1, []MagicType{SorceryMagic}},
	RetortInfernalPower:  {4, 1, []MagicType{DeathMagic}},
	RetortManaFocusing:   {books: 4, realms: 1},
	RetortNodeMastery:    {1, 3, []MagicType{ChaosMagic, NatureMagic, SorceryMagic}},
}

// HasRequiredBooks is a creation rule. Treasure can grant a retort without it.
func (r Retort) HasRequiredBooks(books []WizardBook) bool {
	if r < 0 || r >= RetortNone {
		return r == RetortNone
	}
	rule := creationBooks[r]
	if rule.realms == 0 {
		return true
	}
	var seen [ArcaneMagic]bool
	qualified := 0
	for _, b := range books {
		if b.Magic < LifeMagic || b.Magic >= ArcaneMagic || seen[b.Magic] || b.Count < rule.books {
			continue
		}
		if len(rule.schools) != 0 && !slices.Contains(rule.schools, b.Magic) {
			continue
		}
		seen[b.Magic] = true
		qualified++
	}
	return qualified >= rule.realms
}

func (r Retort) BookRequirement() string {
	if r < 0 || r >= RetortNone {
		return ""
	}
	rule := creationBooks[r]
	if rule.realms == 0 {
		return ""
	}
	books := fmt.Sprintf("%d book", rule.books)
	if rule.books > 1 {
		books += "s"
	}
	switch len(rule.schools) {
	case 1:
		return fmt.Sprintf("%d %s books", rule.books, rule.schools[0])
	case 3:
		return fmt.Sprintf("%s each in %s, %s and %s", books, rule.schools[0], rule.schools[1], rule.schools[2])
	}
	if rule.realms == 1 {
		return books + " in one realm"
	}
	return fmt.Sprintf("%s in each of %d realms", books, rule.realms)
}

func (r Retort) DependencyExplanation() string {
	if need := r.BookRequirement(); need != "" {
		return r.String() + " requires " + need + "."
	}
	return ""
}
