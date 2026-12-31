package player

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
)

// Older native campaigns only recorded awareness. A missing field
// means the introduction has already been handled for known wizards.
type GreetingState uint8

const (
	GreetingDone GreetingState = iota
	ContactMade
	GreetingDue
)

// DialogueState belongs to the listener's record of the speaker. Keep the
// event separate from the randomly chosen wording, including across saves.
// Zero state means no outstanding business for existing native campaigns.
type DialogueState struct {
	Greeting     GreetingState
	FinalWar     bool
	Pending      dialogue.Message
	Reply        dialogue.Message
	Bounty       dialogue.Message
	BrokenTreaty data.TreatyType
	SpellGift    string
}

// SetMessage mirrors the presence bit used by older native saves.
// Clearing a line does not clear the reaction against which a later
// incident competes in the same month.
func (r *Relationship) SetMessage(m dialogue.Message) {
	r.Dialogue.Pending = m
	r.PendingAction = m.Group != 0
}

// 1.31 uses the sum for Life and the larger count for Death and Chaos.
// The shared-rank bonus deliberately skips Death.
func computeStartingRelation(a, b setup.WizardCustom) int {
	life := a.MagicLevel(data.LifeMagic) + b.MagicLevel(data.LifeMagic)
	death := max(a.MagicLevel(data.DeathMagic), b.MagicLevel(data.DeathMagic))
	chaos := max(a.MagicLevel(data.ChaosMagic), b.MagicLevel(data.ChaosMagic))
	value := 2*life - 3*death
	if life > 0 && death > 0 {
		value = -5 * (life + death)
	}
	value -= 2 * chaos
	for _, school := range []data.MagicType{data.NatureMagic, data.SorceryMagic, data.LifeMagic, data.ChaosMagic} {
		value += 2 * min(a.MagicLevel(school), b.MagicLevel(school))
	}
	return max(-90, value)
}

func copyUnmet(src map[data.BannerType]*Relationship) map[data.BannerType]*Relationship {
	if len(src) == 0 {
		return nil
	}
	out := make(map[data.BannerType]*Relationship, len(src))
	for k, v := range src {
		if v != nil {
			copied := *v
			out[k] = &copied
		}
	}
	return out
}

// Diplomacy starts at world creation. Learning a book before meeting the
// other wizard must not reroll the baseline or reveal their existence.
func (p *Player) PrepareRelations(other *Player) {
	if p == other || p.IsNeutral() || other.IsNeutral() {
		return
	}
	p.reaction(other)
	other.reaction(p)
}

// RestoreRelation initializes one direction during import. A saved
// opinion can predate contact and must stay out of the audience list.
func (p *Player) RestoreRelation(other *Player, known bool, r Relationship) {
	*p.reaction(other) = r
	if known {
		p.AwarePlayer(other)
	}
}

func (p *Player) reaction(other *Player) *Relationship {
	if r := p.PlayerRelations[other]; r != nil {
		return r
	}
	if p.unmetRelations == nil {
		p.unmetRelations = make(map[data.BannerType]*Relationship)
	}
	if r := p.unmetRelations[other.GetBanner()]; r != nil {
		return r
	}
	score := computeStartingRelation(p.Wizard, other.Wizard)
	r := &Relationship{StartingRelation: score, VisibleRelation: score}
	p.unmetRelations[other.GetBanner()] = r
	return r
}

// ClampTreatyInterests runs before proposal selection and whenever a
// diplomatic audience opens. Monthly recovery then works on those values.
func ClampTreatyInterests(players []*Player) {
	clamp := func(r *Relationship) {
		r.TreatyInterest = max(-200, min(120, r.TreatyInterest))
	}
	for _, p := range players {
		for _, r := range p.PlayerRelations {
			clamp(r)
		}
		for _, r := range p.unmetRelations {
			clamp(r)
		}
	}
}

func (r *Relationship) recoverInterest(towardRival bool, roll func(int) int) {
	advance := func(value int) int {
		if value < 100 {
			value += 10
		}
		if towardRival && value < 0 {
			value += 1 + roll(5)
		}
		if towardRival && value < 50 {
			value += 1 + roll(5)
		}
		return value
	}
	r.TreatyInterest = advance(r.TreatyInterest)
	r.TradeInterest = advance(r.TradeInterest)
	r.PeaceInterest = advance(r.PeaceInterest)
	if towardRival {
		r.PeaceInterest = max(-200, min(200, r.PeaceInterest))
	}
}

func (r *Relationship) drift(turn uint64, roll func(int) int) int {
	v := r.VisibleRelation
	if 1+roll(105) <= max(v, -v) {
		return v
	}
	amount := 1 + roll(2)
	// A message can have no weight. Only the signed reaction holds
	// relations steady, and the check follows the conditional d2.
	if r.ActionStrength != 0 {
		return v
	}
	if v < r.StartingRelation {
		return min(r.StartingRelation, v+amount)
	}
	if turn%10 == 0 {
		return max(r.StartingRelation, v-amount)
	}
	return v
}

