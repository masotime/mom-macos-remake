package game

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/camera"
	citylib "github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/set"
)

func TestInsetDrag(t *testing.T) {
	var v hdView
	m := &maplib.Map{Map: terrain.MakeMap(50, 60)}
	r := v.miniRect()
	center := r.Min.Add(r.Size().Div(2))
	// Grab the box away from its center, then cross the longitude seam.
	start := image.Pt(59, 24)
	down := center.Sub(image.Pt(14, 7))
	q := down.Add(image.Pt(36, 22))
	for range 5 {
		if got := v.insetTarget(start, down, q, true, m); got != image.Pt(4, 27) {
			t.Fatalf("dragged to %v", got)
		}
	}
	if got := v.insetTarget(start, down, down, true, m); got != start {
		t.Fatalf("drag jumped at start %v", got)
	}
	if got := v.insetTarget(start, down, q, false, m); got != image.Pt(2, 26) {
		t.Fatalf("outside-focus target %v", got)
	}
	if got := v.insetTarget(image.Pt(10, 10), center, r.Min.Sub(image.Pt(500, 500)), false, m); got != image.Pt(43, 0) {
		t.Fatalf("clamp %v", got)
	}
	v.draggingInset, v.insetAnchor = true, start
	c, box := v.insetLayout(v.project(camera.MakeCameraAt(4, 27), m.Height()), m)
	if m.WrapX(c.X) != start.X || c.Y != start.Y || !q.Sub(r.Min).In(box) {
		t.Fatalf("grab left the anchored map %v %v", c, box)
	}
	for z := hdMinZoom; z <= camera.ZoomMax; z++ {
		v.setZoom(z)
		for _, pos := range []image.Point{{0, 0}, {59, 49}, {28, 41}} {
			_, box = v.insetLayout(v.project(camera.MakeCameraAt(pos.X, pos.Y), m.Height()), m)
			if box.Empty() || !box.In(r.Sub(r.Min).Inset(-1)) {
				t.Errorf("focus outside inset at zoom %d %v: %v", z, pos, box)
			}
		}
	}
}

func navigationWorld() (*Game, *Overworld) {
	model := &GameModel{Plane: data.PlaneArcanus, Players: []*playerlib.Player{{}}}
	m := &maplib.Map{Map: terrain.MakeMap(20, 30), Plane: model.Plane, Data: terrain.MakeTerrainData([]image.Image{nil, nil, nil}, []terrain.TerrainTile{
		{TileIndex: 0, Tile: terrain.TileForest1}, {TileIndex: 1, Tile: terrain.TileOcean}, {TileIndex: 2, Tile: terrain.TileGrasslands1},
	}), ExtraMap: make(map[image.Point]map[maplib.ExtraKind]maplib.ExtraTile), CityProvider: model}
	model.ArcanusMap = m
	fog := make(data.FogMap, m.Width())
	for x := range fog {
		fog[x] = make([]data.FogType, m.Height())
	}
	return &Game{Model: model}, &Overworld{Map: m, Fog: fog}
}

func TestAtlasExploration(t *testing.T) {
	g, world := navigationWorld()
	m := g.Model.CurrentMap()
	p := g.Model.GetHumanPlayer()
	p.ArcanusFog = world.Fog
	rival := &playerlib.Player{}
	g.Model.Players = append(g.Model.Players, rival)
	town := &citylib.City{X: 0, Y: 4, Name: "West", Plane: m.Plane, ReignProvider: rival, Buildings: set.NewSet(building.BuildingFortress)}
	rival.Cities = map[data.PlanePoint]*citylib.City{town.GetPlanePoint(): town}
	for x, unit := range []units.Unit{units.HighMenSpearmen, units.HighMenSpearmen, units.Nightblades} {
		u := units.MakeOverworldUnit(unit, x, 4, m.Plane)
		rival.Stacks = append(rival.Stacks, playerlib.MakeUnitStackFromUnits([]units.StackUnit{u}))
	}
	for i, kind := range []maplib.EncounterType{maplib.EncounterTypeRuins, maplib.EncounterTypePlaneTower} {
		m.ExtraMap[image.Pt(i+3, 4)] = map[maplib.ExtraKind]maplib.ExtraTile{
			maplib.ExtraKindEncounter: &maplib.ExtraEncounter{Type: kind, Units: []units.Unit{units.HighMenSpearmen}},
		}
	}
	m.ExtraMap[image.Pt(5, 4)] = map[maplib.ExtraKind]maplib.ExtraTile{
		maplib.ExtraKindMagicNode: &maplib.ExtraMagicNode{Kind: maplib.MagicNodeNature},
	}
	if entries, n := g.atlasEntries(m.Plane, world); n != 0 || len(entries) != 0 || world.knowsCity(town) {
		t.Fatalf("unexplored details %v", entries)
	}
	for x := range 6 {
		world.Fog[x][4] = data.FogTypeExplored
	}
	entries, n := g.atlasEntries(m.Plane, world)
	if n != 6 || len(entries) != 4 || entries[image.Pt(0, 4)].mark != atlasTown || entries[image.Pt(0, 4)].name != "West" || entries[image.Pt(3, 4)].name != "Ruins" ||
		entries[image.Pt(4, 4)].mark != atlasTower || entries[image.Pt(5, 4)].name != "Nature Node" {
		t.Fatalf("explored towns and sites %v", entries)
	}
	for x := range 3 {
		world.Fog[x][4] = data.FogTypeVisible
	}
	entries, _ = g.atlasEntries(m.Plane, world)
	if len(entries) != 5 || entries[image.Pt(0, 4)].mark != atlasFortress || entries[image.Pt(1, 4)].mark != atlasArmy || entries[image.Pt(2, 4)].mark != atlasGround {
		t.Fatalf("visible armies, garrisons and invisible units %v", entries)
	}
	town.Buildings.Remove(building.BuildingFortress)
	town.Population = 25000
	entries, _ = g.atlasEntries(m.Plane, world)
	if entries[image.Pt(0, 4)].mark != atlasTown {
		t.Fatal("a population capital alone does not mark a fortress")
	}
}

