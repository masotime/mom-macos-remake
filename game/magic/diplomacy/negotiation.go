package diplomacy

import (
	"fmt"
	"math/rand/v2"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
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
		if fort := rival.FindFortressCity(); fort != nil {
			army := func(p *player.Player) int {
				value := 0
				for _, s := range world.FindStacksOnContinent(fort.X, fort.Y, fort.Plane, p) {
					for _, u := range s.Units() {
						if h, ok := u.(*hero.Hero); ok {
							value += h.BaseHireFee()
						} else {
							value += u.GetProductionCost()
						}
					}
				}
				return value
			}
			n.invading, n.defending = army(you), army(rival)
		}
	}
	return n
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
	r := n.opinion
	return min(r.PeaceInterest, r.TradeInterest, r.TreatyInterest) < -100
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
		if dice.IntN(2) == 0 {
			return response{accepted: true}
		}
		score = -1
	} else {
		score = n.proposalScore(difficulty, 1+dice.IntN(100))
		n.adjustInterests(10)
		n.opinion.TreatyInterest -= 21 + dice.IntN(30)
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
		if !canOffer(n.you, n.rival, answer.spell) {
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
	whole := max(0, min(30000, reserve)) / 25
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
	if !canOffer(n.you, n.rival, s) {
		return false
	}
	n.rival.LearnSpell(s)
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

func canOffer(from, to *player.Player, s spellbook.Spell) bool {
	return from.KnownSpells.Contains(s) && !to.KnownSpells.Contains(s) && to.Wizard.CanAcquireSpell(s)
}
func spellValue(to *player.Player, s spellbook.Spell) int {
	if !to.Wizard.CanAcquireSpell(s) {
		return -1
	}
	cost := s.ResearchCost
	switch {
	case to.KnownSpells.Contains(s):
		return 0
	case to.ResearchCandidateSpells.Contains(s):
		return cost - cost/10
	case to.ResearchPoolSpells.Contains(s):
		return cost
	default:
		return cost + cost/2
	}
}

func offers(from, to *player.Player, minimum, count int) []spellbook.Spell {
	var pool []spellbook.Spell
	for _, s := range from.KnownSpells.Spells {
		if !to.KnownSpells.Contains(s) && spellValue(to, s) >= minimum {
			pool = append(pool, s)
		}
	}
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	return pool[:min(count, len(pool))]
}

type exchange struct {
	receive  spellbook.Spell
	payments []spellbook.Spell
}

func (n negotiation) exchanges() []exchange {
	var choices []exchange
	for _, s := range offers(n.rival, n.you, 0, 10) {
		// The counteroffer threshold is stored in one byte by DOS 1.31.
		price := int(uint8(spellValue(n.you, s)))
		payments := offers(n.you, n.rival, price, 4)
		if len(payments) > 0 {
			choices = append(choices, exchange{s, payments})
		}
		if len(choices) == 5 {
			break
		}
	}
	if len(choices) > 0 {
		n.adjustInterests(10)
		n.opinion.TradeInterest -= 21 + dice.IntN(50)
	} else {
		n.adjustInterests(30)
	}
	return choices
}

func (n negotiation) exchange(choice exchange, give spellbook.Spell) bool {
	if !slices.Contains(choice.payments, give) || !canOffer(n.you, n.rival, give) || !canOffer(n.rival, n.you, choice.receive) {
		return false
	}
	n.you.LearnSpell(choice.receive)
	n.rival.LearnSpell(give)
	if give.ResearchCost > choice.receive.ResearchCost {
		n.adjustInterests(20)
		n.rival.AdjustDiplomaticRelation(n.you, 5)
	}
	return true
}

func (n negotiation) threaten() string {
	r := n.opinion
	score := r.HiddenRelation + n.rival.Personality.Modifier() + n.militaryModifier(true) + 2 + dice.IntN(100) + dice.IntN(100)
	n.directChange(-1 - dice.IntN(15))
	r.TreatyInterest = -120
	r.Threats++
	n.adjustInterests(100)
	switch {
	case score < 0:
		n.you.DeclareWar(n.rival)
		return "You have gone too far. We are at war."
	case score >= 200:
		if spells := offers(n.rival, n.you, 0, 1); len(spells) > 0 {
			r.PeaceCounter = 6 + dice.IntN(15)
			n.you.LearnSpell(spells[0])
			return fmt.Sprintf("I will teach you %s in exchange for peace.", spells[0].DisplayName())
		}
	case score >= 90:
		amount := (3 + dice.IntN(8)) * n.turn / 25 * 25
		if amount > n.rival.Gold {
			amount = n.rival.Gold / 4
		}
		if amount > 0 {
			r.PeaceCounter = 6 + dice.IntN(15)
			n.you.AddGold(amount)
			return fmt.Sprintf("Take %d gold and leave my people in peace.", amount)
		}
	}
	return "Your threats mean nothing to me."
}
