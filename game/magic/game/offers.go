package game

import (
	"math/rand/v2"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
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

// Heroes already in service, dead heroes, the Chosen and the two
// realm-specific champions are subject to the same gates on a free summon.
func availableHero(p *player.Player, h *hero.Hero) bool {
	if h == nil || h.Status != hero.StatusAvailable {
		return false
	}
	switch h.HeroType {
	case hero.HeroTorin:
		return false
	case hero.HeroElana:
		return p.HasLifeBooks()
	case hero.HeroMortu:
		return p.HasDeathBooks()
	}
	return true
}

func summonedHero(p *player.Player, champion bool) *hero.Hero {
	if len(p.AliveHeroes()) == len(p.Heroes) {
		return nil
	}
	var pool []hero.HeroType
	for kind := hero.HeroType(1); kind < hero.HeroNone; kind++ {
		h := p.HeroPool[kind]
		if h != nil && h.IsChampion() == champion {
			pool = append(pool, kind)
		}
	}
	if len(pool) > 0 {
		for range 100 {
			if h := p.HeroPool[pool[rand.N(len(pool))]]; availableHero(p, h) {
				return h
			}
		}
	}
	// Summon Champion can still find an ordinary hero when its pool is exhausted.
	if champion {
		return summonedHero(p, false)
	}
	return nil
}

func (game *Game) maybeHireHero(p *player.Player) {
	if rand.N(100) >= heroChance(p) {
		return
	}
	// The original tries ten random heroes from the 34 ordinary slots.
	for range 10 {
		kind := hero.HeroType(1 + rand.IntN(int(hero.HeroNone)-1))
		h := p.HeroPool[kind]
		if !availableHero(p, h) || h.GetRequiredFame() > p.GetFame() {
			continue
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
		return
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
	available := turn >= 30 && p.Gold >= full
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
		if game.GetMap(s.Plane()).HasOpenTower(s.X(), s.Y()) {
			return [2]bool{true, true}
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

func (game *Game) maybeHireMercenaries(p *player.Player) {
	fame := p.GetFame()
	if game.Model.TurnNumber < 30 || rand.N(100) >= offerChance(p, 1+fame/20) {
		return
	}
	fortress := p.FindFortressCity()
	if fortress == nil {
		return
	}
	planes := game.mercenaryPlanes(p)
	level := mercenaryRoll(rand.N(100) + 1 + fame)
	// Draw with rejection, including the two unused catalog slots.
	for range 19 {
		i := rand.N(198)
		if i >= len(units.AllUnits) {
			continue
		}
		u := &units.AllUnits[i]
		if !mercenaryAllowed(u, planes) {
			continue
		}
		count := mercenaryRoll(rand.N(100) + 1 + fame)
		price, ok := mercenaryPrice(p, game.Model.TurnNumber, u.ProductionCost, level, count)
		if !ok {
			return
		}
		var recruits []*units.OverworldUnit
		for range count {
			recruit := units.MakeOverworldUnitFromUnit(*u, fortress.X, fortress.Y, fortress.Plane, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider())
			recruit.AddExperience(units.NormalExperienceLevel(level).ExperienceRequired(false, false))
			recruits = append(recruits, recruit)
		}
		select {
		case game.Events <- &GameEventHireMercenaries{Cost: price, Units: recruits, Player: p}:
		default:
		}
		return
	}
}
