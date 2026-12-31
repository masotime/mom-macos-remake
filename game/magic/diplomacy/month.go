package diplomacy

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/player"
)

// Queue once, after diplomatic growth. In 1.31 contact clears any
// agreement made before this pass. A declaration at first contact has
// already advanced the state, so that war survives.
func queueGreetings(human *player.Player) {
	for rival, r := range human.PlayerRelations {
		if r.Dialogue.Greeting != player.ContactMade || r.Dialogue.FinalWar {
			continue
		}
		r.Dialogue.Greeting = player.GreetingDue
		r.Treaty = data.TreatyNone
		if other := rival.PlayerRelations[human]; other != nil {
			other.Treaty = data.TreatyNone
		}
	}
}

type monthlyAction uint8

const (
	silent monthlyAction = iota
	introduce
	reward
	keepMessage
	weighWarOrPeace
	proposeTerms
)

// Choose_Diplomacy_Messages, before testing spontaneous war and borders.
// The double weight on visible relations and the *strict* die cutoffs
// are intentional. In particular a friendly wizard rarely makes an offer.
func chooseAction(r *player.Relationship, p player.Personality, roll func(int) int) monthlyAction {
	if r.Dialogue.FinalWar {
		return silent
	}
	if r.Dialogue.Greeting == player.GreetingDue {
		return introduce
	}
	if r.Dialogue.Bounty.Group != 0 {
		return reward
	}
	switch r.Dialogue.Pending.Group {
	case dialogue.Withdraw, dialogue.War, dialogue.Whim, dialogue.EndOfPeace:
		return keepMessage
	}
	if mood(r, p)+r.VisibleRelation >= -100 {
		return silent
	}
	chance := 2 * r.ActionStrength
	if chance < 0 {
		if r.Threats > 0 || 1+roll(75) < -chance {
			return weighWarOrPeace
		}
		return silent
	}
	if r.Treaty == data.TreatyWar && 31+roll(100) < r.PeaceInterest {
		return weighWarOrPeace
	}
	if r.Threats == 0 {
		chance += 3
	}
	if 1+roll(100) < chance && roll(4) == 0 {
		if r.Threats > 0 {
			r.Threats = 0
			return keepMessage
		}
		return proposeTerms
	}
	// The ally can consider a target, but 1.31 always clears the
	// message here. It never actually asks for war on that wizard.
	if r.Treaty == data.TreatyAlliance {
		roll(10)
	}
	return silent
}

func responseToPlayer(human, rival *player.Player, turn int, roll func(int) int) *Envoy {
	r := human.PlayerRelations[rival]
	switch chooseAction(r, rival.Personality, roll) {
	case silent:
		r.SetMessage(dialogue.Message{})
	case introduce:
		r.Dialogue.Greeting = player.GreetingDone
		personality := rival.Personality
		if personality < player.Maniacal || personality > player.Peaceful {
			personality = player.Aggressive
		}
		r.SetMessage(dialogue.Message{Group: dialogue.Introduction + dialogue.Group(personality-player.Maniacal)})
	case reward:
		r.SetMessage(r.Dialogue.Bounty)
	case weighWarOrPeace:
		if offer := considerIncident(human, rival, turn, roll); offer != nil {
			return offer
		}
	case proposeTerms:
		if !rival.IsAwareOf(human) {
			r.SetMessage(dialogue.Message{})
		} else if r.Dialogue.Pending.Group == 0 || roll(2) != 0 {
			if offer := positiveEnvoy(human, rival, roll); offer != nil {
				if !offer.wanted.Valid() {
					offer.incentive(human, turn, roll)
				}
				return offer.queue(human)
			}
		}
	}
	if msg := r.Dialogue.Pending; msg.Group != 0 {
		return &Envoy{Rival: rival, Message: msg}
	}
	return nil
}

// A failed roll retains the specific complaint. A declaration or a
// successful peace proposal replaces it, including during a truce.
func considerIncident(human, rival *player.Player, turn int, roll func(int) int) *Envoy {
	r := human.PlayerRelations[rival]
	switch {
	case r.ActionStrength == 0:
		r.SetMessage(dialogue.Message{})
	case r.Treaty != data.TreatyWar:
		respondToOffense(human, rival, r.ActionStrength, roll)
		if r.Treaty == data.TreatyWar {
			r.SetMessage(dialogue.Message{Group: dialogue.War})
		}
	case r.HiddenRelation+r.VisibleRelation+rival.Personality.Modifier()+1+roll(100)+r.PeaceInterest >= 50 && roll(8) == 0:
		offer := &Envoy{Rival: rival, treaty: data.TreatyNone}
		offer.incentive(human, turn, roll)
		return offer.queue(human)
	}
	return nil
}

// Peace reverses the population ratio and skips the personality and
// one-in-eight checks used for a pact or alliance. A zero denominator
// omits the incentive instead of crashing on small kingdoms.
func (e *Envoy) incentive(human *player.Player, turn int, roll func(int) int) {
	size, other := populationRating(e.Rival), populationRating(human)
	if e.treaty == data.TreatyNone {
		if other == 0 || 1+roll(100) > size*30/other {
			return
		}
	} else if size == 0 || e.Rival.Personality <= player.Ruthless || 1+roll(100) > other*30/size || roll(8) != 0 {
		return
	}
	if roll(4) != 0 {
		e.gold = (size/(2+roll(3)) + turn) / 25 * 25
	} else if spells := e.Rival.ExchangeSpells(human, 0, roll); len(spells) > 0 {
		e.spell = spells[0]
	}
}
