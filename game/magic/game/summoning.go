package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// The 1.31 summon checks are strict, including Resurrection. Count active
// armies on both planes, not lair rosters or temporary battlefield units.
func (m *GameModel) canSummon(p *player.Player) bool {
	limit := 950
	if p.IsHuman() {
		limit = 980
	}
	for _, w := range m.Players {
		limit -= w.UnitCount()
		if limit <= 0 {
			return false
		}
	}
	return true
}

func (g *Game) summoningNotice(p *player.Player, message string) {
	if p.IsHuman() {
		g.Events <- &GameEventNotice{Message: message}
	}
}

func (g *Game) doSummonHero(p *player.Player, champion bool) {
	if p.FreeHeroSlots() == 0 {
		g.summoningNotice(p, "All six hero slots are occupied.")
		return
	}
	h := summonedHero(p, champion)
	if h == nil {
		g.summoningNotice(p, "No eligible hero answered the summons.")
		return
	}
	g.Events <- &GameEventSummonHero{Hero: h, Player: p, Champion: champion, Female: h.IsFemale()}
	g.Events <- &GameEventHireHero{Hero: h, Player: p, Summoned: true}
	g.RefreshUI()
}

func (g *Game) doIncarnation(p *player.Player) {
	h := p.HeroPool[hero.HeroTorin]
	switch {
	case p.FreeHeroSlots() == 0:
		g.summoningNotice(p, "All six hero slots are occupied.")
	case h == nil || h.Status != hero.StatusAvailable && h.Status != hero.StatusDead:
		g.summoningNotice(p, "The Chosen is unavailable.")
	default:
		g.Events <- &GameEventHireHero{Hero: h, Player: p, Summoned: true}
	}
}

func (g *Game) resurrection(p *player.Player, sound int) {
	heroes := p.GetDeadHeroes()
	switch {
	case len(heroes) == 0:
		g.summoningNotice(p, "No dead heroes to resurrect.")
	case p.FreeHeroSlots() == 0:
		g.summoningNotice(p, "All six hero slots are occupied.")
	case p.IsAI() || len(heroes) == 1:
		// The list is ordered by DOS unit number. A rival uses its last entry.
		g.restoreHero(p, heroes[len(heroes)-1], sound)
	default:
		group, quit := g.MakeResurrectionUI(p, heroes, sound)
		g.Events <- &GameEventRunUI{Group: group, Quit: quit}
	}
}

func (g *Game) restoreHero(p *player.Player, h *hero.Hero, sound int) {
	if h == nil || h.Status != hero.StatusDead || h.HeroType == hero.HeroTorin || p.HeroPool[h.HeroType] != h {
		return
	}
	if p.IsAI() {
		if p.AddHeroToFortress(h) {
			g.ResolveStackAt(h.GetX(), h.GetY(), h.GetPlane())
		}
		return
	}
	// AddHero marks the hero employed only after it found a real slot.
	if !p.AddHeroToSummoningCircle(h) {
		g.summoningNotice(p, "Resurrection needs a Summoning Circle and an open hero slot.")
		return
	}
	at := h.GetPlanePoint()
	g.ResolveStackAt(at.X, at.Y, at.Plane)
	g.Model.Plane = at.Plane
	g.Events <- &GameEventInvokeRoutine{Routine: func(yield coroutine.YieldFunc) {
		g.doCastOnMap(yield, at.X, at.Y, 3, sound, "Resurrection", func(x, y, frame int) {})
		g.RefreshUI()
	}}
}
