package game

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Determine_Offer applies Famous before the ten percent cap. The AI
// adjustment and the occupied hero slot divisor both come after it.
func offerChance(p *player.Player, base int) int {
	if p.Wizard.RetortEnabled(data.RetortFamous) {
		base *= 2
	}
	chance := min(10, base)
	if p.IsAI() {
		chance += 10
	}
	return chance
}

func heroChance(p *player.Player) int {
	n := len(p.AliveHeroes())
	if n >= len(p.Heroes) {
		return 0
	}
	return offerChance(p, 3+p.GetFame()/25) / (1 + (n+1)/2)
}

func offerPrice(p *player.Player, price int) int {
	if p.Wizard.RetortEnabled(data.RetortCharismatic) {
		return price / 2
	}
	return price
}

// The original checks three times the item cost before quoting the (lower)
// popup price. Charismatic affects that quote only.
func merchantPrice(p *player.Player, value int) (int, bool) {
	return offerPrice(p, value), !p.IsAI() && p.Gold >= 3*value
}

func heroPrice(p *player.Player, h *hero.Hero) (int, bool) {
	if p.IsAI() {
		price := offerPrice(p, h.BaseHireFee())
		return price, price <= p.Gold*9/10
	}
	// 1.31 checks the undiscounted fee even when the wizard is Charismatic.
	full := h.GetHireFee()
	return offerPrice(p, full), p.Gold >= full
}

// Heroes already in service, dead heroes, the Chosen and the four
// realm-specific champions are subject to the same gates on a free summon.
func availableHero(p *player.Player, h *hero.Hero) bool {
	if h == nil || h.Status != hero.StatusAvailable {
		return false
	}
	switch h.HeroType {
	case hero.HeroTorin:
		return false
	case hero.HeroElana, hero.HeroRoland:
		return p.HasLifeBooks()
	case hero.HeroMortu, hero.HeroRavashack:
		return p.HasDeathBooks()
	}
	return true
}

type heroRequest int

const (
	paidHero heroRequest = iota
	freeHero
	freeChampion
)

// DOS draws unit numbers, including heroes who cannot accept. Picking a
// random eligible hero selects too many champions when few remain.
func rollHero(p *player.Player, request heroRequest, roll func(int) int) *hero.Hero {
	if p.FreeHeroSlots() == 0 {
		return nil
	}
	var roster [34]*hero.Hero
	for _, h := range p.HeroPool {
		if h != nil && h.GetLbxIndex() >= 0 && h.GetLbxIndex() < len(roster) {
			roster[h.GetLbxIndex()] = h
		}
	}
	first, size, tries, fame := 0, 34, 10, p.GetFame()
	switch request {
	case freeHero:
		size, tries, fame = 24, 100, 200
	case freeChampion:
		first, size, tries, fame = 24, 10, 100, 200
	}
	eligible := func(index int) *hero.Hero {
		if h := roster[index]; availableHero(p, h) && h.GetRequiredFame() <= fame {
			return h
		}
		return nil
	}
	for range tries {
		if h := eligible(first + roll(size)); h != nil {
			return h
		}
	}
	if request == freeChampion {
		// 1.31 changes the class to unrestricted but never resets the
		// exhausted counter. The do-while loop gets just one more roll.
		return eligible(roll(len(roster)))
	}
	return nil
}

func summonedHero(p *player.Player, champion bool) *hero.Hero {
	if champion {
		return rollHero(p, freeChampion, dice.IntN)
	}
	return rollHero(p, freeHero, dice.IntN)
}

func (game *Game) maybeHireHero(p *player.Player) {
	if dice.IntN(100) >= heroChance(p) || !p.CanRecruit(1) {
		return
	}
	h := rollHero(p, paidHero, dice.IntN)
	if h == nil {
		return
	}
	price, canHire := heroPrice(p, h)
	if !canHire {
		if p.IsHuman() {
			h.GainLevel(units.ExperienceChampionHero)
		}
		return
	}
	select {
	case game.Events <- &GameEventHireHero{Cost: price, Hero: h, Player: p}:
	default:
	}
}

func mercenaryRoll(roll int) int {
	switch {
	case roll > 90:
		return 3
	case roll > 60:
		return 2
	default:
		return 1
	}
}

func mercenaryPrice(p *player.Player, turn uint64, production, level, count int) (int, bool) {
	full := (production * (3 + level) / 2) * count
	price := offerPrice(p, full)
	available := turn >= 30 && p.Gold > full
	if p.IsAI() {
		available = available && turn >= 50 && p.Gold/2 >= price
	}
	return price, available
}

func (game *Game) mercenaryPlanes(p *player.Player) [2]bool {
	var present [2]bool
	for _, c := range p.Cities {
		present[c.Plane] = true
	}
	for _, s := range p.Stacks {
		present[s.Plane()] = true
	}
	if world := game.GetMap(data.PlaneArcanus); world != nil {
		for _, pt := range world.GetOpenTowerLocations() {
			if p.ControlsTower(world, pt.X, pt.Y) {
				return [2]bool{true, true}
			}
		}
	}
	return present
}

func mercenaryAllowed(u *units.Unit, planes [2]bool) bool {
	if u.Race == data.RaceFantastic || u.Race == data.RaceHero || u.Sailing || u.IsSettlers() {
		return false
	}
	if slices.Contains(data.MyrranRaces(), u.Race) {
		return planes[data.PlaneMyrror]
	}
	return planes[data.PlaneArcanus]
}

// Each rejected draw uses one attempt, including the retired roster slots.
func rollMercenary(planes [2]bool, roll func(int) int) units.Unit {
	for range 20 {
		u := units.FromRoster(roll(198))
		if !u.IsNone() && mercenaryAllowed(&u, planes) {
			return u
		}
	}
	return units.UnitNone
}

func (game *Game) maybeHireMercenaries(p *player.Player) {
	fame := p.GetFame()
	if game.Model.TurnNumber < 30 || dice.IntN(100) >= offerChance(p, 1+fame/20) {
		return
	}
	fortress := p.FindFortressCity()
	if fortress == nil {
		return
	}
	planes := game.mercenaryPlanes(p)
	level := mercenaryRoll(dice.IntN(100) + 1 + fame)
	u := rollMercenary(planes, dice.IntN)
	if u.IsNone() {
		return
	}
	count := mercenaryRoll(dice.IntN(100) + 1 + fame)
	price, ok := mercenaryPrice(p, game.Model.TurnNumber, u.ProductionCost, level, count)
	if !ok || !p.CanRecruit(count) {
		return
	}
	var recruits []*units.OverworldUnit
	for range count {
		recruit := units.MakeOverworldUnitFromUnit(u, fortress.X, fortress.Y, fortress.Plane, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider())
		recruit.AddExperience(units.NormalExperienceLevel(level).ExperienceRequired(false, false))
		recruits = append(recruits, recruit)
	}
	select {
	case game.Events <- &GameEventHireMercenaries{Cost: price, Units: recruits, Player: p}:
	default:
	}
}
