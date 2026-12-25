package city

import (
	"image"
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

type townRuler struct {
	NoReign
	rules data.EconomicModifiers
}

func (r *townRuler) Economy() data.EconomicModifiers { return r.rules }

func economyTown() (*City, *townRuler, map[image.Point]maplib.FullTile) {
	tiles := make(map[image.Point]maplib.FullTile)
	for i := range 8 {
		tiles[image.Pt(i, 0)] = maplib.FullTile{Tile: terrain.TileGrasslands1}
	}
	r := &townRuler{NoReign: NoReign{TaxRate: fraction.FromInt(1)}, rules: data.DifficultyAverage.Economy(true, false)}
	c := MakeCity("Test", 5, 5, data.RaceHighMen, make(building.BuildingInfos, 40), &Catchment{Map: tiles}, &NoCities{}, r)
	c.Population, c.Workers, c.Farmers = 4000, 2, 2
	c.ProducingBuilding = building.BuildingNone
	return c, r, tiles
}

func deposit(b data.BonusType, shared bool) maplib.FullTile {
	return maplib.FullTile{Tile: terrain.TileMountain1, IsShared: shared, Extras: map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindBonus: &maplib.ExtraBonus{Bonus: b}}}
}

func TestSettlementEconomy(t *testing.T) {
	c, r, tiles := economyTown()
	c.Population = 5000
	c.AddBuilding(building.BuildingMarketplace)
	c.AddBuilding(building.BuildingBank)
	if c.GoldIncome() != 10 {
		t.Fatal("two half bonuses should sum before rounding", c.GoldIncome())
	}
	c.Race = data.RaceDwarf
	r.TaxRate = fraction.Make(3, 2)
	if c.GoldTaxation() != 14 {
		t.Fatal("double after truncation", c.GoldTaxation())
	}
	tiles[image.Pt(0, 1)] = deposit(data.BonusGoldOre, true)
	tiles[image.Pt(1, 1)] = deposit(data.BonusGem, false)
	c.AddBuilding(building.BuildingMinersGuild)
	if c.GoldMinerals() != 19 {
		t.Fatal(c.GoldMinerals())
	}
	c.Race = data.RaceHighMen
	if c.GoldMinerals() != 9 {
		t.Fatal(c.GoldMinerals())
	}
	c.Race = data.RaceDwarf
	c.Population = 25000
	r.TaxRate = fraction.FromInt(3)
	if c.GoldIncome() != 255 {
		t.Fatal(c.GoldIncome())
	}
	c.Outpost = true
	c.Population = 300
	if c.GoldIncome() != 0 || c.WorkProductionRate() != 0 || c.FoodProductionRate() != 0 || c.ComputePower() != 0 || c.ResearchProduction() != 0 || c.ComputeUpkeep() != 0 {
		t.Fatal("outpost producing resources")
	}
}

func TestTownCostAndProduction(t *testing.T) {
	c, _, tiles := economyTown()
	tiles[image.Pt(0, 1)] = deposit(data.BonusIronOre, true)
	u := units.Unit{ProductionCost: 45, ProductionCostReduction: true}
	if got := c.UnitProductionCost(&u); got != 44 {
		t.Fatal(got)
	}
	c.AddBuilding(building.BuildingMinersGuild)
	if got := c.UnitProductionCost(&u); got != 42 {
		t.Fatal(got)
	}
	c.Race = data.RaceDwarf
	tiles[image.Pt(1, 1)] = deposit(data.BonusCoal, false)
	if got := c.UnitProductionCost(&u); got != 22 {
		t.Fatal(got)
	}
	u.ProductionCostReduction = false
	if c.UnitProductionCost(&u) != 45 {
		t.Fatal("ineligible purchase reduced")
	}
	c, _, tiles = economyTown()
	c.Workers = 4
	tiles[image.Pt(0, 0)] = maplib.FullTile{Tile: terrain.TileNatureForest}
	tiles[image.Pt(1, 0)] = maplib.FullTile{Tile: terrain.TileForest1}
	c.AddEnchantment(data.CityEnchantmentGaiasBlessing, data.BannerBlue)
	c.AddEnchantment(data.CityEnchantmentCursedLands, data.BannerRed)
	if c.ProductionBeforeCurse() != 10 || c.WorkProductionRate() != 5 {
		t.Fatal(c.ProductionBeforeCurse(), c.WorkProductionRate())
	}
}

