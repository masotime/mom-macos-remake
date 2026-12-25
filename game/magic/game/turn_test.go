package game

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func turnWorld() (*Game, *player.Player, *player.Player, *player.Player) {
	m, n, _ := raidWorld()
	m.Events = make(chan GameEvent, 1000)
	m.TurnNumber = 0
	p := m.GetHumanPlayer()
	q := player.MakePlayer(setup.WizardCustom{Name: "Rival", Banner: data.BannerRed, Race: data.RaceOrc}, false, 14, 10, nil, m)
	c := n.GetCities()[0]
	ChangeCityOwner(c, n, q, ChangeCityRemoveOwnerEnchantments)
	m.Players = []*player.Player{p, q, n}
	g := &Game{Model: m, Events: m.Events}
	for _, w := range []*player.Player{p, q} {
		c := w.GetCities()[0]
		c.ProducingBuilding = building.BuildingNone
		c.ProducingUnit = units.OrcSpearmen
		c.Production = 100
		c.Farmers = 6
		c.ResetCitizens()
		w.Gold = 200
		w.Mana = 100
	}
	return g, p, q, n
}

func TestReceiptsPrecedeRivalOrders(t *testing.T) {
	g, p, _, _ := turnWorld()
	c := p.GetCities()[0]
	c.Production = 0
	c.BuildingInfo[c.BuildingInfo.GetBuildingIndex(building.BuildingLibrary)].Research = 3
	c.AddBuilding(building.BuildingLibrary)
	c.AddBuilding(building.BuildingAlchemistsGuild)
	p.ResearchingSpell = spellbook.Spell{Name: "Stone Skin", Index: 7, ResearchCost: 500}
	before := g.Model.ComputePower(p)
	gold, work := p.GoldIncome(), c.WorkProductionRate()
	study := p.ComputeEffectiveResearchPerTurn(p.SpellResearchPerTurn(before), p.ResearchingSpell)
	if !g.prepareRivals(nil) {
		t.Fatal("planning interrupted")
	}
	c.RemoveBuilding(building.BuildingLibrary)
	c.RemoveBuilding(building.BuildingAlchemistsGuild)
	c.Workers, c.Farmers = c.Citizens(), 0
	if work == c.WorkProductionRate() || c.ComputePower() != 0 || c.ResearchProduction() != 0 {
		t.Fatal("city view should show the changed workforce and buildings")
	}
	start := p.Gold
	if got := g.fundMagic(p); got != before || p.Gold-start != gold || p.ResearchProgress != study {
		t.Errorf("got power %d gold %d study %v, expected %d %d %v", got, p.Gold-start, p.ResearchProgress, before, gold, study)
	}
	pop := c.Population
	g.advanceCities(p)
	if c.Production != work || c.Population < pop {
		t.Errorf("expected %.0f work and no starvation, got %.0f work and %d people", work, c.Production, c.Population)
	}
}

func TestRivalChecksTheOpeningHarvest(t *testing.T) {
	g, _, rival, _ := turnWorld()
	// Leave both food production and projected upkeep unscaled.
	g.Model.Settings.Difficulty = data.DifficultyIntro
	c := rival.GetCities()[0]
	c.Farmers, c.Workers = 6, c.NonRebels()-6
	if !g.prepareRivals(nil) || c.SurplusFood() != 3 {
		t.Fatal("expected food for three recruits")
	}
	for range c.SurplusFood() {
		armyMember(rival, units.OrcSpearmen, c.X)
	}
	c.Farmers, c.Workers = 5, c.NonRebels()-5
	if c.SurplusFood() >= rival.TotalUnitUpkeepFood() || rival.FoodPerTurn() != 0 {
		t.Fatalf("live surplus %d, recorded %d, rations %d, income %d", c.SurplusFood(), rival.CityReceipts().SurplusFood(c), rival.TotalUnitUpkeepFood(), rival.FoodPerTurn())
	}
	(&ai.Enemy2AI{}).ManageRealm(rival, g.Model)
	if c.Farmers != 5 {
		t.Errorf("moved a worker for a projected shortage in a later month, farmers %d", c.Farmers)
	}
}

