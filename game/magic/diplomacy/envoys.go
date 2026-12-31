package diplomacy

import (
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
	Notice   string
	Message  dialogue.Message
	treaty   data.TreatyType
	gold     int
	spell    spellbook.Spell
	wanted   spellbook.Spell
	payments []spellbook.Spell
	wizards  []*player.Player
}

func active(p *player.Player) bool {
	return p != nil && !p.IsNeutral() && !p.Banished && !p.Defeated && p.FindFortressCity() != nil
}

func population(p *player.Player) int {
	pop := 0
	for _, c := range p.Cities {
		pop += c.Citizens()
	}
	return pop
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
		if r.Treaty == data.TreatyWar && !other.Defeated {
			n++
		}
	}
	return n
}

func moveTowardsWar(target, rival *player.Player, difficulty int, roll func(int) int) {
	r := target.PlayerRelations[rival]
	if r.PeaceCounter > 0 || r.Treaty == data.TreatyWar {
		return
	}
	if r.Treaty == data.TreatyNone {
		rival.DeclareWar(target)
		return
	}
	if difficulty < 2 {
		return
	}
	expansion := rival.Objective == player.Expansionist
	if (r.Treaty == data.TreatyAlliance && (roll(4) == 0 || expansion && roll(2) == 0)) ||
		(r.Treaty == data.TreatyPact && (roll(2) == 0 || expansion)) {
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
		rival.DeclareWar(target)
		return
	}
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
			if r.Treaty == data.TreatyWar {
				return
			}
		}
	}
	for ally, relation := range human.PlayerRelations {
		if relation.Treaty != data.TreatyWar || ally == rival || r.Treaty == data.TreatyAlliance {
			continue
		}
		if partner := rival.PlayerRelations[ally]; partner != nil && partner.Treaty == data.TreatyAlliance && roll(10) == 0 {
			moveTowardsWar(target, rival, level, roll)
			if r.Treaty == data.TreatyWar {
				return
			}
		}
	}
	if level >= 2 && warCount(human) < level && r.VisibleRelation < -30 && roll(15) < -r.VisibleRelation/10 {
		moveTowardsWar(target, rival, level, roll)
	}
}

// A formation at an open tower can threaten cities on either plane.
// Use wrapped Chebyshev distance. Workers and settlers do not count.
func trespassing(world DiplomaticWorld, owner, visitor *player.Player) bool {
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
		for _, city := range owner.Cities {
			if city.Plane != stack.Plane() && !board.HasOpenTower(stack.X(), stack.Y()) {
				continue
			}
			dx, dy := board.XDistance(city.X, stack.X()), city.Y-stack.Y()
			if max(dx, -dx, dy, -dy) < 3 {
				return true
			}
		}
	}
	return false
}

func borderIncident(world DiplomaticWorld, rival, visitor *player.Player, violation bool) string {
	r := visitor.PlayerRelations[rival]
	if !violation || r.Treaty == data.TreatyWar {
		r.WarningCounter = 0
		return ""
	}
	if r.Treaty == data.TreatyAlliance || r.Treaty == data.TreatyPact {
		r.WarningCounter++
		switch r.WarningCounter {
		case 1:
			rival.AdjustDiplomaticRelation(visitor, -1-dice.IntN(5), world.GetTurnNumber(), int(world.GetDifficulty()))
			return "Withdraw your soldiers at least three squares from my cities, or our treaty will end."
		case 2:
			return ""
		default:
			r.WarningCounter = 0
			rival.AdjustDiplomaticRelation(visitor, -5, world.GetTurnNumber(), int(world.GetDifficulty()))
			rival.BreakTreaty(visitor)
			return "Your army stayed within my borders. Our agreement is over."
		}
	}
	r.WarningCounter = 0
	if dice.IntN(100) < 5 {
		rival.AdjustDiplomaticRelation(visitor, -1-dice.IntN(5), world.GetTurnNumber(), int(world.GetDifficulty()))
		if dice.IntN(5) == 0 {
			return "Keep your soldiers away from my cities."
		}
	}
	return ""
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
	if r.Treaty == data.TreatyWar {
		return nil
	}
	if score+1+roll(100) >= 25 {
		if offer, found := rivalExchange(human, rival, roll); found {
			return offer
		}
	}
	if r.VisibleRelation > 0 && r.Treaty == data.TreatyNone && population(human) > population(rival) {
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

func considerPeace(r *player.Relationship, modifier, strength int, roll func(int) int) bool {
	if strength == 0 {
		return false
	}
	// Negative incidents use the offense gate even at war. Other
	// reactions first test willingness to discuss a peace treaty.
	if strength < 0 {
		if r.Threats == 0 && 1+roll(75) >= -2*strength {
			return false
		}
	} else if 31+roll(100) >= r.PeaceInterest {
		return false
	}
	mood := r.HiddenRelation + r.VisibleRelation + modifier
	return mood+1+roll(100)+r.PeaceInterest >= 50 && roll(8) == 0
}

func responseToPlayer(human, rival *player.Player, turn int) *Envoy {
	r := human.PlayerRelations[rival]
	v := r.ActionStrength
	if r.Treaty == data.TreatyWar {
		if considerPeace(r, rival.Personality.Modifier(), v, dice.IntN) {
			return &Envoy{Rival: rival, treaty: data.TreatyNone}
		}
		return nil
	}
	if v < 0 {
		if r.PeaceCounter == 0 && (r.Threats > 0 || 1+dice.IntN(75) < -2*v) {
			respondToOffense(human, rival, v, dice.IntN)
		}
		return nil
	}
	chance := 2 * v
	if r.Threats == 0 {
		chance += 3
	}
	if dice.IntN(100)+1 < chance && dice.IntN(4) == 0 {
		if r.Threats > 0 {
			r.Threats = 0
			return nil
		}
		if offer := positiveEnvoy(human, rival, dice.IntN); offer != nil {
			if offer.wanted.Valid() {
				return offer
			}
			count := population(rival)
			if count > 0 && rival.Personality > player.Ruthless && dice.IntN(100) < population(human)*30/count && dice.IntN(8) == 0 {
				if dice.IntN(4) != 0 {
					offer.gold = min(rival.Gold, (count/(dice.IntN(3)+2)+turn)/25*25)
				} else if spells := offers(rival, human, 0, 1); len(spells) > 0 {
					offer.spell = spells[0]
				}
			}
			return offer
		}
	}
	return nil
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
			borderIncident(world, b, a, trespassing(world, b, a))
		}
	}
	joinWars(players)
}

