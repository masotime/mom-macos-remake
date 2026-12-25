package game

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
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

// Resolve each purchase before quoting the next. Both hires share one
// world capacity check per ruler. Recruits join before monthly training.
func (g *Game) makeOffers(p *player.Player, yield coroutine.YieldFunc) {
	if p.IsHuman() && (yield == nil || g.HudUI == nil) {
		// Noninteractive callers collect the prompts for later.
		g.rollOffers(p, dice.IntN, g.queueOffer)
		return
	}
	g.rollOffers(p, dice.IntN, func(event GameEvent) { g.presentOffer(yield, event) })
}

func (g *Game) queueOffer(event GameEvent) {
	select {
	case g.Events <- event:
	default:
	}
}

func (g *Game) rollOffers(p *player.Player, roll func(int) int, present func(GameEvent)) {
	if !p.Defeated && !p.Banished && !p.IsNeutral() && p.FindFortressCity() != nil {
		g.maybeBuyFromMerchant(p, roll, present)
		if g.Model.canOfferHires() {
			g.maybeHireMercenaries(p, roll, present)
			g.maybeHireHero(p, roll, present)
		}
	}
}

func (game *Game) maybeBuyFromMerchant(player *player.Player, roll func(int) int, present func(GameEvent)) {
	if player.IsAI() || roll(100) >= offerChance(player, 2+player.GetFame()/25) {
		return
	}

	// The merchant brings their own stock, with a twelve-book allowance
	// in every realm. Only an accepted offer consumes the item in HD.
	artifact := game.drawArtifact(func(data.MagicType) int { return 12 }, 0, "", roll)
	if artifact == nil {
		return
	}

	cost, ok := merchantPrice(player, artifact.Cost)
	if !ok {
		return
	}

	present(&GameEventMerchant{Cost: cost, Artifact: artifact, Player: player})
}

func (game *Game) maybeHireHero(p *player.Player, roll func(int) int, present func(GameEvent)) {
	if roll(100) >= heroChance(p) || !p.CanRecruit(1) {
		return
	}
	h := rollHero(p, paidHero, roll)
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
	present(&GameEventHireHero{Cost: price, Hero: h, Player: p})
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

func (game *Game) maybeHireMercenaries(p *player.Player, roll func(int) int, present func(GameEvent)) {
	fame := p.GetFame()
	if game.Model.TurnNumber < 30 || roll(100) >= offerChance(p, 1+fame/20) {
		return
	}
	fortress := p.FindFortressCity()
	if fortress == nil {
		return
	}
	planes := game.mercenaryPlanes(p)
	level := mercenaryRoll(roll(100) + 1 + fame)
	u := rollMercenary(planes, roll)
	if u.IsNone() {
		return
	}
	count := mercenaryRoll(roll(100) + 1 + fame)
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
	present(&GameEventHireMercenaries{Cost: price, Units: recruits, Player: p})
}

func (game *Game) presentOffer(yield coroutine.YieldFunc, event GameEvent) {
	switch offer := event.(type) {
	case *GameEventHireHero:
		player := offer.Player
		if !player.CanRecruit(1) {
			if offer.Summoned {
				game.summoningNotice(player, "There is no room for another hero in the world.")
			}
			break
		}
		if offer.Cost > 0 {
			// This turn's merchant and mercenaries may have been paid
			// between queuing and presenting the hero.
			if _, ok := heroPrice(player, offer.Hero); !ok {
				if player.IsHuman() {
					offer.Hero.GainLevel(units.ExperienceChampionHero)
				}
				break
			}
		}
		if player.IsHuman() {
			if !offer.Summoned {
				game.doHireHero(yield, offer.Cost, offer.Hero, player, paidOffer, data.PlanePoint{})
			} else if town := player.FindSummoningCity(); town != nil {
				game.doHireHero(yield, offer.Cost, offer.Hero, player, summonOffer, town.GetPlanePoint())
			} else {
				game.summoningNotice(player, "No Summoning Circle available.")
			}
		} else if player.AIBehavior != nil {
			player.AIBehavior.HandleHireHero(player, offer.Hero, offer.Cost, true, data.PlanePoint{})
			if offer.Hero.Status == hero.StatusEmployed {
				game.ResolveStackAt(offer.Hero.GetX(), offer.Hero.GetY(), offer.Hero.GetPlane())
			}
		}
	case *GameEventHireMercenaries:
		player := offer.Player
		if !player.CanRecruit(len(offer.Units)) {
			break
		}
		if player.IsHuman() {
			game.doHireMercenaries(yield, offer.Cost, offer.Units, player)
		} else if player.AIBehavior != nil {
			player.AIBehavior.HandleHireMercenaries(player, offer.Units, offer.Cost)
			if len(offer.Units) > 0 && player.FindStackByUnit(offer.Units[0]) != nil {
				u := offer.Units[0]
				game.ResolveStackAt(u.GetX(), u.GetY(), u.GetPlane())
			}
		}
	case *GameEventMerchant:
		if offer.Player.IsHuman() {
			game.doMerchant(yield, offer.Cost, offer.Artifact, offer.Player)
		} else if offer.Player.AIBehavior != nil {
			offer.Player.AIBehavior.HandleMerchantItem(offer.Player, offer.Artifact, offer.Cost)
		}
	}
}
