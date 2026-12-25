package city

import (
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
)

// Capacity lists the food sources that determine how many citizens a
// settlement can support. Shared tiles are already apportioned.
type Capacity struct {
	Terrain, Gaia, Famine, WildGame, Granary, Market int
}

func (f Capacity) Total() int {
	return f.Terrain + f.Gaia + f.Famine + f.WildGame + f.Granary + f.Market
}

func (c *City) foodBonuses() Capacity {
	f := Capacity{WildGame: c.ComputeWildGame()}
	if c.Buildings.Contains(building.BuildingGranary) {
		f.Granary = 2
	}
	if c.Buildings.Contains(building.BuildingFarmersMarket) {
		f.Market = 3
	}
	return f
}
func (c *City) flatFood() int { return c.foodBonuses().Total() }

func (c *City) fertileQuarters(quarters int) int {
	if c.HasEnchantment(data.CityEnchantmentGaiasBlessing) {
		return quarters * 3 / 2
	}
	return quarters
}
func (c *City) capacity() Capacity {
	f := c.foodBonuses()
	quarters := c.terrainFoodQuarters()
	f.Terrain = quarters / 4
	fertile := c.fertileQuarters(quarters) / 4
	f.Gaia = fertile - f.Terrain
	if c.HasEnchantment(data.CityEnchantmentFamine) {
		f.Famine = fertile/2 - fertile
	}
	return f
}

// RacialGrowth is the flat monthly adjustment in residents.
func (c *City) RacialGrowth() int {
	switch c.Race {
	case data.RaceBarbarian:
		return 20
	case data.RaceLizard:
		return 10
	case data.RaceGnoll, data.RaceKlackon, data.RaceNomad, data.RaceDraconian:
		return -10
	case data.RaceHighElf, data.RaceDarkElf, data.RaceDwarf, data.RaceTroll:
		return -20
	}
	return 0
}

// GrowthReport keeps the city inspector and the monthly update on the
// same integer arithmetic. The raw capacity still affects growth over 25.
type GrowthReport struct {
	Capacity                                                Capacity
	Limit, FoodDeficit, Rate                                int
	Natural, Race                                           int
	StreamOfLife, Boom                                      bool
	Housing, Sawmill, BuildersHall, DarkRituals, Difficulty int
	AtLimit                                                 bool
}

func (c *City) Growth() GrowthReport { return Receipts(nil).growth(c) }

func (r Receipts) growth(c *City) GrowthReport {
	n := c.Citizens()
	g := GrowthReport{Capacity: c.capacity()}
	capacity := g.Capacity.Total()
	g.Limit = min(MAX_CITY_CITIZENS, capacity)
	rules := c.economy()
	if rules.NeutralCap > 0 {
		g.Limit = min(g.Limit, 8, rules.NeutralCap)
	}
	switch {
	case n == 0, n == capacity:
		g.AtLimit = n == capacity
		return g
	case capacity == 0:
		g.Rate = -10 * n
		return g
	}
	if food := r.SurplusFood(c); food < 0 {
		g.FoodDeficit = -food
		g.Rate = 50 * food
		return g
	}
	if n >= MAX_CITY_CITIZENS || (rules.NeutralCap > 0 && n >= min(8, rules.NeutralCap)) {
		g.AtLimit = true
		return g
	}
	g.Natural = (capacity - n + 1) / 2 * 10
	g.Race = c.RacialGrowth()
	growth := (g.Natural+g.Race)/10 + g.Capacity.Granary + g.Capacity.Market
	g.StreamOfLife = c.HasEnchantment(data.CityEnchantmentStreamOfLife)
	g.Boom = c.CityServices.PopulationBoomActive(c)
	if g.StreamOfLife {
		growth *= 2
	}
	if g.Boom {
		growth *= 2
	}
	if c.HasEnchantment(data.CityEnchantmentDarkRituals) {
		g.DarkRituals = -25
	}
	if c.ProducingBuilding == building.BuildingHousing {
		if n == 1 {
			g.Housing = 50
		} else {
			g.Housing = 100 * c.Workers / n
		}
		if c.Buildings.Contains(building.BuildingSawmill) {
			g.Sawmill = 10
		}
		if c.Buildings.Contains(building.BuildingBuildersHall) {
			g.BuildersHall = 15
		}
	}
	growth = growth * (100 + g.Housing + g.Sawmill + g.BuildersHall + g.DarkRituals) / 100
	g.Difficulty = rules.Growth
	g.Rate = 10 * max(0, growth*g.Difficulty/100)
	return g
}

