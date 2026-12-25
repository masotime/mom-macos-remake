package game

import (
	"image"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/banish"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func conquestFixture() (*Game, *player.Player, *player.Player, *player.Player) {
	wizard := func(banner data.BannerType, human bool) *player.Player {
		return player.MakePlayer(setup.WizardCustom{Race: data.RaceHighMen, Banner: banner}, human, 6, 6, nil, &player.NoGlobalEnchantments{})
	}
	human, rival, neutral := wizard(data.BannerRed, true), wizard(data.BannerBlue, false), wizard(data.BannerBrown, false)
	events := make(chan GameEvent, 40)
	m := &GameModel{Players: []*player.Player{human, rival, neutral}, Events: events}
	m.allSpells.AddSpell(spellbook.Spell{Name: "Spell of Return", Magic: data.ArcaneMagic, OverrideCost: 1000})
	return &Game{Model: m, Events: events}, human, rival, neutral
}

func conquestTown(w *player.Player, x int, fort bool) *city.City {
	c := city.MakeCity("Tower", x, 1, w.Wizard.Race, nil, &NoCatchment{}, &NoServices{}, w)
	c.Population = 9000
	if fort {
		c.AddBuilding(building.BuildingFortress)
		c.AddBuilding(building.BuildingSummoningCircle)
	}
	w.AddCity(c)
	c.ResetCitizens()
	return c
}