func TestHoverSurvey(t *testing.T) {
	g, w := navigationWorld()
	p := image.Pt(2, 8)
	m := g.Model.CurrentMap()
	m.SetBonus(p.X, p.Y, data.BonusWildGame)
	if s := g.describeTile(w, p); s.name != "" || len(s.details) != 0 {
		t.Fatal("unexplored tile leaked details")
	}
	w.Fog[p.X][p.Y] = data.FogTypeExplored
	actual := g.describeTile(w, p)
	if actual.name != "Forest" || actual.yields != [3]string{"1/2", "+3%", "0%"} || len(actual.details) != 2 || actual.details[1].text != "+2 food" {
		t.Fatalf("%+v", actual)
	}
	_, site := g.hoverSite(p, false, w.Fog)
	if !site.Enabled || !site.Partial || site.MaximumPopulation != 2 || site.ProductionBonus != 3 {
		t.Fatalf("unexplored neighbors leaked through forecast %+v", site)
	}
	for _, column := range w.Fog {
		for i := range column {
			column[i] = data.FogTypeExplored
		}
	}
	g.RefreshUI()
	_, site = g.hoverSite(p, false, w.Fog)
	if !site.Enabled || site.Partial || site.MaximumPopulation != 12 || site.ProductionBonus != 63 {
		t.Fatalf("site %+v", site)
	}
	city := &citylib.City{X: 29, Y: 8, Plane: g.Model.Plane}
	g.Model.Players[0].Cities = map[data.PlanePoint]*citylib.City{city.GetPlanePoint(): city}
	g.RefreshUI()
	if _, site := g.hoverSite(p, false, w.Fog); site.Enabled {
		t.Fatal("ignored nearby city across seam")
	}
	m.Map.Terrain[15][8] = 1
	if _, site := g.hoverSite(image.Pt(15, 8), false, w.Fog); site.Enabled {
		t.Fatal("ocean site offered")
	}
	enc := &maplib.ExtraEncounter{Type: maplib.EncounterTypeAncientTemple, Units: []units.Unit{units.HighMenSwordsmen}, ExploredBy: set.MakeSet[maplib.Wizard]()}
	m.ExtraMap[p][maplib.ExtraKindEncounter] = enc
	for _, known := range []bool{false, true} {
		d := g.describeTile(w, p).details
		if (d[len(d)-1].text == enc.Units[0].Name) != known {
			t.Fatal("incorrect scouting details", d)
		}
		enc.ExploredBy.Insert(g.Model.Players[0])
	}
	enc.Units = append(enc.Units, units.Ghoul)
	enc.Scout(g.Model.Players[0], true)
	d := g.describeTile(w, p).details
	if d[len(d)-2].text != enc.Units[0].Name || d[len(d)-1].text != enc.Units[1].Name {
		t.Fatal("second surviving guard missing from surveyed tile", d)
	}
	for _, tile := range []image.Rectangle{image.Rect(0, 1335, 150, 1440), image.Rect(1960, 1320, 2100, 1440)} {
		box := tileSummaryRect(tile, 3)
		if box.Overlaps(tile) || !box.In(g.hd.mapRect()) {
			t.Fatal(box)
		}
	}
}
