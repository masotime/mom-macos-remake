package cityview

import (
	"cmp"
	"fmt"
	"image"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestProductionHousing(t *testing.T) {
	for _, race := range append(data.ArcanianRaces(), data.MyrranRaces()...) {
		want := 42
		switch race {
		case data.RaceHighElf, data.RaceDarkElf:
			want = 43
		case data.RaceTroll, data.RaceGnoll, data.RaceKlackon, data.RaceLizard:
			want = 44
		}
		if got := productionIndex(building.BuildingHousing, race); got != want {
			t.Errorf("%s housing uses sprite %d, want %d", race, got, want)
		}
	}
}

// The starter city is inland with a river, a nearby forest and no mining tiles.
type productionValley struct {
	city.CatchmentProvider
	city.CityServicesProvider
}

func (productionValley) OnShore(int, int) bool                           { return false }
func (productionValley) ByRiver(int, int) bool                           { return true }
func (productionValley) GetGoldBonus(int, int) int                       { return 0 }
func (productionValley) FindRoadConnectedCities(*city.City) []*city.City { return nil }
func (productionValley) GetCatchmentArea(x, y int) map[image.Point]maplib.FullTile {
	area := make(map[image.Point]maplib.FullTile)
	for dx := -2; dx <= 2; dx++ {
		for dy := -2; dy <= 2; dy++ {
			if dx*dx+dy*dy <= 5 {
				area[image.Pt(x+dx, y+dy)] = maplib.FullTile{Tile: terrain.TileGrasslands1}
			}
		}
	}
	area[image.Pt(x-2, y-1)] = maplib.FullTile{Tile: terrain.TileForest1}
	area[image.Pt(x+1, y)] = maplib.FullTile{Tile: terrain.TileRiver0001}
	return area
}

func productionControl(t *testing.T, menu *ui.UI, x, y int) *ui.UIElement {
	t.Helper()
	for _, e := range menu.GetHighestLayer() {
		if e.LeftClick != nil && image.Pt(x, y).In(e.Rect) {
			return e
		}
	}
	t.Fatalf("no production control at %d,%d", x, y)
	return nil
}

type corruptedMine struct{ productionValley }

func (v corruptedMine) GetCatchmentArea(x, y int) map[image.Point]maplib.FullTile {
	area := v.productionValley.GetCatchmentArea(x, y)
	area[image.Pt(x+1, y)] = maplib.FullTile{Tile: terrain.TileHills1, Extras: map[maplib.ExtraKind]maplib.ExtraTile{
		maplib.ExtraKindBonus:      &maplib.ExtraBonus{Bonus: data.BonusCoal},
		maplib.ExtraKindCorruption: &maplib.ExtraCorruption{},
	}}
	return area
}

func TestMineralDiscountLabel(t *testing.T) {
	c := budgetPlayer().FindCity(4, 5, data.PlaneArcanus)
	c.ProducingBuilding, c.ProducingUnit = building.BuildingNone, units.HighMenSwordsmen
	c.ProducingUnit.ProductionCostReduction = false
	if r := projectReport(c); !slices.Contains(r.a, civicRow{"Mineral discount", "None"}) {
		t.Fatalf("fixed price: %+v", r)
	}
	c.ProducingUnit.ProductionCostReduction = true
	if r := projectReport(c); !slices.Contains(r.a, civicRow{"Mineral discount", "0%"}) {
		t.Fatalf("no deposits: %+v", r)
	}
	c.CatchmentProvider = corruptedMine{}
	if r := projectReport(c); !slices.Contains(r.a, civicRow{"Corrupted deposits  × 1", "0%"}) || !strings.Contains(r.note, "Purify") {
		t.Fatalf("corrupted deposit: %+v", r)
	}
}

// Exercise the longer recruitment column even when no local game data is installed.
func TestProductionRecruitRows(t *testing.T) {
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	c := city.MakeCity("Port", 5, 5, data.RaceHighMen, make(building.BuildingInfos, 36), productionValley{}, nil, recruitTown{})
	c.Buildings.InsertMany(building.Buildings()...)
	c.ProducingBuilding, c.ProducingUnit = building.BuildingNone, units.HighMenSwordsmen
	b := &BuildScreen{City: c, ProducingBuilding: c.ProducingBuilding, ProducingUnit: c.ProducingUnit}
	b.UI = b.makeProductionUI(&building.BuildingDescriptions{Descriptions: make([]string, 36)})
	initialGroups := len(b.UI.Groups)
	expected := c.ComputePossibleUnits()
	slices.SortFunc(expected, func(a, b units.Unit) int { return cmp.Compare(a.Name, b.Name) })
	var rows []*ui.UIElement
	for _, e := range b.UI.GetHighestLayer() {
		if e.DoubleLeftClick != nil && e.Rect.Min.X >= 239 {
			rows = append(rows, e)
		}
	}
	slices.SortFunc(rows, func(a, b *ui.UIElement) int { return cmp.Compare(a.Rect.Min.Y, b.Rect.Min.Y) })
	if len(rows) != len(expected) || len(rows) <= 10 {
		t.Fatalf("got %d rows for %d late-game units", len(rows), len(expected))
	}
	for i, row := range rows {
		if row.Rect.Empty() || !row.Rect.In(image.Rect(239, 26, 314, 190)) || (i > 0 && rows[i-1].Rect.Overlaps(row.Rect)) {
			t.Fatalf("unreachable or overlapping unit row %d at %v", i, row.Rect)
		}
		row.LeftClick(row)
		if b.State != BuildScreenRunning || b.ProducingBuilding != building.BuildingNone || !b.ProducingUnit.Equals(expected[i]) {
			t.Fatalf("row %d selected %q, want %q", i, b.ProducingUnit.Name, expected[i].Name)
		}
		if !c.ProducingUnit.Equals(units.HighMenSwordsmen) || len(b.UI.Groups) != initialGroups {
			t.Fatal("browsing changed the project or left an old detail group")
		}
	}
	last := rows[len(rows)-1]
	last.DoubleLeftClick(last)
	if b.State != BuildScreenOk || !b.ProducingUnit.Equals(expected[len(expected)-1]) {
		t.Fatal("double-click failed to accept the staged recruit")
	}
}

func TestAlderkeepProduction(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to exercise the city and production chooser with local game data")
	}
	oldHD, oldScale := scale.HD, scale.ScaleAmount
	scale.HD = true
	scale.UpdateScale(7)
	defer func() { scale.HD = oldHD; scale.UpdateScale(oldScale) }()
	cache := lbx.MakeLbxCache(os.DirFS(path))
	info, err := building.ReadBuildingInfo(cache)
	if err != nil {
		t.Fatal(err)
	}
	p := player.MakePlayer(setup.WizardCustom{Banner: data.BannerBlue, Race: data.RaceHighMen}, true, 12, 12, nil, nil)
	c := city.MakeCity("Alderkeep", 6, 6, data.RaceHighMen, info, productionValley{}, productionValley{}, p)
	c.Population, c.Farmers, c.Workers = 10000, 6, 4
	c.Buildings.InsertMany(building.BuildingFortress, building.BuildingSummoningCircle, building.BuildingBuildersHall,
		building.BuildingBarracks, building.BuildingSmithy, building.BuildingLibrary)
	p.AddCity(c)
	screen := MakeCityScreen(cache, c, p, building.BuildingNone)
	click := func(menu *ui.UI, x, y int) {
		t.Helper()
		button := productionControl(t, menu, x, y)
		button.LeftClick(button)
	}
	open := func() *BuildScreen {
		t.Helper()
		click(screen.UI, 255, 192) // Change
		b := screen.BuildScreen
		if b == nil || b.State != BuildScreenRunning || b.ProducingBuilding != c.ProducingBuilding || !b.ProducingUnit.Equals(c.ProducingUnit) {
			t.Fatal("opening Change failed to preselect current production")
		}
		return b
	}
	checkPrice := func(menu *ui.UI, x, y int) {
		t.Helper()
		click(menu, x, y)
		modal := productionControl(t, menu, 160, 100)
		if modal.Layer < 1 || modal.Escape == nil {
			t.Fatalf("missing price report at %d,%d", x, y)
		}
		modal.Escape(modal)
		for range 9 {
			screen.Update()
		}
		if menu.GetHighestLayerValue() != 0 {
			t.Fatal("price report didn't close")
		}
	}
	b := open()
	projects, recruits := b.options()
	if len(projects) != 10 || len(recruits) != 4 {
		t.Fatalf("starter has %d building choices and %d recruits", len(projects), len(recruits))
	}
	for _, option := range append(projects, recruits...) {
		if option.art == nil || option.art == skin.Emblem(2) || option.art == skin.Emblem(3) {
			t.Errorf("%s has no dedicated starter art", option.name)
		}
	}
	click(b.UI, 40, 66) // Armory
	if b.ProducingBuilding != building.BuildingArmory || !b.ProducingUnit.IsNone() || c.ProducingBuilding != building.BuildingHousing {
		t.Fatal("building selection must only stage the Armory")
	}
	checkPrice(b.UI, 128, 103)
	if c.ProducingBuilding != building.BuildingHousing || b.State != BuildScreenRunning {
		t.Fatal("preview committed the project")
	}
	click(b.UI, 195, 181) // OK
	screen.Update()
	if screen.BuildScreen != nil || c.ProducingBuilding != building.BuildingArmory {
		t.Fatal("OK did not commit the building to the city")
	}
	c.Production = 7.5
	checkPrice(screen.UI, 282, 163)
	checkPrice(screen.UI, 284, 175)
	checkPrice(screen.UI, 292, 143)
	for _, key := range []ebiten.Key{ebiten.KeyEscape, ebiten.KeyEnter} {
		b = open()
		row := productionControl(t, b.UI, 260, 82) // Swordsmen
		row.LeftClick(row)
		if b.ProducingBuilding != building.BuildingNone || !b.ProducingUnit.Equals(units.HighMenSwordsmen) || c.ProducingBuilding != building.BuildingArmory {
			t.Fatal("recruit selection must only stage the Swordsmen")
		}
		checkPrice(b.UI, 164, 51)
		checkPrice(b.UI, 275, 168)
		row.RightClick(row)
		b.UI.HandleKeys([]ebiten.Key{key})
		if b.UI.GetHighestLayerValue() == 0 || b.State != BuildScreenRunning {
			t.Fatal("a key passed through help to the chooser")
		}
		click(b.UI, 160, 100)
		for range 10 {
			screen.Update()
		}
		b.UI.HandleKeys([]ebiten.Key{key})
		screen.Update()
		if screen.BuildScreen != nil || c.Production != 7.5 {
			t.Fatal("closing failed or changed accumulated production")
		}
		if key == ebiten.KeyEscape && (c.ProducingBuilding != building.BuildingArmory || !c.ProducingUnit.IsNone()) {
			t.Fatal("Escape changed the production order")
		}
		if key == ebiten.KeyEnter && (c.ProducingBuilding != building.BuildingNone || !c.ProducingUnit.Equals(units.HighMenSwordsmen)) {
			t.Fatal("Enter did not switch to Swordsmen")
		}
	}
	b = open()
	click(b.UI, 40, 34) // Trade Goods
	if b.ProducingBuilding != building.BuildingTradeGoods || !b.ProducingUnit.IsNone() {
		t.Fatal("staging Trade Goods left a pending recruit")
	}
	click(b.UI, 125, 181) // Cancel
	screen.Update()
	if screen.BuildScreen != nil || !c.ProducingUnit.Equals(units.HighMenSwordsmen) || c.ProducingBuilding != building.BuildingNone || c.Production != 7.5 {
		t.Fatal("Cancel failed to preserve the unit and work already completed")
	}

	// A saved order can become unavailable after selling a prerequisite.
	c.RemoveBuilding(building.BuildingSmithy)
	b = open()
	click(b.UI, 195, 181)
	b.UI.HandleKeys([]ebiten.Key{ebiten.KeyEnter})
	if b.State != BuildScreenRunning || !b.ProducingUnit.Equals(units.HighMenSwordsmen) {
		t.Fatal("accepted a production order with no available selection")
	}
	click(b.UI, 40, 50) // Housing
	b.UI.HandleKeys([]ebiten.Key{ebiten.KeyNumpadEnter})
	screen.Update()
	if screen.BuildScreen != nil || c.ProducingBuilding != building.BuildingHousing || !c.ProducingUnit.IsNone() {
		t.Fatal("numpad Enter failed to replace an unavailable order")
	}
}