func TestFortressLoss(t *testing.T) {
	for _, tc := range []struct {
		human       bool
		skill, mana int
		returning   bool
	}{
		{true, 7, 0, true}, {false, 39, 100, false}, {false, 40, 0, false}, {false, 40, 1, true}, {false, 41, 101, true},
	} {
		g, a, b, n := conquestFixture()
		if tc.human {
			a, b = b, a
		}
		target := conquestTown(b, 0, true)
		survivor := conquestTown(b, 1, false)
		survivor.Race = data.RaceBarbarian
		b.Mana, b.Gold, b.CastingSkillPower = tc.mana, 200, tc.skill*(tc.skill-1)+1
		b.Fame = 5
		b.OrderSpell(spellbook.Spell{Name: "Old", OverrideCost: 700})
		b.CastingSpellProgress = 600
		g.takeCity(a, b, target, cityCaptured)
		if b.Banished != tc.returning || b.Defeated == tc.returning || a.Mana != tc.mana/2 || a.Fame != 6 || b.Fame != 2 || !a.OwnsCity(target) || target.HasFortress() || n.Defeated {
			t.Fatalf("%+v banished %t, defeated %t, gold %d, fame %d, mana %d", tc, b.Banished, b.Defeated, a.Gold, a.Fame, a.Mana)
		}
		if g.Model.conquestOver() == tc.returning {
			t.Fatalf("%+v incorrect campaign result", tc)
		}
		if tc.returning {
			if b.RemainingSpellCost() != 1000 || b.Mana != tc.mana/2 || a.Gold != 100 || b.FindSummoningCity() != nil {
				t.Fatal("incorrect return")
			}
			if !tc.human {
				g.doCastSpell(b, b.CastingSpell)
				if b.Banished || b.FindFortressCity() != survivor || b.FindSummoningCity() != survivor || b.Wizard.Race != survivor.Race {
					t.Fatal("AI did not return to its own town")
				}
				for len(g.Events) > 0 {
					if _, ok := (<-g.Events).(*GameEventSelectLocationForSpell); ok {
						t.Fatal("human asked to choose AI fortress")
					}
				}
			}
		} else if a.Gold != 150 || !n.OwnsCity(survivor) || b.CastingSpell.Valid() {
			t.Fatal("remaining empire did not dissolve")
		}
	}
}
func TestConquestCleanupAndLoot(t *testing.T) {
	g, a, b, n := conquestFixture()
	target := conquestTown(b, 0, true)
	survivor := conquestTown(b, 1, false)
	target.BuildingInfo = make(building.BuildingInfos, 50)
	target.AddBuilding(building.BuildingBarracks)
	target.BuildingInfo[3].ConstructionCost = 85
	target.AddBuilding(building.BuildingSmithy)
	target.BuildingInfo[8].ConstructionCost = 75
	b.AddEnchantment(data.EnchantmentHolyArms)
	survivor.AddEnchantment(data.CityEnchantmentAltarOfBattle, b.GetBanner())
	node := &maplib.ExtraMagicNode{MeldingWizard: b, GuardianSpiritMeld: true, Warped: true}
	g.Model.MyrrorMap = &maplib.Map{ExtraMap: map[image.Point]map[maplib.ExtraKind]maplib.ExtraTile{{}: {maplib.ExtraKindMagicNode: node}}}
	for i, u := range []units.Unit{units.HighMenSwordsmen, units.MagicSpirit, units.HighMenSpearmen} {
		b.AddUnit(b.UpdateUnit(units.MakeOverworldUnit(u, 1+i/2, 1, data.PlaneArcanus)))
	}
	for _, name := range []string{"One", "Two", "Three"} {
		b.KnownSpells.AddSpell(spellbook.Spell{Name: name, Magic: data.ArcaneMagic, ResearchCost: 20})
	}
	b.KnownSpells.AddSpell(spellbook.Spell{Name: "Off realm", Magic: data.ChaosMagic})
	g.takeCity(a, b, target, cityRazed)
	if len(a.KnownSpells.Spells) != 2 || a.KnownSpells.FindByName("Off realm").Valid() || a.Gold != 15 || a.OwnsCity(target) {
		t.Fatal("raze loot")
	}
	if n.UnitCount() != 1 || !n.OwnsCity(survivor) || survivor.HasEnchantment(data.CityEnchantmentAltarOfBattle) || b.UnitCount() != 0 || len(b.Cities) > 0 || node.MeldingWizard != nil || node.GuardianSpiritMeld || node.Warped || b.HasEnchantment(data.EnchantmentHolyArms) {
		t.Fatal("elimination left active assets")
	}
	c := conquestTown(n, 3, false)
	for range 100 {
		if got := n.ComputePlunderedGold(c); got < 9 || got > 90 {
			t.Fatal(got)
		}
	}
	g.takeCity(a, n, c, cityCaptured)
	if n.Defeated || n.Gold != 0 {
		t.Fatal("neutral player treated as wizard")
	}
}
func TestCircleAndLastTown(t *testing.T) {
	g, a, b, _ := conquestFixture()
	home := conquestTown(a, 1, true)
	home.RemoveBuilding(building.BuildingSummoningCircle)
	c := conquestTown(a, 2, false)
	c.AddBuilding(building.BuildingSummoningCircle)
	c.ProducingUnit = units.HighMenSpearmen
	c.Production = 30
	g.takeCity(b, a, c, cityCaptured)
	if a.FindSummoningCity() != home || c.Production != 0 || !c.ProducingUnit.Equals(units.UnitNone) || c.ProducingBuilding != building.BuildingTradeGoods {
		t.Fatal("relocation or capture production")
	}
	if g.Model.conquestOver() {
		t.Fatal("premature defeat")
	}
	g.takeCity(b, a, home, cityRazed)
	if !g.Model.conquestOver() || !a.Defeated || a.Banished {
		t.Fatal("no final defeat")
	}
}

