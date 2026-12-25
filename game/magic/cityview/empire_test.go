package cityview

import (
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/set"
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

func TestFameAndJustCauseAreIndependent(t *testing.T) {
	p := budgetPlayer()
	c := p.FindCity(4, 5, data.PlaneArcanus)
	c.Buildings.Clear()
	before := c.ComputeUnrest()
	p.Fame = 30
	if before < 1 || c.ComputeUnrest() != before || p.GetFame() != 30 {
		t.Fatal("ordinary fame changed unrest")
	}
	p.GlobalEnchantments.Insert(data.EnchantmentJustCause)
	if c.ComputeUnrest() != before-1 || p.GetFame() != 40 {
		t.Fatal("Just Cause must grant both effects")
	}
}

func TestAllocationAccounts(t *testing.T) {
	p := budgetPlayer()
	p.Wizard.Books = []data.WizardBook{{Magic: data.NatureMagic, Count: 9}}
	p.Wizard.Retorts = []data.Retort{data.RetortArchmage, data.RetortSageMaster, data.RetortNatureMastery, data.RetortConjurer}
	p.PowerDistribution = player.PowerDistribution{Mana: .20, Research: .45, Skill: .35}
	c := p.GetCities()[0]
	c.Buildings.Insert(building.BuildingLibrary)
	c.BuildingInfo[c.BuildingInfo.GetBuildingIndex(building.BuildingLibrary)] = building.BuildingInfo{Name: "Library", Research: 2}
	p.ResearchingSpell = spellbook.Spell{Name: "Sprites", Magic: data.NatureMagic, Section: spellbook.SectionSummoning}
	w := budgetWorld{}
	power := w.PowerSources(p, nil)
	base := p.SpellResearchPerTurn(power)
	a := empireAccount(p, w, EmpireResearch)
	if a.net() != p.ComputeEffectiveResearchPerTurn(base, p.ResearchingSpell) || a.net() != 11 {
		t.Fatalf("expected 6 base and 85%% bonus, got %+v", a)
	}
	seen := map[string]bool{}
	for _, row := range slices.Concat(a.entries, a.adjustments) {
		seen[row.source] = true
	}
	if len(a.adjustments) != 5 || a.adjustments[4].source != "Rounding" {
		t.Fatalf("Apply the four bonuses to the same base before rounding: %v", a.adjustments)
	}
	for _, name := range []string{"Library", "Power allocation", "Spellbooks", "Nature Mastery", "Conjurer", "Sage Master", "Rounding"} {
		if !seen[name] {
			t.Error("missing", name)
		}
	}
	assertAccount(t, p, w, EmpireSkill, p.CastingSkillPerTurn(power))
	p.ResearchingSpell = spellbook.Spell{}
	assertAccount(t, p, w, EmpireResearch, int(base))
	p.Banished = true
	assertAccount(t, p, w, EmpireResearch, 0)
	assertAccount(t, p, w, EmpireSkill, 0)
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
		for _, row := range slices.Concat(a.rows(itemize, ledgerCapacity), a.adjustments) {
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
	if a := empireAccount(p, w, EmpireGold); len(a.rows(true, ledgerCapacity)) <= len(a.rows(false, ledgerCapacity)) {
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

func TestCombinedManaUpkeep(t *testing.T) {
	p := budgetPlayer()
	p.Wizard.Retorts = []data.Retort{data.RetortConjurer, data.RetortChanneler, data.RetortManaFocusing}
	p.PowerDistribution = player.PowerDistribution{Mana: 1}
	p.AddEnchantment(data.EnchantmentPlanarSeal)
	var w budgetWorld
	w.spells = []player.CityEnchantment{{City: p.FindCity(4, 5, data.PlaneArcanus), Enchantment: city.Enchantment{Enchantment: data.CityEnchantmentFamine, Owner: p.GetBanner()}}}
	spells := data.EnchantmentPlanarSeal.UpkeepMana() + data.CityEnchantmentFamine.UpkeepMana()
	creatures := 0
	for i := 1; i <= 14; i++ {
		kind := units.WarBear
		kind.UpkeepMana = i
		unit := units.MakeOverworldUnit(kind, i, 8, data.PlaneArcanus)
		cost := i
		if i%2 == 0 {
			unit.SetUndead()
			cost = cost * 3 / 2
		}
		unit.AddEnchantment(data.UnitEnchantmentIronSkin)
		p.AddUnit(unit)
		creatures += cost
		spells += data.UnitEnchantmentIronSkin.UpkeepMana()
		savings := (creatures + 3) / 4
		total := creatures - savings + spells
		expected := 11 - total/2 // 9 + 2 from Mana Focusing
		if got := p.ManaPerTurn(9, w); got != expected {
			t.Fatalf("total %d, got %d want %d", total, got, expected)
		}
		a := assertAccount(t, p, w, EmpireMana, expected)
		if base, cost := a.subtotals(); base != 9 || cost != float64(creatures+spells) {
			t.Fatalf("Expected allocated mana and undiscounted upkeep, got %v / %v", base, cost)
		}
		if len(a.adjustments) != 3 || a.adjustments[0].source != "Mana Focusing" ||
			a.adjustments[0].expense || a.adjustments[0].change != 2 ||
			a.adjustments[1].source != "Conjurer discount" || !a.adjustments[1].expense ||
			a.adjustments[1].change != float64(savings) ||
			a.adjustments[2].source != "Channeler discount" || !a.adjustments[2].expense ||
			a.adjustments[2].change != float64(total-total/2) {
			t.Fatalf("Incorrect global adjustments for %d MP: %+v", total, a.adjustments)
		}
	}
}

func TestFortressCasters(t *testing.T) {
	p := budgetPlayer()
	c := p.FindCity(4, 5, data.PlaneArcanus)
	c.Buildings.Insert(building.BuildingFortress)
	for _, kind := range []hero.HeroType{hero.HeroBrax, hero.HeroTorin} {
		h := hero.MakeHeroSimple(kind)
		h.Abilities[data.AbilityCaster] = data.MakeAbilityValue(data.AbilityCaster, 5)
		h.SetX(c.X)
		h.SetY(c.Y)
		p.AddUnit(h)
	}
	stack := p.FindStack(c.X, c.Y, c.Plane)
	p.SplitStack(stack, stack.Units()[:1])
	u := units.WarBear
	u.Abilities = []data.Ability{data.MakeAbilityValue(data.AbilityCaster, 10)}
	p.AddUnit(units.MakeOverworldUnit(u, c.X, c.Y, c.Plane))
	if got := p.ComputeOverworldCastingSkill() - p.ComputeCastingSkill(); got != 4 {
		t.Fatalf("two heroes with skill 5 should give 2 each, got %d", got)
	}
	p.CastingSkillPower = 21
	p.Wizard.Retorts = []data.Retort{data.RetortArchmage}
	p.PowerDistribution = player.PowerDistribution{Mana: 1}
	a := assertAccount(t, p, budgetWorld{}, EmpireSkill, 0)
	b := a.casting
	if b == nil || b.wizard != 15 || !b.archmage || len(b.heroes) != 2 || b.fortress != 4 || b.wizard+b.fortress != p.ComputeOverworldCastingSkill() {
		t.Fatalf("training, wizard level and hero skill should be independent: %+v", b)
	}
	for _, h := range b.heroes {
		if h.name == "" || h.skill != 5 || h.help != 2 {
			t.Fatalf("unexpected fortress contribution %+v", h)
		}
	}
	p.Mana, p.RemainingCastingSkill = 100, 7
	p.OrderSpell(spellbook.Spell{Name: "Estimate", OverrideCost: 25})
	if f := p.ForecastCasting(9, 0); f.ThisTurn != 11 || f.NextTurn != 14 {
		t.Fatalf("missing fortress skill or top-up: %+v", f)
	}
	p.UpdateUnitLocation(stack.Units()[0], c.X, c.Y, data.PlaneMyrror)
	if f := p.ForecastCasting(9, 0); f.ThisTurn != 9 || f.NextTurn != 0 {
		t.Fatalf("stale fortress forecast: %+v", f)
	}
	a = assertAccount(t, p, budgetWorld{}, EmpireSkill, 0)
	if len(a.casting.heroes) != 1 || a.casting.fortress != 2 {
		t.Fatal("hero on the opposite plane still contributes")
	}
}

func TestSignedFamePayroll(t *testing.T) {
	p := budgetPlayer()
	p.Fame = -2
	if p.TotalUnitUpkeepGold() != 2 || p.GetFame() != -2 {
		t.Fatal("empty payroll with negative Fame", p.TotalUnitUpkeepGold(), p.GetFame())
	}
	p.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 4, 5, data.PlaneArcanus))
	pay := p.ArmyWages()
	a := assertAccount(t, p, budgetWorld{}, EmpireGold, p.GoldIncome()-pay-2)
	if len(a.adjustments) != 1 || a.adjustments[0].source != "Fame penalty" || a.adjustments[0].change != -2 {
		t.Fatal(a.adjustments)
	}
	p.GlobalEnchantments.Insert(data.EnchantmentJustCause)
	if p.GetFame() != 8 || p.TotalUnitUpkeepGold() != 0 {
		t.Fatal("Just Cause should offset the base loss", p.GetFame())
	}
	assertAccount(t, p, budgetWorld{}, EmpireGold, p.GoldIncome())
}
