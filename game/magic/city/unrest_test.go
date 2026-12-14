package city

import (
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
	"github.com/kazzmir/master-of-magic/lib/set"
	"testing"
)

type policing struct {
	NoReign
	guards                  []units.StackUnit
	divine, infernal, death bool
}

func (p *policing) GetUnits(int, int, data.Plane) []units.StackUnit { return p.guards }
func (p *policing) HasDivinePower() bool                            { return p.divine }
func (p *policing) HasInfernalPower() bool                          { return p.infernal }
func (p *policing) HasDeathBooks() bool                             { return p.death }

type unrestWorld struct {
	NoCities
	spells map[data.BannerType]*set.Set[data.Enchantment]
}

func (w *unrestWorld) GetAllGlobalEnchantments() map[data.BannerType]*set.Set[data.Enchantment] {
	return w.spells
}

func TestGarrisonPairs(t *testing.T) {
	owner := &policing{}
	city := MakeCity("Test", 10, 10, data.RaceHighMen, nil, &Catchment{Map: makeSimpleMap()}, &NoCities{}, owner)
	for i, rate := range []int{0, 10, 20, 30, 45, 60, 75} {
		owner.TaxRate = fraction.Make(i, 2)
		for n := 1; n <= 25; n++ {
			city.Population = n * 1000
			owner.guards = nil
			for count := 0; count <= 9; count++ {
				want := max(0, n*rate/100-count/2)
				if got := city.ComputeUnrest(); got != want {
					t.Fatalf("%d%% tax unrest, %d townsfolk, %d guards got %d want %d", rate, n, count, got, want)
				}
				owner.guards = append(owner.guards, units.MakeOverworldUnit(units.HighMenSpearmen, 10, 10, city.Plane))
			}
		}
	}
	owner.TaxRate = fraction.FromInt(1)
	city.Population = 10000
	dead := units.MakeOverworldUnit(units.HighMenSwordsmen, 10, 10, city.Plane)
	dead.SetUndead()
	changed := units.MakeOverworldUnit(units.HighMenSpearmen, 10, 10, city.Plane)
	changed.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin)
	owner.guards = []units.StackUnit{dead, changed, units.MakeOverworldUnit(units.MagicSpirit, 10, 10, city.Plane), units.MakeOverworldUnit(units.HeroBrax, 10, 10, city.Plane)}
	if got := city.ComputeUnrest(); got != 1 {
		t.Fatalf("three eligible guards, got %d", got)
	}
	owner.guards = append(owner.guards, units.MakeOverworldUnit(units.HighMenSpearmen, 10, 10, city.Plane))
	if got := city.ComputeUnrest(); got != 0 {
		t.Fatalf("four eligible guards, got %d", got)
	}
}

func TestUnrestOrder(t *testing.T) {
	owner := &policing{divine: true}
	owner.TaxRate = fraction.FromInt(1)
	owner.guards = []units.StackUnit{units.MakeOverworldUnit(units.HighMenSpearmen, 10, 10, data.PlaneArcanus)}
	world := &unrestWorld{spells: make(map[data.BannerType]*set.Set[data.Enchantment])}
	c := MakeCity("Test", 10, 10, data.RaceGnoll, nil, &Catchment{Map: makeSimpleMap()}, world, owner)
	c.Population = 20000
	check := func(want int) {
		t.Helper()
		if got := c.ComputeUnrest(); got != want {
			t.Fatalf("got %d, want %d", got, want)
		}
	}
	check(6) // 20% + 10% from High Men
	c.Buildings.Insert(building.BuildingShrine)
	check(5)
	c.Buildings.Insert(building.BuildingTemple)
	check(3)
	owner.divine, owner.infernal = true, true
	check(3)
	owner.divine = false
	c.AddEnchantment(data.CityEnchantmentEvilPresence, data.BannerRed)
	check(6)
	owner.death = true
	check(3)
	c.Buildings.InsertMany(building.BuildingOracle, building.BuildingAnimistsGuild)
	check(0)
	world.spells[data.BannerBlue] = set.NewSet(data.EnchantmentArmageddon)
	check(0)
	world.spells[data.BannerRed] = set.NewSet(data.EnchantmentGreatWasting)
	check(7)
	world.spells[data.BannerGreen] = set.NewSet(data.EnchantmentArmageddon)
	check(8)
	owner.GetGlobalEnchantments().Insert(data.EnchantmentJustCause)
	c.AddEnchantment(data.CityEnchantmentGaiasBlessing, data.BannerBlue)
	check(5)
	for _, curse := range []data.CityEnchantment{data.CityEnchantmentFamine, data.CityEnchantmentPestilence, data.CityEnchantmentCursedLands, data.CityEnchantmentDarkRituals} {
		c.AddEnchantment(curse, data.BannerRed)
	}
	check(14)
	c.Population = 2000
	check(2)
	c.AddEnchantment(data.CityEnchantmentStreamOfLife, data.BannerBlue)
	check(0)
}
