package city

import (
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// WorkRemaining uses the discounted cost of the current order. Housing
// and Trade Goods are continuous, with no amount that can be bought.
func (c *City) WorkRemaining() int {
	if c.Outpost {
		return 0
	}
	var cost int
	switch c.ProducingBuilding {
	case building.BuildingHousing, building.BuildingTradeGoods:
		return 0
	case building.BuildingNone:
		if c.ProducingUnit.IsNone() {
			return 0
		}
		cost = c.UnitProductionCost(&c.ProducingUnit)
	default:
		cost = c.BuildingInfo.ProductionCost(c.ProducingBuilding)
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
	stops := c.orderRequires(b)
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

func (c *City) orderRequires(b building.Building) bool {
	if c.ProducingBuilding == building.BuildingNone {
		return slices.Contains(c.ProducingUnit.RequiredBuildings, b)
	}
	return slices.Contains(c.BuildingInfo.Dependencies(c.ProducingBuilding), b)
}

// DamageBuildings resolves one pass in building index order, checking
// prerequisites at the time of each hit. A cancelled order keeps its work.
func (c *City) DamageBuildings(percent int, roll func(int) int) []building.Building {
	var destroyed []building.Building
	if percent <= 0 {
		return nil
	}
	for _, b := range building.Buildings() {
		if !b.IsTownBuilding() || !c.Buildings.Contains(b) || roll(100) >= percent || c.RequiredBy(b) != building.BuildingNone {
			continue
		}
		destroyed = append(destroyed, b)
		c.RemoveBuilding(b)
		if c.orderRequires(b) {
			c.ProducingBuilding, c.ProducingUnit = building.BuildingHousing, units.UnitNone
		}
	}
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
