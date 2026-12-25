package city

// Receipts holds the yields calculated before rival orders. Key by town,
// since conquest can change who receives the income. A nil ledger or a
// newly founded town uses live values, as do the individual city views.
type Receipts map[*City]yields

type yields struct {
	food, gold, power, research int
	work                        float32
}

func (r Receipts) Record(c *City) {
	r[c] = yields{
		food: c.FoodProductionRate(), gold: c.GoldSurplus(),
		power: c.ComputePower(), research: c.ResearchProduction(),
		work: c.WorkProductionRate(),
	}
}

func (r Receipts) Gold(c *City) int {
	if y, ok := r[c]; ok {
		return y.gold
	}
	return c.GoldSurplus()
}

func (r Receipts) SurplusFood(c *City) int {
	if y, ok := r[c]; ok {
		return y.food - c.RequiredFood()
	}
	return c.SurplusFood()
}

func (r Receipts) Power(c *City) int {
	if y, ok := r[c]; ok {
		return y.power
	}
	return c.ComputePower()
}

func (r Receipts) Research(c *City) int {
	if y, ok := r[c]; ok {
		return y.research
	}
	return c.ResearchProduction()
}

func (r Receipts) work(c *City) float32 {
	if y, ok := r[c]; ok {
		return y.work
	}
	return c.WorkProductionRate()
}
