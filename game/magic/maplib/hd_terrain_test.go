package maplib

import (
	"bytes"
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

func TestLandscapeShader(t *testing.T) {
	if _, err := loadLandscape(); err != nil {
		t.Fatal(err)
	}
	orbitalShader()
	influenceShader()
	trackShader()
	corruptionShader()
	hillShader()
}

func TestPlanetSite(t *testing.T) {
	for k := terrain.Ocean; k <= terrain.ChaosNode; k++ {
		code := planetSite(k)
		water := k == terrain.Ocean || k == terrain.Lake || k == terrain.Shore
		if code.A != 255 || (water && code.R != 0) || (!water && code.R != 255) {
			t.Errorf("invalid coast code for %v: %v", k, code)
		}
	}
	if planetSite(terrain.Mountain).G <= planetSite(terrain.Hill).G || planetSite(terrain.Hill).G <= planetSite(terrain.Grass).G {
		t.Error("missing elevation difference")
	}
	if planetSite(terrain.Desert).B >= planetSite(terrain.Forest).B {
		t.Error("missing moisture difference")
	}
}

func TestReliefPlacement(t *testing.T) {
	for _, w := range []int{5, 48, 60, 61} {
		for n := 2; n <= 7; n++ {
			grid := placement(w, 40, n)
			if !bytes.Equal(grid, placement(w, 40, n)) {
				t.Fatal("placements changed on reload")
			}
			for i, v := range grid {
				if int(v) >= n {
					t.Fatalf("variant %d from sheet of %d", v, n)
				}
				east := i + 1
				if east%w == 0 {
					east -= w
				}
				if n >= 4 && (v == grid[east] || i >= w && v == grid[i-w]) {
					t.Fatalf("repeated form %d at %d/%d, width %d", v, i%w, i/w, w)
				}
			}
		}
	}
}

func TestReliefEdges(t *testing.T) {
	// Deliberately disagree with the art encoded in the original tile IDs.
	// The renderer must follow the live neighbors after a spell or studio edit.
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		for _, pair := range [][2]terrain.Tile{
			{terrain.TileMountain_1111, terrain.TileMountain1},
			{terrain.TileHills_1111, terrain.TileHills1},
			{terrain.TileForest2, terrain.TileForest3},
		} {
			m := Map{Map: terrain.MakeMap(3, 3), Plane: plane}
			m.Map.Terrain[1][1] = pair[0].Index(plane)
			m.Map.Terrain[2][0] = pair[1].Index(plane)
			for mask := range 16 {
				arms := [4]float64{}
				for i, p := range [...]image.Point{{0, 1}, {2, 1}, {1, 0}, {1, 2}} {
					tile := terrain.TileGrasslands1
					if mask&(1<<i) != 0 {
						tile, arms[i] = pair[1], 1
					}
					m.Map.Terrain[p.X][p.Y] = tile.Index(plane)
				}
				want := reliefEdges{arms[0], arms[1], arms[2], arms[3], arms[1]+arms[2] == 2}
				if got := m.reliefEdges(1, 1, m.landform(1, 1), nil); got != want {
					t.Fatalf("plane %v terrain %v mask %04b: got %+v, want %+v", plane, pair[0].TerrainType(), mask, got, want)
				}
			}
		}
	}
}

func TestReliefBoundaries(t *testing.T) {
	for _, width := range []int{60, 200} {
		m := Map{Map: terrain.MakeMap(3, width)}
		fog := make(data.FogMap, width)
		for x := range fog {
			fog[x] = make([]data.FogType, m.Height())
		}
		set := func(x, y int, tile terrain.Tile) {
			m.Map.Terrain[m.WrapX(x)][y] = tile.Index(m.Plane)
		}
		set(-1, 0, terrain.TileMountain1)
		set(-1, 1, terrain.TileMountain1)
		set(0, 0, terrain.TileMountain1)
		set(0, 1, terrain.TileMountain1)
		set(0, 2, terrain.TileHills1)
		set(1, 1, terrain.TileForest1)
		fog[0][1] = data.FogTypeVisible
		if got := m.reliefEdges(0, 1, terrain.Mountain, fog); got != (reliefEdges{}) {
			t.Fatalf("unexplored neighbors changed a visible silhouette: %+v", got)
		}
		fog[width-1][0], fog[width-1][1] = data.FogTypeVisible, data.FogTypeExplored
		fog[0][2] = data.FogTypeExplored
		for _, x := range []int{-width, 0, width} {
			if got := m.reliefEdges(x, 1, terrain.Mountain, fog); got != (reliefEdges{west: 1, south: .5}) {
				t.Fatalf("incorrect flank at longitude %d: %+v", x, got)
			}
			if m.reliefEdges(x-1, 1, terrain.Mountain, fog).interior {
				t.Fatal("a hidden diagonal filled the corner")
			}
		}
		fog[0][0] = data.FogTypeVisible
		if !m.reliefEdges(-1, 1, terrain.Mountain, fog).interior {
			t.Fatal("expected continuous mountains across the seam")
		}
		if m.reliefEdges(0, 0, terrain.Mountain, nil).north != 0 ||
			m.reliefEdges(0, 2, terrain.Hill, nil) != (reliefEdges{north: .5}) {
			t.Fatal("relief crossed a pole or lost a foothill")
		}
	}
}

