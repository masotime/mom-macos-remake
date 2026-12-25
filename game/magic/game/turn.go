package game

import (
	"fmt"
	"strings"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

func (m *GameModel) stoppedBy() *player.Player {
	for _, p := range m.Players {
		if !p.Defeated && p.HasEnchantment(data.EnchantmentTimeStop) {
			return p
		}
	}
	return nil
}

// recheckStudy runs after an external source of knowledge. It returns
// true only when the human needs a new choice. An unrelated discovery
// must never reset a project or open the research picker.
func (m *GameModel) recheckStudy(p *player.Player, previous spellbook.Spell) bool {
	if previous.Invalid() || p.ResearchingSpell.Valid() || !p.KnownSpells.Contains(previous) ||
		p.Defeated || p.IsNeutral() {
		return false
	}
	if p.IsHuman() {
		return len(p.ResearchCandidateSpells.Spells) > 0
	}
	ai.ChooseResearch(p, m)
	return false
}

func (g *Game) fundMagic(p *player.Player) int {
	power := g.Model.ComputePower(p)
	collectIncome(p, power)
	p.CastingSkillPower += p.CastingSkillPerTurn(power)
	if !p.MagicSuspended() && p.ResearchingSpell.Valid() {
		p.ResearchProgress += p.ComputeEffectiveResearchPerTurn(p.SpellResearchPerTurn(power), p.ResearchingSpell)
	}
	return power
}

// Every ruler receives income before anyone chooses a new project.
func (g *Game) finishResearch(p *player.Player, present func(GameEvent)) {
	if p.MagicSuspended() {
		return
	}
	spell := p.ResearchingSpell
	if spell.Valid() {
		if p.ResearchProgress < spell.ResearchCost {
			return
		}
		p.LearnSpell(spell)
	}
	if !p.IsHuman() {
		// Finish the choice before events, upkeep and the next AI planning
		// pass. No research from this month carries into the new project.
		if !g.Model.GetAggressiveAI() && (spell.Valid() || g.Model.TurnNumber < 2) {
			ai.ChooseResearch(p, g.Model)
		}
		return
	}
	var event GameEvent
	// A completed study and the next choice are a single book session.
	// Handle the final discovery even when no research remains.
	if !(g.Sample && g.Model.TurnNumber == 0) && len(p.ResearchCandidateSpells.Spells) > 0 {
		event = &GameEventResearchSpell{Player: p, Learned: spell}
	} else if spell.Valid() {
		event = &GameEventLearnedSpell{Player: p, Spell: spell}
	}
	if event != nil {
		if present == nil {
			g.Events <- event
		} else {
			present(event)
		}
	}
}

// One line per distinct loss, in the order first reported.
func upkeepReport(lost []string) string {
	count := make(map[string]int)
	var lines []string
	for _, msg := range lost {
		if count[msg] == 0 {
			lines = append(lines, msg)
		}
		count[msg]++
	}
	for i, msg := range lines {
		if count[msg] > 1 {
			lines[i] = fmt.Sprintf("%d × %s", count[msg], msg)
		}
	}
	return strings.Join(lines, "\n")
}

func (g *Game) payBills(p *player.Player) {
	lost := g.payUpkeep(p, dice.IntN)
	if p.IsHuman() && len(lost) > 0 {
		g.Events <- &GameEventScroll{Text: upkeepReport(lost)}
	}
}

// Before either hiring roll, even the human needs space for a full
// three-unit band below the rival limit. Check once per wizard.
func (m *GameModel) canOfferHires() bool {
	return m.worldUnitCount() < rivalUnitLimit-3
}

// Economic settlement belongs to the world clock. Every ruler receives
// income before the event roll. Nobody can move between that roll and
// the last town finishing its project.
func (g *Game) settleMonth(present func(GameEvent)) map[*player.Player]int {
	m := g.Model
	collected := make(map[*player.Player]int, len(m.Players))
	active := func(p *player.Player) bool { return !p.Skip && !p.Defeated }
	for _, p := range m.Players {
		if active(p) && !p.IsNeutral() {
			collected[p] = g.fundMagic(p)
		}
	}
	for _, p := range m.Players {
		if active(p) && !p.IsNeutral() {
			g.finishResearch(p, present)
		}
	}
	g.advanceEvents(g.Settings != nil && g.Settings.RandomEvents, dice.IntN)
	for _, p := range m.Players {
		if active(p) && !p.IsNeutral() {
			g.payBills(p)
		}
	}
	for _, p := range m.Players {
		if active(p) {
			g.advanceCities(p)
		}
	}
	m.receipts = nil
	m.reactToMaintainedMagic()
	g.worldEnchantments()
	// A monthly review must see the buildings left after Meteor Storm.
	if m.GrandVizier && len(m.Players) > 0 {
		if p := m.GetHumanPlayer(); active(p) {
			for _, c := range p.GetCities() {
				ai.VizierOrder(p, c, m, false, dice.IntN)
			}
		}
	}
	for _, p := range m.Players {
		if active(p) {
			g.makeOffers(p, present)
		}
	}
	m.advanceDiplomacy(present)
	m.coolVolcanoes(dice.IntN)
	return collected
}

func (g *Game) EndOfTurn() {
	g.finishMonth(nil)
}

// During play the answer can change the rest of this month's calculations.
// Reuse the same screens as manually opened and queued events.
func (g *Game) presentDecision(yield coroutine.YieldFunc, event GameEvent) {
	switch e := event.(type) {
	case *GameEventDiplomacy:
		g.showAudience(yield, e)
	case *GameEventLearnedSpell:
		g.doLearnSpell(yield, e.Player, e.Spell)
	case *GameEventResearchSpell:
		g.ResearchNewSpell(yield, e.Player, e.Learned)
	default:
		g.presentOffer(yield, event)
	}
}

func (g *Game) finishMonth(present func(GameEvent)) {
	m := g.Model
	caster := m.stoppedBy()
	for _, p := range m.Players {
		if !p.Skip && !p.Defeated && (caster == nil || p == caster) {
			m.DoPurify(p)
			m.DoBuildRoads(p)
		}
	}
	var collected map[*player.Player]int
	if caster == nil {
		collected = g.settleMonth(present)
	} else {
		m.receipts = nil
		caster.Mana -= data.EnchantmentTimeStop.UpkeepMana()
		if caster.Mana < 0 {
			caster.Mana = 0
			caster.RemoveEnchantment(data.EnchantmentTimeStop)
			if caster.IsHuman() {
				g.Events <- &GameEventNotice{Message: "Time Stop has ended. There was not enough mana to sustain it."}
			}
			// Cancellation precedes spell payments and recovery in the same month.
			caster = nil
		}
	}
	for _, p := range m.Players {
		if p.Skip || p.Defeated {
			continue
		}
		for _, c := range p.GetCities() {
			c.SoldBuilding = false
		}
		if caster == nil || p == caster {
			if !p.IsNeutral() {
				p.AdvanceCasting()
			}
			g.advanceTroops(p, dice.IntN)
		} else {
			herbs := p.HasEnchantment(data.EnchantmentHerbMastery)
			for u := range p.Units() {
				unitMagic(u, herbs, dice.IntN)
			}
			refreshMoves(p)
		}
		p.Gold = min(player.ReserveLimit, p.Gold)
		p.Mana = min(player.ReserveLimit, p.Mana)
	}
	m.recordHistory(collected)
	m.TurnNumber++
	if m.TurnNumber%4 == 0 {
		g.RequestRecovery()
	}
	for _, p := range m.Players {
		if !p.Skip && !p.Defeated && !p.IsNeutral() {
			p.UpdateFogVisibility()
			if p.HasEnchantment(data.EnchantmentAwareness) {
				g.doExploreFogForAwareness(p)
			}
		}
	}
	g.discoverWizards(nil)
	g.logTurn()
}

// A paid spell waits for its owner's action phase. For example, the
// human can blast an AI order after payment but before it takes effect.
func (g *Game) resolvePaidOrder(p *player.Player) bool {
	spell := p.CastingSpell
	if !spell.Valid() || p.RemainingSpellCost() != 0 {
		return false
	}
	g.doCastSpell(p, spell)
	p.InterruptCastingSpell()
	if p.Banished && spell.Name == "Spell of Return" {
		p.OrderSpell(spell)
	}
	return true
}

func (g *Game) StartPlayerTurn(p *player.Player) {
	if p.IsHuman() {
		g.Model.ScrollEvents = nil
	}
	if p.Skip || p.Defeated {
		return
	}
	p.MovedStacksThisTurn = 0
	p.SuppressAutoNextTurn = false
	// The training scenario gives its first company one free month.
	// Campaigns begin in January with exactly the setup reserves.
	if g.Sample && g.Model.TurnNumber == 0 {
		g.fundMagic(p)
		g.finishResearch(p, nil)
		g.payBills(p)
		g.advanceCities(p)
		p.AdvanceCasting()
		g.advanceTroops(p, dice.IntN)
		g.makeOffers(p, nil)
		p.UpdateFogVisibility()
	}
	// A target choice can enqueue a retry, a ward choice and finally a
	// cutscene. Even the first camera jump must wait for the entire chain.
	if g.resolvePaidOrder(p) && p.IsHuman() && len(g.Events) > 0 {
		g.movementAfterSpell = p
		return
	}
	g.selectTurnStack(p)
}

// Called when the event queue is empty, including after a cancelled cast.
// Selecting the first army can itself enqueue a move. Resume exactly once.
func (g *Game) resumeMovementAfterSpell() bool {
	p := g.movementAfterSpell
	if p == nil {
		return false
	}
	g.movementAfterSpell = nil
	if p.Defeated || p.Skip || g.Model.CurrentPlayer != 0 || g.Model.GetHumanPlayer() != p {
		return false
	}
	g.selectTurnStack(p)
	return true
}

func (m *GameModel) CityReceipts() city.Receipts { return m.receipts }

// The rival planning loop precedes the movement loop. A newly completed
// Time Stop can suspend even a wizard who has already given orders.
// Standard rivals commit to orders in wizard order. An empty plan is
// meaningful: do not give a second chance after seeing earlier armies move.
func (g *Game) prepareRivals(yield coroutine.YieldFunc) bool {
	m := g.Model
	// Freeze town yields before the first rival makes changes. Membership,
	// population and army costs are still evaluated at collection time.
	m.receipts = make(city.Receipts)
	for _, town := range m.AllCities() {
		m.receipts.Record(town)
	}
	g.rivalOrders = make(map[*player.Player][]player.AIDecision)
	m.retireObsoleteUnits()
	for _, p := range m.Players[1:] {
		if p.Skip || p.Defeated || p.IsNeutral() {
			continue
		}
		if stop := m.stoppedBy(); stop != nil && stop != p {
			continue
		}
		if p.AIBehavior != nil {
			p.AIBehavior.PreTurn(p)
		}
		if _, ok := p.AIBehavior.(*ai.Enemy2AI); ok && !m.GetAggressiveAI() {
			// Tick before a paid spell can install a fresh timer. Old native
			// saves default to zero, ready on the next active rival turn.
			p.AIMagic.CircleTimer--
			p.ReviewHostility(m.TurnNumber, m.Players)
			ai.ReviewMagicStrategy(p, m, dice.IntN)
		}
		hadOrder := p.CastingSpell.Valid()
		g.StartPlayerTurn(p)
		if p.AIBehavior != nil {
			p.AIBehavior.NewTurn(p)
		}
		if governor, ok := p.AIBehavior.(*ai.Enemy2AI); ok {
			if !m.GetAggressiveAI() {
				g.planRivalMagic(p, hadOrder)
			}
			governor.ManageRealm(p, m)
			for _, u := range ai.ReviewForces(p, m, m.Settings.Magic) {
				m.spellCasualty(p, u)
			}
			if !m.GetAggressiveAI() {
				g.shiftRivalArmies(p)
				plan, ready := g.planOrders(yield, p)
				if !ready {
					g.rivalOrders = nil
					m.receipts = nil
					return false
				}
				g.rivalOrders[p] = plan
				for _, u := range ai.ReviewSpecialists(p, m) {
					m.spellCasualty(p, u)
				}
			}
		}
	}
	return true
}

func (g *Game) takeOrders(yield coroutine.YieldFunc, p *player.Player) ([]player.AIDecision, bool) {
	if plan, ok := g.rivalOrders[p]; ok {
		delete(g.rivalOrders, p)
		return plan, true
	}
	// Raiders, alternative controllers and an entry mid-turn plan on demand.
	return g.planOrders(yield, p)
}

func (g *Game) DoNextTurn() {
	g.advanceTurn(nil)
}

func (g *Game) advanceTurn(yield coroutine.YieldFunc) {
	if g.TurnHook != nil {
		g.TurnHook()
	}
	m := g.Model
	if len(m.Players) == 0 {
		return
	}
	if m.CurrentPlayer < 0 {
		m.CurrentPlayer = 0
		g.StartPlayerTurn(m.Players[0])
		return
	}
	if m.CurrentPlayer == 0 && !g.prepareRivals(yield) {
		return
	}
	for i := m.CurrentPlayer + 1; i < len(m.Players); i++ {
		p := m.Players[i]
		if p.Defeated || p.Skip {
			continue
		}
		if stop := m.stoppedBy(); stop != nil && stop != p && !p.IsNeutral() {
			continue
		}
		m.CurrentPlayer = i
		if p.IsNeutral() && p.AIBehavior != nil {
			p.AIBehavior.PreTurn(p)
			p.AIBehavior.NewTurn(p)
		}
		return
	}
	g.rivalOrders = nil
	m.releaseFrozenRivals()
	var present func(GameEvent)
	if yield != nil && g.HudUI != nil {
		present = func(event GameEvent) { g.presentDecision(yield, event) }
	}
	g.finishMonth(present)
	m.CurrentPlayer = 0
	if stop := m.stoppedBy(); stop != nil && stop != m.Players[0] {
		// Slot zero is bypassed while a rival owns Time Stop.
		if !g.prepareRivals(yield) {
			return
		}
		for i, p := range m.Players {
			if p == stop {
				m.CurrentPlayer = i
				break
			}
		}
		return
	}
	g.StartPlayerTurn(m.Players[0])
}
