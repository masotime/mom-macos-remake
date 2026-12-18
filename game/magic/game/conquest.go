package game

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strings"

	"github.com/kazzmir/master-of-magic/game/magic/banish"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

type cityResult int

const (
	cityHeld cityResult = iota
	cityCaptured
	cityRazed
	cityPillaged
	cityRuins
)

func (r cityResult) rampage() bool { return r == cityPillaged || r == cityRuins }

// A failed assault still angers the owner of a settled town, even
// when both armies survive. The town remains in the defender's hands.
func (m *GameModel) defendedTown(attacker, defender *player.Player, town *city.City) {
	if town == nil || town.Outpost || town.GetBanner() != defender.GetBanner() {
		return
	}
	penalty := -20
	if town.HasFortress() {
		penalty = -60
	}
	defender.AdjustDiplomaticRelation(attacker, penalty, m.TurnNumber, int(m.GetDifficulty()))
}

// Resolve both an empty city and a battle through this same transaction.
// Size, loot, fortress casters and the original summoning circle must all
// be evaluated before ownership changes or anyone leaves the garrison.
func (g *Game) takeCity(attacker, defender *player.Player, town *city.City, result cityResult) {
	raze := result == cityRazed || result == cityRuins
	capital, circle := town.HasFortress(), town.HasSummoningCircle()
	skill := defender.ComputeOverworldCastingSkill()
	gold := defender.ComputePlunderedGold(town)
	loot := gold
	if raze && !attacker.IsNeutral() {
		for _, b := range town.Buildings.Values() {
			if i := town.BuildingInfo.GetBuildingIndex(b); i >= 3 && i < len(town.BuildingInfo) {
				loot += town.BuildingInfo[i].ConstructionCost / 10
			}
		}
	}
	if !defender.IsNeutral() {
		defender.Gold = max(0, defender.Gold-gold)
		defender.Fame = max(0, defender.Fame+town.FameForCaptureOrRaze(false))
	}
	if result == cityPillaged {
		if !g.WatchMode && defender.IsHuman() {
			g.Events <- &GameEventScroll{Title: "Town pillaged", Text: fmt.Sprintf("Rampaging monsters pillaged %s and took %d gold. The town remains yours.", town.Name, gold)}
		}
		return
	}
	if !attacker.IsNeutral() {
		before := attacker.Gold
		attacker.AddGold(loot)
		loot = attacker.Gold - before
		attacker.Fame = max(0, attacker.Fame+town.FameForCaptureOrRaze(!raze))
	}
	if !town.Outpost && !attacker.IsNeutral() && !defender.IsNeutral() {
		defender.AdjustDiplomaticRelation(attacker, -40, g.Model.TurnNumber, int(g.Model.GetDifficulty()))
		attacker.DeclareWar(defender)
	}
	if raze {
		defender.RemoveCity(town)
		if world := g.Model.GetMap(town.Plane); world != nil {
			world.RemoveRoad(town.X, town.Y)
		}
	} else {
		ChangeCityOwner(town, defender, attacker, ChangeCityRemoveOwnerEnchantments)
		if attacker.IsHuman() && g.Model.GetMap(town.Plane) != nil {
			attacker.ExploreFogSquare(town.X, town.Y, 2, town.Plane)
		}
	}
	if circle && !capital {
		if home := defender.FindFortressCity(); home != nil {
			home.AddBuilding(building.BuildingSummoningCircle)
		}
	}
	attacker.DidConquerCity(town, raze)
	defender.DidLoseCity(town)
	// Account for city plunder and the separate transfer from a fallen
	// wizard. Use balance changes because either reserve may be capped.
	afterCity, mana := attacker.Gold, attacker.Mana
	report := func() {
		if g.WatchMode || (!attacker.IsHuman() && !defender.IsHuman()) {
			return
		}
		verb := "captured"
		if raze {
			verb = "razed"
		}
		if defender.IsHuman() {
			name := attacker.Wizard.Name
			if result == cityRuins {
				name, verb = "Rampaging monsters", "destroyed"
			} else if attacker.IsNeutral() {
				name = "Raiders"
			}
			title := "City " + verb
			if town.Outpost {
				title = "Outpost destroyed"
			}
			report := fmt.Sprintf("%s %s %s on %s (%d, %d).", name, verb, town.Name, town.Plane, town.X, town.Y)
			if gold > 0 {
				report += fmt.Sprintf("\nYour treasury lost %d gold.", gold)
			}
			if circle && !capital {
				report += circleReturnNotice(defender)
			}
			g.Events <- &GameEventScroll{Title: title, Text: report}
		} else if town.Outpost {
			g.Events <- &GameEventScroll{
				Title: "Outpost destroyed",
				Text:  fmt.Sprintf("Your army destroyed %s on %s (%d, %d). Outposts cannot be occupied and yield no gold.", town.Name, town.Plane, town.X, town.Y),
			}
		} else {
			var lines, reserves []string
			if loot > 0 {
				lines = append(lines, fmt.Sprintf("You took %d gold from %s.", loot, town.Name))
			}
			if n := attacker.Gold - afterCity; n > 0 {
				reserves = append(reserves, fmt.Sprintf("%d gold", n))
			}
			if n := attacker.Mana - mana; n > 0 {
				reserves = append(reserves, fmt.Sprintf("%d mana", n))
			}
			if len(reserves) != 0 {
				lines = append(lines, fmt.Sprintf("You gained %s from %s’s reserves.", strings.Join(reserves, " and "), defender.Wizard.Name))
			}
			if len(lines) != 0 {
				g.Events <- &GameEventScroll{Title: "City " + verb, Text: strings.Join(lines, "\n")}
			}
		}
	}
	if defender.IsNeutral() || (!capital && len(defender.Cities) > 0) {
		report()
		return
	}

	// WIZARDS.EXE 0x6f514 skips both minimums for the human.
	canReturn := len(defender.Cities) > 0 && (defender.IsHuman() || (skill >= 40 && defender.Mana > 0))
	if canReturn {
		spell := defender.KnownSpells.FindByName("Spell of Return")
		if !spell.Valid() {
			spell = g.Model.allSpells.FindByName("Spell of Return")
		}
		canReturn = spell.Valid()
		if canReturn {
			defender.OrderSpell(spell)
			defender.Banished = true
			for _, other := range defender.Cities {
				other.RemoveBuilding(building.BuildingSummoningCircle)
			}
		}
	}
	if capital {
		g.Model.creditBanishment(attacker, defender)
		attacker.DidBanish(defender)
	}
	if !attacker.IsNeutral() {
		attacker.Fame += 5
		attacker.AddMana(defender.Mana / 2)
	}
	defender.Mana /= 2
	outcome, penalty := banish.Exiled, -20
	if !canReturn {
		outcome, penalty = banish.FinalCity, -40
		if len(defender.Cities) > 0 {
			outcome = banish.RealmDissolved
		}
		g.Model.eliminate(attacker, defender)
	}
	report()
	for _, p := range g.Model.Players {
		if p != attacker && p != defender {
			p.AdjustDiplomaticRelation(attacker, penalty, g.Model.TurnNumber, int(g.Model.GetDifficulty()))
		}
	}
	if (attacker.IsHuman() || defender.IsHuman()) && !g.WatchMode {
		g.Events <- &GameEventShowBanish{Attacker: attacker, Defender: defender, Outcome: outcome}
	}
	if !attacker.IsNeutral() && (!defender.IsHuman() || !canReturn) {
		spells := conquestSpells(attacker, defender)
		if attacker.IsHuman() && len(spells) > 0 {
			g.Events <- &GameEventScroll{Title: "Captured spells", Text: "You recovered " + strings.Join(spells, " and ") + "."}
		}
	}
	if !g.WatchMode {
		g.Events <- &conquestEvent{attacker, defender}
	}
}

