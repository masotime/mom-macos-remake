package game

import (
	"fmt"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// Report the actual placement. A full circle can send a new arrival to
// an adjacent square. Detect Magic never reveals a rival's coordinates.
func arrivalLocation(p *player.Player, at data.PlanePoint) string {
	if !p.IsHuman() {
		return ""
	}
	name := ""
	if town := p.FindCity(at.X, at.Y, at.Plane); town != nil {
		name = town.Name + "  ·  "
	}
	return fmt.Sprintf("%s%s (%d, %d)", name, at.Plane, at.X, at.Y)
}

func circleReturnNotice(p *player.Player) string {
	if home := p.FindFortressCity(); p.IsHuman() && home != nil && home.HasSummoningCircle() {
		return "\nSummoning Circle moved to " + arrivalLocation(p, home.GetPlanePoint()) + "."
	}
	return ""
}

// Count live units of every owner on both planes. Temporary lair guards
// and tactical summons occupy separate reserved slots in the classic game.
func (m *GameModel) worldUnitCount() int {
	count := 0
	for _, w := range m.Players {
		count += w.UnitCount()
	}
	return count
}

const rivalUnitLimit = 950

// Create_Unit permits equality, while summoning requires a spare slot
// after the summon.
func (m *GameModel) RecruitmentSlots(p *player.Player) int {
	limit := rivalUnitLimit
	if p.IsHuman() {
		limit = 980
	}
	return max(0, limit+1-m.worldUnitCount())
}

func (m *GameModel) canSummon(p *player.Player) bool {
	return m.RecruitmentSlots(p) > 1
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
	g.arriveSummonedHero(p, h)
	g.RefreshUI()
}

// The rival receives the hero at its fortress before planning. Only the
// human has an offer to accept or decline at the Summoning Circle.
func (g *Game) arriveSummonedHero(p *player.Player, h *hero.Hero) {
	if p.IsHuman() {
		g.Events <- &GameEventHireHero{Hero: h, Player: p, Summoned: true}
	} else if p.AddHeroToFortress(h) {
		g.ResolveStackAt(h.GetX(), h.GetY(), h.GetPlane())
	}
}

func (g *Game) doIncarnation(p *player.Player) {
	h := p.HeroPool[hero.HeroTorin]
	switch {
	case p.FreeHeroSlots() == 0:
		g.summoningNotice(p, "All six hero slots are occupied.")
	case h == nil || h.Status != hero.StatusAvailable && h.Status != hero.StatusDead:
		g.summoningNotice(p, "The Chosen is unavailable.")
	default:
		g.arriveSummonedHero(p, h)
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

// Temporary encounter guards have a stand-in owner outside Players.
// Open towers and cleared nodes can also host normal world armies.
func (m *GameModel) battleUnitRecords(defender *player.Player, guards *player.UnitStack) int {
	total := 0
	for _, p := range m.Players {
		total += p.UnitCount()
	}
	if !slices.Contains(m.Players, defender) {
		total += guards.Size()
	}
	return total
}
