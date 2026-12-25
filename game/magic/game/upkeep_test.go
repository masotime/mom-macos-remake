package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func supplyFixture() (*Game, *player.Player, *player.Player) {
	g, p, rival, _ := conquestFixture()
	land, _ := navigationWorld()
	other, _ := navigationWorld()
	g.Model.ArcanusMap, g.Model.MyrrorMap = land.Model.ArcanusMap, other.Model.ArcanusMap
	g.Model.ArcanusMap.CityProvider = g.Model
	g.Model.MyrrorMap.CityProvider = g.Model
	g.Model.Settings.Difficulty = data.DifficultyAverage
	p.GlobalEnchantmentsProvider, rival.GlobalEnchantmentsProvider = g.Model, g.Model
	p.TaxRate = fraction.Zero()
	p.Mana, p.Gold, p.Fame = 0, 0, 0
	return g, p, rival
}

func suppliedTown(g *Game, p *player.Player, x, people, farmers int) *city.City {
	c := city.MakeCity("Supply", x, 6, data.RaceHighMen, make(building.BuildingInfos, 40), g.Model.ArcanusMap, &NoServices{}, p)
	c.Population, c.Farmers, c.Workers = people*1000, farmers, people-farmers
	c.ProducingBuilding = building.BuildingNone
	return p.AddCity(c)
}

