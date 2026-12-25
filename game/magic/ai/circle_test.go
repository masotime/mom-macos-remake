package ai

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

func TestCircleOrderAndReturn(t *testing.T) {
	p := testPlayer()
	p.AIMagic.CircleTimer = -1
	s := spellbook.Spell{Index: 203, Name: "Summoning Circle", AiGroup: 89, CastCost: 50, Eligibility: spellbook.EligibilityOverlandOnly}
	p.KnownSpells.AddSpell(s)
	home := p.AddCity(testCity("Home", 1, 1))
	home.AddBuilding(building.BuildingFortress)
	home.AddBuilding(building.BuildingSummoningCircle)
	outpost := p.AddCity(testCity("Outpost", 1, 4))
	outpost.Outpost = true
	m := &maplib.Map{Map: terrain.MakeMap(8, 8)}
	for x := 1; x <= 4; x++ {
		for _, y := range []int{1, 4} {
			m.Map.Terrain[x][y] = terrain.TileGrasslands1.Index(data.PlaneArcanus)
		}
	}
	w := armySurveyWorld{&stubAIServices{}, []*city.City{home, outpost}, m}
	high := func(n int) int { return n - 1 }
	a := makePlan(p, w, high)
	if a.groups()[circle] != 0 {
		t.Fatal("outposts cannot host a relocation")
	}

	large := p.AddCity(testCity("Large", 2, 4))
	small := p.AddCity(testCity("Small", 3, 4))
	foreign := testCity("Neutral", 4, 4)
	large.Population, small.Population = 12000, 5000
	w.towns = append(w.towns, large, small, foreign)
	// Remote land has three friendly towns including the outpost.
	// One neutral leaves the fortress island ahead, with no other target.
	p.ArcanusFog[4][4] = data.FogTypeVisible
	if a.groups()[circle] != 0 {
		t.Fatal("expected no target on the preferred island")
	}
	p.RemoveCity(outpost)
	w.towns = w.towns[0:1]
	w.towns = append(w.towns, large, small, foreign, testCity("Other", 1, 4))
	p.ArcanusFog[1][4] = data.FogTypeExplored
	if a.groups()[circle] != 100 || a.pick(circle).Index != s.Index || p.AIMagic.CircleTimer != -1 {
		t.Fatal("a preview should not consume the cooldown")
	}
	p.Mana = 50
	if got := ChooseOrder(p, w, high); got.Index != s.Index || p.AIMagic.CircleTimer != -1 {
		t.Fatal("expected a paid order without consuming the cooldown", got)
	}
	p.AIMagic.CircleTimer = 0
	if a.groups()[circle] != 0 {
		t.Fatal("countdown must be negative")
	}
	p.AIMagic.CircleTimer = -1
	dest, _ := FriendlyTown(p, w, s, high)
	if dest != large || p.AIMagic.CircleTimer != 50 {
		t.Fatal("expected largest town on the contested island and 20 + d30")
	}
	home.RemoveBuilding(building.BuildingSummoningCircle)
	large.AddBuilding(building.BuildingSummoningCircle)
	dest, _ = FriendlyTown(p, w, s, high)
	if dest != home || p.AIMagic.CircleTimer != 100 {
		t.Fatal("expected a return to the fortress and two d50")
	}
}
