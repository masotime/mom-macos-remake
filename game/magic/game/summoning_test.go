package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"testing"
)

func lostHero(t *testing.T, p *player.Player, ty hero.HeroType) *hero.Hero {
	t.Helper()
	h := p.HeroPool[ty]
	if !p.AddHero(h, 2, 3, data.PlaneArcanus) {
		t.Fatal("hire")
	}
	h.AddExperience(47)
	h.SetName("Fallow")
	h.AddEnchantment(data.UnitEnchantmentBless)
	h.Equipment[0] = &artifact.Artifact{Name: "Token"}
	h.AdjustHealth(-h.GetHealth())
	p.RemoveUnit(h)
	return h
}

func TestResurrectionAtMovedCircle(t *testing.T) {
	g, p, _, _ := turnWorld()
	p.GetCities()[0].AddBuilding(building.BuildingFortress)
	altar := city.MakeCity("Altar", 7, 3, data.RaceOrc, g.Model.BuildingInfo, g.Model.MyrrorMap, g.Model, p)
	altar.Plane = data.PlaneMyrror
	p.AddCity(altar)
	h := lostHero(t, p, hero.HeroBrax)
	torin := lostHero(t, p, hero.HeroTorin)
	spell := spellbook.Spell{Name: "Resurrection"}
	g.doCastSpell(p, spell)
	if h.Status != hero.StatusDead || p.UnitCount() != 0 {
		t.Fatal("consumed hero without circle")
	}
	altar.AddBuilding(building.BuildingSummoningCircle)
	g.doCastSpell(p, spell)
	if h.Status != hero.StatusEmployed || h.GetPlanePoint() != altar.GetPlanePoint() || g.Model.Plane != altar.Plane || torin.Status != hero.StatusAvailable || torin.GetExperience() != 20 {
		t.Fatal("automatic resurrection", h.Status, h.GetPlanePoint())
	}
	if h.GetName() != "Fallow" || h.GetExperience() != 47 || h.GetHealth() != h.GetMaxHealth() || h.HasEnchantment(data.UnitEnchantmentBless) || h.Equipment[0] != nil || h.GetMovesLeft(true).IsZero() {
		t.Fatal("incorrect restored record")
	}
	anim := 0
	for len(g.Events) > 0 {
		switch (<-g.Events).(type) {
		case *GameEventRunUI:
			t.Fatal("no choice necessary")
		case *GameEventInvokeRoutine:
			anim++
		}
	}
	if anim != 1 {
		t.Fatal("animation count", anim)
	}
	g.doIncarnation(p)
	if e, ok := (<-g.Events).(*GameEventHireHero); !ok || e.Hero != torin || !e.Summoned {
		t.Fatal("dead Chosen requires Incarnation")
	}
}

func TestRivalRestoresLastDeadRank(t *testing.T) {
	for bonuses := range 4 {
		g, _, p, _ := turnWorld()
		c := p.GetCities()[0]
		c.AddBuilding(building.BuildingFortress)
		want := 20
		if bonuses&1 != 0 {
			p.Wizard.Retorts = []data.Retort{data.RetortWarlord}
		}
		if bonuses&2 != 0 {
			p.AddEnchantment(data.EnchantmentCrusade)
		}
		h := lostHero(t, p, hero.HeroFang)
		other := lostHero(t, p, hero.HeroBrax)
		lostHero(t, p, hero.HeroTorin)
		if h.GetExperience() != want || h.GetHealth() != 0 {
			t.Fatal("recorded rank", h.GetExperience(), h.GetHealth())
		}
		g.doCastSpell(p, spellbook.Spell{Name: "Resurrection"})
		if h.GetHeroExperienceLevel() != units.GetHeroExperienceLevel(47, bonuses&1 != 0, bonuses&2 != 0) {
			t.Errorf("promotions counted twice with bonuses %d", bonuses)
		}
		if h.Status != hero.StatusEmployed || other.Status != hero.StatusDead || h.GetPlanePoint() != c.GetPlanePoint() || h.GetExperience() != want || h.GetHealth() != h.GetMaxHealth() {
			t.Fatal("rival resurrection", h.Status, h.GetExperience(), h.GetPlanePoint())
		}
	}
}

