package player

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// An active peace timer is an undertaking by the other wizard not to
// attack its holder. Pact and alliance apply in both directions.
func (p *Player) ProtectedFrom(other *Player) bool {
	r := p.PlayerRelations[other]
	return r != nil && (r.PeaceCounter > 0 || r.Treaty == data.TreatyPact || r.Treaty == data.TreatyAlliance)
}

func (p *Player) treatyPair(other *Player) (*Relationship, *Relationship) {
	p.AwarePlayer(other)
	other.AwarePlayer(p)
	return p.PlayerRelations[other], other.PlayerRelations[p]
}

// A treaty with the human forces the AI to give its troops fresh orders.
// Engineering orders live on each builder and survive even in an escort
// stack. Stasis is a spell, not an order the commander can cancel.
func (p *Player) clearTreatyOrders() {
	for _, stack := range p.Stacks {
		for _, unit := range stack.Units() {
			raw := unit.GetRawUnit()
			if raw.HasAbility(data.AbilityConstruction) {
				continue
			}
			stack.CurrentPath = nil
			unit.SetBuildRoadPath(nil)
			if unit.GetBusy() != units.BusyStatusStasis {
				unit.SetBusy(units.BusyStatusNone)
			}
		}
	}
}

func (p *Player) SignTreaty(other *Player, treaty data.TreatyType) {
	if p == other || p.IsNeutral() || other.IsNeutral() || treaty == data.TreatyWar {
		return
	}
	a, b := p.treatyPair(other)
	for _, r := range []*Relationship{a, b} {
		r.Treaty = treaty
		r.Hostility = HostilityNone
	}
	if p.IsHuman() && other.IsAI() {
		other.clearTreatyOrders()
	} else if other.IsHuman() && p.IsAI() {
		p.clearTreatyOrders()
	}
	if treaty != data.TreatyNone {
		return
	}
	v := min(100, a.VisibleRelation+40)
	a.VisibleRelation, b.VisibleRelation = v, v
	if p.IsHuman() {
		a.PeaceCounter = 8 + dice.IntN(6)
	}
	if other.IsHuman() {
		b.PeaceCounter = 8 + dice.IntN(6)
	}
	for _, city := range p.Cities {
		city.RemoveAllEnchantmentsByOwner(other.GetBanner())
	}
	for _, city := range other.Cities {
		city.RemoveAllEnchantmentsByOwner(p.GetBanner())
	}
	p.postponeHostility()
	other.postponeHostility()
	p.UpdateUnrest()
	other.UpdateUnrest()
}

func (p *Player) BreakTreaty(other *Player) {
	if p == other || p.IsNeutral() || other.IsNeutral() {
		return
	}
	a, b := p.treatyPair(other)
	bonus := 0
	switch a.Treaty {
	case data.TreatyPact:
		bonus = 10
	case data.TreatyAlliance:
		bonus = 20
	case data.TreatyWar:
		return
	}
	if p.Personality == Lawful {
		bonus *= 2
	}
	// 1.31 subtracts a negative modifier here. Keep this counterintuitive
	// interaction without reproducing signed byte overflow.
	a.HiddenRelation += bonus
	if a.Treaty == data.TreatyAlliance {
		a.StartingRelation = min(100, a.StartingRelation+bonus)
		b.StartingRelation = a.StartingRelation
	}
	if bonus > 0 {
		a.Dialogue.BrokenTreaty, b.Dialogue.BrokenTreaty = a.Treaty, a.Treaty
		a.VisibleRelation = max(-100, a.VisibleRelation-1-dice.IntN(20))
		b.VisibleRelation = a.VisibleRelation
	}
	for _, third := range p.GetKnownPlayers() {
		if third != other && third != p && !third.IsNeutral() {
			third.reaction(other).HiddenRelation -= 5
		}
	}
	for _, r := range []*Relationship{a, b} {
		r.Treaty = data.TreatyNone
		r.TreatyInterest, r.TradeInterest, r.PeaceInterest = -200, -200, -200
	}
	// The separate truce countdown survives a break and a declaration.
	p.postponeHostility()
	other.postponeHostility()
}

func (p *Player) DeclareWar(other *Player) {
	if p == other || p.IsNeutral() || other.IsNeutral() || p.Defeated || other.Defeated {
		return
	}
	newA, newB := !p.IsAwareOf(other), !other.IsAwareOf(p)
	a, b := p.treatyPair(other)
	// A first encounter in battle still gets an introduction. Moving
	// straight to "due" keeps the contact pass from undoing this war.
	if p.IsHuman() && (newA || a.Dialogue.Greeting == ContactMade) {
		a.Dialogue.Greeting = GreetingDue
	}
	if other.IsHuman() && (newB || b.Dialogue.Greeting == ContactMade) {
		b.Dialogue.Greeting = GreetingDue
	}
	if a.Treaty == data.TreatyWar {
		return
	}
	p.BreakTreaty(other)
	value := -76 - dice.IntN(25)
	for _, r := range []*Relationship{a, b} {
		r.Treaty = data.TreatyWar
		r.Hostility = HostilityWarlike
		r.StartingRelation = max(-100, r.StartingRelation-5)
		r.VisibleRelation = value
		r.PeaceInterest = -130
	}
	// Declaration rolls again after the break, target first.
	other.postponeHostility()
	p.postponeHostility()
}
