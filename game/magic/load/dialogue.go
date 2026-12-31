package load

import (
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

const finalWar = 4

func importedTreaty(code int8) data.TreatyType {
	switch code {
	case 1:
		return data.TreatyPact
	case 2:
		return data.TreatyAlliance
	case 3, finalWar:
		return data.TreatyWar
	}
	return data.TreatyNone
}

// Resolve the original indices before cities and spells are reordered.
// Some data fields are shared by messages that never occur in a new game.
func (d *DiplomacyData) dialogueState(j int, players []*player.Player, cities []CityData, spells spellbook.Spells) player.DialogueState {
	wizard := func(i int) string {
		if i >= 0 && i < len(players) && players[i] != nil {
			return players[i].Wizard.Name
		}
		return ""
	}
	spell := func(id int16) string {
		if id > 0 {
			return spells.FindById(int(id)).Name
		}
		return ""
	}
	message := func(group dialogue.Group) dialogue.Message {
		if group == 0 || group > dialogue.NearCity {
			return dialogue.Message{}
		}
		m := dialogue.Message{Group: group}
		switch group {
		case dialogue.Bounty:
			m.Subject, m.Gold = wizard(int(d.ProposedEnemy[j])), int(d.ProposedGold[j])
		case 6:
			m.Subject = wizard(int(d.Spell[j]))
		case 11, 26, 35, 63:
			m.Subject = units.FromRoster(int(d.Spell[j])).Name
		case 3, dialogue.Enchantment, dialogue.CitySpell, 27, 28, 36, 37, 64, 65:
			m.Subject = spell(d.Spell[j])
		case dialogue.DemandBreak, dialogue.JoinWar:
			m.Subject = wizard(int(d.WarRequestTarget[j]))
		case dialogue.DropAlly:
			m.Subject = wizard(int(d.BreakAllianceTarget[j]))
		case dialogue.OfferTrade:
			m.Subject = spell(d.ExchangeWanted[j])
		case 50:
			m.Gold = int(d.ProposedGold[j])
		case dialogue.RememberGift:
			m.Subject = spell(d.TributeSpell[j])
		}
		switch group {
		case dialogue.CityAttack, dialogue.CitySpell, 24, 28, 33, 37, 61, dialogue.NearCity:
			if index := int(d.City[j]); index < len(cities) {
				c := cities[index]
				m.City = string(firstNonZero(c.Name))
				if c.Size == 0 {
					m.CitySize = "Outpost"
				} else if c.Size >= 1 && c.Size <= 5 {
					m.CitySize = city.CitySize(c.Size - 1).String()
				}
			}
		}
		return m
	}
	state := player.DialogueState{
		FinalWar:     d.DiplomacyStatus[j] == finalWar,
		Pending:      message(dialogue.Group(d.Action[j])),
		Reply:        message(dialogue.Group(d.ReplyMessage[j])),
		BrokenTreaty: importedTreaty(d.BrokenTreaty[j]),
		SpellGift:    spell(d.TributeSpell[j]),
	}
	switch d.ContactProgress[j] {
	case 0:
		if d.Contacted[j] == 1 {
			state.Greeting = player.ContactMade
		}
	case 1:
		state.Greeting = player.GreetingDue
	}
	if d.PendingProposal[j] != 0 {
		state.Bounty = message(dialogue.Bounty)
	}
	return state
}
