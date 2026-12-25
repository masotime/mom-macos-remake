package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"image"
	"testing"
)

func TestBanishmentCounterCost(t *testing.T) {
	g, p, q, _ := conquestFixture()
	q.AddEnchantment(data.EnchantmentSuppressMagic)
	p.Banished = true
	s := spellbook.Spell{Name: "Spell of Return", Magic: data.ArcaneMagic, CastCost: 1000, Eligibility: spellbook.EligibilityOverlandOnly}
	for _, tc := range []struct {
		retorts              []data.Retort
		price, counters, fee int
	}{
		{nil, 1000, 83, 0},
		{[]data.Retort{data.RetortArchmage}, 1000, 50, 0},
		{[]data.Retort{data.RetortRunemaster}, 750, 100, 250},
		{[]data.Retort{data.RetortRunemaster, data.RetortArchmage}, 750, 62, 250},
	} {
		p.Wizard.Retorts = tc.retorts
		p.OrderSpell(s)
		cost := s.CounterCost(p.ComputeEffectiveSpellCost(s, true))
		blocked := 0
		for roll := range 250 {
			if hit, _ := g.Model.counterSpell(p, s, cost, func(int) int { return roll }); hit {
				blocked++
			}
		}
		fee := p.SpellBlastPrice(true)
		if cost != tc.price || blocked != tc.counters || fee != tc.fee {
			t.Errorf("retorts %v got counter cost %d, blocked %d/250, AI fee %d, want %d, %d, %d", tc.retorts, cost, blocked, fee, tc.price, tc.counters, tc.fee)
		}
	}
}

func TestCounterOrderAndSpectatorGlobal(t *testing.T) {
	g, p, q, r := conquestFixture()
	p.Wizard.Retorts = []data.Retort{data.RetortArchmage, data.RetortChaosMastery}
	p.AddEnchantment(data.EnchantmentSuppressMagic)
	q.AddEnchantment(data.EnchantmentTranquility)
	r.AddEnchantment(data.EnchantmentSuppressMagic)
	s := spellbook.Spell{Magic: data.ChaosMagic}
	for i, want := range []data.Enchantment{data.EnchantmentSuppressMagic, data.EnchantmentTranquility} {
		calls := 0
		ok, why := g.Model.counterSpell(p, s, 500, func(n int) int {
			if n != 250 {
				t.Fatal(n)
			}
			calls++
			if calls == i+1 {
				return 61
			}
			return 62
		})
		if !ok || why.Enchantment != want || calls != i+1 {
			t.Fatal(i, calls, why)
		}
	}
	g.WatchMode = true
	ran := 0
	g.Events <- &GameEventCastGlobalEnchantment{Player: q, Enchantment: data.DeathWish, After: func() { ran++ }}
	g.ProcessEvents(func() error { t.Fatal("spectator cast animated"); return nil })
	if ran != 1 {
		t.Fatal("spectator global lost its effect")
	}
}

func TestOverlandRemoval(t *testing.T) {
	m, rival, _ := raidWorld()
	p := m.Players[0]
	rival.Wizard.Retorts = []data.Retort{data.RetortArchmage, data.RetortSorceryMastery}
	for _, s := range []spellbook.Spell{
		{Name: "Stasis", CastCost: 100, Magic: data.SorceryMagic},
		{Name: "Flight", CastCost: 40, Magic: data.SorceryMagic},
		{Name: "Warp Node", CastCost: 100, Magic: data.ChaosMagic},
		{Name: "Famine", CastCost: 50, Magic: data.DeathMagic},
	} {
		m.allSpells.AddSpell(s)
	}
	action := spellbook.Spell{Name: "Disenchant Area", OverrideCost: 100}
	x, y, plane := 6, 4, data.PlaneArcanus
	node := &maplib.ExtraMagicNode{Warped: true, WarpedOwner: rival}
	m.ArcanusMap.ExtraMap[image.Pt(x, y)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindMagicNode: node}
	c := p.GetCities()[0]
	c.AddEnchantment(data.CityEnchantmentFamine, rival.GetBanner())
	c.AddEnchantment(data.CityEnchantmentProsperity, p.GetBanner())
	st := monsterStack(p, units.OrcSpearmen)
	applyStasis(st)
	u := st.Units()[0]
	u.AddEnchantment(data.UnitEnchantmentFlight)
	at := func(draw int) int {
		return m.disenchant(p, action, x, y, plane, func(n int) int {
			if n != 250 {
				t.Fatal(n)
			}
			return draw
		})
	}
	if at(125) != 0 || !node.Warped || at(124) != 3 || u.GetBusy() != units.BusyStatusNone || u.WorkTurns() != 0 || !u.HasEnchantment(data.UnitEnchantmentFlight) || c.HasEnchantment(data.CityEnchantmentFamine) || !c.HasEnchantment(data.CityEnchantmentProsperity) || node.WarpedOwner != nil {
		t.Fatal("area eligibility or threshold")
	}
	p.RemoveUnit(u)
	target := monsterStack(rival, units.OrcSpearmen).Units()[0]
	target.AddEnchantment(data.UnitEnchantmentSpellLock)
	target.AddEnchantment(data.UnitEnchantmentFlight)
	target.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin)
	if at(45) != 0 || at(44) != 1 || !target.HasEnchantment(data.UnitEnchantmentFlight) {
		t.Fatal("lock must shield other spells")
	}
	if at(35) != 0 {
		t.Fatal("unit defenses use five times the raw cost")
	}
	p.Wizard.Retorts = []data.Retort{data.RetortRunemaster}
	action.Name = "Disenchant True"
	if at(125) != 0 || at(124) != 1 || !target.HasEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin) {
		t.Fatal("true dispel, runemaster or mutation")
	}
}