func TestTownReceiptsRefreshAtConquest(t *testing.T) {
	g, p, q, _ := turnWorld()
	m := g.Model
	c := q.GetCities()[0]
	c.AddBuilding(building.BuildingAlchemistsGuild)
	before := m.ComputePower(p)
	bonus := c.ComputePower()
	if !g.prepareRivals(nil) || bonus == 0 {
		t.Fatal("missing opening income")
	}
	c.RemoveBuilding(building.BuildingAlchemistsGuild)
	ChangeCityOwner(c, q, p, ChangeCityRemoveOwnerEnchantments)
	c.AddBuilding(building.BuildingAlchemistsGuild)
	if m.ComputePower(p) != before || m.ComputePower(q) != 0 {
		t.Fatal("conquest must record income with the surviving buildings")
	}
	food := p.FoodPerTurn()
	armyMember(p, units.OrcSpearmen, c.X)
	if p.FoodPerTurn() != food-1 {
		t.Fatal("newly present soldiers still need provisions")
	}
	g.EndOfTurn()
	if m.CityReceipts() != nil || m.ComputePower(p) != before+c.ComputePower() || c.ComputePower() == 0 {
		t.Fatalf("ledger %v, power %d, expected %d + %d", m.CityReceipts(), m.ComputePower(p), before, c.ComputePower())
	}
}

func TestMarriageRefreshesOnlyTheNewTown(t *testing.T) {
	g, p, n := eventFixture()
	home, acquired := p.GetCities()[0], n.GetCities()[0]
	if !g.prepareRivals(nil) {
		t.Fatal("planning interrupted")
	}
	for _, town := range []*city.City{home, acquired} {
		town.AddBuilding(building.BuildingAlchemistsGuild)
	}
	if e, _ := g.tryEvent(RandomEventDiplomaticMarriage, p, firstEvent); e == nil {
		t.Fatal("marriage failed")
	}
	receipts := g.Model.CityReceipts()
	if receipts.Power(acquired) != acquired.ComputePower() || receipts.Power(home) == home.ComputePower() {
		t.Fatal("only the acquired town should be revalued")
	}
}

func TestPopulationChangeTitle(t *testing.T) {
	for _, tc := range []struct {
		n, farmers int
		want       string
	}{{6000, 0, "POPULATION DECLINE"}, {5999, 5, "CITY GROWTH"}} {
		g, p, _, _ := turnWorld()
		c := p.GetCities()[0]
		c.Population, c.Farmers = tc.n, tc.farmers
		c.Workers = c.Citizens() - c.Farmers
		g.advanceCities(p)
		got := ""
		for len(g.Events) != 0 {
			if scroll, ok := (<-g.Events).(*GameEventScroll); ok {
				got = scroll.Title
			}
		}
		if got != tc.want {
			t.Errorf("%d -> %d population, got %q, want %q", tc.n, c.Population, got, tc.want)
		}
	}
}

func TestSharedMonth(t *testing.T) {
	g, p, q, n := turnWorld()
	m := g.Model
	g.DoNextTurn()
	if m.CurrentPlayer != 1 || q.UnitCount() != 0 || p.UnitCount() != 0 {
		t.Fatal("early production")
	}
	g.DoNextTurn()
	if m.Players[m.CurrentPlayer] != n || q.UnitCount() != 0 || p.UnitCount() != 0 {
		t.Fatal("monthly settlement ran before neutral movement")
	}
	g.DoNextTurn()
	if m.TurnNumber != 1 || m.CurrentPlayer != 0 {
		t.Fatal("wrong month or player")
	}
	for _, w := range []*player.Player{p, q} {
		if w.UnitCount() != 1 || w.Stacks[0].Units()[0].GetExperience() != 1 {
			t.Fatal("both empires must have trained and received experience", w.GetBanner(), w.UnitCount())
		}
	}
	gold, mana := q.Gold, q.Mana
	g.DoNextTurn()
	if q.UnitCount() != 1 || q.Gold != gold || q.Mana != mana {
		t.Fatal("rival collected twice")
	}
}