func TestHDLandmarks(t *testing.T) {
	visited := map[*ebiten.Image]bool{}
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		for kind := EncounterTypeLair; kind <= EncounterTypeSorceryNode; kind++ {
			pic := EncounterArtOn(plane, kind)
			shared := plane == data.PlaneMyrror && kind == EncounterTypePlaneTower
			if pic == nil || visited[pic] != shared || pic.Bounds().Dx() < 300 || pic.Bounds().Dy() < 300 {
				t.Errorf("missing, small or incorrectly paired %s landmark on %v", kind.Name(), plane)
			}
			visited[pic] = true
		}
	}
	if len(visited) != 21 {
		t.Error("check encounter index when site list changes")
	}
	if len(ExtraDrawOrder) != 7 {
		t.Fatal("review drawExtra for new tile kinds")
	}
}

func TestTowerAcrossPlanes(t *testing.T) {
	a, b := hdart.Landscape(data.PlaneArcanus), hdart.Landscape(data.PlaneMyrror)
	for i, plain := range a.Sites {
		shared := i == int(EncounterTypePlaneTower) || i == hdart.OpenTower
		x, _ := a.MapSite(i)
		y, _ := b.MapSite(i)
		if (plain == b.Sites[i]) != shared || (x == y) != shared {
			t.Errorf("wrong pairing for site %d on inspection or map", i)
		}
	}
	guarded, _ := a.MapSite(int(EncounterTypePlaneTower))
	open, _ := a.MapSite(hdart.OpenTower)
	if open == guarded || a.Sites[hdart.OpenTower] == a.Sites[EncounterTypePlaneTower] {
		t.Error("opening a tower must reveal the portal")
	}
}

func TestCorruptionEdges(t *testing.T) {
	for _, width := range []int{60, 200} {
		m := Map{Map: terrain.MakeMap(6, width), ExtraMap: make(map[image.Point]map[ExtraKind]ExtraTile)}
		fog := make(data.FogMap, width)
		for x := range fog {
			fog[x] = make([]data.FogType, m.Height())
		}
		for _, p := range []image.Point{{0, 2}, {width, 2}, {-width, 2}} {
			for _, d := range clockwiseNeighbors {
				u := p.Add(d)
				m.SetCorruption(m.WrapX(u.X), u.Y)
			}
			if m.corruptionLinks(p, nil) != 255 || m.corruptionLinks(p, fog) != 0 {
				t.Fatal("unexplored damage must not affect the shape of a visible patch")
			}
			fog[width-1][2] = data.FogTypeExplored
			fog[width-1][1] = data.FogTypeVisible
			if m.corruptionLinks(p, fog) != 1<<6|1<<7 {
				t.Fatal("west and northwest neighbors must join across longitude zero")
			}
			m.RemoveCorruption(width-1, 2)
			if m.corruptionLinks(p, fog) != 1<<7 {
				t.Fatal("purification did not separate the patch")
			}
			clear(fog[width-1])
		}
	}
}

func TestLandscapeGridTracksChanges(t *testing.T) {
	m := Map{Map: terrain.MakeMap(2, 3)}
	m.Map.Terrain[0][0] = terrain.TileGrasslands1.Index(data.PlaneArcanus)
	m.Map.Terrain[2][1] = terrain.TileRiver0001.Index(data.PlaneArcanus)
	original := m.landscapeTexture()
	if m.landform(-1, 1) != terrain.River || !bytes.Equal(m.landscape.pixels[20:24], []byte{0, 255, 128, 255}) {
		t.Fatal("river missing at the world seam")
	}
	m.Map.Terrain[2][1] = terrain.TileOcean.Index(data.PlaneMyrror)
	if m.landscapeTexture() != original || !bytes.Equal(m.landscape.pixels[20:24], []byte{255, 0, 128, 255}) {
		t.Fatal("expected the changed terrain to update the existing texture")
	}
	m.ResetCache()
	if m.landscape != nil {
		t.Fatal("landscape cache survived reset")
	}
}

type crossingTown struct{}

func (crossingTown) ContainsCity(x, y int, plane data.Plane) bool { return x == 4 && y == 2 }

func TestRoadConnections(t *testing.T) {
	m := Map{Map: terrain.MakeMap(6, 5), ExtraMap: make(map[image.Point]map[ExtraKind]ExtraTile), CityProvider: crossingTown{}}
	road := ExtraRoad{Map: &m, X: 0, Y: 2}
	if got := road.links(); got != 0x101<<DirectionWest {
		t.Fatalf("town approach at seam %x", got)
	}
	for i, d := range clockwiseNeighbors {
		m.SetRoad(m.WrapX(d.X), 2+d.Y, true)
		links := road.links()
		if links&(1<<i) == 0 {
			t.Errorf("road missing in direction %d", i)
		}
		for direction, on := range m.GetRoadNeighbors(0, 2) {
			if (links&(1<<direction) != 0) != on {
				t.Fatalf("mismatch at %d", direction)
			}
		}
	}
	if got := road.links(); got != 255 {
		t.Fatalf("eight roads: %x", got)
	}
}
