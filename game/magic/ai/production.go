package ai

import (
	"cmp"
	"image"
	"slices"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Choose once, on the game thread. Reserve tests and payments see the
// treasury left by earlier towns. A completed project reopens the queue.
func (ai *Enemy2AI) ManageProduction(p *player.Player, world player.AIServices) {
	if world.GetAggressiveAI() {
		return
	}
	cities := p.GetCities()
	slices.SortStableFunc(cities, func(a, b *city.City) int { return cmp.Compare(a.Founded, b.Founded) })
	for _, c := range cities {
		if !c.Outpost {
			governTown(p, c, world, dice.IntN)
		}
	}
}

func rushProject(c *city.City, gold *int, roll func(int) int) bool {
	price := c.RushCost()
	if price <= 0 {
		return false
	}
	var factor int
	switch {
	case c.ProducingBuilding != building.BuildingNone:
		factor = 2 + roll(4)
	case c.ProducingUnit.IsSettlers():
		factor = 1 + roll(4)
	default:
		factor = 4 + roll(5)
	}
	return *gold > price*factor && c.BuyProduction(gold)
}

func objectiveBias(objective player.Objective, category int) int {
	switch objective {
	case player.Militarist:
		switch category {
		case 4:
			return 10
		case 7, 8:
			return 5
		}
	case player.Theurgist:
		if category == 2 || category == 3 {
			return 10
		}
	case player.Perfectionist:
		switch category {
		case 0, 1, 5, 6:
			return 5
		}
	case player.Expansionist:
		switch category {
		case 4:
			return 2
		case 7:
			return 5
		case 8:
			return 3
		case 9:
			return 10
		}
	}
	return 0
}

type productionChoice struct {
	unit      units.Unit
	structure building.Building
	weight    int
}

func pickProject(choices []productionChoice, roll func(int) int) productionChoice {
	weights := make([]int, len(choices))
	for i, item := range choices {
		weights[i] = item.weight
	}
	if choice := classicDraw(weights, roll); choice >= 0 {
		return choices[choice]
	}
	return productionChoice{unit: units.UnitNone, structure: building.BuildingHousing}
}

// Calculate_Product_Array sorts in DOS record order before applying the
// menu caps. If twelve troops fit, start over without the two basic lines.
// Weighting and suppression happen after the limits, even for neutrals.
// Call with temporary slices. The HD production UI keeps every legal option.
func productionMenu(roster []units.Unit, structures []building.Building) ([]units.Unit, []building.Building) {
	slices.SortFunc(roster, func(a, b units.Unit) int {
		return cmp.Or(cmp.Compare(a.LbxFile, b.LbxFile), cmp.Compare(a.Index, b.Index))
	})
	if len(roster) >= 12 {
		roster = slices.DeleteFunc(roster, func(u units.Unit) bool { return u.Name == "Spearmen" || u.Name == "Swordsmen" })
	}
	roster = roster[:min(len(roster), 12)]
	var info building.BuildingInfos
	slices.SortFunc(structures, func(a, b building.Building) int {
		return cmp.Compare(info.GetBuildingIndex(a), info.GetBuildingIndex(b))
	})
	return roster, structures[:min(len(structures), 12, 20-len(roster))]
}

type townNeeds struct {
	troops, settler, engineer, vizier bool
	humanHomeland                     bool
	turn, transports                  int
	objective                         player.Objective
}

func assessTown(p *player.Player, c *city.City, world player.AIServices, guards int, roll func(int) int) townNeeds {
	land := world.GetMap(c.Plane).Map.FindContinent(c.X, c.Y)
	needs := townNeeds{vizier: p.IsHuman(), turn: int(world.GetTurnNumber()), settler: c.Citizens() > 2, engineer: true, objective: p.Objective}
	// One civilian of each kind in production across the empire, or
	// already working on this landmass, removes demand for another.
	for _, other := range p.Cities {
		if other == c {
			continue
		}
		if other.ProducingUnit.IsSettlers() {
			needs.settler = false
		}
		if other.ProducingUnit.HasAbility(data.AbilityConstruction) {
			needs.engineer = false
		}
	}
	for u := range p.Units() {
		local := u.GetPlane() == c.Plane && land.Contains(image.Pt(u.GetX(), u.GetY()))
		// The human routine counts ships only on this landmass, even
		// though most boats are already at sea. Rivals count their fleet.
		if u.IsTransport() && (!needs.vizier || local) {
			needs.transports++
		}
		if !local {
			continue
		}
		if u.HasAbility(data.AbilityCreateOutpost) {
			needs.settler = false
		}
		if u.HasAbility(data.AbilityConstruction) {
			needs.engineer = false
		}
	}
	die := 15
	if !needs.vizier && needs.turn <= 200 {
		for _, enemy := range world.GetEnemies(p) {
			if !enemy.IsHuman() {
				continue
			}
			if capital := enemy.FindFortressCity(); capital != nil && capital.Plane == c.Plane && land.Contains(image.Pt(capital.X, capital.Y)) {
				needs.humanHomeland = true
				die = 30
			}
		}
	}
	needs.troops = roll(die) >= guards && (!needs.vizier || needs.turn >= 20 || guards < 2)
	return needs
}

func (needs townNeeds) unitWeight(u units.Unit) int {
	w := u.ProductionCost / 10
	w *= w
	switch {
	case u.IsSettlers() || u.HasAbility(data.AbilityConstruction):
		if u.IsSettlers() && !needs.settler || !u.IsSettlers() && !needs.engineer {
			return 0
		}
		if needs.turn < 50 {
			w = w * 3 / 2
		}
		return w * (10 + objectiveBias(needs.objective, 9)) / 10
	case u.HasAbility(data.AbilityTransport):
		period, limit := 40, 8
		if needs.vizier {
			period, limit = 30, 10
		}
		if needs.transports > limit {
			return 0
		}
		return w * max(0, needs.turn/period-needs.transports)
	case needs.troops:
		return w * (10 + objectiveBias(needs.objective, 8)) / 10
	}
	return 0
}

func governTown(p *player.Player, c *city.City, world player.AIServices, roll func(int) int) {
	previous := c.ProducingBuilding
	switch {
	case previous == building.BuildingHousing || previous == building.BuildingTradeGoods:
		if roll(6) != 0 {
			return
		}
	case previous != building.BuildingNone || !c.ProducingUnit.IsNone():
		rushProject(c, &p.Gold, roll)
		return
	}
	chooseProject(p, c, world, roll)
}

// The Grand Vizier takes over after a completion. The second, monthly
// pass only reconsiders idle projects, including the two perpetual ones.
func VizierOrder(p *player.Player, c *city.City, world player.AIServices, completed bool, roll func(int) int) {
	if !p.IsHuman() || c.Outpost || c.Citizens() == 0 {
		return
	}
	if !completed {
		switch c.ProducingBuilding {
		case building.BuildingHousing, building.BuildingTradeGoods:
			if roll(4) != 0 {
				return
			}
		case building.BuildingNone:
			if !c.ProducingUnit.IsNone() {
				return
			}
		default:
			return
		}
	}
	chooseProject(p, c, world, roll)
}

func chooseProject(p *player.Player, c *city.City, world player.AIServices, roll func(int) int) {
	guards := len(c.GetGarrison())
	needs := assessTown(p, c, world, guards, roll)
	options := c.ComputePossibleBuildings(false)
	// Through turn 200 the human home continent gets both the d30
	// troop roll and a free choice before any automatic construction.
	if !needs.humanHomeland {
		for i, b := range []building.Building{building.BuildingBarracks, building.BuildingBuildersHall, building.BuildingShrine, building.BuildingSmithy, building.BuildingGranary} {
			if guards > i && options.Contains(b) {
				c.ProducingBuilding = b
				c.ProducingUnit = units.UnitNone
				return
			}
		}
	}
	// The 1.31 loop checks this town's project once per owned town.
	chance := 40 + 10*(len(p.Cities)/8)
	if c.ProducingBuilding == building.BuildingTradeGoods {
		chance -= 10 * len(p.Cities)
	}
	if !needs.vizier && roll(100) < chance {
		c.ProducingBuilding = building.BuildingTradeGoods
		c.ProducingUnit = units.UnitNone
		return
	}
	var choices []productionChoice
	roster, structures := productionMenu(c.ComputePossibleUnits(), options.Values())
	for _, u := range roster {
		if w := needs.unitWeight(u); w > 0 {
			choices = append(choices, productionChoice{unit: u, structure: building.BuildingNone, weight: w})
		}
	}
	if !needs.troops {
		for _, b := range structures {
			cat := c.BuildingInfo.BuildingInfo(b).Category
			w := baseProjectWeight(cat) + objectiveBias(needs.objective, cat)
			if b == building.BuildingHousing && c.Citizens() < 5 {
				w *= 2
			}
			choices = append(choices, productionChoice{unit: units.UnitNone, structure: b, weight: w})
		}
	}
	choice := pickProject(choices, roll)
	c.ProducingUnit, c.ProducingBuilding = choice.unit, choice.structure
}