func TestPaidSpellAwaitsAction(t *testing.T) {
	g, p, q, _ := turnWorld()
	spell := spellbook.Spell{Name: "Awareness", CastCost: 20, Magic: data.ArcaneMagic, Eligibility: spellbook.EligibilityOverlandOnly}
	q.RemainingCastingSkill = 25
	q.OrderSpell(spell)
	g.EndOfTurn()
	if !q.CastingSpell.Valid() || q.RemainingSpellCost() != 0 || q.HasEnchantment(data.EnchantmentAwareness) {
		t.Fatal("paid rival order fired before the human could respond", q.CastingSpell)
	}
	mana := p.Mana
	ok, _ := g.attackWizard(p, q, "Spell Blast", nil)
	g.DoNextTurn()
	if !ok || p.Mana != mana-20 || q.CastingSpell.Valid() || q.HasEnchantment(data.EnchantmentAwareness) {
		t.Fatal("paid spell couldn't be interrupted", p.Mana, mana)
	}
}

func TestTownSpellBeforeAutomaticMovement(t *testing.T) {
	useHDMap(t)
	for _, tc := range []string{"cast", "cancel", "retry", "still casting"} {
		t.Run(tc, func(t *testing.T) {
			g, p, _, _ := turnWorld()
			armyMember(p, units.OrcSpearmen, 3)
			army := p.Stacks[0]
			army.CurrentPath = pathfinding.Path{{4, 4}}
			town := p.GetCities()[0]
			p.OrderSpell(spellbook.Spell{Name: "Gaia's Blessing", CastCost: 20, Magic: data.NatureMagic, Eligibility: spellbook.EligibilityOverlandOnly})
			if tc != "still casting" {
				p.RemainingCastingSkill = 25
				if !p.AdvanceCasting() {
					t.Fatal("spell payment")
				}
			}
			g.StartPlayerTurn(p)
			if tc != "still casting" {
				if len(g.Events) != 1 {
					t.Fatalf("wanted only the targeting prompt, got %d events", len(g.Events))
				}
				target := (<-g.Events).(*GameEventSelectLocationForSpell)
				if tc == "retry" {
					town.AddEnchantment(data.CityEnchantmentGaiasBlessing, p.GetBanner())
					target.SelectedFunc(func() error { return nil }, town.X, town.Y)
					if len(g.Events) != 2 {
						t.Fatal("expected notice and another target prompt")
					}
					<-g.Events
					target = (<-g.Events).(*GameEventSelectLocationForSpell)
					town.CancelEnchantment(data.CityEnchantmentGaiasBlessing, p.GetBanner())
				}
				if tc != "cancel" {
					target.SelectedFunc(func() error { return nil }, town.X, town.Y)
					if len(g.Events) == 0 {
						t.Fatal("missing town spell")
					}
					if e, ok := (<-g.Events).(*GameEventTownSpell); !ok || e.Scene.Name != "Gaia's Blessing" {
						t.Fatal("army moved ahead of the town spell")
					}
					for len(g.Events) > 0 {
						if _, ok := (<-g.Events).(*GameEventRefreshUI); !ok {
							t.Fatal("unexpected movement during the spell")
						}
					}
				}
				if !g.resumeMovementAfterSpell() || g.resumeMovementAfterSpell() {
					t.Fatal("expected exactly one resumption")
				}
			}
			moves, cameras := 0, 0
			for len(g.Events) > 0 {
				switch (<-g.Events).(type) {
				case *GameEventMoveCamera:
					cameras++
				case *GameEventMoveUnit:
					moves++
				}
			}
			if p.SelectedStack != army || moves != 1 || cameras != 1 {
				t.Fatalf("route lost or repeated, %d moves and %d camera jumps", moves, cameras)
			}
		})
	}
}

func TestTimeStopPhases(t *testing.T) {
	g, p, q, n := turnWorld()
	m := g.Model
	p.AwarePlayer(q)
	p.PlayerRelations[q].PeaceCounter = 2
	p.AddEnchantment(data.EnchantmentTimeStop)
	p.Mana = 200
	u := armyMember(p, units.OrcSpearmen, 6)
	v := armyMember(q, units.OrcSpearmen, 0)
	for i := range 2 {
		g.DoNextTurn()
		if m.Players[m.CurrentPlayer] != n {
			t.Fatal("neutral did not get its raid phase")
		}
		g.DoNextTurn()
		if m.CityReceipts() != nil {
			t.Fatal("stale receipts after Time Stop")
		}
		if m.CurrentPlayer != 0 || p.UnitCount() != 1 || q.UnitCount() != 1 || p.Gold != 200 || q.Gold != 200 || p.Mana != 0 || p.HasEnchantment(data.EnchantmentTimeStop) != (i == 0) {
			t.Fatal("stopped economy or 200 mana threshold", i, p.Mana, p.Gold, q.Gold)
		}
		if p.PlayerRelations[q].PeaceCounter != 2 {
			t.Fatal("truce elapsed during Time Stop", i)
		}
		if u.GetExperience() != i+1 || v.GetExperience() != i {
			t.Fatal("XP recovery after cancellation", u.GetExperience(), v.GetExperience())
		}
	}
	g.DoNextTurn()
	if m.CurrentPlayer != 1 {
		t.Fatal("rivals did not resume")
	}
}