func TestGrowthAfterLosingCapacity(t *testing.T) {
	c, _, tiles := economyTown()
	// Five grasslands supply 7.5 food. A Granary and Farmers' Market
	// raise the limit to 12 and still add 50 residents above it in 1.31.
	for i := 5; i < 8; i++ {
		delete(tiles, image.Pt(i, 0))
	}
	c.Race = data.RaceHighElf
	c.AddBuilding(building.BuildingGranary)
	c.AddBuilding(building.BuildingFarmersMarket)
	c.Population, c.Farmers, c.Workers = 18430, 12, 6
	g := c.Growth()
	if g.Limit != 12 || g.Natural != -20 || g.Rate != 10 || c.NextPopulation(g.Rate) != 18440 {
		t.Fatalf("above capacity: %+v", g)
	}
	c.Population, c.Workers = 12000, 0
	if g := c.Growth(); !g.AtLimit || g.Rate != 0 {
		t.Fatalf("at capacity: %+v", g)
	}
}

func TestTownGrowthAndDifficulty(t *testing.T) {
	c, r, _ := economyTown()
	if c.BaseFoodLevel() != 12 || c.PopulationGrowthRate() != 40 {
		t.Fatal(c.BaseFoodLevel(), c.PopulationGrowthRate())
	}
	c.Race = data.RaceBeastmen
	if c.PopulationGrowthRate() != 40 {
		t.Fatal("beastmen", c.PopulationGrowthRate())
	}
	c.Race = data.RaceDarkElf
	if c.PopulationGrowthRate() != 20 {
		t.Fatal("dark elves", c.PopulationGrowthRate())
	}
	c.Race = data.RaceHighMen
	r.rules = data.DifficultyAverage.Economy(false, false)
	if c.PopulationGrowthRate() != 60 || c.FoodProductionRate() != 6 || c.WorkProductionRate() != 7 || c.GoldIncome() != 6 || r.rules.Upkeep(7) != 5 {
		t.Fatal(c.PopulationGrowthRate(), c.FoodProductionRate(), c.WorkProductionRate(), c.GoldIncome(), r.rules)
	}
	r.rules = data.DifficultyAverage.Economy(false, true)
	if c.PopulationGrowthRate() != 20 {
		t.Fatal(c.PopulationGrowthRate())
	}
	c.Population, c.Farmers = 6000, 3
	if c.PopulationGrowthRate() != 0 {
		t.Fatal("neutral growth above difficulty cap")
	}
	r.rules = data.DifficultyAverage.Economy(true, false)
	c.Population, c.Farmers = 4990, 2
	c.advancePopulation(nil)
	if c.Population != 5000 {
		t.Fatal("excess growth carried", c.Population)
	}
	c.Farmers = 0
	if c.PopulationGrowthRate() != -250 {
		t.Fatal(c.PopulationGrowthRate())
	}
	c.Population = 1000
	c.advancePopulation(nil)
	if c.Population != 1050 {
		t.Fatal("last citizen starved", c.Population)
	}
	c.AddBuilding(building.BuildingFortress)
	c.ProducingUnit = units.HighMenSettlers
	c.Production = 300
	c.AdvanceGrowthAndProduction()
	if c.CanRecruitSettlers() || c.Population < 1000 || c.ProducingBuilding != building.BuildingHousing {
		t.Fatal("last settler abandoned capital")
	}
}

func TestGrowthPreservesExtraFarmersAfterCollectingWork(t *testing.T) {
	for _, tc := range []struct {
		pop, farmers, want int
	}{
		{3990, 3, 3}, // Both sizes require two farmers.
		{4990, 2, 3}, // Subsistence rises by one.
		{4990, 3, 4}, // Carry the extra farmer over that increase.
		{4990, 4, 5}, // Keep all citizens farming.
	} {
		c, r, _ := economyTown()
		r.TaxRate = fraction.FromInt(0)
		c.Population, c.Farmers = tc.pop, tc.farmers
		c.ResetCitizens()
		c.ProducingUnit = units.HighMenSwordsmen
		work := c.WorkProductionRate()
		c.AdvanceGrowthAndProduction()
		c.ResetCitizens()
		if c.Population != tc.pop+10 || c.Farmers != tc.want || c.Workers != c.NonRebels()-tc.want || c.Production != work {
			t.Errorf("at %d with %d farmers, grew to %d with %d farmers, %d workers and %.0f work, want %d farmers and %.0f work",
				tc.pop, tc.farmers, c.Population, c.Farmers, c.Workers, c.Production, tc.want, work)
		}
	}
}

