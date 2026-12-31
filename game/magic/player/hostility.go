package player

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
)

func (p Personality) WarModifier() int {
	if p < Maniacal || p > Peaceful {
		return 0
	}
	return [...]int{0, 40, 20, 10, 10, -40, -20}[p]
}

func (p *Player) postponeHostility() {
	p.HostilityReview = 16 + dice.IntN(10)
}

func (p *Player) AttackedBy(other *Player) {
	if other == nil || other == p || other.IsNeutral() || p.IsNeutral() {
		return
	}
	newContact := p.IsHuman() && !p.IsAwareOf(other)
	p.AwarePlayer(other)
	r := p.PlayerRelations[other]
	if newContact {
		r.Dialogue.Greeting = ContactMade
	}
	// This assignment can even lower a previous hostility level.
	switch r.Treaty {
	case data.TreatyAlliance:
		r.Hostility = HostilityNone
	case data.TreatyWar:
		r.Hostility = HostilityWarlike
	default:
		r.Hostility = HostilityAnnoyed
	}
	p.postponeHostility()
}

func (p *Player) ReviewHostility(turn uint64, others []*Player) {
	p.reviewHostility(turn, others, dice.IntN)
}

func (p *Player) reviewHostility(turn uint64, others []*Player, roll func(int) int) {
	if turn < 100 || p.IsHuman() || p.IsNeutral() {
		return
	}
	p.HostilityReview--
	if p.HostilityReview > 0 {
		return
	}
	p.HostilityReview = 16 + roll(10)
	for _, other := range others {
		if other == p || other.IsNeutral() {
			continue
		}
		r, ok := p.GetDiplomaticRelation(other)
		if !ok {
			continue
		}
		r.Hostility = HostilityNone
		if other.Defeated {
			continue
		}
		// The original tests the acting wizard's own slot 90 here.
		if r.Treaty == data.TreatyWar || p.CastingSpell.Name == "Fire Elemental" {
			r.Hostility = HostilityWarlike
			chance := 0
			switch p.Personality {
			case Maniacal:
				chance = 4
			case Ruthless:
				chance = 2
			case Chaotic, Lawful, Peaceful:
				chance = 1
			}
			if chance > 0 && roll(10) < chance {
				r.Hostility = HostilityJihad
			}
			continue
		}
		mastery := other.CastingSpell.IsSpellOfMastery()
		if p.ProtectedFrom(other) && !mastery {
			continue
		}
		chance := (100 - r.VisibleRelation) / 4
		if r.VisibleRelation < 0 {
			chance = 50 - r.VisibleRelation/2
		}
		adjustment := p.Personality.WarModifier()
		if p.Personality == Lawful && r.HiddenRelation < 0 {
			adjustment = -adjustment
		}
		// DOS adds the signed hidden opinion even when it is positive.
		chance += adjustment + r.HiddenRelation
		if mastery {
			chance += 50
		}
		if roll(100)+1 < chance {
			r.Hostility = HostilityAnnoyed
			if roll(100)+1 < chance && roll(100)+1 < chance {
				r.Hostility = HostilityWarlike
			}
		}
	}
}
