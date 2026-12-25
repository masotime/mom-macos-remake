package city

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// UnitPrice records the same mineral calculation used by production,
// the buy order and the recruitment preview. Percent is before the cap.
type UnitPrice struct {
	Base, Coal, Iron, SharedLoss, Percent int
	Corrupted                             int // disabled coal or iron deposits
	Eligible, Dwarves, MinersGuild        bool
}

func (c *City) QuoteUnit(unit *units.Unit) UnitPrice {
	q := UnitPrice{Base: unit.ProductionCost, Eligible: unit.ProductionCostReduction}
	if !q.Eligible {
		return q
	}
	q.Dwarves = c.Race == data.RaceDwarf
	q.MinersGuild = c.Buildings.Contains(building.BuildingMinersGuild)
	for _, tile := range c.GetCatchmentArea() {
		ore := tile.GetBonus()
		switch ore {
		case data.BonusCoal:
			q.Coal++
		case data.BonusIronOre:
			q.Iron++
		default:
			if tile.Corrupted() && tile.RawBonus().UnitReductionBonus() > 0 {
				q.Corrupted++
			}
			continue
		}
		value := ore.UnitReductionBonus()
		if q.Dwarves {
			value *= 2
		}
		if q.MinersGuild {
			value *= 2
		}
		// Sharing rounds down on each deposit, after both multipliers.
		if tile.IsShared {
			q.SharedLoss += value - value/2
			value /= 2
		}
		q.Percent += value
	}
	return q
}

func (q UnitPrice) Discount() int { return min(q.Percent, 50) }
func (q UnitPrice) Cost() int     { return q.Base * (100 - q.Discount()) / 100 }

func (c *City) UnitProductionCost(unit *units.Unit) int {
	return c.QuoteUnit(unit).Cost()
}

// ProjectCost is zero for continuous orders such as Housing and Trade Goods.
func (c *City) ProjectCost() int {
	if c.Outpost {
		return 0
	}
	switch c.ProducingBuilding {
	case building.BuildingHousing, building.BuildingTradeGoods:
		return 0
	case building.BuildingNone:
		if c.ProducingUnit.IsNone() {
			return 0
		}
		return c.UnitProductionCost(&c.ProducingUnit)
	default:
		return c.BuildingInfo.ProductionCost(c.ProducingBuilding)
	}
}

func (c *City) WorkRemaining() int {
	cost := c.ProjectCost()
	if cost == 0 {
		return 0
	}
	return max(0, cost-int(c.Production))
}

// RushCost follows City_Cost_To_Buy_Product. The threshold uses half
// the remaining work, rounded down, which matters on odd costs.
func (c *City) RushCost() int {
	remaining := c.WorkRemaining()
	switch {
	case int(c.Production) == 0:
		return remaining * 4
	case int(c.Production) < remaining/2:
		return remaining * 3
	default:
		return remaining * 2
	}
}

// BuyProduction funds the current project for completion next turn.
func (c *City) BuyProduction(gold *int) bool {
	cost := c.RushCost()
	if cost <= 0 || cost > *gold {
		return false
	}
	*gold -= cost
	c.Production = float32(int(c.Production) + c.WorkRemaining())
	return true
}

func (c *City) ProducingTurnsLeft() int {
	if c.ProducingBuilding == building.BuildingNone && c.ProducingUnit.IsNone() {
		return 0
	}
	remaining := c.WorkRemaining()
	if remaining == 0 {
		return 1
	}
	work := int(c.WorkProductionRate())
	if work <= 0 {
		return 999
	}
	return (remaining + work - 1) / work
}

// A standing building blocks a sale. An unfinished order can be
// interrupted with a warning and keeps its accumulated production.
type BuildingSale struct {
	Gold            int
	RequiredBy      building.Building
	StopsProduction bool
}