func TestCropAndOutpost(t *testing.T) {
	c, _, tiles := economyTown()
	c.Race = data.RaceHalfling
	c.AddBuilding(building.BuildingAnimistsGuild)
	c.AddBuilding(building.BuildingForestersGuild)
	c.AddBuilding(building.BuildingGranary)
	c.AddBuilding(building.BuildingFarmersMarket)
	tiles[image.Pt(0, 1)] = deposit(data.BonusWildGame, true)
	c.AddEnchantment(data.CityEnchantmentFamine, data.BannerRed)
	// (3*2 + 2)/2 + 2 + 3 + 1
	if c.FoodProductionRate() != 10 || c.MaximumCitySize() != 12 {
		t.Fatal(c.FoodProductionRate(), c.MaximumCitySize())
	}
	c.Population, c.Outpost = 800, true
	if growth, loss := c.OutpostChances(); growth != 40 || loss != 15 {
		t.Fatal(growth, loss)
	}
	rolls := []int{39, 2, 15}
	next := func(n int) int {
		v := rolls[0]
		rolls = rolls[1:]
		if v >= n {
			t.Fatalf("roll %d/%d", v, n)
		}
		return v
	}
	if _, ok := c.growOutpost(next).(*CityEventOutpostHamlet); !ok || c.Outpost || c.Population != 1110 {
		t.Fatal(c.Population)
	}
	c.Population, c.Outpost = 100, true
	rolls = []int{40, 14, 1}
	if _, ok := c.growOutpost(next).(*CityEventOutpostDestroyed); !ok || c.Population != 0 {
		t.Fatal(c.Population)
	}
}

func TestGaiaRestoresCorrectLatitude(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to test terrain transitions")
	}
	file, err := lbx.CacheFromPath(path).GetLbxFile("terrain.lbx")
	if err != nil {
		t.Fatal(err)
	}
	td, err := terrain.ReadTerrainData(file)
	if err != nil {
		t.Fatal(err)
	}
	w := &maplib.Map{Map: terrain.MakeMap(40, 60), Data: td, Plane: data.PlaneArcanus, ExtraMap: make(map[image.Point]map[maplib.ExtraKind]maplib.ExtraTile)}
	for _, x := range w.Map.Terrain {
		for y := range x {
			x[y] = terrain.TileAllDesert1.Index(w.Plane)
		}
	}
	c := &City{X: 0, Y: 4}
	c.RestoreLand(w, func(n int) int { return 0 })
	for x := range w.Width() {
		for y := range w.Height() {
			want := terrain.Desert
			if (x <= 2 || x >= 58) && y >= 2 && y <= 6 {
				want = terrain.Grass
			}
			actual := w.GetTile(x, y).Tile.TerrainType()
			if actual != want {
				t.Fatalf("(%d,%d) %v, expected %v", x, y, actual, want)
			}
		}
	}
}

func TestGrowthSourcesAndNextMonth(t *testing.T) {
	c, _, _ := economyTown()
	c.AddBuilding(building.BuildingGranary)
	c.AddBuilding(building.BuildingFarmersMarket)
	c.AddBuilding(building.BuildingSawmill)
	c.AddBuilding(building.BuildingBuildersHall)
	c.ProducingBuilding = building.BuildingHousing
	c.Race = data.RaceHighElf
	c.AddEnchantment(data.CityEnchantmentStreamOfLife, data.BannerBlue)
	c.AddEnchantment(data.CityEnchantmentDarkRituals, data.BannerBlue)
	c.Population = 4990
	g := c.Growth()
	if g.Limit != 17 || g.Limit != c.MaximumCitySize() || g.Capacity.Terrain != 12 || g.Natural != 70 || g.Race != -20 || g.Rate != 300 || g.Housing != 50 || g.DarkRituals != -25 || g.BuildersHall != 15 || g.Sawmill != 10 || c.NextPopulation(g.Rate) != 5000 {
		t.Fatalf("growth ledger %+v", g)
	}
	c.advancePopulation(nil)
	if c.Population != 5000 || c.PowerPerCitizen() != .5 || c.PowerCitizens() != 2 {
		t.Fatal("wrong projection or racial power")
	}
	c.AddEnchantment(data.CityEnchantmentGaiasBlessing, data.BannerBlue)
	c.AddEnchantment(data.CityEnchantmentFamine, data.BannerBlue)
	if f := c.Growth().Capacity; f.Gaia != 6 || f.Famine != -9 || f.Total() != 14 {
		t.Fatalf("fertility %+v", f)
	}
	c.Population = 9000
	c.Farmers = 0
	if g = c.Growth(); g.FoodDeficit != 4 || g.Rate != -200 {
		t.Fatalf("deficit %+v", g)
	}
	c.Population = 14000
	if g = c.Growth(); !g.AtLimit || g.Rate != 0 {
		t.Fatalf("capacity %+v", g)
	}
}