// Every normal construction order has a distinct painted preview. In
// particular the short City Walls illustration is different from the city
// panorama, and the three housing styles have independent art keys.
func TestProductionPaintings(t *testing.T) {
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	seen := make(map[*citySprite]int)
	check := func(index int) {
		t.Helper()
		sprite := replacement(index)
		if sprite == nil || sprite.Art == nil || sprite.Mask == nil {
			t.Fatalf("missing illustration for %d", index)
		}
		if previous, ok := seen[sprite]; ok {
			t.Errorf("art reused for %d and %d", index, previous)
		}
		seen[sprite] = index
		// A cut must have a visible center and no opaque neighboring corners.
		r := sprite.Mask.Bounds()
		if sprite.Mask.AlphaAt(r.Dx()/2, r.Dy()/2).A < 48 {
			t.Errorf("empty center for %d", index)
		}
		for _, x := range []int{0, r.Dx() - 1} {
			for _, y := range []int{0, r.Dy() - 1} {
				if sprite.Mask.AlphaAt(x, y).A > 96 {
					t.Errorf("neighboring art in corner %d,%d of %d", x, y, index)
				}
			}
		}
	}
	for _, b := range building.Buildings() {
		switch b {
		case building.BuildingHousing:
			for _, r := range []data.Race{data.RaceHighMen, data.RaceHighElf, data.RaceTroll} {
				check(productionIndex(b, r))
			}
		default:
			check(productionIndex(b, data.RaceHighMen))
		}
	}
}

