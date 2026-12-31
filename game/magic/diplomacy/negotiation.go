package diplomacy

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

type World interface {
	GetTurnNumber() uint64
	FindStacksOnContinent(x, y int, plane data.Plane, owner *player.Player) []*player.UnitStack
}

type negotiation struct {
	you, rival                *player.Player
	opinion, mirror           *player.Relationship
	turn, invading, defending int
}

func newNegotiation(you, rival *player.Player, year int, world World) negotiation {
	you.AwarePlayer(rival)
	rival.AwarePlayer(you)
	n := negotiation{you: you, rival: rival, opinion: you.PlayerRelations[rival], mirror: rival.PlayerRelations[you], turn: max(1, 12*(year-1400))}
	if world != nil {
		n.turn = int(world.GetTurnNumber())
		n.measureForces(world)
	}
	return n
}

// A computer can compare armies without establishing reciprocal contact.
func (n *negotiation) measureForces(world World) {
	if fort := n.rival.FindFortressCity(); fort != nil {
		army := func(p *player.Player) int {
			value := 0
			for _, s := range world.FindStacksOnContinent(fort.X, fort.Y, fort.Plane, p) {
				for _, u := range s.Units() {
					value += u.GetRawUnit().StrategicCost()
				}
			}
			return value
		}
		n.invading, n.defending = army(n.you), army(n.rival)
	}
}

func (n negotiation) militaryModifier(extortion bool) int {
	limit := 50
	if extortion {
		limit = 100
	}
	switch {
	case n.defending == 0:
		return limit
	case n.invading == 0:
		return -limit
	case n.defending > n.invading:
		return -50 - 100*n.defending/n.invading
	default:
		return -50 + 100*n.invading/n.defending
	}
}

type proposal int

const (
	pact proposal = iota
	alliance
	peace
	attackRival
	breakAlliance
)

func (n negotiation) difficulty(kind proposal, target *player.Player) (int, bool) {
	r := n.opinion
	switch kind {
	case pact:
		return 75, r.Treaty == data.TreatyNone && r.VisibleRelation > 10
	case alliance:
		return 125, r.Treaty != data.TreatyWar && r.Treaty != data.TreatyAlliance && r.VisibleRelation > 50
	case peace:
		return 60, r.Treaty == data.TreatyWar
	case attackRival, breakAlliance:
		if target == nil || target.Defeated || target.Banished || target.IsNeutral() || !n.you.IsAwareOf(target) {
			return 0, false
		}
		other := n.rival.PlayerRelations[target]
		if other == nil {
			return 0, false
		}
		if kind == attackRival {
			return 150 + other.VisibleRelation, r.Treaty != data.TreatyWar && other.Treaty != data.TreatyWar
		}
		return 175 + other.VisibleRelation, r.VisibleRelation > 24 && other.Treaty == data.TreatyAlliance
	}
	return 0, false
}

func (n negotiation) adjustInterests(penalty int) {
	n.opinion.TreatyInterest -= penalty
	n.opinion.TradeInterest -= penalty
	n.opinion.PeaceInterest -= penalty
}
func (n negotiation) impatient() bool {
	return lowestInterest(n.opinion) < -100
}
func (n negotiation) proposalScore(difficulty, roll int) int {
	r := n.opinion
	score := r.VisibleRelation + r.HiddenRelation + r.TreatyInterest + n.rival.Personality.Modifier() + n.militaryModifier(false) - difficulty + roll
	if r.Treaty == data.TreatyAlliance {
		score += 40
	}
	return score
}

type response struct {
	accepted bool
	gold     int
	spell    spellbook.Spell
}

func (n negotiation) consider(kind proposal, target *player.Player) response {
	difficulty, eligible := n.difficulty(kind, target)
	if !eligible {
		return response{}
	}
	var score int
	if kind == attackRival && n.opinion.Treaty == data.TreatyAlliance && n.you.PlayerRelations[target].Treaty == data.TreatyWar {
		// Asking an ally to join an existing war skips the ordinary test.
		if dice.IntN(8) < 4 {
			return response{accepted: true}
		}
		score = -1
	} else {
		score = n.proposalScore(difficulty, 1+dice.IntN(100))
		n.adjustInterests(10)
		n.opinion.TreatyInterest -= 21 + dice.IntN(30)
		if kind == peace {
			// Propose_Treaty collects two extra audience penalties even on refusal.
			n.adjustInterests(20)
		}
	}
	if score >= 0 {
		return response{accepted: true}
	}
	if score < -75 {
		return response{}
	}
	price := (2 + dice.IntN(8) + dice.IntN(8)) * n.turn / 25 * 25
	if price > n.you.Gold {
		price = 0
	}
	spells := offers(n.you, n.rival, n.turn, 1)
	if (price == 0 || score < -50) && len(spells) > 0 {
		return response{spell: spells[0]}
	}
	return response{gold: price}
}

func (n negotiation) sign(kind proposal, target *player.Player, answer response) bool {
	if _, ok := n.difficulty(kind, target); !ok {
		return false
	}
	switch {
	case answer.gold > 0:
		if answer.gold > n.you.Gold {
			return false
		}
		n.you.Gold -= answer.gold
		n.rival.AddGold(answer.gold)
	case answer.spell.Valid():
		if !n.you.CanOfferSpell(n.rival, answer.spell) {
			return false
		}
		n.rival.LearnSpell(answer.spell)
	case !answer.accepted:
		return false
	}
	switch kind {
	case pact:
		n.you.SignTreaty(n.rival, data.TreatyPact)
	case alliance:
		n.you.SignTreaty(n.rival, data.TreatyAlliance)
	case peace:
		n.you.SignTreaty(n.rival, data.TreatyNone)
	case attackRival:
		n.rival.DeclareWar(target)
	case breakAlliance:
		n.rival.BreakTreaty(target)
	}
	return true
}