func conquestSpells(winner, loser *player.Player) []string {
	var eligible []spellbook.Spell
	for _, s := range loser.KnownSpells.Spells {
		if s.Magic != data.ArcaneMagic && loser.Wizard.MagicLevel(s.Magic) == 0 {
			continue
		}
		if winner.Wizard.CanAcquireSpell(s) && !winner.KnownSpells.Contains(s) {
			eligible = append(eligible, s)
		}
	}
	rand.Shuffle(len(eligible), func(i, j int) { eligible[i], eligible[j] = eligible[j], eligible[i] })
	var names []string
	for _, s := range eligible[:min(2, len(eligible))] {
		winner.LearnSpell(s)
		names = append(names, s.DisplayName())
	}
	return names
}

// Human resignation is evaluated after the banishment reward. The
// decisive conquest takes half the remaining reserves a second time.
func (m *GameModel) resignInExile(winner, loser *player.Player) {
	if !loser.Banished || loser.Defeated {
		return
	}
	if !winner.IsNeutral() {
		winner.AddMana(loser.Mana / 2)
		winner.Fame += 5
		conquestSpells(winner, loser)
	}
	for _, p := range m.Players {
		if p != winner && p != loser {
			p.AdjustDiplomaticRelation(winner, -40, m.TurnNumber, int(m.GetDifficulty()))
		}
	}
	m.eliminate(winner, loser)
}

