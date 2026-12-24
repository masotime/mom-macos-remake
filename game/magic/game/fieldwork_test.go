package game

import (
	"encoding/json"
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func roundTripFieldwork(t *testing.T, m *GameModel) *GameModel {
	t.Helper()
	raw, err := json.Marshal(SerializeModel(m, "Work", nil))
	if err != nil {
		t.Fatal(err)
	}
	var saved SerializedGame
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	return MakeModelFromSerialized(&saved, nil, nil, spellbook.Spells{}, m.ArtifactPool, m.BuildingInfo, m.ArcanusMap.Data)
}

func TestRoadCrewAndSaving(t *testing.T) {
	if roadMonths(terrain.ChaosNode, 1) != 8 || roadMonths(terrain.Mountain, 3) != 2 || roadMonths(terrain.Hill, 4) != 1 || roadMonths(terrain.Grass, 9) != 1 || roadMonths(terrain.Ocean, 3) != 0 {
		t.Fatal("invalid construction table or rounding")
	}
	m, _, _ := raidWorld()
	g := Game{Model: m}
	p := m.Players[0]
	s := monsterStack(p, units.OrcEngineers, units.DwarfEngineer)
	p.SelectedStack = s
	engineer, dwarf := s.Units()[0], s.Units()[1]
	dwarf.AddEnchantment(data.UnitEnchantmentEndurance)
	if constructionPoints(s.Units()) != 4 {
		t.Fatal("Dwarf with Endurance should supply three points")
	}
	s.SetActive(dwarf, false)
	route := pathfinding.Path{{6, 4}, {7, 4}}
	if got := g.ComputeRoadTime(route, s); got != 7 {
		t.Fatalf("three months per square plus one travel month, got %d", got)
	}
	engineer.SetBuildRoadPath(route)
	if !g.MaybeBuildRoads(s, p) || p.SelectedStack.Size() != 1 || p.SelectedStack.Leader() != engineer || dwarf.GetBusy() != units.BusyStatusNone {
		t.Fatal("order did not split off selected engineer")
	}
	m.DoBuildRoads(p)
	if engineer.WorkTurns() != 2 || m.ArcanusMap.ContainsRoad(6, 4) {
		t.Fatal("early road completion")
	}
	m = roundTripFieldwork(t, m)
	p = m.Players[0]
	m.DoBuildRoads(p)
	if m.ArcanusMap.ContainsRoad(6, 4) {
		t.Fatal("saved progress overcounted")
	}
	m.DoBuildRoads(p)
	if !m.ArcanusMap.ContainsRoad(6, 4) {
		t.Fatal("road did not finish after reloading")
	}
	for u := range p.Units() {
		if u.GetRawUnit().Name == engineer.GetRawUnit().Name && u.GetRace() == data.RaceOrc {
			if u.GetBusy() != units.BusyStatusNone || u.WorkTurns() != 0 || len(u.GetBuildRoadPath()) != 1 {
				t.Fatal("next order was lost")
			}
		}
	}
}

func TestPurifyCrews(t *testing.T) {
	for count, want := range map[int]int{1: 5, 2: 3, 3: 3, 4: 2, 9: 2} {
		m, _, _ := raidWorld()
		p := m.Players[0]
		m.ArcanusMap.SetRoad(6, 4, false)
		m.ArcanusMap.SetCorruption(6, 4)
		for range count {
			monsterStack(p, units.OrcShamans)
		}
		for u := range p.Units() {
			u.SetBusy(units.BusyStatusPurify)
		}
		for turn := 1; turn <= want; turn++ {
			m.DoPurify(p)
			if m.ArcanusMap.HasCorruption(6, 4) != (turn < want) {
				t.Fatalf("crew %d, turn %d", count, turn)
			}
		}
	}
}

func TestPurifyInterrupted(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.Players[0]
	m.ArcanusMap.SetRoad(6, 4, false)
	m.ArcanusMap.SetCorruption(6, 4)
	s := monsterStack(p, units.OrcShamans, units.OrcShamans)
	for u := range p.Units() {
		u.SetBusy(units.BusyStatusPurify)
	}
	for range 2 {
		m.DoPurify(p)
	}
	s.Units()[0].SetBusy(units.BusyStatusNone)
	m = roundTripFieldwork(t, m)
	p = m.Players[0]
	for range 2 {
		m.DoPurify(p)
	}
	if !m.ArcanusMap.HasCorruption(6, 4) {
		t.Fatal("interrupted work should be lost")
	}
	m.DoPurify(p)
	if m.ArcanusMap.HasCorruption(6, 4) {
		t.Fatal("remaining priest lost their work")
	}
}

func TestLegacyRoadTime(t *testing.T) {
	td := spellTestTerrain()
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m, _, _ := raidWorld()
		m.ArcanusMap.Data, m.MyrrorMap.Data = td, td
		m.GetMap(plane).Map.Terrain[4][5] = terrain.TileLand.Index(plane)
		p := m.GetHumanPlayer()
		p.AddUnit(units.MakeOverworldUnitFromUnit(units.OrcEngineers, 4, 5, plane, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
		m = roundTripFieldwork(t, m)
		g := Game{Model: m}
		p = m.GetHumanPlayer()
		s := p.FindStack(4, 5, plane)
		route := pathfinding.Path{{4, 5}}
		if got := g.ComputeRoadTime(route, s); got != 2 {
			t.Fatalf("%v: land marker estimate = %d months", plane, got)
		}
		s.Leader().SetBuildRoadPath(route)
		if !g.MaybeBuildRoads(s, p) {
			t.Fatalf("%v: could not start road", plane)
		}
		m.DoBuildRoads(p)
		if m.GetMap(plane).ContainsRoad(4, 5) || s.Leader().WorkTurns() != 1 {
			t.Fatalf("%v: expected one more month", plane)
		}
		m = roundTripFieldwork(t, m)
		m.DoBuildRoads(m.GetHumanPlayer())
		w := m.GetMap(plane)
		if !w.ContainsRoad(4, 5) || w.Map.Terrain[4][5] != terrain.TileLand.Index(plane) {
			t.Fatalf("%v: missing road or changed legacy terrain", plane)
		}
	}
}

func TestOldRoadSave(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.Players[0]
	s := monsterStack(p, units.OrcEngineers)
	s.Units()[0].SetBusy(units.BusyStatusBuildRoad)
	p.RoadWorkArcanus[image.Pt(6, 4)] = 6
	m.DoBuildRoads(p)
	if !m.ArcanusMap.ContainsRoad(6, 4) || len(p.RoadWorkArcanus) > 0 {
		t.Fatal("failed to migrate two prior months")
	}
}
