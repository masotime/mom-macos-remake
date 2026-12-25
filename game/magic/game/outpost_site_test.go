package game

import (
	"image"
	"slices"
	"testing"
	"testing/fstest"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestSurveySharesAndWildGame(t *testing.T) {
	g, w := navigationWorld()
	m := g.Model.CurrentMap()
	for x := range w.Fog {
		for y := range w.Fog[x] {
			w.Fog[x][y] = data.FogTypeVisible
		}
	}
	m.SetBonus(8, 5, data.BonusWildGame)
	// 21 forests. The player gets the real 10 + 2. Rivals see 10.5 + 0.5.
	s := m.Survey(6, 5, w.Fog)
	if s.Population != 12 || s.RivalValue() != 173 {
		t.Fatalf("unshared %+v", s)
	}
	c := &city.City{X: 10, Y: 5, Plane: m.Plane}
	g.Model.Players[0].Cities = map[data.PlanePoint]*city.City{c.GetPlanePoint(): c}
	if s = m.Survey(6, 5, w.Fog); s.Population != 10 || s.Production != 57 || s.RivalValue() != 157 {
		t.Fatalf("three shared forests including game %+v", s)
	}
	w.Fog[10][5] = data.FogTypeUnexplored
	if s = m.Survey(6, 5, w.Fog); s.Population != 12 || s.Production != 63 {
		t.Fatalf("undiscovered town exposed %+v", s)
	}
	m.Data.Tiles[2].Tile = terrain.TileRiver1001
	m.Map.Terrain[0][3] = 2
	m.Map.Terrain[29][2] = 1
	w.Fog[29][2] = data.FogTypeUnexplored
	if s = m.Survey(0, 3, w.Fog); s.Trade != 20 || !s.Partial {
		t.Fatal(s)
	}
	w.Fog[29][2] = data.FogTypeExplored
	if s = m.Survey(0, 3, w.Fog); s.Trade != 30 || s.Partial || !m.OnShore(0, 3) {
		t.Fatal(s)
	}
}

func TestSettlementOrders(t *testing.T) {
	g, p, q, _ := turnWorld()
	m := g.Model
	land := m.ArcanusMap
	pt := image.Pt(10, 4) // exactly four from both towns across the seam
	allowed := func() bool { return m.IsSettlableLocation(pt.X, pt.Y, land.Plane) }
	q.LiftFogSquare(10, 4, 2, land.Plane)
	land.SetCorruption(10, 4)
	if !allowed() || !slices.Contains(m.FindSettlableLocations(10, 4, land.Plane, q.ArcanusFog), pt) || m.IsSettlableLocation(11, 4, land.Plane) {
		t.Fatal("inconsistent restrictions")
	}
	first := armyMember(q, units.OrcSettlers, 10)
	second := armyMember(q, units.HighMenSettlers, 10)
	land.SetPlaneTower(10, 4)
	if allowed() || g.CreateOutpost(first, q) != nil || q.UnitCount() != 2 {
		t.Fatal("tower consumed settler")
	}
	delete(land.ExtraMap[pt], maplib.ExtraKindOpenTower)
	land.ExtraMap[pt][maplib.ExtraKindEncounter] = &maplib.ExtraEncounter{}
	if allowed() {
		t.Fatal("intact encounter allowed")
	}
	delete(land.ExtraMap[pt], maplib.ExtraKindEncounter)
	p.GlobalEnchantments.Insert(data.EnchantmentAwareness)
	g.Cache = lbx.MakeLbxCache(fstest.MapFS{})
	outpost := g.CreateOutpost(second, q)
	if outpost == nil || !outpost.Outpost || outpost.Population != 300 || outpost.Race != data.RaceHighMen || !land.ContainsRoad(10, 4) || p.IsAwareOf(q) || q.IsAwareOf(p) || p.ArcanusFog[11][5] != data.FogTypeExplored || p.ArcanusFog[12][5] != data.FogTypeUnexplored {
		t.Fatal("founding or awareness")
	}
	if g.CreateOutpost(first, q) != nil || q.UnitCount() != 1 || q.FindStackByUnit(first) == nil {
		t.Fatal("stale order consumed second unit")
	}
	for len(m.AllCities()) < maxSettlements {
		i := len(m.AllCities())
		c := &city.City{X: i % 14, Y: i / 14, Plane: data.PlaneMyrror}
		q.Cities[c.GetPlanePoint()] = c
	}
	if m.IsSettlableLocation(6, 0, land.Plane) {
		t.Fatal("town limit")
	}
}

func TestExistingTownForecast(t *testing.T) {
	g, p, _, _ := turnWorld()
	c := p.GetCities()[0]
	p.LiftFogSquare(c.X, c.Y, 2, c.Plane)
	c.Buildings.Insert(building.BuildingSawmill)
	c.Buildings.Insert(building.BuildingMarketplace)
	_, s := g.surveySite(image.Pt(c.X, c.Y), true, p.ArcanusFog)
	if !s.Enabled || s.Partial || s.MaximumPopulation != c.MaximumCitySize() || s.ProductionBonus != 25 || s.GoldBonus != 50 {
		t.Fatal(s)
	}
}

func TestRiverOutletsInSurveyAndTown(t *testing.T) {
	g, _ := navigationWorld()
	m := g.Model.CurrentMap()
	c := &city.City{X: 6, Y: 5, Plane: m.Plane, CatchmentProvider: m}
	m.Data.Tiles[1].Tile = terrain.TileLake
	m.Map.Terrain[6][4] = 1
	m.Map.Terrain[8][5] = 2
	for id, want := range map[int]int{0xc9: 12, 0xe8: 12, 0x1c4: 10, 0x1d9: 10} {
		m.Data.Tiles[2].Tile = terrain.GetTile(id)
		if s, n := m.Survey(6, 5, nil), c.BaseFoodLevel(); s.Population != want || n != want {
			t.Errorf("outlet %#x, survey %d, town %d, want %d", id, s.Population, n, want)
		}
	}

	m.Data.Tiles[2].Tile = terrain.GetTile(0xc9)
	neighbor := &city.City{X: 10, Y: 5, Plane: m.Plane}
	g.Model.Players[0].Cities = map[data.PlanePoint]*city.City{neighbor.GetPlanePoint(): neighbor}
	// Share two forests and the two-food outlet. Keep fractions until the end.
	if m.Survey(6, 5, nil).Population != 10 || c.BaseFoodLevel() != 10 {
		t.Fatal("shared outlet counted at full value")
	}
}

func TestSettlementUsesLivingSettlersBaseRace(t *testing.T) {
	g, _, q, _ := turnWorld()
	g.Cache = lbx.MakeLbxCache(fstest.MapFS{})
	dead := armyMember(q, units.OrcSettlers, 10)
	dead.SetUndead()
	s := q.FindStackByUnit(dead)
	if computeUnitBuildPowers(s).CreateOutpost {
		t.Error("undead settlers offered an outpost order")
	}

	living := armyMember(q, units.HighMenSettlers, 10)
	living.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonWings)
	if !computeUnitBuildPowers(s).CreateOutpost || living.GetRace() != data.RaceFantastic {
		t.Fatal("expected a mixed stack with a transformed living settler")
	}
	before := len(q.Cities)
	g.settleStack(q, s)
	town := q.FindCity(10, 4, data.PlaneArcanus)
	if len(q.Cities) != before+1 || town == nil || town.Race != data.RaceHighMen || q.FindStackByUnit(dead) == nil || q.FindStackByUnit(living) != nil {
		t.Fatal("expected only the living High Men to found a High Men outpost")
	}
}

func TestSettlementRechecksUndeath(t *testing.T) {
	g, _, q, _ := turnWorld()
	g.Cache = lbx.MakeLbxCache(fstest.MapFS{})
	u := armyMember(q, units.OrcSettlers, 10)
	if !readySettler(u) {
		t.Fatal("living settler should qualify")
	}
	escort := armyMember(q, units.OrcSwordsmen, 10)
	order := &ai.FieldOrder{
		From:    data.PlanePoint{X: 10, Y: 4, Plane: data.PlaneArcanus},
		Members: []units.StackUnit{u},
		Action:  ai.FoundTown,
	}
	u.SetUndead()
	g.applyFieldOrder(q, order)
	if q.FindStackByUnit(u) != q.FindStackByUnit(escort) {
		t.Fatal("stale field order detached the founder")
	}
	if g.CreateOutpost(u, q) != nil || q.FindStackByUnit(u) == nil {
		t.Fatal("order consumed a now-undead settler")
	}
}