// Render and hit-test the same art for every slot, even the special buildings
// that cannot be queued through the normal production window.
func TestCityPlotCatalogue(t *testing.T) {
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	check := func(index int) {
		t.Helper()
		s := replacement(index)
		if s == nil || s.Art == nil || s.Mask == nil || s.Size.X < 1 || s.Size.Y < 1 {
			t.Fatalf("missing plot %d", index)
		}
		if s.Art.Bounds().Size() != s.Mask.Bounds().Size() {
			t.Errorf("hit mask for plot %d is misaligned", index)
		}
		if !slices.ContainsFunc(s.Mask.Pix, func(a uint8) bool { return a >= 128 }) {
			t.Errorf("empty plot %d", index)
		}
	}
	for b := building.BuildingNone + 1; b <= BuildingHutHouse5; b++ {
		check(GetBuildingIndex(b))
	}
	for kind := range 4 {
		check(105 + kind)
	}
}

func TestRushQuote(t *testing.T) {
	for _, tc := range []struct {
		gold int
		want string
	}{
		{168, "Finish Swordsmen in Alderkeep for 120 gold?\nTreasury now  168 gold\nAfter purchase  48 gold"},
		{120, "Finish Swordsmen in Alderkeep for 120 gold?\nTreasury now  120 gold\nAfter purchase  0 gold"},
		{20, "Finishing Swordsmen in Alderkeep costs 120 gold.\nTreasury now  20 gold\nStill needed  100 gold"},
	} {
		if got := rushQuote("Swordsmen", "Alderkeep", 120, tc.gold); got != tc.want {
			t.Errorf("balance %d: %q", tc.gold, got)
		}
	}
}

