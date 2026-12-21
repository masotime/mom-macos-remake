package maplib

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

func TestMinimapLayer(t *testing.T) {
	m := Map{Map: terrain.MakeMap(2, 3), Plane: data.PlaneArcanus}
	m.Map.Terrain[1][0] = terrain.TileGrasslands1.Index(m.Plane)
	fog := data.FogMap{{0, 0}, {data.FogTypeVisible, 0}, {0, data.FogTypeVisible}}
	size := image.Rect(0, 0, 48, 32)
	var transform ebiten.GeoM
	transform.Scale(16, 16)
	check := func(reason string, rebuild bool) {
		t.Helper()
		m.landscapeTexture()
		if got := m.landscape.inset.refresh(&m, size, transform, fog); got != rebuild {
			t.Fatalf("%s: rebuilt %v, want %v", reason, got, rebuild)
		}
	}
	check("first view", true)
	check("idle", false)
	fog[1][0] = data.FogTypeExplored
	check("sight moved over known land", false)
	fog[2][0] = data.FogTypeVisible
	check("scouted adjacent tile", true)
	fog[2][0] = data.FogTypeUnexplored
	check("shroud returned", true)
	m.Map.Terrain[1][0] = terrain.TileForest3.Index(m.Plane)
	m.landscapeTexture() // the main view draws before the minimap
	check("same ground color, different terrain", true)
	check("stable forest", false)
	m.SetBonus(0, 0, data.BonusCoal)
	check("unexplored deposit", false)
	m.SetRoad(1, 0, false)
	check("first marker", true)
	m.SetRoad(1, 0, true)
	check("enchanted road draws live", false)
	m.SetBonus(1, 0, data.BonusWildGame)
	check("resource on an existing marker draws live", false)
	p := image.Pt(1, 0)
	m.ExtraMap[p][ExtraKindEncounter] = &ExtraEncounter{Type: EncounterTypeNatureNode}
	check("guarded node", true)
	m.RemoveEncounter(1, 0)
	check("guard gone, other markers remain", true)
	m.RemoveRoad(1, 0)
	check("deposit becomes static", true)
	m.ExtraMap[p][ExtraKindBonus].(*ExtraBonus).Bonus = data.BonusCoal
	check("deposit changed in place", true)
	m.SetCorruption(1, 0)
	check("weathering over deposit", true)
	m.RemoveCorruption(1, 0)
	check("purified deposit", true)
	m.RemoveBonus(1, 0)
	m.ExtraMap[p][ExtraKindEncounter] = &ExtraEncounter{Type: EncounterTypeLair}
	check("lair", true)
	m.ExtraMap[p][ExtraKindEncounter].(*ExtraEncounter).Type = EncounterTypeCave
	check("site changed in place", true)
	m.RemoveEncounter(1, 0)
	m.SetPlaneTower(1, 0)
	check("tower opened", true)
	delete(m.ExtraMap[p], ExtraKindOpenTower)
	m.SetRoad(1, 0, false)
	check("tower replaced", true)
	m.RemoveRoad(1, 0)
	m.SetRoad(2, 1, false)
	check("marker moved, count unchanged", true)
	m.RemoveRoad(2, 1)
	check("last marker gone", true)
	fog = nil
	check("full exploration", true)
	check("no fog", false)
	m.Map.Terrain[2][0] = terrain.TileMountain1.Index(m.Plane)
	m.Map.Terrain[0][0] = terrain.TileHills1.Index(m.Plane)
	check("pass across the seam", true)
	m.Map.Terrain[2][0] = terrain.TileVolcano.Index(m.Plane)
	check("volcano replaces mountain", true)
	check("stable mixed highlands", false)
	transform.Translate(1, 0)
	check("changed projection, same size", true)
	transform.Scale(2, 2)
	size = image.Rect(0, 0, 96, 64)
	check("resize", true)
	m.Plane = data.PlaneMyrror
	check("different palette", true)
	m.ResetCache()
	check("reload", true)
}