func TestMineralQuote(t *testing.T) {
	c, _, tiles := economyTown()
	c.Race = data.RaceDwarf
	c.ProducingUnit = units.DwarfSwordsmen
	c.Production = 32
	u := &c.ProducingUnit
	tiles[image.Pt(0, 1)] = deposit(data.BonusCoal, false)
	if q := c.QuoteUnit(u); q.Coal != 1 || q.Iron != 0 || !q.Dwarves || q.MinersGuild || q.Base != 50 || q.Discount() != 20 || q.Cost() != 40 || c.WorkRemaining() != 8 || c.RushCost() != 16 {
		t.Fatalf("Dwarf Swordsmen price %+v, remaining %d, rush %d", q, c.WorkRemaining(), c.RushCost())
	}
	c.Race = data.RaceHighMen
	tiles[image.Pt(1, 1)] = deposit(data.BonusIronOre, true)
	tiles[image.Pt(2, 1)] = deposit(data.BonusIronOre, true)
	if q := c.QuoteUnit(u); q.Iron != 2 || q.SharedLoss != 6 || q.Discount() != 14 || q.Cost() != 43 {
		t.Fatal(q)
	}
	c.Race = data.RaceDwarf
	c.AddBuilding(building.BuildingMinersGuild)
	if q := c.QuoteUnit(u); q.SharedLoss != 20 || q.Percent != 60 || q.Discount() != 50 || q.Cost() != 25 || c.WorkRemaining() != 0 || c.RushCost() != 0 {
		t.Fatal(q)
	}
	cursed := deposit(data.BonusCoal, false)
	cursed.Extras[maplib.ExtraKindCorruption] = &maplib.ExtraCorruption{}
	tiles[image.Pt(0, 1)] = cursed
	if q := c.QuoteUnit(u); q.Coal != 0 || q.Corrupted != 1 || q.Cost() != 40 {
		t.Fatal(q)
	}
	u.ProductionCostReduction = false
	if q := c.QuoteUnit(u); q.Eligible || q.Iron != 0 || q.Corrupted != 0 || q.Cost() != 50 {
		t.Fatal(q)
	}
}

type neutralTownRuler struct{ *townRuler }

func (*neutralTownRuler) GetBanner() data.BannerType { return data.BannerBrown }

func TestResearchRequiresWizardAndTown(t *testing.T) {
	c, owner, _ := economyTown()
	index := c.BuildingInfo.GetBuildingIndex(building.BuildingLibrary)
	c.BuildingInfo[index].Research = 2
	c.AddBuilding(building.BuildingLibrary)
	c.ReignProvider = &neutralTownRuler{owner}
	if n := c.ResearchProduction(); n != 0 {
		t.Fatalf("neutral library produced %d research", n)
	}
	c.ReignProvider = owner
	if n := c.ResearchProduction(); n != 2 {
		t.Fatalf("captured library produced %d research", n)
	}
	c.Population = 0
	if n := c.ResearchProduction(); n != 0 {
		t.Fatalf("empty settlement produced %d research", n)
	}
}

type alchemistRuler struct{ *townRuler }

func (r alchemistRuler) HasAlchemy() bool { return true }

func TestEquipmentAndTrainingAtProduction(t *testing.T) {
	for _, alchemy := range []bool{false, true} {
		c, r, area := economyTown()
		if alchemy {
			c.ReignProvider = alchemistRuler{r}
		}
		// Both deposits are shared. Sharing scales yield, not equipment.
		mithril, adamantium := image.Pt(0, 1), image.Pt(1, 1)
		area[mithril] = deposit(data.BonusMithrilOre, true)
		area[adamantium] = deposit(data.BonusAdamantiumOre, true)
		check := func(bonus data.WeaponBonus, xp int) {
			t.Helper()
			c.ProducingUnit = units.HighMenSwordsmen
			c.Production = 100
			for _, ev := range c.AdvanceGrowthAndProduction() {
				if trained, ok := ev.(*CityEventNewUnit); ok {
					if trained.WeaponBonus != bonus || trained.Experience != xp {
						t.Fatalf("Alchemy %t gave %v and %d XP, want %v and %d XP", alchemy, trained.WeaponBonus, trained.Experience, bonus, xp)
					}
					return
				}
			}
			t.Fatal("no troop trained")
		}
		if alchemy {
			check(data.WeaponMagic, 0)
		} else {
			check(data.WeaponNone, 0)
		}
		c.AddBuilding(building.BuildingAlchemistsGuild)
		c.AddBuilding(building.BuildingFightersGuild)
		check(data.WeaponAdamantium, 20)
		area[adamantium].Extras[maplib.ExtraKindCorruption] = &maplib.ExtraCorruption{}
		c.AddBuilding(building.BuildingWarCollege)
		check(data.WeaponMythril, 60)
		area[mithril].Extras[maplib.ExtraKindCorruption] = &maplib.ExtraCorruption{}
		c.AddEnchantment(data.CityEnchantmentAltarOfBattle, data.BannerBlue)
		check(data.WeaponMagic, 120)
		delete(area[adamantium].Extras, maplib.ExtraKindCorruption)
		check(data.WeaponAdamantium, 120)
	}
}