func (c *City) PopulationGrowthRate() int { return c.Growth().Rate }

// PlagueLossFaces counts the outcomes of a ten-sided die that remove a
// citizen. The event rolls before the city recalculates monthly growth.
func (c *City) PlagueLossFaces() int {
	n := c.Citizens()
	if n <= 2 {
		return 0
	}
	return min(10, n-1)
}

func (c *City) advancePopulation(r Receipts) {
	next := c.NextPopulation(r.growth(c).Rate)
	if next/1000 <= c.Citizens() {
		c.Population = next
		return
	}
	// Keep the player's surplus above subsistence as the town grows.
	extra := max(0, c.Farmers-c.ComputeSubsistenceFarmers())
	c.Population = next
	c.Farmers = min(c.NonRebels(), c.ComputeSubsistenceFarmers()+extra)
	c.Workers = c.NonRebels() - c.Farmers
}

// NextPopulation applies the DOS headcount limits before other turn events.
func (c *City) NextPopulation(rate int) int {
	n := c.Citizens()
	next := c.Population + rate
	switch {
	case next >= (n+1)*1000:
		// The DOS counter resets on growth, dropping the excess.
		return (n + 1) * 1000
	case next < 1000:
		return 1050
	default:
		return next
	}
}

// OutpostChances returns the independent monthly chances of gaining and
// losing houses, in percent. It does not make either roll.
func (c *City) OutpostChances() (int, int) {
	growth := c.BaseFoodLevel()
	switch c.Race {
	case data.RaceBarbarian, data.RaceHalfling:
		growth += 15
	case data.RaceGnoll, data.RaceHighElf, data.RaceKlackon, data.RaceBeastmen, data.RaceDraconian:
		growth += 5
	case data.RaceDarkElf:
		growth += 2
	case data.RaceDwarf:
		growth += 7
	case data.RaceTroll:
		growth += 3
	default:
		growth += 10
	}
	if c.HasEnchantment(data.CityEnchantmentGaiasBlessing) {
		growth += 20
	}
	if c.HasEnchantment(data.CityEnchantmentStreamOfLife) {
		growth += 10
	}
	// Use each actual mineral once. The original's city-index lookup
	// could read outside the catchment and accidentally count one 21 times.
	for _, tile := range c.GetCatchmentArea() {
		switch tile.GetBonus() {
		case data.BonusWildGame, data.BonusNightshade, data.BonusNone:
		case data.BonusIronOre, data.BonusSilverOre:
			growth += 5
		default:
			growth += 10
		}
	}
	loss := 5
	if c.HasEnchantment(data.CityEnchantmentEvilPresence) {
		loss += 5
	}
	for _, curse := range []data.CityEnchantment{data.CityEnchantmentPestilence, data.CityEnchantmentFamine, data.CityEnchantmentChaosRift} {
		if c.HasEnchantment(curse) {
			loss += 10
		}
	}
	return min(100, growth*c.economy().Outpost/100), loss
}

func (c *City) GrowOutpost() CityEvent {
	return c.growOutpost(dice.IntN)
}

func (c *City) growOutpost(roll func(int) int) CityEvent {
	growth, loss := c.OutpostChances()
	houses := c.GetOutpostHouses()
	if roll(100) < growth {
		houses += 1 + roll(3)
	}
	if roll(100) < loss {
		houses -= 1 + roll(2)
	}
	c.Population = max(0, houses*100)
	switch {
	case houses <= 0:
		return &CityEventOutpostDestroyed{}
	case houses >= 10:
		c.Outpost = false
		// The former house counter remains as the hamlet's tens.
		c.Population = 1000 + houses*10
		c.Farmers = c.ComputeSubsistenceFarmers()
		c.ResetCitizens()
		return &CityEventOutpostHamlet{}
	}
	return nil
}