func TestMonthlyMeteorUsesNightshade(t *testing.T) {
	m, rival, _ := raidWorld()
	p := m.Players[0]
	town := p.GetCities()[0]
	town.AddBuilding(building.BuildingAnimistsGuild)
	m.ArcanusMap.SetBonus(6, 4, data.BonusNightshade)
	if town.EffectiveNightshade() != 1 || !town.Counters(spellbook.Spell{Magic: data.ChaosMagic}, 0, m.DispelOwner(p.GetBanner())) {
		t.Fatal("nightshade should cancel a zero-cost monthly check")
	}
	m.ArcanusMap.SetCorruption(6, 4)
	if town.EffectiveNightshade() != 0 {
		t.Fatal("corruption")
	}
	rival.AddEnchantment(data.EnchantmentMeteorStorm)
	town.Outpost = true
	town.AddEnchantment(data.CityEnchantmentConsecration, p.GetBanner())
	g := Game{Model: m}
	g.worldEnchantments()
	if len(p.Cities) != 1 {
		t.Fatal("consecrated")
	}
	town.RemoveEnchantments(data.CityEnchantmentConsecration)
	g.worldEnchantments()
	if len(p.Cities) != 0 {
		t.Fatal("exposed outpost")
	}
}

func TestImportedAreaPowerSurvivesTargetSelection(t *testing.T) {
	for _, name := range []string{"Disenchant Area", "Disenchant True"} {
		g, p, _, _ := conquestFixture()
		// A DOS order records strength and an unpaid balance, without a
		// separate spellbook override. Clear the balance before targeting.
		p.CastingSpell = spellbook.Spell{Name: name, SpellType: 19, CastCost: 50, Eligibility: spellbook.EligibilityOverlandOnly}
		p.CastingCost, p.CastingSpellProgress = 150, 150
		if !g.resolvePaidOrder(p) || p.CastingSpell.Valid() || len(g.Events) == 0 {
			t.Fatal("expected a finished order and pending target", name)
		}
		target, ok := (<-g.Events).(*GameEventSelectLocationForSpell)
		if !ok || target.Spell.Cost(true) != 150 {
			t.Fatalf("%s lost its infusion at targeting, got %+v", name, target)
		}
	}
}

func TestDisenchantTargets(t *testing.T) {
	m, rival, _ := raidWorld()
	p := m.GetHumanPlayer()
	at := func(x int, plane data.Plane) bool { return m.canTargetDisenchant(p, x, 4, plane) }
	for _, z := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		node := &maplib.ExtraMagicNode{MeldingWizard: rival, Warped: true}
		m.GetMap(z).ExtraMap[image.Pt(3, 4)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindMagicNode: node}
		if at(3, z) {
			t.Fatal("unexplored node revealed")
		}
		p.ExploreFogSquare(3, 4, 1, z)
		if !at(3, z) || at(4, z) {
			t.Fatal("only the warped node should be eligible")
		}
		node.Warped = false
		if at(3, z) {
			t.Fatal("an ordinary node is not a dispel target")
		}
		rival.AddUnit(units.MakeOverworldUnit(units.OrcSpearmen, 3, 4, z))
		if at(3, z) {
			t.Fatal("army revealed through fog")
		}
		p.LiftFogSquare(3, 4, 1, z)
		if !at(3, z) {
			t.Fatal("visible army on ordinary node was ignored")
		}
		rival.FindStack(3, 4, z).Units()[0].AddEnchantment(data.UnitEnchantmentInvisibility)
		if at(3, z) {
			t.Fatal("invisible army revealed")
		}
		p.AddUnit(units.MakeOverworldUnit(units.OrcSpearmen, 4, 4, z))
		if !at(4, z) {
			t.Fatal("friendly unit was ignored")
		}
	}
	p.ExploreFogSquare(0, 4, 1, data.PlaneArcanus)
	if !at(0, data.PlaneArcanus) {
		t.Fatal("known town was ignored")
	}
}

func TestOverlandDispelOrder(t *testing.T) {
	m, other, _ := raidWorld()
	caster := m.Players[0]
	town := caster.GetCities()[0]
	for _, s := range []string{"Wall of Fire", "Famine", "Immolation", "Giant Strength"} {
		m.allSpells.AddSpell(spellbook.Spell{Name: s, CastCost: 20})
	}
	town.AddEnchantment(data.CityEnchantmentFamine, other.GetBanner())
	town.AddEnchantment(data.CityEnchantmentWallOfFire, other.GetBanner())
	target := monsterStack(other, units.OrcSpearmen).Units()[0]
	target.AddEnchantment(data.UnitEnchantmentGiantStrength)
	target.AddEnchantment(data.UnitEnchantmentImmolation)
	rolls := 0
	removed := m.disenchant(caster, spellbook.Spell{Name: "Disenchant Area", OverrideCost: 100}, 6, 4, data.PlaneArcanus, func(int) int {
		rolls++
		if rolls == 1 || rolls == 3 {
			return 0
		}
		return 249
	})
	if removed != 2 || rolls != 4 || town.HasEnchantment(data.CityEnchantmentWallOfFire) || !town.HasEnchantment(data.CityEnchantmentFamine) {
		t.Errorf("expected Wall of Fire before Famine, %d removals from %d rolls", removed, rolls)
	}
	if target.HasEnchantment(data.UnitEnchantmentImmolation) || !target.HasEnchantment(data.UnitEnchantmentGiantStrength) {
		t.Error("Immolation must roll before Giant Strength")
	}
}