func TestSummonCapacity(t *testing.T) {
	g, p, rival, n := turnWorld()
	for i := range 980 {
		// Count units of every owner, including raiders.
		if g.Model.canSummon(rival) != (i < 950) || !g.Model.canSummon(p) {
			t.Fatal("at", i)
		}
		u := units.MakeOverworldUnit(units.OrcSpearmen, 0, 0, data.PlaneArcanus)
		n.Stacks = append(n.Stacks, player.MakeUnitStackFromUnits([]units.StackUnit{u}))
	}
	g.doCastSpell(p, spellbook.Spell{Name: "Incarnation"})
	if g.Model.canSummon(p) || len(g.Events) == 0 {
		t.Fatal("missing cap")
	}
	if _, ok := (<-g.Events).(*GameEventNotice); !ok {
		t.Fatal("missing warning")
	}
}

func TestRecruitmentAndSummoningLimits(t *testing.T) {
	g, h, p, n := turnWorld()
	m := g.Model
	add := func(number int) {
		for i := range number {
			u := units.MakeOverworldUnitFromUnit(units.OrcSpearmen, 2, 2, data.Plane(i%2), n.GetBanner(), n.MakeExperienceInfo(), n.MakeUnitEnchantmentProvider())
			n.Stacks = append(n.Stacks, player.MakeUnitStackFromUnits([]units.StackUnit{u}))
		}
	}
	add(946)
	if !m.canOfferHires() {
		t.Fatal("last hiring roll suppressed")
	}
	add(1)
	if m.canOfferHires() || !m.canSummon(p) || !h.CanRecruit(3) {
		t.Fatal("947 units should block paid offers only")
	}
	add(3)
	if !p.CanRecruit(1) || p.CanRecruit(2) || m.canSummon(p) || m.canSummon(n) {
		t.Fatal("rival boundary")
	}
	g.advanceCities(p)
	if p.UnitCount() != 1 || p.CanRecruit(1) || n.CanRecruit(1) {
		t.Fatal("last ordinary rival recruit", p.UnitCount())
	}
	u := units.MakeOverworldUnit(units.OrcSpearmen, 1, 1, data.PlaneArcanus)
	if n.CreateUnit(u) != nil || n.UnitCount() != 950 {
		t.Fatal("unexpected raider")
	}
	add(28)
	if !m.canSummon(h) || !h.CanRecruit(2) || h.CanRecruit(3) {
		t.Fatal("mercenary offer must fit as a group")
	}
	add(1)
	if m.canSummon(h) || !h.CanRecruit(1) {
		t.Fatal("human boundary")
	}
	g.advanceCities(h)
	if h.UnitCount() != 1 || h.CanRecruit(1) {
		t.Fatal("last ordinary human recruit", h.UnitCount())
	}
	if h.AddHero(h.HeroPool[hero.HeroBrax], 4, 4, data.PlaneArcanus) || h.FreeHeroSlots() != 6 {
		t.Fatal("hero occupied an unavailable slot")
	}
	town := h.GetCities()[0]
	town.ProducingUnit = units.OrcSettlers
	town.Production = 500
	before := town.Population
	g.advanceCities(h)
	if h.UnitCount() != 1 || town.Population < before || town.Production != 0 || town.ProducingBuilding != building.BuildingTradeGoods || !town.ProducingUnit.IsNone() {
		t.Fatalf("failed settlers, population %d => %d, project %v", before, town.Population, town.ProducingBuilding)
	}
	if len(g.Events) == 0 {
		t.Fatal("no limit warning")
	}
	n.RemoveUnit(n.Stacks[0].Units()[0])
	if !h.CanRecruit(1) || h.CanRecruit(2) || m.canSummon(h) {
		t.Fatal("vacant place was not released")
	}
}

