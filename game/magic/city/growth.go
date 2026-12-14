package city

import (
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
)

// All intermediate growth calculations are in tens of people. Capacity
// above 25 still contributes to the rate, but cannot add a 26th citizen.
func (c *City) PopulationGrowthRate() int {
	n := c.Citizens()
	capacity := c.foodCapacity()
	switch {
	case n == 0, n == capacity:
		return 0
	case capacity == 0:
		return -10 * n
	}
	if food := c.SurplusFood(); food < 0 {
		return 50 * food
	}
	if n >= MAX_CITY_CITIZENS {
		return 0
	}
	growth := (capacity - n + 1) / 2
	switch c.Race {
	case data.RaceBarbarian:
		growth += 2
	case data.RaceLizard:
		growth++
	case data.RaceGnoll, data.RaceKlackon, data.RaceNomad, data.RaceDraconian:
		growth--
	case data.RaceHighElf, data.RaceDarkElf, data.RaceDwarf, data.RaceTroll:
		growth -= 2
	}
	if c.Buildings.Contains(building.BuildingGranary) {
		growth += 2
	}
	if c.Buildings.Contains(building.BuildingFarmersMarket) {
		growth += 3
	}
	if c.HasEnchantment(data.CityEnchantmentStreamOfLife) {
		growth *= 2
	}
	if c.CityServices.PopulationBoomActive(c) {
		growth *= 2
	}
	modifier := 100
	if c.HasEnchantment(data.CityEnchantmentDarkRituals) {
		modifier -= 25
	}
	if c.ProducingBuilding == building.BuildingHousing {
		if n == 1 {
			modifier += 50
		} else {
			modifier += 100 * c.Workers / n
		}
		if c.Buildings.Contains(building.BuildingSawmill) {
			modifier += 10
		}
		if c.Buildings.Contains(building.BuildingBuildersHall) {
			modifier += 15
		}
	}
	rules := c.economy()
	if rules.NeutralCap > 0 && n >= min(8, rules.NeutralCap) {
		return 0
	}
	growth = growth * modifier / 100
	return 10 * max(0, growth*rules.Growth/100)
}

func (c *City) advancePopulation() {
	n := c.Citizens()
	next := c.Population + c.PopulationGrowthRate()
	switch {
	case next >= (n+1)*1000:
		// The DOS counter resets on growth, dropping the excess.
		c.Population = (n + 1) * 1000
	case next < 1000:
		c.Population = 1050
	default:
		c.Population = next
	}
}

func (c *City) outpostChances() (int, int) {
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
	growth, loss := c.outpostChances()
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
