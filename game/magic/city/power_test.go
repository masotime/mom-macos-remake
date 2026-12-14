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
		if got := c.ComputePower(); got != want {
			t.Fatalf("got %d want %d", got, want)
		}
	}
	check(1)
	w.bad = true
	check(2) // pre-moon 1.5 rounds down
	c.AddEnchantment(data.CityEnchantmentDarkRituals, data.BannerBlue)
	check(6)
	w.good, w.bad = true, false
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