// Update each pair once. Exile prevents audiences, but treaties, interest
// and visible relations keep changing until a wizard is defeated.
func (p *Player) diplomaticPair(other *Player) bool {
	return p != other && !p.IsNeutral() && !other.IsNeutral() && !p.Defeated && !other.Defeated
}

func (p *Player) AdvanceTreatyWith(other *Player, turn uint64, difficulty int) {
	p.advanceTreatyWith(other, turn, difficulty, dice.IntN)
}

func (p *Player) advanceTreatyWith(other *Player, turn uint64, difficulty int, roll func(int) int) {
	if !p.diplomaticPair(other) {
		return
	}
	a, b := p.reaction(other), other.reaction(p)
	a.PeaceCounter = max(0, a.PeaceCounter-1)
	b.PeaceCounter = max(0, b.PeaceCounter-1)
	if roll(2) == 0 {
		switch a.Treaty {
		case data.TreatyPact:
			other.AdjustDiplomaticRelation(p, 1+roll(3), turn, difficulty)
		case data.TreatyAlliance:
			other.AdjustDiplomaticRelation(p, 1+roll(6), turn, difficulty)
		}
	}
}

// Diplomacy_Growth applies empire pressure after treaty gains and before
// gravitation. The higher player index supplies the mirrored score.
func (p *Player) DriftWith(other *Player, turn uint64) {
	if !p.diplomaticPair(other) {
		return
	}
	a, b := p.reaction(other), other.reaction(p)
	v := b.drift(turn, dice.IntN)
	a.VisibleRelation, b.VisibleRelation = v, v
}

// Negotiation interest recovers after proposals. Truces tick earlier, after movement.
func (p *Player) RecoverInterestWith(other *Player) {
	if p == other || p.IsNeutral() || other.IsNeutral() {
		return
	}
	a, b := p.reaction(other), other.reaction(p)
	if p.diplomaticPair(other) {
		// Both sides get +10 below 100. The extra d5 rolls and the
		// peace cap start at column 1, skipping only the human target.
		a.recoverInterest(other.IsAI(), dice.IntN)
		b.recoverInterest(p.IsAI(), dice.IntN)
	}
	// Discard the amount and message even if no meeting took place.
	for _, r := range []*Relationship{a, b} {
		r.SetMessage(dialogue.Message{})
		r.ActionStrength = 0
		r.Dialogue.Bounty = dialogue.Message{}
	}
}

func (r *Relationship) scaledChange(amount int, personality Personality) int {
	v := r.VisibleRelation
	switch {
	case amount > 0 && v < 0:
		amount = min(10-v, amount*2)
	case amount < 0 && v > 0:
		amount *= 2
	default:
		amount /= 1 + max(v, -v)/25
	}
	switch personality {
	case Lawful:
		if amount < 0 {
			amount *= 2
		}
	case Maniacal:
		if amount < 0 {
			amount = amount * 3 / 2
		} else {
			amount = amount * 3 / 4
		}
	}
	return amount
}

// The receiver is the wizard reacting to the actor. Charismatic applies to
// the actor after all ordinary scaling. Direct tribute changes bypass this.
func (p *Player) AdjustDiplomaticRelation(actor *Player, amount int, turn uint64, difficulty int) {
	p.ReactToIncident(actor, dialogue.Message{}, amount, turn, difficulty)
}

// The human pays with a more valuable spell. As with treaty growth and
// Aura of Majesty, DOS action 0 never queues an audience response.
func (p *Player) RewardSpellTrade(human *Player) {
	p.AdjustDiplomaticRelation(human, 5, 0, 0)
}