func TestBattleFame(t *testing.T) {
	_, a, b, _ := conquestFixture()
	u := units.MakeOverworldUnit(units.GreatDrake, 0, 1, data.PlaneArcanus)
	b.AddUnit(u)
	b.Fame = 20
	if gain, loss := countBattleLosses(b.Stacks[0], 4, nil).fame(a, b); gain != 1 || loss != 0 {
		t.Fatalf("survivors %d %d", gain, loss)
	}
	b.Fame++
	u.Damage = u.GetMaxHealth()
	if gain, loss := countBattleLosses(b.Stacks[0], 4, nil).fame(a, b); gain != 2 || loss != -1 {
		t.Fatalf("death %d %d", gain, loss)
	}
	controlled := &combat.Army{Uncredited: map[units.StackUnit]bool{u: true}}
	fewer := countBattleLosses(b.Stacks[0], 4, controlled)
	if gain, loss := fewer.fame(a, b); fewer.killed != 3 || gain != 0 || loss != 0 {
		t.Fatalf("controlled Great Drake %d %d %d", fewer.killed, gain, loss)
	}
	raised := &combat.Army{RaisedLosses: []units.StackUnit{u}}
	more := countBattleLosses(player.MakeUnitStackFromUnits(nil), 3, raised)
	if gain, loss := more.fame(a, b); more.killed != 4 || gain != 2 || loss != -1 {
		t.Fatalf("lost animated Great Drake %d %d %d", more.killed, gain, loss)
	}
}

func TestHeroPenaltyBeforeBattleFame(t *testing.T) {
	_, a, b, _ := conquestFixture()
	h := hero.MakeHeroSimple(hero.HeroBrax)
	h.Experience = 20
	h.Damage = h.GetMaxHealth()
	losses := countBattleLosses(player.MakeUnitStackFromUnits([]units.StackUnit{h}), 4, nil)
	for fame, want := range map[int]int{20: -1, 21: -1, 22: -2} {
		b.Fame = fame
		if gain, loss := losses.fame(a, b); gain != 1 || loss != want {
			t.Fatalf("base %d, gain %d, loss %d", fame, gain, loss)
		}
	}
}

func TestHeroCasualtyValue(t *testing.T) {
	_, a, b, _ := conquestFixture()
	for _, kind := range hero.AllHeroTypes() {
		h := hero.MakeHeroSimple(kind)
		price, bonus := h.BaseHireFee(), 0
		if kind == hero.HeroTorin {
			price, bonus = 600, 1
		}
		if got := h.GetRawUnit().StrategicCost(); got != price {
			t.Errorf("%s strategic value %d, want %d", h.Name, got, price)
		}
		h.Damage = h.GetMaxHealth()
		stack := player.MakeUnitStackFromUnits([]units.StackUnit{h})
		if gain, _ := countBattleLosses(stack, 1, nil).fame(a, b); gain != bonus {
			t.Errorf("%s gave %d fame, want %d", h.Name, gain, bonus)
		}
	}
}

func TestConquestReserveLimitsAndResignation(t *testing.T) {
	for _, balance := range []int{0, 29998} {
		g, loser, winner, _ := conquestFixture()
		target := conquestTown(loser, 0, true)
		conquestTown(loser, 1, false)
		winner.Mana, winner.Gold = balance, balance
		loser.Mana, loser.Gold = 101, 200
		g.takeCity(winner, loser, target, cityCaptured)
		if !loser.Banished || winner.Mana != min(balance+50, 30000) || winner.Gold != min(balance+100, 30000) {
			t.Fatal("exile spoils")
		}
		g.Model.resignInExile(winner, loser)
		g.Model.resignInExile(winner, loser)
		if !loser.Defeated || winner.Mana != min(balance+75, 30000) || winner.Gold != min(balance+150, 30000) || winner.Fame != 11 {
			t.Errorf("final rewards %+v", []int{winner.Mana, winner.Gold, winner.Fame})
		}
	}
}