func (m *GameModel) eliminate(winner, loser *player.Player) {
	if loser.Defeated || loser.IsNeutral() {
		return
	}
	loser.Defeated, loser.Banished = true, false
	loser.InterruptCastingSpell()
	loser.ClearEnchantments()
	if !winner.IsNeutral() {
		winner.AddGold(loser.Gold / 2)
	}
	loser.Gold, loser.Mana = 0, 0
	m.creditBanishment(winner, loser)
	winner.DidDefeat(loser)
	neutral := m.GetNeutralPlayer()
	for _, p := range m.Players {
		delete(p.PlayerRelations, loser)
		for _, c := range p.Cities {
			c.RemoveAllEnchantmentsByOwner(loser.GetBanner())
		}
	}
	clear(loser.PlayerRelations)
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		if board := m.GetMap(plane); board != nil {
			for _, node := range board.GetMeldedNodes(loser) {
				node.MeldingWizard, node.GuardianSpiritMeld = nil, false
				node.Warped, node.WarpedOwner = false, nil
			}
		}
	}
	for _, u := range slices.Collect(loser.Units()) {
		garrison := loser.FindCity(u.GetX(), u.GetY(), u.GetPlane()) != nil
		loser.RemoveUnit(u)
		if garrison && !u.IsHero() && u.GetRace() != data.RaceFantastic && neutral != nil {
			neutral.AddUnit(neutral.UpdateUnit(u))
		}
	}
	loser.SelectedStack = nil
	for _, c := range loser.Cities {
		if neutral != nil {
			ChangeCityOwner(c, loser, neutral, ChangeCityRemoveOwnerEnchantments)
		} else {
			loser.RemoveCity(c)
		}
	}
	for _, p := range m.Players {
		p.UpdateUnrest()
	}
}

// A banished wizard holding a city still counts as a rival.
func (m *GameModel) conquestOver() bool {
	if len(m.Players) == 0 || !m.Players[0].IsHuman() || m.Players[0].Skip {
		return false
	}
	if m.Players[0].Defeated {
		return true
	}
	hadRival := false
	for _, p := range m.Players[1:] {
		if !p.IsNeutral() {
			if !p.Defeated {
				return false
			}
			hadRival = true
		}
	}
	return hadRival
}

type conquestEvent struct{ winner, loser *player.Player }