func Negotiate(world DiplomaticWorld, players []*player.Player) []*Envoy {
	if len(players) < 2 || players[0].Banished {
		return nil
	}
	human := players[0]
	computerDiplomacy(world, players, dice.IntN)
	if !human.IsHuman() || !active(human) {
		return nil
	}
	player.ClampTreatyInterests(players)
	var events []*Envoy
	for _, rival := range players {
		if rival == human || !active(rival) || !human.IsAwareOf(rival) || !rival.IsAwareOf(human) {
			continue
		}
		r := human.PlayerRelations[rival]
		old := r.Treaty
		if envoy := responseToPlayer(human, rival, int(world.GetTurnNumber())); envoy != nil {
			envoy.wizards = players
			events = append(events, envoy)
			continue
		}
		if r.Treaty == old {
			needForWar(world, human, human, rival, dice.IntN)
		}
		var notice string
		if r.Treaty != old {
			notice = "I am ending our treaty."
			if r.Treaty == data.TreatyWar {
				notice = "I declare war on you."
			}
		} else {
			notice = borderIncident(world, rival, human, trespassing(world, rival, human))
		}
		if notice != "" {
			events = append(events, &Envoy{Rival: rival, Notice: notice})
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
	if e.Notice != "" {
		m.page(e.Notice)
		m.addExit("Continue", m.exit)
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
		m.question(m.line(dialogue.Message{Group: dialogue.DemandBreak, Subject: ally.Wizard.Name}))
		m.AddItem("End alliance", true, func() {
			m.you.BreakTreaty(ally)
			m.incomingOffer(e)
		})
		m.addExit("Refuse (Hate)", func() {
			m.opinion.VisibleRelation, m.mirror.VisibleRelation = -100, -100
			m.adjustInterests(10)
			m.exit()
		})
		return
	}
	m.incomingOffer(e)
}

func (m *audienceMenu) incomingOffer(e *Envoy) {
	// A proposal may include several pages and a second offer. Charge
	// the audience once, on the final answer, including a refusal.
	finish := func() {
		m.adjustInterests(10)
		switch {
		case e.wanted.Valid():
			m.opinion.TradeInterest -= 21 + dice.IntN(30)
		case e.treaty == data.TreatyNone:
			m.opinion.PeaceInterest -= 51 + dice.IntN(50)
		default:
			m.opinion.TreatyInterest -= 21 + dice.IntN(30)
		}
		m.exit()
	}
	if e.wanted.Valid() {
		m.pause(m.line(dialogue.Message{Group: dialogue.OfferTrade, Subject: e.wanted.Name}), func() { m.welcomeExchange(e, finish) }, false)
		return
	}
	group := map[data.TreatyType]dialogue.Group{data.TreatyPact: dialogue.OfferPact, data.TreatyAlliance: dialogue.OfferAlliance, data.TreatyNone: dialogue.OfferPeace}[e.treaty]
	m.question(m.line(dialogue.Message{Group: group}))
	accept := func(extra bool) {
		if extra {
			if e.gold > 0 && m.rival.Gold >= e.gold {
				m.rival.Gold -= e.gold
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
	}
	m.AddItem("Accept", true, func() { accept(false) })
	m.addExit("Decline", func() {
		if e.gold <= 0 && !e.spell.Valid() {
			finish()
			return
		}
		m.question(m.prompts.Incentive(e.gold, e.spell.Name, dice.IntN))
		m.AddItem("Accept", true, func() { accept(true) })
		m.addExit("Decline", finish)
	})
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
		m.addExit("Decline", finish)
	}
	choose()
}