// As in the DOS tribute menu the denominations depend on the recipient's
// treasury. Disable any quote that the giver cannot pay.
func tributeAmounts(reserve int) []int {
	// A loaded treasury can exceed the monthly closing balance. The
	// menu accepts up to 32,000 even though receipts stop at 30,000.
	whole := max(0, min(32_000, reserve)) / 25
	var choices []int
	for i := 1; i <= min(4, whole); i++ {
		choices = append(choices, i*max(4, whole)/4*25)
	}
	return choices
}

func (n negotiation) directChange(amount int) {
	n.opinion.VisibleRelation = max(-100, min(100, n.opinion.VisibleRelation+amount))
	n.mirror.VisibleRelation = n.opinion.VisibleRelation
}

func (n negotiation) giveGold(i, roll int) bool {
	options := tributeAmounts(n.rival.Gold)
	if i < 0 || i >= len(options) || n.you.Gold < options[i] {
		return false
	}
	n.you.Gold -= options[i]
	n.rival.AddGold(options[i])
	strength := 4 * (i + 1)
	if n.rival.LatestWizardPower().Army == 0 {
		strength = 8
	}
	n.directChange(strength * (i + 1) * roll / 10)
	return true
}

func (n negotiation) giveSpell(s spellbook.Spell) bool {
	if !n.you.CanOfferSpell(n.rival, s) {
		return false
	}
	n.rival.LearnSpell(s)
	n.opinion.Dialogue.SpellGift = s.Name
	factor := (100 - n.opinion.VisibleRelation) / 10
	if n.opinion.VisibleRelation < 0 {
		factor = 20
	}
	amount := factor * (2 + dice.IntN(8) + dice.IntN(8)) / 10
	n.directChange(amount)
	n.opinion.PeaceInterest = min(200, n.opinion.PeaceInterest+amount)
	n.opinion.HiddenRelation = min(30, n.opinion.HiddenRelation+3+dice.IntN(8))
	return true
}

func offers(from, to *player.Player, minimum, count int) []spellbook.Spell {
	list := from.ExchangeSpells(to, minimum, dice.IntN)
	return list[:min(count, len(list))]
}

type exchange struct {
	receive  spellbook.Spell
	payments []spellbook.Spell
}

func (n negotiation) exchanges() []exchange {
	var choices []exchange
	// The result of the exchange mood roll is never used in 1.31.
	dice.IntN(100)
	for i, s := range offers(n.rival, n.you, 0, 10) {
		// The counteroffer threshold is stored in one byte by DOS 1.31.
		price := int(uint8(n.you.SpellTradeValue(s)))
		if i < len(n.you.ExchangePrices) {
			n.you.ExchangePrices[i] = uint8(price)
		}
		payments := offers(n.you, n.rival, price, 4)
		if len(payments) > 0 && len(choices) < 5 {
			choices = append(choices, exchange{s, payments})
		}
	}
	if len(choices) > 0 {
		n.adjustInterests(10)
		n.opinion.TradeInterest -= 21 + dice.IntN(50)
	}
	return choices
}

// Closing the whole exchange costs interest even when no pair was available.
// A generous payment can overwrite trade interest, so cap it after that reaction.
func (n negotiation) finishExchange() {
	n.adjustInterests(30)
	n.opinion.TradeInterest = min(50, n.opinion.TradeInterest)
}

func (n negotiation) exchange(choice exchange, give spellbook.Spell) bool {
	if !slices.Contains(choice.payments, give) || !n.you.CanOfferSpell(n.rival, give) || !n.rival.CanOfferSpell(n.you, choice.receive) {
		return false
	}
	n.you.LearnSpell(choice.receive)
	n.rival.LearnSpell(give)
	if give.ResearchCost > choice.receive.ResearchCost {
		n.adjustInterests(20)
		n.rival.RewardSpellTrade(n.you)
	}
	return true
}

func (n negotiation) endAgreement() {
	n.you.BreakTreaty(n.rival)
	n.adjustInterests(100)
}

func (n negotiation) threaten(roll func(int) int) dialogue.Message {
	// The audience charges the human after any war or treaty reset.
	defer n.adjustInterests(100)
	r := n.opinion
	score := r.HiddenRelation + n.rival.Personality.Modifier() + n.militaryModifier(true) + 2 + roll(100) + roll(100)
	r.ActionStrength -= 1 + roll(5)
	r.Threats++
	n.directChange(-1 - roll(15))
	r.TreatyInterest = -120
	switch {
	case score < 0:
		n.you.DeclareWar(n.rival)
		return dialogue.Message{Group: dialogue.War}
	case score >= 200:
		if spells := offers(n.rival, n.you, 0, 1); len(spells) > 0 {
			r.PeaceCounter = 6 + roll(15)
			n.you.LearnSpell(spells[0])
			return dialogue.Message{Group: dialogue.TeachSpell, Subject: spells[0].Name}
		}
	case score >= 90:
		amount := (3 + roll(8)) * n.turn / 25 * 25
		if amount > n.rival.Gold {
			amount = n.rival.Gold / 4
		}
		if amount > 0 {
			r.PeaceCounter = 6 + roll(15)
			n.you.AddGold(amount)
			return dialogue.Message{Group: dialogue.PayGold, Gold: amount}
		}
	}
	return dialogue.Message{Group: dialogue.Defy}
}
