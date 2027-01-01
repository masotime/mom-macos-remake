package diplomacy

import (
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

type DiplomaticWorld interface {
	World
	GetMap(data.Plane) *maplib.Map
	GetDifficulty() data.DifficultySetting
}

// Compile all proposals before presenting the first audience.
// An offer cannot spend or teach anything until the human accepts it.
type Envoy struct {
	Rival    *player.Player
	Message  dialogue.Message
	treaty   data.TreatyType
	gold     int
	spell    spellbook.Spell
	wanted   spellbook.Spell
	payments []spellbook.Spell
	wizards  []*player.Player
}

func (e *Envoy) terms() dialogue.Message {
	if e.wanted.Valid() {
		return dialogue.Message{Group: dialogue.OfferTrade, Subject: e.wanted.Name}
	}
	switch e.treaty {
	case data.TreatyPact:
		return dialogue.Message{Group: dialogue.OfferPact}
	case data.TreatyAlliance:
		return dialogue.Message{Group: dialogue.OfferAlliance}
	default:
		return dialogue.Message{Group: dialogue.OfferPeace}
	}
}

func (e *Envoy) queue(human *player.Player) *Envoy {
	e.Message = e.terms()
	human.PlayerRelations[e.Rival].SetMessage(e.Message)
	return e
}

func (e *Envoy) proposal() bool {
	// Don't turn an incomplete notice from an imported save into a
	// different bargain. Normal proposals carry their actual terms.
	return e.Message.Group == 0 || e.Message.Group == dialogue.Bounty || e.Message == e.terms()
}

func active(p *player.Player) bool {
	return p != nil && !p.IsNeutral() && !p.Banished && !p.Defeated && p.FindFortressCity() != nil
}

func populationRating(p *player.Player) int {
	pop := 0
	for _, c := range p.Cities {
		pop += c.Citizens()
	}
	return pop / 10
}

// WIZARDS.EXE 0x67B55 and 0x67B94 use identical thresholds.
// An existing alliance can therefore turn into a pact.
func computerTreaty(current data.TreatyType, score int) data.TreatyType {
	if score <= 150 {
		return current
	}
	if current == data.TreatyAlliance {
		return data.TreatyPact
	}
	return data.TreatyAlliance
}

func betweenComputers(a, b *player.Player, world DiplomaticWorld, roll func(int) int) {
	difficulty := int(world.GetDifficulty())
	r := a.PlayerRelations[b]
	score := r.HiddenRelation + r.VisibleRelation + b.Personality.Modifier() + 1 + roll(100) + (4+roll(5))*difficulty
	switch r.Treaty {
	case data.TreatyPact:
		score += 10
	case data.TreatyAlliance:
		score += 20
	}
	next := computerTreaty(r.Treaty, r.TreatyInterest+score)
	if next != r.Treaty {
		a.SignTreaty(b, next)
	}
	// The 1.31 bilateral spell trade gives each participant a spell they
	// already know. Avoid changing either player's research pool here.
	if roll(20) == 0 {
		b.AdjustDiplomaticRelation(a, 6+roll(5), world.GetTurnNumber(), difficulty)
	}
	if r.Treaty == data.TreatyWar && r.PeaceInterest > 100 {
		a.SignTreaty(b, data.TreatyNone)
	}
	r.TradeInterest -= 30
	r.TreatyInterest -= 30
	r.PeaceInterest -= 30
}

func warCount(p *player.Player) int {
	n := 0
	for other, r := range p.PlayerRelations {
		if r.Treaty == data.TreatyWar && !other.IsNeutral() {
			n++
		}
	}
	return n
}

func moveTowardsWar(target, rival *player.Player, difficulty int, roll func(int) int) {
	r := target.PlayerRelations[rival]
	if r.PeaceCounter > 0 {
		return
	}
	if r.Treaty != data.TreatyAlliance && r.Treaty != data.TreatyPact {
		if target.IsHuman() {
			group := dialogue.War
			if r.VisibleRelation >= 0 {
				group = dialogue.EndOfPeace
			}
			r.SetMessage(dialogue.Message{Group: group})
			r.ActionStrength = 10000
		}
		rival.DeclareWar(target)
		return
	}
	if difficulty < 2 {
		return
	}
	expansion := rival.Objective == player.Expansionist
	if (r.Treaty == data.TreatyAlliance && (roll(4) == 0 || roll(2) == 0 && expansion)) ||
		(r.Treaty == data.TreatyPact && (roll(2) == 0 || expansion)) {
		if target.IsHuman() {
			r.SetMessage(dialogue.Message{Group: dialogue.Withdraw})
			r.ActionStrength = 10000
		}
		rival.BreakTreaty(target)
		r.VisibleRelation = min(30, r.VisibleRelation)
		rival.PlayerRelations[target].VisibleRelation = r.VisibleRelation
	}
}

func needForWar(world DiplomaticWorld, human, target, rival *player.Player, roll func(int) int) {
	r := target.PlayerRelations[rival]
	if r == nil || r.Treaty == data.TreatyWar || r.PeaceCounter > 0 || target.IsHuman() && world.GetTurnNumber() < 100 {
		return
	}
	level := int(world.GetDifficulty())
	if rival.Personality == player.Chaotic && roll(300) < level {
		if target.IsHuman() {
			r.SetMessage(dialogue.Message{Group: dialogue.Whim})
			r.ActionStrength = 2000
		}
		rival.DeclareWar(target)
	} else {
		// The military, alliance and opinion checks are independent. An
		// earlier attempt can fail or just dissolve a pact, leaving the
		// next check free to act on the new treaty status.
		for i := range 2 {
			if roll(20) != 0 {
				continue
			}
			if i == 0 && (rival.Personality == player.Lawful || (rival.Objective != player.Militarist && rival.Objective != player.Expansionist)) {
				continue
			}
			n := negotiation{you: target, rival: rival}
			n.measureForces(world)
			if n.militaryModifier(true)+r.VisibleRelation+r.HiddenRelation+rival.Personality.Modifier() <= -150 {
				moveTowardsWar(target, rival, level, roll)
			}
		}
	}
	for _, ally := range human.GetKnownPlayers() {
		if !hasTreaty(human, ally, data.TreatyWar) || ally == rival || human.PlayerRelations[ally].Dialogue.FinalWar {
			continue
		}
		if partner := rival.PlayerRelations[ally]; partner != nil && partner.Treaty == data.TreatyAlliance && roll(10) == 0 && !hasTreaty(rival, target, data.TreatyAlliance) {
			moveTowardsWar(target, rival, level, roll)
		}
	}
	if level >= 2 && warCount(human) < level && r.VisibleRelation < -30 && roll(15) < -r.VisibleRelation/10 {
		moveTowardsWar(target, rival, level, roll)
	}
}

// A formation at an open tower can threaten cities on either plane.
// Use wrapped Chebyshev distance. Workers and settlers do not count.
func threatenedCity(world DiplomaticWorld, owner, visitor *player.Player) *city.City {
	// The first qualifying city in slot order supplies the name. Imported
	// towns retain their old slots in Founded, even across ownership changes.
	towns := owner.GetCities()
	for _, stack := range visitor.Stacks {
		soldiers := false
		for _, u := range stack.Units() {
			if !u.HasAbility(data.AbilityCreateOutpost) && !u.HasAbility(data.AbilityConstruction) {
				soldiers = true
				break
			}
		}
		if !soldiers {
			continue
		}
		board := world.GetMap(stack.Plane())
		if board == nil {
			continue
		}
		for _, city := range towns {
			if city.Plane != stack.Plane() && !board.HasOpenTower(stack.X(), stack.Y()) {
				continue
			}
			dx, dy := board.XDistance(city.X, stack.X()), city.Y-stack.Y()
			if max(dx, -dx, dy, -dy) < 3 {
				return city
			}
		}
	}
	return nil
}

// 1.31 routes even the first warning through Change_Relations. A small
// penalty can round to zero or lose to an earlier reaction. The warning
// counter advances either way.
func borderIncident(world DiplomaticWorld, rival, visitor *player.Player, town *city.City, roll func(int) int) {
	r := visitor.PlayerRelations[rival]
	if r.Treaty == data.TreatyWar {
		return
	}
	if town == nil {
		r.WarningCounter = 0
		return
	}
	turn, difficulty := world.GetTurnNumber(), int(world.GetDifficulty())
	warn := func(group dialogue.Group, loss int) {
		rival.ReactToIncident(visitor, dialogue.Message{Group: group, City: town.Name}, -loss, turn, difficulty)
	}
	if r.Treaty == data.TreatyPact || r.Treaty == data.TreatyAlliance {
		switch r.WarningCounter {
		case 0:
			warn(dialogue.NearCity, 1+roll(5))
			r.WarningCounter = 1
		case 1:
			r.WarningCounter = 2
		default:
			r.WarningCounter = 0
			warn(dialogue.Broken, 5)
			rival.BreakTreaty(visitor)
			visitor.BreakTreaty(rival)
		}
		return
	}
	r.WarningCounter = 0
	if roll(100) < 5 {
		loss := 1 + roll(5)
		if roll(5) == 0 {
			warn(dialogue.NearCity, loss)
		} else {
			rival.AdjustDiplomaticRelation(visitor, -loss, turn, difficulty)
		}
	}
}

func positiveEnvoy(human, rival *player.Player, roll func(int) int) *Envoy {
	r := human.PlayerRelations[rival]
	score := r.HiddenRelation + r.VisibleRelation + rival.Personality.Modifier()
	var proposal *Envoy
	if r.Treaty == data.TreatyNone && r.VisibleRelation > 15 && score+1+roll(100)+r.TreatyInterest >= 50 {
		proposal = &Envoy{Rival: rival, treaty: data.TreatyPact}
	}
	if (r.Treaty == data.TreatyPact || proposal != nil) && r.VisibleRelation > 50 && score+1+roll(100)+r.TreatyInterest >= 100 {
		proposal = &Envoy{Rival: rival, treaty: data.TreatyAlliance}
	}
	if proposal != nil {
		return proposal
	}
	// Before trying a trade, 1.31 sometimes prices a request to
	// attack an unknown enemy. It discards the request but the rolls
	// affect which offer and spells the player sees next.
	for other, relation := range rival.PlayerRelations {
		if other != human && !other.IsNeutral() && relation.Treaty == data.TreatyWar && !human.IsAwareOf(other) {
			if roll(10) == 0 && len(rival.ExchangeSpells(human, 0, roll)) == 0 {
				roll(3)
			}
			break
		}
	}
	if score+1+roll(100) >= 25 {
		if offer, found := rivalExchange(human, rival, roll); found {
			return offer
		}
	}
	if r.VisibleRelation > 0 && r.Treaty == data.TreatyNone && populationRating(human) > populationRating(rival) {
		return &Envoy{Rival: rival, treaty: data.TreatyPact}
	}
	return nil
}

// A qualifying spell outside the six candidates still rules out a fallback pact.
func rivalExchange(human, rival *player.Player, roll func(int) int) (*Envoy, bool) {
	r := human.PlayerRelations[rival]
	modifier := r.TradeInterest
	if modifier > 0 {
		modifier = min(30, modifier/5)
	}
	if r.Treaty == data.TreatyAlliance {
		modifier += 25
	}
	// 1.31 includes the interest adjustment and -125 twice.
	value := r.HiddenRelation + r.VisibleRelation/2 + rival.Personality.Modifier() + 2*modifier - 250 + 1 + roll(100)
	divisor := 100 - value
	if value >= 0 {
		divisor = max(50, 20000/(value+200))
	}
	wants := human.ExchangeSpells(rival, 0, roll)
	if len(wants) == 0 {
		return nil, false
	}
	threshold := int(uint8(100 * int(uint8(rival.SpellTradeValue(wants[0]))) / divisor))
	human.ExchangePrices[0] = uint8(threshold)
	// The minimum uses the full cost. The second comparison uses a
	// byte. Any match spends both interests, but only matches among
	// the first six candidates can fill the four menu slots.
	found := false
	var payments []spellbook.Spell
	for i, s := range rival.ExchangeSpells(human, threshold, roll) {
		if int(uint8(human.SpellTradeValue(s))) <= threshold {
			found = true
			if i < 6 && len(payments) < 4 {
				payments = append(payments, s)
			}
		}
	}
	if !found {
		return nil, false
	}
	r.TradeInterest = 0
	rival.PlayerRelations[human].TradeInterest = 0
	if len(payments) == 0 {
		return nil, true
	}
	return &Envoy{Rival: rival, wanted: wants[0], payments: payments}, true
}

// A sufficiently angry response to an incident normally starts with a
// warning. At -75 opinion even the first response goes straight to war.
func respondToOffense(human, rival *player.Player, strength int, roll func(int) int) {
	r := human.PlayerRelations[rival]
	if r.VisibleRelation <= -75 {
		rival.DeclareWar(human)
		return
	}
	mood := r.HiddenRelation + r.VisibleRelation + rival.Personality.Modifier()
	if mood+r.TreatyInterest-(1+roll(100)) > -100 {
		return
	}
	r.Threats++
	if r.Threats == 1 {
		return
	}
	if r.Threats == 2 && r.Treaty != data.TreatyNone {
		rival.BreakTreaty(human)
		return
	}
	if 1+roll(100) < -(strength + rival.Personality.Modifier()/2) {
		rival.DeclareWar(human)
		r.Threats = 1
	}
}

// Player numbers in the DOS diplomacy loops visit each ordered pair.
func computerDiplomacy(world DiplomaticWorld, players []*player.Player, roll func(int) int) {
	human := players[0]
	level := int(world.GetDifficulty())
	for _, a := range players {
		if !active(a) || a.IsHuman() {
			continue
		}
		for _, b := range players {
			if a == b || !active(b) || b.IsHuman() || roll(max(1, 15-2*level)) != 0 || !a.IsAwareOf(b) {
				continue
			}
			betweenComputers(a, b, world, roll)
			breakConflictingAlliances(players)
			needForWar(world, human, a, b, roll)
			borderIncident(world, b, a, threatenedCity(world, b, a), roll)
		}
	}
	joinWars(players)
}

func Negotiate(world DiplomaticWorld, players []*player.Player) []*Envoy {
	if len(players) < 2 {
		return nil
	}
	human := players[0]
	if human.IsHuman() {
		queueGreetings(human)
	}
	if human.Banished || human.CastingSpell.Name == "Spell of Return" {
		return nil
	}
	computerDiplomacy(world, players, dice.IntN)
	if !human.IsHuman() || !active(human) {
		return nil
	}
	player.ClampTreatyInterests(players)
	var events []*Envoy
	for _, rival := range players[1:] {
		r := human.PlayerRelations[rival]
		if r == nil || !active(rival) || r.Dialogue.FinalWar {
			continue
		}
		envoy := responseToPlayer(human, rival, int(world.GetTurnNumber()), dice.IntN)
		if envoy == nil {
			needForWar(world, human, human, rival, dice.IntN)
			if r.Dialogue.Pending.Group == 0 {
				borderIncident(world, rival, human, threatenedCity(world, rival, human), dice.IntN)
			}
			if r.Dialogue.Pending.Group != 0 {
				envoy = &Envoy{Rival: rival, Message: r.Dialogue.Pending}
			}
		}
		if envoy != nil && envoy.Message.Group != dialogue.Thanks && envoy.Message.Group != dialogue.RememberGift {
			envoy.wizards = players
			events = append(events, envoy)
		}
	}
	return events
}

// The order of declarations matters when one ally joins several wars.
func joinWars(players []*player.Player) {
	for _, a := range players {
		if !active(a) || a.IsHuman() {
			continue
		}
		for _, b := range players {
			if !hasTreaty(a, b, data.TreatyAlliance) || b.IsHuman() || !active(b) {
				continue
			}
			for _, c := range players {
				if c != a && c != b && !c.IsHuman() && active(c) && hasTreaty(c, a, data.TreatyWar) && !hasTreaty(c, b, data.TreatyWar) {
					b.DeclareWar(c)
				}
			}
		}
	}
}

func hasTreaty(a, b *player.Player, kind data.TreatyType) bool {
	r := a.PlayerRelations[b]
	return r != nil && r.Treaty == kind
}

// 1.31 checks the whole group after each computer meeting. Both allies
// must be later in player order than the wizard in the middle (B163).
func breakConflictingAlliances(wizards []*player.Player) {
	for i, middle := range wizards {
		if middle.IsHuman() || middle.IsNeutral() {
			continue
		}
		for _, a := range wizards[i+1:] {
			if a.IsHuman() || !hasTreaty(middle, a, data.TreatyAlliance) {
				continue
			}
			for _, b := range wizards[i+1:] {
				if !b.IsHuman() && hasTreaty(a, b, data.TreatyWar) && hasTreaty(middle, b, data.TreatyAlliance) {
					middle.BreakTreaty(a)
					middle.BreakTreaty(b)
					break
				}
			}
		}
	}
}

func (m *audienceMenu) welcome(e *Envoy) {
	if !e.proposal() {
		m.pause(m.line(e.Message), m.exit, true)
		return
	}
	// Recheck alliances at the audience, since an earlier envoy can
	// change them. DOS asks about the last conflicting ally in slot order.
	var ally *player.Player
	for _, other := range e.wizards {
		if other != m.rival && hasTreaty(m.you, other, data.TreatyAlliance) && hasTreaty(m.rival, other, data.TreatyWar) {
			ally = other
		}
	}
	if ally != nil {
		request := dialogue.Message{Group: dialogue.DemandBreak, Subject: ally.Wizard.Name}
		m.askTerms(e, request, func(promised bool) {
			m.you.BreakTreaty(ally)
			m.incomingOffer(e, promised)
		}, func() {
			dice.IntN(6) // DOS rolls a penalty, then overwrites it with Hate.
			m.opinion.VisibleRelation, m.mirror.VisibleRelation = -100, -100
			m.adjustInterests(10)
			m.exit()
		})
		return
	}
	m.incomingOffer(e, false)
}

// DOS runs Get_Proposal_Reply for both the alliance condition and
// the treaty. Each can prompt for the same incentive after a refusal.
// Report whether it was promised, leaving payment to the final agreement.
func (m *audienceMenu) askTerms(e *Envoy, msg dialogue.Message, accept func(bool), refuse func()) {
	options := m.prompts.Options()
	yes, no := options.Accept, options.Reject
	if msg.Group == dialogue.DemandBreak {
		yes, no = options.Agree, options.Cancel
	}
	m.question(m.line(msg))
	m.AddItem(yes, true, func() { accept(false) })
	m.addExit(no, func() {
		if e.gold <= 0 && !e.spell.Valid() {
			refuse()
			return
		}
		m.question(m.prompts.IncentiveLine(e.gold, e.spell.Name, dice.IntN))
		m.AddItem(yes, true, func() { accept(true) })
		m.addExit(no, refuse)
	})
}

func (m *audienceMenu) incomingOffer(e *Envoy, promised bool) {
	// A proposal may include several pages and a second offer. Charge
	// the audience once, on the final answer, including a refusal.
	finish := func() {
		m.adjustInterests(10)
		switch {
		case e.Message.Group == dialogue.Bounty:
			// This unused proposal has no extra cost in 1.31.
		case e.wanted.Valid():
			m.opinion.TradeInterest -= 21 + dice.IntN(30)
		case e.treaty == data.TreatyNone:
			m.opinion.PeaceInterest -= 51 + dice.IntN(50)
		default:
			m.opinion.TreatyInterest -= 21 + dice.IntN(30)
		}
		m.exit()
	}
	if e.Message.Group == dialogue.Bounty {
		// DOS allows acknowledgement, with no choice to take the bounty.
		m.pause(m.line(e.Message), finish, false)
		return
	}
	if e.wanted.Valid() {
		m.pause(m.line(e.terms()), func() { m.welcomeExchange(e, finish) }, false)
		return
	}
	m.askTerms(e, e.terms(), func(extra bool) {
		if promised || extra {
			if e.gold > 0 {
				// As with tribute obtained by threats, DOS credits the
				// amount quoted without debiting the rival's treasury.
				m.you.AddGold(e.gold)
			}
			if e.spell.Valid() && m.rival.CanOfferSpell(m.you, e.spell) {
				m.you.LearnSpell(e.spell)
			}
		}
		m.you.SignTreaty(m.rival, e.treaty)
		if e.treaty == data.TreatyNone {
			// This bonus is specific to accepting the other wizard's peace offer.
			if m.opinion.VisibleRelation < 80 {
				m.directChange(20)
			}
			m.adjustInterests(20)
		}
		finish()
	}, finish)
}

func (m *audienceMenu) welcomeExchange(e *Envoy, finish func()) {
	var choose func()
	compare := func(payment spellbook.Spell) {
		m.page("Trade " + e.wanted.DisplayName() + " for " + payment.DisplayName() + "?")
		if scale.HD {
			m.showOffer(e.wanted, payment)
		}
		m.AddItem("Yes", true, func() {
			if m.you.CanOfferSpell(m.rival, e.wanted) && m.rival.CanOfferSpell(m.you, payment) {
				m.you.LearnSpell(payment)
				m.rival.LearnSpell(e.wanted)
			}
			finish()
		})
		if len(e.payments) > 1 {
			m.addExit("Back", choose)
		} else {
			m.addExit("Decline", finish)
		}
	}
	choose = func() {
		m.page(m.prompts.Receive)
		for _, payment := range e.payments {
			m.addSpell(payment, func() { compare(payment) })
		}
		m.addExit(m.prompts.Options().Cancel, finish)
	}
	choose()
}
