package game

import (
	"image"
	"math"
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
	m := &maplib.Map{Map: terrain.MakeMap(40, 60)}
	i := v.insetLayout(m)
	r := i.rect
	cam := v.project(camera.MakeCameraAt(59, 24), m.Height())
	boxes := i.focus(cam)
	// Both halves of the outline can be picked up away from their center.
	for _, x := range []int{15, r.Dx() - 30} {
		p := image.Pt(x, r.Dy()/2)
		if !p.In(boxes[0]) && !p.In(boxes[1]) {
			t.Fatalf("cannot grab split outline at %v: %v", p, boxes)
		}
		down := r.Min.Add(p)
		if got := i.target(cam, down, down, true); got != image.Pt(59, 24) {
			t.Fatalf("drag jumped at start %v", got)
		}
		q := down.Add(image.Pt(19, 17))
		for range 5 {
			if got := i.target(cam, down, q, true); got != image.Pt(2, 27) {
				t.Fatalf("dragged across seam to %v", got)
			}
		}
	}
	for _, pair := range [][2]image.Point{
		{r.Min.Sub(image.Pt(500, 500)), {0, 0}},
		{r.Max.Add(image.Pt(500, 500)), {59, 39}},
		{r.Min.Add(r.Size().Div(2)), {30, 20}},
	} {
		if got := i.target(cam, r.Min, pair[0], false); got != pair[1] {
			t.Fatalf("outside-focus drag to %v: got %v, want %v", pair[0], got, pair[1])
		}
	}
	// Centering a unit at the pole shifts the projected camera onto the map.
	// Horizontal motion must not bake that shift into the zoom target.
	pole := camera.MakeCameraAt(1, 0)
	pole.SetOffset(.5, .5)
	pole = v.project(pole, m.Height())
	down := r.Min.Add(image.Pt(40, 30))
	if got := i.target(pole, down, down.Sub(image.Pt(19, 0)), true); got != image.Pt(58, 0) {
		t.Fatalf("horizontal drag shifted the pole target to %v", got)
	}
}