func TestOutpostLossNotice(t *testing.T) {
	for _, defend := range []bool{false, true} {
		g, a, b, _ := conquestFixture()
		if defend {
			a, b = b, a
		}
		a.Gold, a.Fame, b.Gold, b.Fame = 32, 6, 90, 7
		home := conquestTown(b, 2, true)
		post := conquestTown(b, 1, false)
		post.Name, post.Outpost, post.Population = "Willow", true, 300
		if g.resolveTown(nil, a, nil, b, post, nil) != cityRazed || len(b.Cities) != 1 || b.Cities[home.GetPlanePoint()] != home || len(a.Cities) != 0 {
			t.Fatal("outpost retained or occupied")
		}
		if a.Gold != 32 || a.Fame != 6 || b.Gold != 90 || b.Fame != 7 {
			t.Fatal("outpost changed gold or Fame")
		}
		if len(g.Events) != 1 {
			t.Fatalf("expected one notice, got %d", len(g.Events))
		}
		msg, ok := (<-g.Events).(*GameEventScroll)
		if !ok || msg.Title != "Outpost destroyed" || !strings.Contains(msg.Text, "Willow on Arcanus (1, 1)") || strings.Contains(msg.Text, "no gold") == defend {
			t.Fatalf("defending %v, got %#v", defend, msg)
		}
	}
}

func TestConquestReportsBeforeAndAfterTransfer(t *testing.T) {
	for _, tc := range []struct {
		extra             bool
		skill, gold, mana int
		want              banish.Outcome
		report            string
	}{
		{true, 39, 0, 0, banish.RealmDissolved, "You took 100 gold from Tower.\nYou gained 50 gold and 66 mana from Vega’s reserves."},
		{true, 40, 0, 0, banish.Exiled, "You took 100 gold from Tower.\nYou gained 66 mana from Vega’s reserves."},
		{false, 40, 0, 0, banish.FinalCity, "You took 200 gold from Tower.\nYou gained 66 mana from Vega’s reserves."},
		{true, 21, 29972, 30000, banish.RealmDissolved, "You took 28 gold from Tower."},
		{true, 21, 29885, 29995, banish.RealmDissolved, "You took 100 gold from Tower.\nYou gained 15 gold and 5 mana from Vega’s reserves."},
	} {
		g, a, b, _ := conquestFixture()
		target := conquestTown(b, 0, true)
		if tc.extra {
			conquestTown(b, 1, false)
		}
		a.Gold, a.Mana = tc.gold, tc.mana
		b.Wizard.Name = "Vega"
		b.Gold, b.Mana, b.CastingSkillPower = 200, 133, tc.skill*(tc.skill-1)+1
		g.takeCity(a, b, target, cityCaptured)
		if len(g.Events) < 2 {
			t.Fatalf("missing events for %+v", tc)
		}
		if m, ok := (<-g.Events).(*GameEventScroll); !ok || m.Text != tc.report {
			t.Fatalf("%+v: unexpected payment report %#v", tc, m)
		}
		if e, ok := (<-g.Events).(*GameEventShowBanish); !ok || e.Outcome != tc.want {
			t.Fatalf("%+v: unexpected ending %#v", tc, e)
		}
	}
}

func TestCircleReturnNotice(t *testing.T) {
	for _, reason := range []cityResult{cityCaptured, cityRazed, cityRuins} {
		g, p, q, _ := conquestFixture()
		home := conquestTown(p, 1, true)
		home.RemoveBuilding(building.BuildingSummoningCircle)
		c := conquestTown(p, 2, false)
		c.AddBuilding(building.BuildingSummoningCircle)
		c.Name = "Camp"
		p.Gold = 20
		g.takeCity(q, p, c, reason)
		if len(g.Events) == 0 {
			t.Fatalf("%v: missing loss notice", reason)
		}
		notice, ok := (<-g.Events).(*GameEventScroll)
		if !ok || !strings.Contains(notice.Text, "\nYour treasury lost 10 gold.\nSummoning Circle moved to Tower  ·  Arcanus (1, 1).") || p.FindSummoningCity() != home {
			t.Fatalf("%v: relocation missing, got %#v", reason, notice)
		}
		conquestTown(q, 3, true)
		if circleReturnNotice(q) != "" {
			t.Fatal("revealed a rival fortress")
		}
	}
}

