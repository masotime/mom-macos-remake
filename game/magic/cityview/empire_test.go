package cityview

import (
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/set"
	"testing"
)

func (productionValley) GetAllGlobalEnchantments() map[data.BannerType]*set.Set[data.Enchantment] {
	return nil
}

func TestGarrisonChangesAndFame(t *testing.T) {
	p := budgetPlayer()
	c := p.FindCity(4, 5, data.PlaneArcanus)
	c.Buildings.Clear()
	c.ResetCitizens()
	expect := func(rebels int) {
		t.Helper()
		if c.Rebels != rebels || c.Workers+c.Farmers+c.Rebels != c.Citizens() {
			t.Fatalf("got %d rebels, %d workers, %d farmers, expected %d rebels", c.Rebels, c.Workers, c.Farmers, rebels)
		}
	}
	expect(2)
	a := p.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 4, 5, c.Plane))
	expect(2)
	b := p.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 4, 5, c.Plane))
	expect(1)
	gross := a.GetUpkeepGold() + b.GetUpkeepGold()
	for i := 0; i <= gross+2; i++ {
		p.Fame = i
		if got := p.TotalUnitUpkeepGold(); got != max(0, gross-i) {
			t.Fatalf("upkeep %d, fame %d, paid %d", gross, i, got)
		}
	}
	p.UpdateUnitLocation(a, 4, 5, data.PlaneMyrror)
	expect(2)
	p.UpdateUnitLocation(a, 4, 5, c.Plane)
	expect(1)
	p.SplitStack(p.FindStackByUnit(a), []units.StackUnit{a})
	c.UpdateUnrest()
	expect(1)
	p.RemoveUnit(a)
	expect(2)
	if p.UnitCount() != 1 || p.FindStackByUnit(b) == nil {
		t.Fatal("removed wrong guard on split tile")
	}
}

type budgetWorld struct {
	spells []player.CityEnchantment
	short  bool
}

func (w budgetWorld) GetCityEnchantmentsByBanner(banner data.BannerType) []player.CityEnchantment {
	return w.spells
}
func (w budgetWorld) ManaShortActive() bool { return w.short }
func (w budgetWorld) PowerSources(p *player.Player, report func(string, string, float64)) int {
	if w.short {
		return 0
	}
	if report != nil {
		report("City", "Capital", 10)
		report("Nature Node", "Arcanus", 4.75)
		report("Warped Chaos Node", "Myrror", -5)
	}
	return 9
}

func budgetPlayer() *player.Player {
	p := player.MakePlayer(setup.WizardCustom{Banner: data.BannerBlue, Race: data.RaceHighMen}, true, 20, 20, nil, &player.NoGlobalEnchantments{})
	info := make(building.BuildingInfos, 36)
	for b, name := range map[building.Building]string{building.BuildingMarketplace: "Marketplace", building.BuildingGranary: "Granary", building.BuildingAnimistsGuild: "Animist's Guild"} {
		info[info.GetBuildingIndex(b)] = building.BuildingInfo{Name: name, UpkeepGold: 1}
	}
	for i, name := range []string{"Brook", "Hill"} {
		c := city.MakeCity(name, 4+6*i, 5, data.RaceHighMen, info, productionValley{}, productionValley{}, p)
		c.Population, c.Farmers, c.Workers = 10000, 7, 3
		c.Buildings.InsertMany(building.BuildingMarketplace, building.BuildingGranary, building.BuildingAnimistsGuild)
		p.AddCity(c)
	}
	return p
}

func assertAccount(t *testing.T, p *player.Player, w budgetWorld, r EmpireResource, want int) account {
	t.Helper()
	a := empireAccount(p, w, r)
	if a.net() != want {
		t.Fatalf("%v got %v, want %+d", r, a, want)
	}
	for _, itemize := range []bool{true, false} {
		var earned, spent float64
		for _, row := range a.rows(itemize) {
			if row.expense {
				spent -= row.change
			} else {
				earned += row.change
			}
		}
		if earned != a.income || spent != a.expenses {
			t.Fatalf("%v columns don't add up: %v %v in %v", r, earned, spent, a)
		}
	}
	return a
}

func TestEmpireFoodAndGold(t *testing.T) {
	p := budgetPlayer()
	var w budgetWorld
	check := func() {
		t.Helper()
		assertAccount(t, p, w, EmpireGold, p.GoldPerTurn())
		assertAccount(t, p, w, EmpireFood, p.FoodPerTurn())
	}
	check()
	for i := 0; i < 4; i++ {
		p.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 4, 5, data.PlaneArcanus))
	}
	p.FindCity(4, 5, data.PlaneArcanus).AddEnchantment(data.CityEnchantmentFamine, p.GetBanner())
	p.FindCity(10, 5, data.PlaneArcanus).AddEnchantment(data.CityEnchantmentProsperity, p.GetBanner())
	h := hero.MakeHeroSimple(hero.HeroType(0))
	h.Abilities[data.AbilityNoble] = data.MakeAbility(data.AbilityNoble)
	h.Status = hero.StatusEmployed
	p.Heroes[0] = h
	if p.GetNobleHeroes() != 1 || p.TotalUnitUpkeepFood() == 0 || p.TotalUnitUpkeepGold() == 0 {
		t.Fatal("fixture needs wages, food and a Noble")
	}
	for _, fame := range []int{0, 1, 100} {
		p.Fame = fame
		for n := 0; n <= 10; n++ {
			for _, c := range p.Cities {
				c.Farmers = n
				c.Workers = 10 - n
			}
			check()
		}
	}
	if a := empireAccount(p, w, EmpireGold); len(a.rows(true)) <= len(a.rows(false)) {
		t.Fatal("expected summary to combine repeated sources")
	}
	p.AddEnchantment(data.EnchantmentTimeStop)
	check()
}

func TestEmpireManaAndPower(t *testing.T) {
	p := budgetPlayer()
	p.AddEnchantment(data.EnchantmentPlanarSeal)
	u := units.MakeOverworldUnit(units.WarBear, 1, 7, data.PlaneMyrror)
	u.AddEnchantment(data.UnitEnchantmentIronSkin)
	p.AddUnit(u)
	w := budgetWorld{spells: []player.CityEnchantment{{
		City:        &city.City{Name: "Foreign town"},
		Enchantment: city.Enchantment{Enchantment: data.CityEnchantmentFamine, Owner: p.GetBanner()},
	}}}
	for _, short := range []bool{false, true} {
		w.short = short
		power := w.PowerSources(p, nil)
		assertAccount(t, p, w, EmpirePower, power)
		for _, focus := range []bool{false, true} {
			p.Wizard.Retorts = nil
			if focus {
				p.Wizard.Retorts = []data.Retort{data.RetortManaFocusing}
			}
			for i := 0; i <= 100; i++ {
				p.PowerDistribution.Mana = float64(i) / 100
				a := assertAccount(t, p, w, EmpireMana, p.ManaPerTurn(power, w))
				if a.expenses <= float64(p.TotalUnitUpkeepMana()) || p.TotalUnitUpkeepMana() <= u.GetUpkeepMana() {
					t.Fatal("missing enchantments")
				}
			}
		}
	}
	p.AddEnchantment(data.EnchantmentTimeStop)
	a := assertAccount(t, p, w, EmpireMana, -data.EnchantmentTimeStop.UpkeepMana())
	if len(a.entries) != 1 {
		t.Fatal("Time Stop should freeze all other upkeep")
	}
}