func TestSummonArrivalPlacement(t *testing.T) {
	for _, tc := range []struct {
		guards  int
		blocked bool
		want    string
	}{
		{0, false, "Town  ·  Arcanus (6, 4)"},
		{9, false, "Arcanus (5, 3)"},
		{9, true, ""},
	} {
		g, p, q, _ := turnWorld()
		c := p.GetCities()[0]
		// The cue follows the cast's tier, even for a customized spell.
		sp := spellbook.Spell{Rarity: spellbook.SpellRarityRare}
		g.doSummonUnit(p, units.GetUnitByName("War Bears"), sp)
		if len(g.Events) != 1 {
			t.Fatal("missing circle")
		}
		if _, ok := (<-g.Events).(*GameEventNotice); !ok || p.UnitCount() != 0 {
			t.Fatal("false arrival without circle")
		}
		c.AddBuilding(building.BuildingSummoningCircle)
		for range tc.guards {
			armyMember(p, units.GreatDrake, 6)
		}
		if tc.blocked {
			for x := 5; x <= 7; x++ {
				for y := 3; y <= 5; y++ {
					if x != 6 || y != 4 {
						g.Model.ArcanusMap.Map.Terrain[x][y] = 0
					}
				}
			}
		}
		g.doSummonUnit(p, units.GetUnitByName("War Bears"), sp)
		seen := 0
		for len(g.Events) > 0 {
			if e, ok := (<-g.Events).(*GameEventSummonUnit); ok {
				seen++
				if e.Rarity != spellbook.SpellRarityRare {
					t.Fatal("lost the spell's tier", e.Rarity)
				}
				if e.Location != tc.want {
					t.Fatalf("got %q, want %q", e.Location, tc.want)
				}
			}
		}
		if tc.blocked {
			if seen != 0 || p.SelectedStack != nil || p.UnitCount() != 9 {
				t.Fatal("dismissed unit announced or selected")
			}
		} else if seen != 1 || p.SelectedStack == nil || p.SelectedStack.Size() != 1 || p.SelectedStack.Units()[0].GetName() != "War Bears" {
			t.Fatal("missing arrival")
		}
		if arrivalLocation(q, q.GetCities()[0].GetPlanePoint()) != "" {
			t.Fatal("leaked rival location")
		}
	}
}

func TestBattleRecordCount(t *testing.T) {
	g, p, r, n := turnWorld()
	for i, w := range []*player.Player{p, r, n} {
		w.AddUnit(units.MakeOverworldUnit(units.OrcSpearmen, i, 1, data.Plane(i%2)))
	}
	if g.Model.battleUnitRecords(n, n.Stacks[0]) != 3 {
		t.Fatal("neutral guard counted twice")
	}
	lair := player.MakeUnitStackFromUnits([]units.StackUnit{units.MakeOverworldUnit(units.Hydra, 3, 1, data.PlaneArcanus)})
	if g.Model.battleUnitRecords(&player.Player{}, lair) != 4 {
		t.Fatal("omitted encounter guard")
	}
}

func TestRivalIncarnationBeforeReplanning(t *testing.T) {
	g, _, p, _ := turnWorld()
	fort := p.GetCities()[0]
	fort.AddBuilding(building.BuildingFortress)
	p.CastingSpell = spellbook.Spell{Name: "Incarnation", CastCost: 500, Eligibility: spellbook.EligibilityOverlandOnly}
	p.CastingSpellProgress = 500
	torin := p.HeroPool[hero.HeroTorin]
	if !g.resolvePaidOrder(p) || torin.Status != hero.StatusEmployed || p.FindStackByUnit(torin) == nil || torin.GetPlanePoint() != fort.GetPlanePoint() {
		t.Fatal("the next survey must include the Chosen at the fortress")
	}
	for len(g.Events) > 0 {
		if _, ok := (<-g.Events).(*GameEventHireHero); ok {
			t.Fatal("duplicate hiring prompt")
		}
	}
}