func TestReturnFortressScouting(t *testing.T) {
	for _, visible := range []bool{false, true} {
		g, h, p, _ := conquestFixture()
		p.Wizard.Name = "Lia"
		p.Banished = true
		h.AwarePlayer(p)
		old := conquestTown(p, 2, false)
		dest := conquestTown(p, 3, false)
		old.Founded, dest.Founded = 1, 2
		dest.Name = "Cairn"
		z := data.PlaneArcanus
		makeUnit := func(raw units.Unit, x int) units.StackUnit {
			return p.AddUnit(units.MakeOverworldUnitFromUnit(raw, x, 1, z, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
		}
		makeUnit(units.OrcCavalry, 2)
		makeUnit(units.OrcSpearmen, 3)
		u := makeUnit(units.GreatDrake, 3)
		p.SplitStack(p.FindStackByUnit(u), []units.StackUnit{u})
		h.ExploreFogSquare(3, 1, 1, z)
		if visible {
			h.LiftFogSquare(3, 1, 1, z)
		}
		g.doCastSpell(p, g.Model.allSpells.FindByName("Spell of Return"))
		if p.Banished || p.FindFortressCity() != dest || p.FindSummoningCity() != dest || len(g.Events) != 1 {
			t.Fatal("wrong strongest town or return event", visible, len(g.Events))
		}
		n, ok := (<-g.Events).(*returnEvent)
		if !ok || (n.home != nil) != visible || visible && n.home != dest {
			t.Fatal("return scene exposed the wrong town", visible, n)
		}
		title, caption := n.caption()
		if !strings.Contains(title, "Lia") || strings.Contains(caption, "Cairn") != visible || strings.Contains(caption, "(3, 1)") != visible {
			t.Fatal("fortress information", visible, title, caption)
		}
		if returnReport(p, p, dest, 0).home != dest {
			t.Fatal("the returning wizard cannot see the capital")
		}
	}
}

func TestConquestSpellDraws(t *testing.T) {
	_, winner, loser, _ := conquestFixture()
	winner.Wizard.AddMagicLevel(data.DeathMagic, 1)
	loser.Wizard.AddMagicLevel(data.DeathMagic, 3)
	for _, s := range []spellbook.Spell{
		{Name: "Third", Magic: data.DeathMagic, Index: 3},
		{Name: "Too rare", Magic: data.DeathMagic, Index: 25, Rarity: spellbook.SpellRarityRare},
		{Name: "First", Magic: data.DeathMagic, Index: 1},
		{Name: "Other realm", Magic: data.ChaosMagic, Index: 81},
	} {
		loser.KnownSpells.AddSpell(s)
	}
	draws := 0
	got := drawConquestSpells(winner, loser, func(n int) int {
		draws++
		if draws <= 100 {
			if n != 3 {
				t.Fatalf("first stage die %d, want three shared-realm slots", n)
			}
			if draws == 1 {
				return 2 // a rejected rarity still uses a trial
			}
			return draws % 2
		}
		if n != 2 || draws > 103 {
			t.Fatalf("loot draw %d, d%d", draws, n)
		}
		if draws == 103 {
			return 0
		}
		return 1 // repeat the first selection once
	})
	if draws != 103 || len(got) != 2 || got[0] != "Third" || got[1] != "First" || !winner.KnownSpells.FindByName("First").Valid() {
		t.Fatalf("got %v from %d draws", got, draws)
	}
}

func TestCityCurseBilledToCaster(t *testing.T) {
	g, a, b, _ := conquestFixture()
	c := conquestTown(b, 1, false)
	c.AddEnchantment(data.CityEnchantmentPestilence, a.GetBanner())
	c.AddEnchantment(data.CityEnchantmentWallOfFire, b.GetBanner())
	if x, y := a.TotalEnchantmentUpkeep(g.Model), b.TotalEnchantmentUpkeep(g.Model); x != 5 || y != 2 {
		t.Fatalf("attacker pays %d, defender pays %d, want 5 and 2", x, y)
	}
	c.CancelEnchantment(data.CityEnchantmentPestilence, a.GetBanner())
	if x, y := a.TotalEnchantmentUpkeep(g.Model), b.TotalEnchantmentUpkeep(g.Model); x != 0 || y != 2 {
		t.Fatalf("after dispel attacker pays %d, defender pays %d, want 0 and 2", x, y)
	}
}

func TestRazeBeforeCasualtyCleanup(t *testing.T) {
	g, defender, attacker, _ := turnWorld()
	attacker.Personality = player.Aggressive
	town := defender.GetCities()[0]
	for range 4 {
		armyMember(attacker, units.OrcSwordsmen, 5)
	}
	stack := attacker.FindStack(5, 4, data.PlaneArcanus)
	guard := armyMember(defender, units.OrcSpearmen, town.X)
	guard.AdjustHealth(-guard.GetHealth())
	// At 4:1 all hundred faces pass. At 4:0 none do.
	battle := &townBattle{combat: &combat.CombatModel{AttackingArmy: &combat.Army{}, DefendingArmy: &combat.Army{}}, guards: defender.FindStackByUnit(guard)}
	if g.Model.razeForces(attacker, defender, stack, town, battle).chance(attacker, defender) != 100 {
		t.Fatal("dead garrison disappeared before the raze decision")
	}
	defender.RemoveUnit(guard)
	if g.Model.razeForces(attacker, defender, stack, town, nil).chance(attacker, defender) != 0 {
		t.Fatal("unguarded city treated as contested")
	}
}

func TestRazeOnSettlementIsland(t *testing.T) {
	g, defender, attacker, _ := turnWorld()
	town := defender.GetCities()[0]
	home := conquestTown(defender, 0, false)
	home.AddBuilding(building.BuildingSummoningCircle)
	clear(g.Model.ArcanusMap.Map.Terrain[3])
	clear(g.Model.ArcanusMap.Map.Terrain[11])
	attacking := armyMember(attacker, units.OrcSwordsmen, 5)
	recalled := armyMember(attacker, units.OrcSwordsmen, 5)
	fallen := armyMember(attacker, units.OrcSwordsmen, 5)
	fallen.AdjustHealth(-fallen.GetHealth())
	stack := attacker.FindStackByUnit(attacking)
	guard := func() units.StackUnit { return armyMember(defender, units.OrcSpearmen, town.X) }
	corpse, slain, retreating, recalledGuard := guard(), guard(), guard(), guard()
	corpse.AdjustHealth(-corpse.GetHealth())
	slain.AdjustHealth(-slain.GetHealth())
	fight := &combat.CombatModel{
		AttackingArmy:    &combat.Army{RecalledUnits: []*combat.ArmyUnit{{Unit: recalled}}},
		DefendingArmy:    &combat.Army{RecalledUnits: []*combat.ArmyUnit{{Unit: recalledGuard}}},
		ZombieSources:    []units.StackUnit{corpse},
		SurvivingSummons: 1,
	}
	battle := &townBattle{
		combat:  fight,
		guards:  defender.FindStackByUnit(slain),
		retreat: []escapeMove{{unit: retreating, to: image.Pt(3, 4)}},
		raised:  joinRaised(fight, attacker, defender, stack),
	}
	// The two recalls and the escaping defender remain active, but their
	// overland records no longer count on this island. The fallen soldiers
	// count until removal, with the zombie changing sides exactly once.
	got := g.Model.razeForces(attacker, defender, stack, town, battle)
	if want := (razeTally{active: 6, own: 3, enemy: 1}); got != want {
		t.Fatalf("town forces %+v, want %+v", got, want)
	}
	if retreating.GetX() != town.X || defender.FindStackByUnit(corpse) != battle.guards || recalled.GetX() != 5 {
		t.Fatal("census moved a participant ahead of the battle report")
	}
}

func TestRazePersonalities(t *testing.T) {
	_, d, a, _ := turnWorld()
	a.AwarePlayer(d)
	for _, tc := range []struct {
		p      player.Personality
		bias   int
		troops razeTally
		want   int
	}{
		{player.Lawful, 0, razeTally{2, 3, 1}, 0},
		{player.Lawful, -1, razeTally{2, 3, 2}, 60},
		{player.Lawful, 1, razeTally{3, 3, 2}, 50},
		{player.Peaceful, 0, razeTally{3, 6, 1}, 50},
		{player.Chaotic, 0, razeTally{3, 1, 0}, 10},
		{player.Maniacal, 0, razeTally{2, 2, 3}, 18},
		{player.Ruthless, 0, razeTally{3, 2, 2}, 10},
	} {
		a.Personality = tc.p
		a.PlayerRelations[d].HiddenRelation = tc.bias
		if got := tc.troops.chance(a, d); got != tc.want {
			t.Errorf("%+v: got %d", tc, got)
		}
	}
}

func TestCaptureAddsToSignedFame(t *testing.T) {
	for _, raze := range []bool{false, true} {
		g, a, b, _ := conquestFixture()
		c := conquestTown(b, 0, false)
		conquestTown(b, 1, false)
		a.Fame, b.Fame = -8, 1
		result, want := cityCaptured, a.Fame+c.FameForCaptureOrRaze(true)
		if raze {
			result, want = cityRazed, 0
		}
		g.takeCity(a, b, c, result)
		if a.Fame != want || b.Fame != 0 {
			t.Fatalf("raze %v got %d/%d Fame, want %d/0", raze, a.Fame, b.Fame, want)
		}
	}
}

func TestExiledCircleAfterReload(t *testing.T) {
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		g, human, rival, _ := conquestFixture()
		tower := conquestTown(rival, 1, true)
		tower.RemoveBuilding(building.BuildingSummoningCircle)
		for _, world := range []data.Plane{plane, plane.Opposite()} {
			site := city.MakeCity("Outlying", 2, 1, rival.Wizard.Race, nil, &NoCatchment{}, &NoServices{}, rival)
			site.Plane, site.Population = world, 4000
			rival.AddCity(site)
		}
		displaced := rival.FindCity(2, 1, plane)
		displaced.AddBuilding(building.BuildingSummoningCircle)
		rival.Mana, rival.CastingSkillPower = 2000, 1600
		g.takeCity(human, rival, tower, cityCaptured)
		if !rival.Banished || rival.FindSummoningCity() != nil {
			t.Fatal("circle stayed active during exile")
		}
		// Older imports rebuilt the circle from stale coordinates even
		// though the wizard no longer had an active fortress.
		displaced.AddBuilding(building.BuildingSummoningCircle)
		restore := func(p *player.Player) *player.Player {
			saved := player.SerializePlayer(p)
			q, cities, _ := player.ReconstructPlayer(&saved, g.Model, g.Model.allSpells, nil, &NoServices{})
			cities(nil, nil)
			for _, c := range q.Cities {
				c.CatchmentProvider = &NoCatchment{}
			}
			return q
		}
		p := restore(rival)
		if !p.Banished || p.CastingSpell.Name != "Spell of Return" || p.FindSummoningCity() != nil || p.FindFortressCity() != nil {
			t.Fatal("stale circle came back during exile", plane)
		}
		town := p.FindCity(2, 1, plane.Opposite())
		if town == nil || p.FindCity(2, 1, plane) == nil {
			t.Fatal("lost town")
		}
		returnCapital(p, town)
		p = restore(p)
		home := p.FindCity(2, 1, plane.Opposite())
		if home == nil || p.Banished || !home.HasFortress() || !home.HasSummoningCircle() || p.FindCity(2, 1, plane).HasSummoningCircle() {
			t.Fatal("lost circle after return", plane)
		}
	}
}
