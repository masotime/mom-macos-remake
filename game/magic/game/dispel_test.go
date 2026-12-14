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