func TestComputerTimeStop(t *testing.T) {
	g, p, q, n := turnWorld()
	m := g.Model
	q.AddEnchantment(data.EnchantmentTimeStop)
	q.Mana = 200
	g.DoNextTurn()
	g.DoNextTurn()
	if m.Players[m.CurrentPlayer] != n {
		t.Fatal("neutral phase missing")
	}
	g.DoNextTurn()
	if m.Players[m.CurrentPlayer] != q || q.Mana != 0 || !q.HasEnchantment(data.EnchantmentTimeStop) {
		t.Fatal("human got a frozen turn")
	}
	ai.ReviewGlobals(q)
	g.DoNextTurn()
	g.DoNextTurn()
	if m.Players[m.CurrentPlayer] != p || q.HasEnchantment(data.EnchantmentTimeStop) || p.Gold != 200 || m.TurnNumber != 2 {
		t.Fatal("wrong recovery", m.TurnNumber, p.Gold)
	}
}

func TestStudyCompletionRoute(t *testing.T) {
	study := spellbook.Spell{Name: "Light", Magic: data.LifeMagic, ResearchCost: 40}
	next := spellbook.Spell{Name: "Dark", Magic: data.DeathMagic, ResearchCost: 80}
	for _, tc := range []struct{ first, last, ai bool }{
		{first: true}, {}, {last: true}, {ai: true, first: true}, {ai: true}, {ai: true, last: true},
	} {
		g, p, rival, _ := turnWorld()
		if tc.ai {
			p = rival
		}
		if !tc.first {
			p.ResearchingSpell, p.ResearchProgress = study, study.ResearchCost
			p.ResearchPoolSpells.AddSpell(study)
			p.ResearchCandidateSpells.AddSpell(study)
		}
		if !tc.last {
			p.ResearchPoolSpells.AddSpell(next)
			p.ResearchCandidateSpells.AddSpell(next)
		}
		g.fundMagic(p)
		g.finishResearch(p, nil)
		if !tc.first && (!p.KnownSpells.Contains(study) || p.ResearchProgress != 0 || !tc.ai && p.ResearchingSpell.Valid()) {
			t.Fatalf("study was not granted and cleared for %+v", tc)
		}
		if tc.ai {
			if tc.last {
				if p.ResearchingSpell.Valid() || p.PowerDistribution != (player.PowerDistribution{Mana: .5, Skill: .5}) {
					t.Fatal("expected an empty book and an equal split between mana and skill")
				}
			} else if p.ResearchingSpell.Name != next.Name || p.AIMagic.ReviewShares < 16 {
				t.Fatal("no immediate project and distribution review", p.ResearchingSpell.Name, p.AIMagic.ReviewShares)
			}
			if len(g.Events) != 0 {
				t.Fatal("AI study presented to human")
			}
			continue
		}
		if len(g.Events) != 1 {
			t.Fatalf("%+v queued %d events", tc, len(g.Events))
		}
		event := <-g.Events
		if tc.last {
			e, ok := event.(*GameEventLearnedSpell)
			if !ok || e.Spell != study || e.Player != p {
				t.Fatalf("last study offered another choice: %T", event)
			}
		} else {
			e, ok := event.(*GameEventResearchSpell)
			want := study
			if tc.first {
				want = spellbook.Spell{}
			}
			if !ok || e.Learned != want || e.Player != p {
				t.Fatalf("bad study event for %+v: %T", tc, event)
			}
		}
	}
}

