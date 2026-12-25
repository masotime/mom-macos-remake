package city

import (
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"testing"
)

type powerWorld struct {
	NoCities
	good, bad, short bool
}

func (w *powerWorld) GoodMoonActive() bool  { return w.good }
func (w *powerWorld) BadMoonActive() bool   { return w.bad }
func (w *powerWorld) ManaShortActive() bool { return w.short }

func TestPowerOrder(t *testing.T) {
	w := &powerWorld{}
	owner := &policing{infernal: true, death: true}
	c := MakeCity("Hill", 10, 10, data.RaceHighMen, nil, &Catchment{Map: makeSimpleMap()}, w, owner)
	c.Population = 3000
	c.Buildings.Insert(building.BuildingShrine)
	check := func(want int) {
		t.Helper()
		var displayed float64
		total := c.PowerSources(func(_ string, _ building.Building, value float64) {
			displayed += value
		})
		if got := c.ComputePower(); got != want || total != want || displayed != float64(want) {
			t.Fatalf("income %d, report %d, sum %v, want %d", got, total, displayed, want)
		}
	}
	check(1)
	w.bad = true
	check(2) // pre-moon 1.5 rounds down
	c.AddEnchantment(data.CityEnchantmentDarkRituals, data.BannerBlue)
	check(6)
	w.bad = false
	check(3) // both halves of the shrine count before rounding
	c.AddEnchantment(data.CityEnchantmentEvilPresence, data.BannerGreen)
	check(3) // the original scroll shows an extra deduction, the turn does not
	w.good = true
	check(2) // subtract floor(3/2)
	c.Buildings.Insert(building.BuildingTemple)
	check(5)
	c.Buildings.Insert(building.BuildingAlchemistsGuild)
	check(8)
	c.Buildings.Insert(building.BuildingWizardsGuild)
	check(5)
	c.Buildings.Insert(building.BuildingAnimistsGuild)
	check(5)
	c.Race = data.RaceHighElf
	check(6)
	c.Race = data.RaceDarkElf
	check(8)
	c.Plane = data.PlaneMyrror
	c.Buildings.Insert(building.BuildingFortress)
	owner.NumberOfBooks = 9
	check(22)
	w.short = true
	check(0)
	c.Buildings.Insert(building.BuildingMinersGuild)
	if c.mineralYield(1, false) != 1 || c.mineralYield(3, true) != 2 {
		t.Fatal("round mining per square")
	}
	c.Race = data.RaceDwarf
	if c.mineralYield(1, false) != 3 || c.mineralYield(3, true) != 4 {
		t.Fatal("Dwarves double before guild and sharing")
	}
}