// ReactToIncident queues only the strongest adjusted reaction for the
// human. An empty message is a passive change, even if the amount is large.
func (p *Player) ReactToIncident(actor *Player, message dialogue.Message, amount int, turn uint64, difficulty int) {
	if p == actor || p.IsHuman() || p.IsNeutral() || actor.IsNeutral() || amount == 0 || p.Defeated || actor.Defeated {
		return
	}
	// The actor's contact bit gates an incident. An imported campaign
	// can have one-way contact. Looking up the observer's record must
	// not turn a private reaction into a meeting.
	back := actor.PlayerRelations[p]
	if back == nil || back.Dialogue.FinalWar {
		return
	}
	r := p.reaction(actor)
	unmodified := r.scaledChange(amount, p.Personality)
	delta := unmodified
	if actor.Wizard.RetortEnabled(data.RetortCharismatic) {
		if delta > 0 {
			delta *= 2
		} else {
			delta /= 2
		}
	}
	// For ordinary incidents during a war, only human offenders
	// affect peace interest. DOS takes this quarter after Charismatic.
	if r.Treaty == data.TreatyWar && delta < 0 {
		if actor.IsHuman() {
			r.PeaceInterest += delta / 4
			back.PeaceInterest -= delta / 4
		}
		delta = 0
	}
	if actor.IsAI() && turn > 200 {
		if delta > 0 {
			delta *= 2
		} else {
			delta /= 1 + difficulty/2
		}
	}
	if delta != 0 {
		r.VisibleRelation = max(-100, min(100, r.VisibleRelation+delta))
		r.TreatyInterest += delta
		r.TradeInterest += delta
		back.TreatyInterest, back.TradeInterest = r.TreatyInterest, r.TradeInterest
		if unmodified < 0 {
			r.PeaceInterest += unmodified / 4
			back.PeaceInterest -= unmodified / 4
		} else {
			r.PeaceInterest += unmodified
		}
		if actor.IsHuman() && message.Group != 0 && max(delta, -delta) > max(back.ActionStrength, -back.ActionStrength) {
			back.ActionStrength = delta
			back.SetMessage(message)
		}
	}
	switch r.Treaty {
	case data.TreatyWar:
		r.VisibleRelation = min(-25, r.VisibleRelation)
		r.Hostility = HostilityWarlike
	case data.TreatyAlliance:
		r.Hostility = HostilityNone
	default:
		r.VisibleRelation = min(65, r.VisibleRelation)
	}
	back.VisibleRelation = r.VisibleRelation
	p.postponeHostility()
}

type SubvertedRelation struct {
	Wizard        *Player
	Before, After int
	TruceEnded    bool
}

// Apply_Subversion reads the AI wizard's contact flag and visible
// score, then mirrors the result. Old campaigns can have one-way
// contact. Updating the other side must not introduce the wizards.
func (p *Player) Subvert(wizards []*Player) []SubvertedRelation {
	var results []SubvertedRelation
	for _, other := range wizards {
		if other == p || other.IsHuman() || other.IsNeutral() || other.Defeated {
			continue
		}
		r, known := other.GetDiplomaticRelation(p)
		if !known {
			continue
		}
		back := p.reaction(other)
		before, after := r.VisibleRelation, max(-100, r.VisibleRelation-25)
		if p.IsAwareOf(other) {
			results = append(results, SubvertedRelation{Wizard: other, Before: before, After: after, TruceEnded: r.PeaceCounter > 0 || back.PeaceCounter > 0})
		}
		r.VisibleRelation, back.VisibleRelation = after, after
		r.PeaceCounter, back.PeaceCounter = 0, 0
	}
	return results
}

// Reactions to the spell being cast and to maintaining it are separate.
// Conditional penalties depend on the affected wizard's books.
func (p *Player) GlobalReaction(e data.Enchantment) int {
	switch e {
	case data.EnchantmentEternalNight:
		return -12
	case data.EnchantmentEvilOmens:
		if p.HasLifeBooks() || p.Wizard.MagicLevel(data.NatureMagic) > 0 {
			return -20
		}
	case data.EnchantmentZombieMastery:
		return -14
	case data.EnchantmentAuraOfMajesty:
		return 10
	case data.EnchantmentWindMastery:
		return -4
	case data.EnchantmentNaturesWrath:
		if p.HasDeathBooks() || p.Wizard.MagicLevel(data.ChaosMagic) > 0 {
			return -20
		}
	case data.EnchantmentChaosSurge:
		if p.Wizard.MagicLevel(data.ChaosMagic) == 0 {
			return -10
		}
	case data.EnchantmentDoomMastery:
		return -8
	case data.EnchantmentGreatWasting:
		return -20
	case data.EnchantmentMeteorStorm:
		return -15
	case data.EnchantmentArmageddon, data.EnchantmentSuppressMagic:
		return -25
	case data.EnchantmentTranquility:
		if p.Wizard.MagicLevel(data.ChaosMagic) > 0 {
			return -20
		}
	case data.EnchantmentLifeForce:
		if p.HasDeathBooks() {
			return -20
		}
	case data.EnchantmentCrusade:
		return -10
	case data.EnchantmentHolyArms:
		return -5
	}
	return 0
}

func (p *Player) ReactToGlobal(actor *Player, e data.Enchantment, maintained bool, turn uint64, difficulty int) {
	value := p.GlobalReaction(e)
	if maintained {
		value /= 10
	}
	var message dialogue.Message
	if e != data.EnchantmentAuraOfMajesty {
		message = dialogue.Message{Group: dialogue.Enchantment, Subject: e.String()}
	}
	p.ReactToIncident(actor, message, value, turn, difficulty)
}

func (p *Player) ReactToMastery(actor *Player, maintained bool, turn uint64, difficulty int) {
	amount := -50
	if maintained {
		amount /= 2
	}
	p.ReactToIncident(actor, dialogue.Message{Group: dialogue.Mastery}, amount, turn, difficulty)
}