func TestRivalFindsCurrentStudy(t *testing.T) {
	g, _, rival, _ := turnWorld()
	study := spellbook.Spell{Index: 2, Name: "Resist Elements", Magic: data.NatureMagic, ResearchCost: 40}
	next := spellbook.Spell{Index: 4, Name: "Giant Strength", Magic: data.NatureMagic, ResearchCost: 80}
	rival.AIMagic.ReviewShares = 9
	rival.ResearchingSpell, rival.ResearchProgress = study, 27
	for _, spell := range []spellbook.Spell{study, next} {
		rival.ResearchPoolSpells.AddSpell(spell)
		rival.ResearchCandidateSpells.AddSpell(spell)
	}
	g.ApplyTreasure(nil, rival, Treasure{Treasures: []TreasureItem{&TreasureSpell{Spell: study}}})
	if rival.ResearchingSpell.Name != next.Name || rival.ResearchProgress != 0 || len(g.Events) > 0 {
		t.Fatalf("replacement %q, progress %d, events %d", rival.ResearchingSpell.Name, rival.ResearchProgress, len(g.Events))
	}
	if rival.AIMagic.ReviewShares < 16 || rival.PowerDistribution.Research != .35 {
		t.Fatal("new study did not reset allocation", rival.AIMagic, rival.PowerDistribution)
	}
	g.ApplyTreasure(nil, rival, Treasure{Treasures: []TreasureItem{&TreasureSpell{Spell: next}}})
	if rival.ResearchingSpell.Valid() || rival.PowerDistribution.Research != 0 {
		t.Fatal("final discovery did not close the book")
	}
}

func TestTradeOrRewardReplacesOnlyTheActiveStudy(t *testing.T) {
	g, p, _, _ := turnWorld()
	study := spellbook.Spell{Index: 2, Name: "Resist Elements", Magic: data.NatureMagic, ResearchCost: 40}
	other := spellbook.Spell{Index: 4, Name: "Giant Strength", Magic: data.NatureMagic, ResearchCost: 80}
	last := spellbook.Spell{Index: 5, Name: "Web", Magic: data.NatureMagic, ResearchCost: 60}
	for _, spell := range []spellbook.Spell{study, other, last} {
		p.ResearchCandidateSpells.AddSpell(spell)
		p.ResearchPoolSpells.AddSpell(spell)
	}
	p.ResearchingSpell, p.ResearchProgress = study, 17
	p.LearnSpell(other)
	if g.Model.recheckStudy(p, study) || p.ResearchingSpell.Name != study.Name || p.ResearchProgress != 17 {
		t.Fatal("unrelated spell interrupted study")
	}
	p.LearnSpell(study)
	if !g.Model.recheckStudy(p, study) || p.ResearchProgress != 0 || !p.ResearchCandidateSpells.Contains(last) {
		t.Fatal("missing immediate research choice")
	}
	p.ResearchingSpell = last
	p.LearnSpell(last)
	if g.Model.recheckStudy(p, last) {
		t.Fatal("empty research picker")
	}
}

func TestRivalFirstResearchAfterIncome(t *testing.T) {
	g, _, p, _ := turnWorld()
	manager := ai.MakeEnemy2AI()
	p.AIBehavior = manager
	s := spellbook.Spell{Index: 2, Name: "Resist Elements", Magic: data.NatureMagic, ResearchCost: 40}
	p.ResearchCandidateSpells.AddSpell(s)
	p.ResearchPoolSpells.AddSpell(s)
	c := p.GetCities()[0]
	c.BuildingInfo[c.BuildingInfo.GetBuildingIndex(building.BuildingLibrary)].Research = 2
	c.AddBuilding(building.BuildingLibrary)
	manager.ManageRealm(p, g.Model)
	if p.ResearchingSpell.Valid() {
		t.Fatal("first project selected before opening settlement")
	}
	g.fundMagic(p)
	g.finishResearch(p, nil)
	if p.ResearchingSpell.Name != s.Name || p.ResearchProgress != 0 {
		t.Fatal("opening research credited to the new project", p.ResearchingSpell.Name, p.ResearchProgress)
	}
	timer := p.AIMagic.ReviewShares
	g.Model.TurnNumber++
	manager.ManageRealm(p, g.Model)
	g.fundMagic(p)
	g.finishResearch(p, nil)
	if p.AIMagic.ReviewShares != timer-1 || p.ResearchProgress <= 0 {
		t.Fatal("ordinary funding reset the review or lost the project", p.AIMagic, p.ResearchProgress)
	}
}