// Each structure must be present at its actual street location, even when
// it uses the shore or wall path instead of a normal building footprint.
func TestConstructionSite(t *testing.T) {
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	if raisingShader() == nil {
		t.Fatal("missing construction effect")
	}
	p := player.MakePlayer(setup.WizardCustom{Race: data.RaceHighMen, Banner: data.BannerBlue}, true, 12, 12, nil, nil)
	for b := building.BuildingBarracks; b <= building.BuildingSummoningCircle; b++ {
		c := city.MakeCity("Test", 6, 6, data.RaceHighMen, nil, productionValley{}, productionValley{}, p)
		c.AddBuilding(b)
		got := 0
		for _, slot := range makeBuildingSlots(c) {
			if isRising(slot, building.BuildingNone, 25) || isRising(slot, b, settledTick) {
				t.Fatalf("unexpected replay on %d", b)
			}
			if isRising(slot, b, 36) {
				got++
				if slot.Building != b || replacement(GetBuildingIndex(b)) == nil {
					t.Errorf("wrong plot for building %d", b)
				}
				slot.IsRubble = true
				if isRising(slot, b, 36) {
					t.Errorf("rubble still under construction for %d", b)
				}
			}
		}
		if got != 1 {
			t.Errorf("building %d affected %d sites", b, got)
		}
	}
}