func recruit(p *player.Player, u units.Unit, x int) units.StackUnit {
	return p.AddUnit(units.MakeOverworldUnitFromUnit(u, x, 1, data.PlaneArcanus, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
}

// Most fixtures exercise both ledger phases without a random event.
func (g *Game) settleUpkeep(p *player.Player, power int, roll func(int) int) []string {
	collectIncome(p, power)
	return g.payUpkeep(p, roll)
}

func TestFoodSalesAndShortage(t *testing.T) {
	g, p, _ := supplyFixture()
	a := suppliedTown(g, p, 3, 3, 2)
	b := suppliedTown(g, p, 10, 3, 2)
	c := suppliedTown(g, p, 17, 3, 0)
	if a.SurplusFood() != 1 || b.SurplusFood() != 1 || c.SurplusFood() != -3 || p.FoodPerTurn() != 2 || p.GoldPerTurn() != 1 {
		t.Fatal(a.SurplusFood(), b.SurplusFood(), c.SurplusFood(), p.FoodPerTurn(), p.GoldPerTurn())
	}
	g.settleUpkeep(p, 0, nil)
	if p.Gold != 1 {
		t.Fatal(p.Gold)
	}
	first := recruit(p, units.HighMenSwordsmen, 1)
	second := recruit(p, units.HighMenSwordsmen, 2)
	last := recruit(p, units.HighMenSwordsmen, 1)
	// Stack order differs from recruitment order.
	if slices.Equal(slices.Collect(p.Units()), []units.StackUnit{first, second, last}) {
		t.Fatal("need independent stack order")
	}
	save := player.SerializePlayer(p)
	resumed, _, _ := player.ReconstructPlayer(&save, g.Model, g.Model.allSpells, nil, &NoServices{})
	roster := recruitmentList(resumed)
	if len(roster) != 3 || roster[2].GetX() != 1 || roster[2].RecruitmentOrder() != last.RecruitmentOrder() {
		t.Fatalf("restore %+v", roster)
	}
	if recruit(resumed, units.HighMenSpearmen, 2).RecruitmentOrder() <= last.RecruitmentOrder() {
		t.Fatal("reused ordinal")
	}
	gold, food, mana := g.CheckDisband(p)
	if !food || !gold || mana {
		t.Fatal(gold, food, mana)
	}
	if msg := g.upkeepWarning(p); !strings.Contains(msg, "1 food") || !strings.Contains(msg, "2 gold") {
		t.Fatal(msg)
	}
	msgs := g.settleUpkeep(p, 0, nil)
	if len(msgs) != 2 || !strings.Contains(msgs[0], "food") || !strings.Contains(msgs[1], "gold") || p.FindStackByUnit(first) == nil || p.FindStackByUnit(last) != nil || p.FindStackByUnit(second) != nil || p.Gold != 0 {
		t.Fatal(msgs, p.Gold)
	}
}

func TestUpkeepLocations(t *testing.T) {
	g, p, _ := supplyFixture()
	c := suppliedTown(g, p, 3, 3, 1)
	recruit(p, units.HighMenSpearmen, 1)
	p.AddUnit(units.MakeOverworldUnitFromUnit(units.HighMenSpearmen, c.X, c.Y, c.Plane, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
	// Simulate the loss of the empire's food supply after allocating jobs.
	c.Farmers, c.Workers = 1, 2
	want := []string{
		"High Men Spearmen in Supply disbanded for lack of food.",
		"High Men Spearmen on Arcanus (1, 1) disbanded for lack of food.",
	}
	if msg := g.upkeepWarning(p); !strings.Contains(msg, "2 food") || strings.Contains(msg, "gold") || strings.Contains(msg, "mana") {
		t.Fatal(msg)
	}
	if summary := upkeepReport([]string{want[0], want[1], want[0]}); summary != "2 × "+want[0]+"\n"+want[1] {
		t.Fatal(summary)
	}
	if got := g.settleUpkeep(p, 0, nil); !slices.Equal(got, want) {
		t.Fatal(got)
	}
	if msg := g.upkeepWarning(p); msg != "" {
		t.Fatal(msg)
	}
	spirit := units.MakeOverworldUnit(units.MagicSpirit, c.X, c.Y, data.PlaneMyrror)
	if got := upkeepUnit(p, spirit); !strings.Contains(got, "Myrror (3, 6)") {
		t.Fatal(got)
	}
}

func TestConjurerSettlement(t *testing.T) {
	g, p, rival := supplyFixture()
	for _, owner := range []*player.Player{p, rival} {
		for i := range 5 {
			recruit(owner, units.MagicSpirit, i+1)
		}
		if manaBill(owner, g.Model) != 5 {
			t.Fatal("expected five ordinary one-mana payments")
		}
		owner.Wizard.Retorts = []data.Retort{data.RetortConjurer}
		owner.Mana = 4
		if lost := g.settleUpkeep(owner, 0, nil); len(lost) > 0 || owner.Mana != 1 {
			t.Fatalf("expected to pay 3 mana for five spirits, left %d, lost %v", owner.Mana, lost)
		}
	}
	// With two mana the first loss still leaves four spirits costing
	// three. Stop at three survivors. At zero mana, one can survive.
	for _, tc := range []struct{ mana, survivors int }{{2, 3}, {0, 1}} {
		p.Mana = tc.mana
		g.settleUpkeep(p, 0, func(int) int { return 3 })
		if p.UnitCount() != tc.survivors || p.Mana != 0 {
			t.Fatalf("%d mana left %d spirits and %d mana", tc.mana, p.UnitCount(), p.Mana)
		}
	}
	p.AddUnit(hero.MakeHeroSimple(hero.HeroTorin))
	if got := p.TotalUnitUpkeepMana(); got != 9 {
		t.Fatalf("Torin and one spirit should cost floor(13 × 3/4), got %d", got)
	}
}

func TestUnpaidHeroDismissal(t *testing.T) {
	g, p, _ := supplyFixture()
	h := hero.MakeHeroSimple(hero.HeroBrax)
	if !p.AddHero(h, 3, 1, data.PlaneArcanus) {
		t.Fatal("could not hire hero")
	}
	h.Equipment[0] = &artifact.Artifact{Type: artifact.ArtifactTypeSword}
	h.AddExperience(69)
	if warn := g.upkeepWarning(p); !strings.Contains(warn, "gold") || !strings.Contains(warn, "equipment") {
		t.Errorf("no warning for unpaid hero: %s", warn)
	}
	// The newest unit is now a transport. Food cannot evict either one.
	recruit(p, units.Trireme, 1)
	p.Gold = p.TotalUnitUpkeepGold()
	if lost := g.payUpkeep(p, nil); len(lost) != 0 || h.Status != hero.StatusEmployed || p.Gold != 0 {
		t.Fatal("food shortage removed a hero or transport", lost)
	}
	lost := g.payUpkeep(p, nil)
	if len(lost) != 1 || !strings.Contains(lost[0], "gold") || p.UnitCount() != 1 || p.FreeHeroSlots() != 6 {
		t.Fatal("wrong wage losses", lost)
	}
	if h.Status != hero.StatusAvailable || h.Equipment[0] != nil || h.GetExperience() != 60 {
		t.Fatal("unpaid hero should return to the hiring pool without gear at base rank")
	}
}

func TestWagesUseFameAtAssessment(t *testing.T) {
	g, p, _ := supplyFixture()
	suppliedTown(g, p, 3, 4, 4)
	for i := range 2 {
		recruit(p, units.HighMenSwordsmen, i+1)
	}
	h := hero.MakeHeroSimple(hero.HeroBrax)
	if !h.AddAbility(data.AbilityLegendary) || !p.AddHero(h, 3, 1, data.PlaneArcanus) || p.TotalUnitUpkeepGold() != 1 {
		t.Fatal("expected four wages less three Fame")
	}
	lost := g.payUpkeep(p, nil)
	if len(lost) != 1 || h.Status != hero.StatusAvailable || p.UnitCount() != 2 || p.Gold != 0 || p.TotalUnitUpkeepGold() != 2 {
		t.Fatalf("losing Fame should affect the next bill, got %v, gold %d", lost, p.Gold)
	}
}

func TestProtectedUpkeepAndAI(t *testing.T) {
	g, p, rival := supplyFixture()
	recruit(p, units.Trireme, 1)
	h := hero.MakeHeroSimple(hero.HeroBrax)
	if !h.AddAbility(data.AbilityNoble) || !p.AddHero(h, 2, 1, data.PlaneArcanus) {
		t.Fatal("expected a Noble hero")
	}
	recruit(rival, units.HighMenSwordsmen, 1)
	rival.Mana, rival.Gold, rival.Fame = 0, 0, 0
	recruit(rival, units.MagicSpirit, 2)
	for _, w := range []*player.Player{p, rival} {
		// Check the shortfall after collection, without the Noble's 10 gold of income.
		if lost := g.payUpkeep(w, nil); len(lost) != 0 || w.UnitCount() != 2 || w.Gold != 0 || w.Mana != 0 {
			t.Fatal(w.GetBanner(), lost, w.UnitCount())
		}
	}
	if rival.TotalUnitUpkeepGold() != 1 || rival.TotalUnitUpkeepFood() != 1 || manaBill(rival, g.Model) != 1 {
		t.Fatal("display-only discount applied to real debit")
	}
	g.Model.Settings.Difficulty = data.DifficultyHard
	if rival.TotalUnitUpkeepGold() != 0 {
		t.Fatal("discount before total")
	}
}

func TestUpkeepPriorities(t *testing.T) {
	for first := range 4 {
		g, p, r := supplyFixture()
		a := suppliedTown(g, p, 3, 4, 3)
		b := suppliedTown(g, r, 10, 4, 3)
		a.AddEnchantment(data.CityEnchantmentProsperity, p.GetBanner())
		a.AddEnchantment(data.CityEnchantmentFamine, r.GetBanner())
		b.AddEnchantment(data.CityEnchantmentFamine, p.GetBanner())
		p.GlobalEnchantments.Insert(data.EnchantmentAwareness)
		p.GlobalEnchantments.Insert(data.EnchantmentJustCause)
		u := recruit(p, units.Colossus, 1)
		u.AddEnchantment(data.UnitEnchantmentIronSkin)
		u.AddEnchantment(data.UnitEnchantmentFlight)
		v := recruit(p, units.MagicSpirit, 2)
		p.Mana = manaBill(p, g.Model) - 1
		if _, _, warn := g.CheckDisband(p); !warn {
			t.Fatal("missing mana warning")
		}
		lost := g.settleUpkeep(p, 0, func(n int) int { return first })
		if len(lost) != 1 || p.Mana < 0 {
			t.Fatal(first, lost, p.Mana)
		}
		if (len(u.GetUpkeepEnchantments()) == 0) != (first == 0) || (!a.HasEnchantment(data.CityEnchantmentProsperity)) != (first == 1) || (p.GlobalEnchantments.Size() == 0) != (first == 2) || (p.FindStackByUnit(v) == nil) != (first == 3) || !a.HasEnchantment(data.CityEnchantmentFamine) || !b.HasEnchantment(data.CityEnchantmentFamine) {
			t.Fatal(first, lost)
		}
	}
}

func TestManaWarningsAndPermanents(t *testing.T) {
	g, p, _ := supplyFixture()
	p.GlobalEnchantments.Insert(data.EnchantmentAwareness)
	if _, _, mana := g.CheckDisband(p); !mana {
		t.Fatal("unfunded spell without a summoning")
	}
	a := suppliedTown(g, p, 4, 4, 3)
	a.AddEnchantment(data.CityEnchantmentProsperity, p.GetBanner())
	u := recruit(p, units.HighMenSpearmen, 0)
	u.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin)
	u.AddEnchantment(data.UnitEnchantmentIronSkin)
	recruit(p, units.Colossus, 2)
	rolls := 0
	notices := g.settleUpkeep(p, 0, func(n int) int { rolls++; return 0 })
	if len(notices) != 4 || rolls != 4 || p.Mana != 0 || !u.HasEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin) || u.HasEnchantment(data.UnitEnchantmentIronSkin) {
		t.Fatal(notices, rolls)
	}
}

func TestCombatUpkeepForecast(t *testing.T) {
	g, p, rival := supplyFixture()
	p.PowerDistribution = player.PowerDistribution{Mana: 1}
	recruit(p, units.Gorgon, 1)
	p.GlobalEnchantments.Insert(data.EnchantmentAwareness)
	// Include income and both categories of expenditure. A spell
	// leaving exactly the indicated reserve should prevent losses.
	p.Wizard.Books = []data.WizardBook{{Magic: data.NatureMagic, Count: 7}}
	suppliedTown(g, p, 2, 3, 2).AddBuilding(building.BuildingFortress)
	power := g.Model.ComputePower(p)
	reserve := g.Model.combatUpkeepReserve(p)
	if reserve <= 0 || power <= 0 || reserve != manaBill(p, g.Model)-power || g.Model.combatUpkeepReserve(rival) != 0 {
		t.Fatalf("forecast %d with %d power against %d upkeep", reserve, power, manaBill(p, g.Model))
	}
	p.Mana = reserve - 1
	if _, _, gap := g.upkeepShortfall(p); gap != 1 {
		t.Fatalf("end turn projected %d", gap)
	}
	p.Mana = reserve
	if lost := g.settleUpkeep(p, power, func(int) int { return 0 }); len(lost) != 0 || p.Mana != 0 {
		t.Fatalf("lost %v, left %d", lost, p.Mana)
	}
	rival.GlobalEnchantments.Insert(data.EnchantmentTimeStop)
	if g.Model.combatUpkeepReserve(p) != 0 {
		t.Fatal("forecast charged frozen wizard")
	}
	rival.RemoveEnchantment(data.EnchantmentTimeStop)
	p.GlobalEnchantments.Insert(data.EnchantmentTimeStop)
	if g.Model.combatUpkeepReserve(p) != data.EnchantmentTimeStop.UpkeepMana() {
		t.Fatal("missed Time Stop bill")
	}
}

func TestPersistentSummonUpkeep(t *testing.T) {
	// These are normally temporary combat summons. If a campaign
	// contains one on the world map, its type still has upkeep.
	_, p, _, _ := conquestFixture()
	for _, raw := range []units.Unit{units.Demon, units.FireElemental, units.EarthElemental, units.AirElemental, units.PhantomBeast, units.PhantomWarrior} {
		p.AddUnit(units.MakeOverworldUnit(raw, 1, 1, data.PlaneArcanus))
	}
	if n := p.TotalUnitUpkeepMana(); n != 28 {
		t.Fatalf("persistent creature upkeep %d, want 28", n)
	}
	p.Wizard.EnableRetort(data.RetortConjurer)
	if n := p.TotalUnitUpkeepMana(); n != 21 {
		t.Fatalf("aggregate Conjurer upkeep %d, want 21", n)
	}
}

// Channeler is applied to the running bill. DOS rounds the deduction
// separately for each unit, losing either too many or too few enchantments.
func TestChannelerRepricesAfterOneLoss(t *testing.T) {
	for _, tc := range []struct {
		spell           data.UnitEnchantment
		reserve, charge int
	}{{data.UnitEnchantmentGiantStrength, 0, 1}, {data.UnitEnchantmentFlight, 1, 3}} {
		g, p, _ := supplyFixture()
		p.Wizard.Retorts = []data.Retort{data.RetortChanneler}
		old := recruit(p, units.HighMenSpearmen, 1)
		recent := recruit(p, units.HighMenSpearmen, 2)
		old.AddEnchantment(tc.spell)
		recent.AddEnchantment(tc.spell)
		p.Mana = tc.reserve
		if bill := manaBill(p, g.Model); bill != tc.charge {
			t.Fatalf("%v starting bill %d", tc.spell, bill)
		}
		lost := g.loseMagic(p, func(int) int { return 0 })
		if len(lost) != 1 || old.HasEnchantment(tc.spell) || !recent.HasEnchantment(tc.spell) || manaBill(p, g.Model) != tc.reserve {
			t.Fatalf("%v: losses %v, bill %d", tc.spell, lost, manaBill(p, g.Model))
		}
	}
}