// Defer the film until after combat cleanup, equipment and the battle report.
func (g *Game) finishConquest(yield coroutine.YieldFunc, e *conquestEvent) {
	if e.loser.IsHuman() && e.loser.Banished && !e.loser.Defeated {
		done, resign := false, false
		text := fmt.Sprintf("You are banished. The Spell of Return needs %d mana. You may use Alchemy. Do you wish to resign?", e.loser.RemainingSpellCost())
		g.HudUI.AddElements(ui.MakeConfirmDialogWithLayer(g.HudUI, g.Cache, &g.ImageCache, 1, text, true, func() { done = true; resign = true }, func() { done = true }))
		for !done {
			if yield() != nil {
				return
			}
			g.Counter++
			g.HudUI.StandardUpdate()
		}
		if resign {
			g.Model.resignInExile(e.winner, e.loser)
		}
	}
	if !g.Model.conquestOver() {
		return
	}
	victor := g.Model.GetHumanPlayer()
	track := music.SongYouWin
	if victor.Defeated {
		victor = e.winner
		track = music.SongYouLose
	}
	g.Music.PushSong(track)
	play, draw := g.conquestEnd(victor)
	g.pushFilm(draw)
	play(yield)
	g.PopDrawer()
	g.Music.PopSong()
	g.endCampaign(yield, nil)
}

func (p *GameModel) computerRazes(attacker, defender *player.Player, stack *player.UnitStack, town *city.City) bool {
	if defender.IsNeutral() {
		return false
	}
	score := 0
	switch attacker.Personality {
	case player.Maniacal:
		score = 25
	case player.Ruthless:
		score = 10
	case player.Lawful:
		score = -200
		if r := attacker.PlayerRelations[defender]; r != nil && r.HiddenRelation != 0 {
			score = 25
		}
	case player.Peaceful:
		score = -200
	}
	survivors := 0
	for _, u := range stack.Units() {
		if u.GetHealth() > 0 {
			survivors++
		}
	}
	if survivors < 3 {
		score += 10
	}
	count := func(w *player.Player) int {
		n := 0
		for _, s := range p.FindStacksOnContinent(town.X, town.Y, town.Plane, w) {
			for _, u := range s.Units() {
				if u.GetHealth() > 0 {
					n++
				}
			}
		}
		return n
	}
	enemies := count(defender)
	if enemies == 0 {
		score -= 200
	} else {
		score += count(attacker)*50/enemies - 50
	}
	if attacker.Personality == player.Chaotic {
		score = max(score, 10)
	}
	return dice.IntN(100) < score
}

func returnCapital(w *player.Player, town *city.City) {
	for _, c := range w.Cities {
		c.RemoveBuilding(building.BuildingFortress)
		c.RemoveBuilding(building.BuildingSummoningCircle)
	}
	w.Banished = false
	w.InterruptCastingSpell()
	town.AddBuilding(building.BuildingFortress)
	town.AddBuilding(building.BuildingSummoningCircle)
	w.Wizard.Race = town.Race
	w.UpdateUnrest()
}

// The return is public to known rivals. A town behind fog must not supply
// even a silhouette of its buildings, race or surroundings to the report.
type returnEvent struct {
	wizard string
	home   *city.City
	sound  int
}

func returnReport(viewer, wizard *player.Player, home *city.City, sound int) *returnEvent {
	e := &returnEvent{wizard: wizard.Wizard.Name, sound: sound}
	if viewer == wizard || viewer.IsVisible(home.X, home.Y, home.Plane) {
		e.home = home
	}
	return e
}

func (e *returnEvent) caption() (string, string) {
	destination := "The new fortress is beyond your sight"
	if e.home != nil {
		destination = fmt.Sprintf("%s  ·  %s (%d, %d)", e.home.String(), e.home.Plane, e.home.X, e.home.Y)
	}
	return e.wizard + " returns from banishment", destination
}

func fallenHeroFame(army *player.UnitStack) int {
	change := 0
	for _, u := range army.Units() {
		if u.IsHero() && u.GetHealth() <= 0 {
			change -= (int(u.GetHeroExperienceLevel()) + 1) / 2
		}
	}
	return change
}

func battleFame(winner, loser *player.Player, army *player.UnitStack, killed int, uncredited map[units.StackUnit]bool) (int, int) {
	gain, loss := 0, 0
	if killed >= 4 && !winner.IsNeutral() {
		gain++
		if loser.Fame > 20 {
			loss--
		}
	}
	for _, u := range army.Units() {
		if u.GetHealth() <= 0 && !uncredited[u] && u.GetRawUnit().StrategicCost() >= 600 {
			gain++
			break
		}
	}
	return gain, loss
}
