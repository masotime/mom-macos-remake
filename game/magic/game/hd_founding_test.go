package game

import (
	"image"
	"math"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

func TestFoundingTerrain(t *testing.T) {
	g, _ := navigationWorld()
	other, _ := navigationWorld()
	g.Model.MyrrorMap = other.Model.ArcanusMap
	g.Model.MyrrorMap.Plane = data.PlaneMyrror
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		// Look at a different plane, surround the site with forest and
		// add the road that CreateOutpost lays before posting its event.
		g.Model.Plane = plane.Opposite()
		town := &city.City{X: 3, Y: 7, Plane: plane}
		world := g.GetMap(plane)
		world.Map.Terrain[3][7] = 2
		world.SetRoad(3, 7, plane == data.PlaneMyrror)
		for id := 0; id < terrain.MyrrorStart; id++ {
			tile := terrain.GetTile(id)
			if !tile.IsLand() || tile.IsMagic() {
				continue
			}
			world.Data.Tiles[2].Tile = tile
			if !g.Model.IsSettlableLocation(3, 7, plane) || g.foundingTerrain(town) != tile.TerrainType() {
				t.Fatalf("%v tile %#x: expected %v, got %v", plane, id, tile.TerrainType(), g.foundingTerrain(town))
			}
		}
		world.ExtraMap[image.Pt(3, 7)][maplib.ExtraKindVolcano] = &maplib.ExtraVolcano{}
		if g.foundingTerrain(town) != terrain.Volcano {
			t.Fatal("missed raised volcano", plane)
		}
	}
}

func TestArrivalAndPlant(t *testing.T) {
	last := arrivalAt(crewAppears)
	var seen [16]bool
	for tick := crewAppears; tick < FoundingTicks+80; tick++ {
		p := arrivalAt(tick)
		seen[p.frame] = true
		if math.Abs(math.Hypot(p.tipX-p.poleX, p.tipY-p.base)-17) > .001 || tick == crewAppears && p.tipY < 110 {
			t.Fatalf("shaft intersects the roof or changes length at %d", tick)
		}
		if p.base > p.foot+1e-6 || math.Abs(p.x-last.x) > .9 || math.Abs(p.foot-last.foot) > 1.1 {
			t.Fatalf("floating or abrupt movement at %d: %+v", tick, p)
		}
		if tick >= standardLands && (p.poleX != arrivalAt(standardLands).poleX || math.Abs(p.base-134) > .001) {
			t.Fatal("standard slid after planting", tick, p)
		}
		last = p
	}
	for i, used := range seen {
		if !used {
			t.Fatal("missing pose", i)
		}
	}
}
