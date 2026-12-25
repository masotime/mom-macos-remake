package game

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
)

func TestPowerSources(t *testing.T) {
	g, _ := navigationWorld()
	m := g.Model
	p := m.Players[0]
	m.MyrrorMap = &maplib.Map{Plane: data.PlaneMyrror, ExtraMap: map[image.Point]map[maplib.ExtraKind]maplib.ExtraTile{}}
	node := func(plane data.Plane, kind maplib.MagicNode, n int, warped bool) {
		m.GetMap(plane).ExtraMap[image.Pt(n, 1)] = map[maplib.ExtraKind]maplib.ExtraTile{
			maplib.ExtraKindMagicNode: &maplib.ExtraMagicNode{Kind: kind, Zone: make([]image.Point, n), MeldingWizard: p, Warped: warped},
		}
	}
	node(data.PlaneArcanus, maplib.MagicNodeNature, 3, false)
	node(data.PlaneArcanus, maplib.MagicNodeChaos, 1, true)
	node(data.PlaneMyrror, maplib.MagicNodeSorcery, 5, false)
	m.MyrrorMap.ExtraMap[image.Pt(2, 2)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindVolcano: &maplib.ExtraVolcano{CastingWizard: p}}
	m.Settings.Magic = data.MagicSettingWeak
	check := func(want float64) {
		t.Helper()
		var raw float64
		total := m.PowerSources(p, func(name, origin string, amount float64) {
			if name == "" || origin == "" {
				t.Fatal("unlabeled power")
			}
			raw += amount
		})
		if raw != want || total != max(0, int(want)) || m.ComputePower(p) != total {
			t.Fatalf("power = %v (%v raw), expected %v", total, raw, want)
		}
	}
	check(-1) // 1 + 2 - 5 + 1
	m.RandomEvents = []*RandomEvent{{Type: RandomEventConjunctionNature}}
	check(-1) // 2 + 1 - 5 + 1
	p.Wizard.Retorts = []data.Retort{data.RetortNodeMastery, data.RetortNatureMastery}
	check(6) // 8 + 2 - 5 + 1
	m.RandomEvents = append(m.RandomEvents, &RandomEvent{Type: RandomEventManaShort})
	check(0)
}

func TestReligiousAndGuildPowerReachesTreasury(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.GetHumanPlayer()
	c := p.GetCities()[0]
	c.Buildings.Clear()
	p.PowerDistribution.Mana = 1
	p.PowerDistribution.Skill, p.PowerDistribution.Research = 0, 0
	for _, step := range []struct {
		building     building.Building
		source       string
		delta, total int
	}{
		{building.BuildingShrine, "Shrine", 1, 1},
		{building.BuildingTemple, "Temple", 2, 3},
		{building.BuildingAlchemistsGuild, "Alchemist's Guild", 3, 6},
		{building.BuildingWizardsGuild, "Wizard's Guild", -3, 3},
		{building.BuildingParthenon, "Parthenon", 3, 6},
		{building.BuildingCathedral, "Cathedral", 4, 10},
	} {
		c.Buildings.Insert(step.building)
		var sum, delta float64
		actual := m.PowerSources(p, func(name, origin string, value float64) {
			sum += value
			if name == step.source && origin == c.Name {
				delta += value
			}
		})
		if delta != float64(step.delta) || sum != float64(step.total) || actual != step.total || p.ManaFromPower(m.ComputePower(p)) != step.total {
			t.Errorf("%s credited %v, rows %v, actual %d", step.source, delta, sum, actual)
		}
	}
	p.Wizard.Retorts = []data.Retort{data.RetortDivinePower}
	var total float64
	if m.PowerSources(p, func(_, _ string, amount float64) { total += amount }) != 15 || total != 15 {
		t.Fatal("religious bonuses must combine before rounding", total)
	}
}

func TestRivalPowerBoundaries(t *testing.T) {
	m, p, _ := raidWorld()
	p.Wizard.Banner = data.BannerRed
	p.Wizard.Retorts = []data.Retort{data.RetortNatureMastery, data.RetortNodeMastery}
	m.Settings.Difficulty, m.Settings.Magic = data.DifficultyEasy, data.MagicSettingPowerful
	m.RandomEvents = []*RandomEvent{{Type: RandomEventConjunctionChaos}}
	c := p.GetCities()[0]
	c.Buildings.Clear()
	c.Buildings.Insert(building.BuildingShrine)
	c.Buildings.Insert(building.BuildingTemple)
	c.Buildings.Insert(building.BuildingAlchemistsGuild)
	for i, n := range []struct {
		kind   maplib.MagicNode
		size   int
		warped bool
	}{
		{maplib.MagicNodeNature, 5, false}, // 7 halved to 3, then two doublings
		{maplib.MagicNodeChaos, 3, false},  // 4 doubled twice
		{maplib.MagicNodeNature, 7, true},  // flat -5
	} {
		m.ArcanusMap.ExtraMap[image.Pt(i, 1)] = map[maplib.ExtraKind]maplib.ExtraTile{
			maplib.ExtraKindMagicNode: &maplib.ExtraMagicNode{Kind: n.kind, Zone: make([]image.Point, n.size), MeldingWizard: p, Warped: n.warped},
		}
	}
	m.MyrrorMap.ExtraMap[image.Pt(2, 2)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindVolcano: &maplib.ExtraVolcano{CastingWizard: p}}
	// Scale the town and the net node income separately. Add the volcano last.
	if got := m.ComputePower(p); got != 7+28+1 {
		t.Errorf("power %d, want 36", got)
	}
	p.CastingSpell.Name = "Spell of Return"
	if got := m.ComputePower(p); got != 0 {
		t.Errorf("power during return %d", got)
	}
}