func TestProjectNames(t *testing.T) {
	oldHD, oldScale := scale.HD, scale.ScaleAmount
	scale.HD = true
	scale.UpdateScale(7)
	defer func() { scale.HD = oldHD; scale.UpdateScale(oldScale) }()
	for _, u := range units.AllUnits {
		c := &city.City{ProducingUnit: u, ProducingBuilding: building.BuildingNone}
		first, last := projectLines(c)
		if strings.TrimSpace(first+" "+last) != u.DisplayName() {
			t.Errorf("%q lost name in %q %q", u.DisplayName(), first, last)
		}
		if u.DisplayName() == u.Race.String()+" "+u.Name && (first != u.Race.String() || last != u.Name) {
			t.Errorf("race split %q %q", first, last)
		}
	}
}

func TestNoPlayerRushForLastTurn(t *testing.T) {
	c := budgetPlayer().FindCity(4, 5, data.PlaneArcanus)
	c.ProducingBuilding, c.ProducingUnit = building.BuildingNone, units.HighMenSwordsmen
	c.Workers, c.Farmers = 2, 2
	work := int(c.WorkProductionRate())
	if work < 1 || c.ProjectCost() <= work {
		t.Fatalf("bad setup: %d of %d", work, c.ProjectCost())
	}
	c.Production = float32(c.ProjectCost() - work)
	if c.RushCost() == 0 || c.ProducingTurnsLeft() != 1 {
		t.Fatal("last production turn must still have a raw price")
	}
	if r := projectReport(c); !slices.Contains(r.b, civicRow{"Rush cost", "Not needed"}) {
		t.Fatalf("unnecessary gold offer: %+v", r.b)
	}
	c.Production--
	if r := projectReport(c); !slices.Contains(r.b, civicRow{"Rush cost", fmt.Sprintf("%d gold", c.RushCost())}) {
		t.Fatalf("missing two-turn quote: %+v", r.b)
	}
	c.Workers, c.Farmers = 0, 0
	if r := projectReport(c); !slices.Contains(r.b, civicRow{"Rush cost", fmt.Sprintf("%d gold", c.RushCost())}) {
		t.Fatalf("missing stalled quote: %+v", r.b)
	}
}