func (c *City) QuoteSale(b building.Building) BuildingSale {
	if c.SoldBuilding || c.Outpost || !c.Buildings.Contains(b) || c.BuildingInfo.GetBuildingIndex(b) < 3 {
		return BuildingSale{}
	}
	cost := c.BuildingInfo.ProductionCost(b)
	if cost <= 0 {
		return BuildingSale{}
	}
	if dep := c.RequiredBy(b); dep != building.BuildingNone {
		return BuildingSale{RequiredBy: dep}
	}
	price := cost / 3
	if b == building.BuildingCityWalls {
		price /= 2
	}
	stops := slices.Contains(c.orderRequirements(), b)
	return BuildingSale{Gold: max(1, price), StopsProduction: stops}
}

// RequiredBy includes replaced buildings, even if the cityscape hides them.
func (c *City) RequiredBy(b building.Building) building.Building {
	for _, dep := range c.BuildingInfo.Allows(b) {
		if c.Buildings.Contains(dep) {
			for next := dep.ReplacedBy(); next != building.BuildingNone && c.Buildings.Contains(next); next = dep.ReplacedBy() {
				dep = next
			}
			return dep
		}
	}
	// Test and editor cities may not have the building database loaded.
	if len(c.BuildingInfo) == 0 {
		if next := b.ReplacedBy(); next != building.BuildingNone && c.Buildings.Contains(next) {
			return next
		}
	}
	return building.BuildingNone
}

func (c *City) orderRequirements() []building.Building {
	if c.ProducingBuilding == building.BuildingNone {
		return c.ProducingUnit.RequiredBuildings
	}
	if c.BuildingInfo.GetBuildingIndex(c.ProducingBuilding) >= len(c.BuildingInfo) {
		return nil
	}
	return c.BuildingInfo.Dependencies(c.ProducingBuilding)
}

// Collateral damage triggers a check of the whole order. Replaced
// buildings remain in Buildings. Terrain requirements have no building.
func (c *City) checkDamagedOrder() {
	for _, b := range c.orderRequirements() {
		if b == building.BuildingNone || c.Buildings.Contains(b) {
			continue
		}
		next := building.BuildingHousing
		if ruler, ok := c.ReignProvider.(interface{ IsAI() bool }); ok && ruler.IsAI() {
			// A vacant order triggers an immediate choice, whereas
			// the governor only reviews Housing one month in six.
			next = building.BuildingNone
		} else if reports, ok := c.CityServices.(interface{ ReportLostProduction(*City) }); ok {
			reports.ReportLostProduction(c)
		}
		c.ProducingUnit, c.ProducingBuilding = units.UnitNone, next
		return
	}
}

// DamageBuildings resolves one pass in building index order, checking
// prerequisites at the time of each hit. A cancelled order keeps its work.
func (c *City) DamageBuildings(percent int, roll func(int) int) []building.Building {
	var destroyed []building.Building
	if percent > 0 {
		for _, b := range building.Buildings() {
			if !b.IsTownBuilding() || !c.Buildings.Contains(b) {
				continue
			}
			// A replaced building still provides its benefits, but only
			// the visible upgrade is exposed to damage this pass.
			if upgrade := b.ReplacedBy(); upgrade != building.BuildingNone && c.Buildings.Contains(upgrade) {
				continue
			}
			if roll(100) >= percent || c.RequiredBy(b) != building.BuildingNone {
				continue
			}
			destroyed = append(destroyed, b)
			c.RemoveBuilding(b)
		}
	}
	c.checkDamagedOrder()
	if len(destroyed) > 0 && c.Citizens() > 0 {
		c.ResetCitizens()
	}
	return destroyed
}

func (c *City) SellBuilding(b building.Building) int {
	sale := c.QuoteSale(b)
	if sale.Gold == 0 {
		return 0
	}
	if sale.StopsProduction {
		c.ProducingBuilding = building.BuildingHousing
		c.ProducingUnit = units.UnitNone
	}
	c.SoldBuilding = true
	c.RemoveBuilding(b)
	c.UpdateUnrest()
	return sale.Gold
}
