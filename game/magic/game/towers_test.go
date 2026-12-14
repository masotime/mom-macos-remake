package game

import (
	"encoding/json"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func towerAt(m *GameModel, x int) {
	m.ArcanusMap.SetPlaneTower(x, 4)
	m.MyrrorMap.SetPlaneTower(x, 4)
}

func TestTowerClaimSurvivesDeparture(t *testing.T) {
	g, p, q, _ := turnWorld()
	m := g.Model
	towerAt(m, 3)
	u := armyMember(p, units.OrcSpearmen, 3)
	m.visitTower(p, p.FindStackByUnit(u))
	p.UpdateUnitLocation(u, 4, 4, data.PlaneArcanus)
	for _, w := range []*maplib.Map{m.ArcanusMap, m.MyrrorMap} {
		if !p.IsVisible(3, 4, w.Plane) || g.mercenaryPlanes(p) != [2]bool{true, true} {
			t.Fatal("lost access after visit", w.Plane)
		}
		bytes, err := json.Marshal(maplib.SerializeMap(w))
		if err != nil {
			t.Fatal(err)
		}
		var saved maplib.SerializedMap
		if err := json.Unmarshal(bytes, &saved); err != nil {
			t.Fatal(err)
		}
		back := maplib.ReconstructMap(saved, w.Data, m, nil, w.Plane)
		if tower := back.OpenTower(3, 4); tower == nil || tower.Owner == nil || *tower.Owner != p.GetBanner() {
			t.Fatal("owner after loading", tower)
		}
	}
	v := armyMember(q, units.OrcSpearmen, 3)
	q.AddEnchantment(data.EnchantmentPlanarSeal)
	m.visitTower(q, q.FindStackByUnit(v))
	if g.mercenaryPlanes(q)[data.PlaneMyrror] {
		t.Fatal("sealed tower changed hands")
	}
	q.RemoveEnchantment(data.EnchantmentPlanarSeal)
	m.visitTower(q, q.FindStackByUnit(v))
	if g.mercenaryPlanes(p)[data.PlaneMyrror] || !g.mercenaryPlanes(q)[data.PlaneMyrror] {
		t.Fatal("failed to transfer claim")
	}
	towerAt(m, 8)
	if m.ArcanusMap.OpenTower(8, 4).Owner != nil || len(m.ArcanusMap.OpenTower(8, 4).Serialize()) != 0 {
		t.Fatal("empty claim assigned default banner")
	}
}