func TestInsetFocus(t *testing.T) {
	var v hdView
	for _, size := range []image.Point{{60, 40}, {100, 100}, {200, 150}} {
		m := &maplib.Map{Map: terrain.MakeMap(size.Y, size.X)}
		i := v.insetLayout(m)
		local := i.rect.Sub(i.rect.Min)
		for z := hdMinZoom; z <= camera.ZoomMax; z++ {
			v.setZoom(z)
			for _, pos := range []image.Point{{0, 0}, size.Sub(image.Pt(1, 1)), size.Div(2)} {
				cam := camera.MakeCameraAt(pos.X, pos.Y)
				cam.SetOffset(.5, .5)
				cam = v.project(cam, m.Height())
				boxes := i.focus(cam)
				a, b := boxes[0].Intersect(local), boxes[1].Intersect(local)
				w := float64(hdColumns*local.Dx()) / cam.GetZoom() / float64(size.X)
				h := float64(hdRows*local.Dy()) / cam.GetZoom() / float64(size.Y)
				if a.Empty() || a.Overlaps(b) || math.Abs(float64(a.Dx()+b.Dx())-w) > 1 || math.Abs(float64(a.Dy())-h) > 1 {
					t.Fatalf("plane %v zoom %d at %v has wrong extent %v, %v (want %.2f × %.2f)", size, z, pos, a, b, w, h)
				}
				if pos.Y == 0 && (a.Min.Y != 0 || b.Empty()) ||
					pos.Y == size.Y-1 && (a.Max.Y != local.Max.Y || b.Empty()) ||
					pos == size.Div(2) && !b.Empty() {
					t.Fatalf("plane %v zoom %d at %v has misplaced outline %v", size, z, pos, boxes)
				}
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

func TestHoverCityOwner(t *testing.T) {
	g, w := navigationWorld()
	p, r, n := g.Model.GetHumanPlayer(), new(playerlib.Player), new(playerlib.Player)
	p.Wizard.Banner = data.BannerBlue
	r.Wizard.Name, r.Wizard.Banner = "Soraya", data.BannerPurple
	n.Wizard.Banner = data.BannerBrown
	g.Model.Players = append(g.Model.Players, r, n)
	town := &citylib.City{X: 2, Y: 8, Plane: g.Model.Plane, Name: "Peak", Population: 5000, ReignProvider: r}
	w.Cities = []*citylib.City{town}
	pos := image.Pt(town.X, town.Y)
	check := func(fog data.FogType, expected string) {
		t.Helper()
		w.Fog[pos.X][pos.Y] = fog
		d := g.describeTile(w, pos)
		if expected == "" {
			if len(d.details) != 0 {
				t.Fatalf("disclosed ruler: %+v", d)
			}
		} else if len(d.details) != 1 || d.details[0].text != "Owner  ·  "+expected || !d.details[0].heading {
			t.Fatalf("expected %q, got %+v", expected, d)
		}
	}
	check(data.FogTypeUnexplored, "")
	check(data.FogTypeVisible, "Unknown wizard")
	if p.IsAwareOf(r) {
		t.Fatal("inspection made diplomatic contact")
	}
	p.PlayerRelations = map[*playerlib.Player]*playerlib.Relationship{r: {}}
	check(data.FogTypeVisible, "Soraya")
	check(data.FogTypeExplored, "")
	p.GlobalEnchantments = set.NewSet(data.EnchantmentAwareness)
	check(data.FogTypeUnexplored, "")
	check(data.FogTypeExplored, "Soraya")
	town.ReignProvider = n
	check(data.FogTypeExplored, "Neutral")
	p.GlobalEnchantments.Remove(data.EnchantmentAwareness)
	check(data.FogTypeExplored, "")
	check(data.FogTypeVisible, "Neutral")
	town.ReignProvider = p
	check(data.FogTypeVisible, "You")
	town.Plane = data.PlaneMyrror
	check(data.FogTypeVisible, "")
}

func TestCorruptedResourceSurvey(t *testing.T) {
	g, w := navigationWorld()
	pos := image.Pt(2, 8)
	m := g.Model.CurrentMap()
	for k := data.BonusWildGame; k <= data.BonusCrysxCrystal; k++ {
		m.SetBonus(pos.X, pos.Y, k)
		m.SetCorruption(pos.X, pos.Y)
		w.Fog[pos.X][pos.Y] = data.FogTypeUnexplored
		if got := g.describeTile(w, pos); len(got.details) != 0 {
			t.Fatal("unexplored damage leaked a resource", got)
		}
		w.Fog[pos.X][pos.Y] = data.FogTypeVisible
		d := g.describeTile(w, pos).details
		if len(d) != 2 || d[0].text != "Corruption" || d[1].text != k.String()+" · inactive" {
			t.Fatal("expected identification without a resource benefit", d)
		}
		m.RemoveCorruption(pos.X, pos.Y)
		if d := g.describeTile(w, pos).details; len(d) == 0 || d[0].text != k.String() {
			t.Fatal("missing resource after purification", d)
		}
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
		if (d[len(d)-1].text == "High Men Swordsmen") != known {
			t.Fatal("incorrect scouting details", d)
		}
		enc.ExploredBy.Insert(g.Model.Players[0])
	}
	enc.Units = append(enc.Units, units.Ghoul)
	enc.Scout(g.Model.Players[0], true)
	d := g.describeTile(w, p).details
	if d[len(d)-2].text != "High Men Swordsmen" || d[len(d)-1].text != enc.Units[1].Name {
		t.Fatal("second surviving guard missing from surveyed tile", d)
	}
	for _, tile := range []image.Rectangle{image.Rect(0, 1335, 150, 1440), image.Rect(1960, 1320, 2100, 1440)} {
		box := tileSummaryRect(tile, 3)
		if box.Overlaps(tile) || !box.In(g.hd.mapRect()) {
			t.Fatal(box)
		}
	}
}
