package player

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
)

// Zero is reserved for human players, raiders and saves predating AI traits.
type Personality int

const (
	PersonalityUnset Personality = iota
	Maniacal
	Ruthless
	Aggressive
	Chaotic
	Lawful
	Peaceful
)

func (p Personality) String() string {
	if p < Maniacal || p > Peaceful {
		return ""
	}
	return [...]string{"", "Maniacal", "Ruthless", "Aggressive", "Chaotic", "Lawful", "Peaceful"}[p]
}
func (p Personality) Modifier() int {
	if p < Maniacal || p > Peaceful {
		return 20
	}
	return (int(p) - 1) * 10
}

type Objective int

const (
	ObjectiveUnset Objective = iota
	Pragmatist
	Militarist
	Theurgist
	Perfectionist
	Expansionist
)

func (o Objective) String() string {
	if o < Pragmatist || o > Expansionist {
		return ""
	}
	return [...]string{"", "Pragmatist", "Militarist", "Theurgist", "Perfectionist", "Expansionist"}[o]
}

// PrimaryRealm breaks book ties in DOS realm order regardless of how a
// preset, imported wizard or the book picker orders its nonempty shelves.
func PrimaryRealm(w setup.WizardCustom) data.MagicType {
	result := data.NatureMagic
	for _, school := range []data.MagicType{data.SorceryMagic, data.ChaosMagic, data.LifeMagic, data.DeathMagic} {
		if w.MagicLevel(school) > w.MagicLevel(result) {
			result = school
		}
	}
	return result
}

// InitialRealms records the two schools consulted by the 1.31 AI.
// The secondary search starts with Nature even when Nature is first.
func InitialRealms(w setup.WizardCustom) [2]data.MagicType {
	first := PrimaryRealm(w)
	second := data.NatureMagic
	for _, r := range []data.MagicType{data.SorceryMagic, data.ChaosMagic, data.LifeMagic, data.DeathMagic} {
		if first != r && w.MagicLevel(r) > w.MagicLevel(second) {
			second = r
		}
	}
	if w.MagicLevel(second) == 0 {
		second = first
	}
	return [2]data.MagicType{first, second}
}

func traitWeights(w setup.WizardCustom) ([7]int, [6]int) {
	var p [7]int
	var o [6]int
	school := PrimaryRealm(w)
	switch school {
	case data.NatureMagic:
		p = [7]int{0, 0, 1, 1, 1, 5, 2}
		o = [6]int{0, 0, 2, 2, 4, 2}
	case data.SorceryMagic:
		p = [7]int{0, 1, 2, 3, 1, 2, 1}
		o = [6]int{0, 0, 1, 4, 2, 3}
	case data.ChaosMagic:
		p = [7]int{0, 1, 2, 2, 5, 0, 0}
		o = [6]int{0, 0, 3, 2, 2, 3}
	case data.LifeMagic:
		p = [7]int{0, 0, 1, 2, 0, 2, 5}
		o = [6]int{0, 0, 2, 3, 4, 1}
	case data.DeathMagic:
		p = [7]int{0, 3, 3, 2, 1, 1, 0}
		o = [6]int{0, 0, 4, 1, 1, 4}
	}
	for _, retort := range w.Retorts {
		switch retort {
		case data.RetortWarlord:
			p[Ruthless] += 2
			p[Aggressive] += 3
			o[Militarist] += 2
			o[Expansionist] += 3
		case data.RetortChaosMastery:
			p[Chaotic] += 3
			o[Theurgist]++
		case data.RetortNatureMastery:
			p[Lawful] += 3
			o[Theurgist]++
		case data.RetortInfernalPower:
			p[Maniacal] += 4
		case data.RetortDivinePower:
			p[Peaceful] += 4
		case data.RetortChanneler:
			p[Aggressive] += 2
		case data.RetortAlchemy:
			o[Perfectionist] += 2
		case data.RetortArchmage:
			o[Theurgist] += 4
		case data.RetortMyrran:
			o[Expansionist] += 4
		case data.RetortConjurer:
			o[Militarist] += 3
		}
	}
	if school == data.LifeMagic {
		p[Maniacal] = 0
	}
	if school == data.DeathMagic {
		p[Peaceful] = 0
	}
	return p, o
}

func chooseTrait(weights []int) int {
	total := 0
	for _, w := range weights {
		total += w
	}
	n := dice.IntN(total)
	for i, w := range weights {
		if n < w {
			return i
		}
		n -= w
	}
	return 0
}

// Roll once at creation. Later rewards do not reroll a wizard's nature.
func (p *Player) RollTraits() {
	if p.IsHuman() || p.IsNeutral() {
		return
	}
	ps, os := traitWeights(p.Wizard)
	p.Personality = Personality(chooseTrait(ps[:]))
	p.Objective = Objective(chooseTrait(os[:]))
}