func TestRivalsIssueOrdersBeforeMovement(t *testing.T) {
	g, h, second, n := turnWorld()
	m := g.Model
	first := player.MakePlayer(setup.WizardCustom{Banner: data.BannerGreen, Race: data.RaceOrc}, false, 14, 10, nil, m)
	first.AIBehavior, second.AIBehavior = ai.MakeEnemy2AI(), ai.MakeEnemy2AI()
	m.Players = []*player.Player{h, first, second, n}
	m.CurrentPlayer = 0
	second.LiftFogAll(data.PlaneArcanus)
	m.ArcanusMap.SetCorruption(0, 4)
	priest := armyMember(second, units.HighMenPriest, 0)
	g.DoNextTurn()
	if m.CurrentPlayer != 1 || len(g.rivalOrders) != 2 || priest.GetBusy() != units.BusyStatusNone {
		t.Fatal("expected both plans and no execution before first rival moves")
	}
	// Even a rival with no troops and an empty plan has already thought.
	if orders, ok := g.rivalOrders[first]; !ok || len(orders) != 0 {
		t.Fatal("missing empty plan", orders)
	}
	g.takeOrders(nil, first)
	// The square changes during the first rival's turn. The second rival
	// still tries the original order, which must now fail its live check.
	m.ArcanusMap.RemoveCorruption(0, 4)
	g.DoNextTurn()
	orders, ok := g.takeOrders(nil, second)
	o := orderFor(t, orders, priest)
	if !ok || m.CurrentPlayer != 2 || o == nil || o.Action != ai.Cleanse || len(g.rivalOrders) != 0 {
		t.Fatal("replanned a later rival or kept spent orders", o)
	}
	g.applyFieldOrder(second, o)
	if priest.GetBusy() != units.BusyStatusNone {
		t.Fatal("purifying a clean square")
	}
}

func TestLiveMonthFinishesResearchAndAudienceBeforeRollover(t *testing.T) {
	g, h, rival, _ := turnWorld()
	m := g.Model
	m.TurnNumber = 119
	for _, p := range []*player.Player{h, rival} {
		p.GetCities()[0].AddBuilding(building.BuildingFortress)
		p.Gold = player.ReserveLimit + 200
	}
	h.AwarePlayer(rival)
	rival.AwarePlayer(h)
	// An insult at Hate always leads to a declaration, independent of the dice.
	r, back := h.PlayerRelations[rival], rival.PlayerRelations[h]
	r.VisibleRelation, back.VisibleRelation = -100, -100
	r.ActionStrength, r.Threats = -90, 1
	study := spellbook.Spell{Name: "Light", Magic: data.LifeMagic, ResearchCost: 40}
	next := spellbook.Spell{Name: "Dark", Magic: data.DeathMagic, ResearchCost: 80}
	h.ResearchingSpell, h.ResearchProgress = study, study.ResearchCost
	for _, s := range []spellbook.Spell{study, next} {
		h.ResearchPoolSpells.AddSpell(s)
		h.ResearchCandidateSpells.AddSpell(s)
	}
	studied, audience := false, false
	g.finishMonth(func(event GameEvent) {
		if m.TurnNumber != 119 {
			t.Fatalf("late prompt %T at turn %d", event, m.TurnNumber)
		}
		switch e := event.(type) {
		case *GameEventResearchSpell:
			if studied || e.Learned.Name != study.Name || !h.KnownSpells.Contains(study) || r.Treaty == data.TreatyWar {
				t.Fatal("study should open once, before negotiation")
			}
			studied = true
			h.ResearchingSpell = next
		case *GameEventDiplomacy:
			if audience || !studied || e.Enemy != rival || r.Treaty != data.TreatyWar || rival.Gold <= player.ReserveLimit {
				t.Fatal("expected the envoy after research and before capping reserves", r.Treaty, rival.Gold)
			}
			audience = true
			r.TradeInterest = 40
		}
	})
	if !studied || !audience || r.TradeInterest != 50 || rival.Gold != player.ReserveLimit || m.TurnNumber != 120 {
		t.Fatalf("study %t, audience %t, interest %d, gold %d, turn %d", studied, audience, r.TradeInterest, rival.Gold, m.TurnNumber)
	}
	for len(g.Events) > 0 {
		switch e := (<-g.Events).(type) {
		case *GameEventResearchSpell, *GameEventDiplomacy:
			t.Fatalf("repeated monthly prompt %T", e)
		}
	}
}
