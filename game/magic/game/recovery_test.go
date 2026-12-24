package game

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestNaturalRecoveryRolls(t *testing.T) {
	// Enumerate a full die, including both sides of the fractional boundary.
	m, _, _ := raidWorld()
	u := monsterStack(m.Players[0], units.OrcSpearmen).Leader()
	for _, divisor := range []int{20, 10, 6, 66} {
		total := 0
		for i := range divisor {
			u.AdjustHealth(100)
			u.AdjustHealth(-7)
			recoverHits(u, divisor, false, func(n int) int {
				if n != divisor {
					t.Fatal(n)
				}
				return i
			})
			total += u.GetHealth() - 1
		}
		if total != 8 {
			t.Fatalf("divisor %d restored %d of 8 expected hits across all rolls", divisor, total)
		}
	}
	u.SetUndead()
	u.AdjustHealth(-2)
	before := u.GetHealth()
	recoverHits(u, 1, true, func(int) int { return 0 })
	if u.GetHealth() != before {
		t.Fatal("undead received natural recovery")
	}
}

func TestHealerOrderAndFullHealing(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.Players[0]
	g := Game{Model: m}
	s := monsterStack(p, units.GreatDrake, units.OrcShamans, units.GreatDrake, units.OrcShamans, units.ShadowDemons)
	troops := s.Units()
	early, late, death := troops[0], troops[2], troops[4]
	early.AdjustHealth(-25)
	late.AdjustHealth(-25)
	death.AdjustHealth(-2)
	before := death.GetHealth()
	p.GetCities()[0].AddBuilding(building.BuildingAnimistsGuild)
	p.SplitStack(s, troops[:1])
	g.advanceTroops(p, func(n int) int { return n - 1 })
	// First Drake gets five natural plus six from Healer. Later one
	// receives only the six-point bonus on a failed recovery roll.
	if early.GetHealth() != 16 || late.GetHealth() != 11 {
		t.Fatalf("healing %d %d", early.GetHealth(), late.GetHealth())
	}
	p.GlobalEnchantments.Insert(data.EnchantmentHerbMastery)
	g.advanceTroops(p, func(int) int { return 0 })
	if early.GetHealth() != 30 || late.GetHealth() != 30 || death.GetHealth() != before {
		t.Fatal("Herb Mastery eligibility")
	}
	p.GlobalEnchantments.Remove(data.EnchantmentHerbMastery)
	p.GetCities()[0].AddEnchantment(data.CityEnchantmentStreamOfLife, p.GetBanner())
	late.AdjustHealth(-25)
	var lost []string
	g.citySpellTurn(p, p.GetCities()[0], func(int) int { return 0 }, &lost)
	if late.GetHealth() != 30 || death.GetHealth() != before {
		t.Fatal("Stream of Life eligibility")
	}
}

func TestArmsmasterAfterPromotion(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.Players[0]
	g := Game{Model: m, Events: make(chan GameEvent, 3)}
	s := monsterStack(p, units.OrcSpearmen, units.GreatDrake, units.OrcSwordsmen)
	s.Units()[2].SetUndead()
	h := hero.MakeHeroSimple(hero.HeroBrax)
	h.Abilities[data.AbilityArmsmaster] = data.MakeAbility(data.AbilityArmsmaster)
	h.AddExperience(19)
	p.AddHero(h, 6, 4, data.PlaneArcanus)
	p.SplitStack(s, []units.StackUnit{h})
	g.advanceTroops(p, func(int) int { return 0 })
	if h.GetExperience() != 20 || s.Leader().GetExperience() != 5 || s.Units()[1].GetExperience() != 0 || s.Units()[2].GetExperience() != 0 {
		t.Fatalf("hero %d soldier %d", h.GetExperience(), s.Leader().GetExperience())
	}
}

func TestStasisDelayAndEscape(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.Players[0]
	s := monsterStack(p, units.OrcShamans, units.OrcSpearmen)
	applyStasis(s)
	m = roundTripFieldwork(t, m)
	p = m.Players[0]
	s = p.Stacks[0]
	g := Game{Model: m}
	g.advanceTroops(p, func(int) int { t.Fatal("rolled too early"); return 0 })
	if s.HasMoves() || separateFrozenUnits(m, p, s) {
		t.Fatal("escaped immediately")
	}
	g.advanceTroops(p, func(int) int { return 0 })
	if !s.HasMoves() || !separateFrozenUnits(m, p, s) || s.Size() != 1 || s.Leader().GetResistance() != 6 || len(p.Stacks) != 2 || p.Stacks[1].HasMoves() {
		t.Fatal("roll 1 should free the Shaman with 6 resistance but leave the guard")
	}
}

func TestHeroEnchantedAbilities(t *testing.T) {
	h := hero.MakeHeroSimple(hero.HeroBrax)
	h.AddEnchantment(data.UnitEnchantmentPlanarTravel)
	h.AddEnchantment(data.UnitEnchantmentInvisibility)
	if !h.HasAbility(data.AbilityPlaneShift) || !h.IsInvisible() {
		t.Fatal("enchanted hero did not get granted abilities")
	}
	base := h.GetResistance()
	h.AddEnchantment(data.UnitEnchantmentResistElements)
	h.AddEnchantment(data.UnitEnchantmentElementalArmor)
	h.AddAbility(data.AbilityCharmed)
	if combat.GetResistanceFor(h, data.NatureMagic) != base+40 || combat.GetResistanceFor(h, data.SorceryMagic) != base+30 {
		t.Fatal("Charmed or exclusive elemental modifier")
	}
}

func TestTimeStopUnitMagicAndSales(t *testing.T) {
	g, p, q, _ := turnWorld()
	p.AddEnchantment(data.EnchantmentTimeStop)
	p.Mana = 200
	p.GetCities()[0].SoldBuilding = true
	q.AddEnchantment(data.EnchantmentHerbMastery)
	s := monsterStack(q, units.OrcSpearmen, units.ShadowDemons)
	for _, u := range s.Units() {
		u.AdjustHealth(-2)
	}
	applyStasis(s)
	g.EndOfTurn()
	if p.GetCities()[0].SoldBuilding {
		t.Error("the caster's sale allowance did not reset")
	}
	if s.Leader().GetDamage() != 0 || s.Units()[1].GetDamage() != 2 {
		t.Error("Herb Mastery should still heal eligible troops")
	}
	for _, u := range s.Units() {
		if u.GetBusy() != units.BusyStatusStasis || u.WorkTurns() != 0 || u.GetExperience() != 0 {
			t.Errorf("Stasis should tick without training: %v, delay %d, XP %d", u.GetBusy(), u.WorkTurns(), u.GetExperience())
		}
	}
}

func TestStreamOfLifeBeforeArmyRecovery(t *testing.T) {
	g, p, _, _ := turnWorld()
	c := p.GetCities()[0]
	c.AddEnchantment(data.CityEnchantmentStreamOfLife, p.GetBanner())
	u := armyMember(p, units.GreatDrake, c.X)
	u.AdjustHealth(-15)
	g.advanceCities(p)
	if u.GetDamage() != 0 {
		t.Errorf("wounds still present after the town phase: %d", u.GetDamage())
	}
	u.AdjustHealth(-15)
	g.advanceTroops(p, func(n int) int { return n - 1 })
	if u.GetDamage() != 12 {
		t.Errorf("later wounds should only receive natural healing: %d", u.GetDamage())
	}
}
