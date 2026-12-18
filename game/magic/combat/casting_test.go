package combat

import (
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
	"math"
	"testing"
)

type castingMap struct{ city.CatchmentProvider }

func (castingMap) TileDistance(x, y, tx, ty int) int {
	dx := math.Abs(float64(tx - x))
	return int(math.Hypot(min(dx, 60-dx), float64(ty-y)))
}

type castlePlayer struct{ ArmyPlayer }

func (castlePlayer) FindFortressCity() *city.City {
	return &city.City{X: 2, Y: 12, Plane: data.PlaneArcanus, CatchmentProvider: castingMap{}}
}

func TestFortressCasting(t *testing.T) {
	p := makeTestCombatPlayer(true)
	p.Wizard.Banner = data.BannerBlue
	p.Mana = 7
	p.CastingSkillPower = 601
	a := &Army{Player: p, ManaPool: initialSkill(p)}
	if a.ManaPool != 25 {
		t.Fatalf("nominal skill %d", a.ManaPool)
	}
	for _, c := range []struct{ x, y, rate, skill int }{
		{2, 12, 5, 14}, {57, 7, 10, 7}, {8, 18, 15, 4}, {2, 0, 20, 3}, {19, 12, 25, 2}, {23, 12, 30, 2},
	} {
		a.Range = computeRangeToFortress(data.PlaneArcanus, c.x, c.y, castlePlayer{p})
		if a.Range.ToFloat()*10 != float64(c.rate) || a.availableSkill() != c.skill {
			t.Errorf("%+v range %v skill %d", c, a.Range, a.availableSkill())
		}
	}
	p.Wizard.Retorts = []data.Retort{data.RetortChanneler}
	if computeRangeToFortress(data.PlaneMyrror, 2, 12, castlePlayer{p}).ToFloat() != 1 || computeRangeToFortress(data.PlaneArcanus, 2, 12, castlePlayer{p}).ToFloat() != .5 {
		t.Error("channeler")
	}
	p.CastingSpell = spellbook.Spell{Name: "Spell of Return"}
	if initialSkill(p) != 0 {
		t.Error("casting while banished")
	}
	p.CastingSpell = spellbook.Spell{}
	p.Wizard.Banner = data.BannerBrown
	if initialSkill(p) != 0 {
		t.Error("neutral casting")
	}
}

func TestInfusionAndRunemaster(t *testing.T) {
	p := makeTestCombatPlayer(true)
	p.Wizard.Retorts = []data.Retort{data.RetortRunemaster}
	a := &Army{Player: p, Range: fraction.Make(3, 2)}
	model := &CombatModel{AttackingArmy: a}
	full := func(n int) int { return n - 1 }
	for _, c := range []struct {
		result      counterResult
		skill, mana int
	}{{unopposed, 12, 27}, {counteredByArmy, 12, 27}, {counteredByNode, 0, 9}} {
		p.Mana = 81
		a.ManaPool = 48
		s := a.infuseSpell(spellbook.Spell{Name: "Disenchant True", SpellType: 18, CastCost: 10, Magic: data.ArcaneMagic}, full)
		if s.Cost(false) != 48 || combatDispelStrength(s, a, nil) != 288 || combatDispelStrength(s, a, &ArmyUnit{}) != 144 {
			t.Errorf("strength %+v", s)
		}
		s2 := a.infuseSpell(spellbook.Spell{Name: "Life Drain", SpellType: 18, CastCost: 10}, full)
		if s2.Cost(false) != 45 {
			t.Errorf("drain %d", s2.Cost(false))
		}
		model.payWizard(a, s, c.result)
		if a.ManaPool != c.skill || p.Mana != c.mana || !a.Casted {
			t.Errorf("paid %+v skill %d mana %d", c, a.ManaPool, p.Mana)
		}
	}
}

func TestCounterOrderAndUnits(t *testing.T) {
	p := makeTestCombatPlayer(false)
	p.Wizard.Retorts = []data.Retort{data.RetortRunemaster}
	a := &Army{Player: p, Range: fraction.FromInt(1)}
	b := &Army{Player: makeTestCombatPlayer(true), CounterMagic: 5}
	b.AddEnchantment(data.CombatEnchantmentCounterMagic)
	m := &CombatModel{AttackingArmy: a, DefendingArmy: b, Zone: ZoneType{Encounter: ZoneChaosNode}}
	web := spellbook.Spell{Name: "Web", CastCost: 10, Magic: data.NatureMagic}
	spider := a.AddUnit(units.MakeOverworldUnitFromUnit(units.GiantSpiders, 0, 0, data.PlaneArcanus, data.BannerBlue, &units.NoExperienceInfo{}, &units.NoEnchantments{}))
	spider.SpellCharges = map[spellbook.Spell]int{web: 1}
	if m.counterSpell(web, a, spider, func(int) int { t.Fatal("innate web rolled"); return 0 }) != unopposed {
		t.Fatal("web")
	}
	if m.counterSpell(web, a, spider, func(int) int { return 0 }) != unopposed {
		t.Error("web")
	}
	if m.counterSpell(web, a, nil, func(int) int { return 100 }) != counteredByNode || b.CounterMagic != 0 || b.HasEnchantment(data.CombatEnchantmentCounterMagic) {
		t.Fatal("node should roll after a failed counter")
	}
	s := spellbook.Spell{Name: "Probe", CastCost: 20, Magic: data.ArcaneMagic}
	p.Wizard.Retorts = append(p.Wizard.Retorts, data.RetortNodeMastery)
	b.CounterMagic = 20
	b.AddEnchantment(data.CombatEnchantmentCounterMagic)
	if m.counterSpell(s, a, nil, func(int) int { return 135 }) != counteredByArmy {
		t.Error("fixed cost uses 15")
	}
	s.SpellType = 18
	if m.counterSpell(s, a, nil, func(int) int { return 135 }) != unopposed || b.CounterMagic != 15 {
		t.Error("variable cost uses 20")
	}
	if m.counterSpell(web, a, &ArmyUnit{Unit: spider.Unit}, func(int) int { return 0 }) != counteredByArmy || b.CounterMagic != 10 {
		t.Error("unit-cast spell")
	}
	b.RemoveEnchantment(data.CombatEnchantmentCounterMagic)
	if b.CounterMagic != 0 {
		t.Error("residual strength")
	}
}

func TestClassicCounterRangeSlots(t *testing.T) {
	for _, c := range []struct {
		rate        int
		side        Team
		enchantment data.CombatEnchantment
	}{
		{5, TeamDefender, data.CombatEnchantmentWarpReality},
		{10, TeamAttacker, data.CombatEnchantmentMetalFires},
		{15, TeamDefender, data.CombatEnchantmentHighPrayer},
		{20, TeamAttacker, data.CombatEnchantmentCounterMagic},
		{25, TeamDefender, data.CombatEnchantmentEntangle},
		{30, TeamDefender, data.CombatEnchantmentPrayer},
	} {
		a := &Army{Player: makeTestCombatPlayer(false), Range: fraction.Make(c.rate, 10)}
		b := &Army{Player: makeTestCombatPlayer(true), CounterMagic: 10}
		b.AddEnchantment(data.CombatEnchantmentCounterMagic)
		model := &CombatModel{AttackingArmy: a, DefendingArmy: b}
		target := model.GetArmyForTeam(c.side)
		target.AddEnchantment(c.enchantment)
		if c.rate == 20 {
			a.CounterMagic = 5
		}
		outcome := model.counterSpell(spellbook.Spell{Name: "Probe", CastCost: 10}, a, nil, func(int) int { return 0 })
		if outcome != counteredByArmy || b.CounterMagic != 10 || target.HasEnchantment(c.enchantment) != (c.rate == 30) || a.CounterMagic != 0 {
			t.Errorf("range %d side effect", c.rate)
		}
	}
}

func TestBattleCasterAvailability(t *testing.T) {
	p := makeTestCombatPlayer(true)
	p.Wizard.Books = []data.WizardBook{{Magic: data.NatureMagic, Count: 10}}
	p.Wizard.Retorts = []data.Retort{data.RetortNatureMastery}
	p.KnownSpells.AddSpell(spellbook.Spell{Name: "Green", Magic: data.NatureMagic, Eligibility: spellbook.EligibilityCombatOnly, SpellType: 1, CastCost: 10})
	p.KnownSpells.AddSpell(spellbook.Spell{Name: "Ward", Magic: data.ArcaneMagic, Eligibility: spellbook.EligibilityBothFriendlyCity, SpellType: 1, CastCost: 2})
	a := &Army{Player: p, ManaPool: 6, Range: fraction.Make(3, 2)}
	u := &ArmyUnit{SpellCharges: map[spellbook.Spell]int{{Name: "Fireball"}: 1}}
	check := func(city, wantWizard, wantUnit bool) {
		t.Helper()
		if wizard, unit := a.spellOptions(u, city); wizard != wantWizard || unit != wantUnit {
			t.Fatalf("wizard %v, unit %v, want %v/%v", wizard, unit, wantWizard, wantUnit)
		}
	}
	p.Mana = 9
	check(false, true, true) // Six after mastery and book discounts, nine at range.
	p.Mana = 8
	check(false, false, true)
	check(true, true, true)
	a.Casted = true
	check(true, false, true)
	u.Casted = true
	check(true, false, false)
	a.Casted = false
	check(true, true, false)
	p.Mana = 0
	check(false, true, false) // May still review costs.
	u.Casted = false
	check(true, false, true)
}

func TestCounterNoticeUsesActualPayment(t *testing.T) {
	p := makeTestCombatPlayer(true)
	p.Wizard.Retorts = []data.Retort{data.RetortRunemaster}
	a := &Army{Player: p, Range: fraction.Make(3, 2)}
	m := &CombatModel{AttackingArmy: a, Zone: ZoneType{Encounter: ZoneChaosNode}, Events: make(chan CombatEvent, 4)}
	s := spellbook.Spell{Name: "Disenchant True", SpellType: 18, CastCost: 10, OverrideCost: 48, Magic: data.ArcaneMagic}
	check := func(want string) {
		t.Helper()
		if len(m.Events) != 1 {
			t.Fatalf("got %d notices", len(m.Events))
		}
		if e, ok := (<-m.Events).(*CombatEventMessage); !ok || e.Message != want {
			t.Fatalf("expected %q, got %#v", want, e)
		}
	}
	for _, tc := range []struct {
		result  counterResult
		message string
	}{
		{counteredByArmy, "Counter Magic stopped Disenchant True.\nSpent 36 casting skill and 54 mana."},
		{counteredByNode, "The Chaos node stopped Disenchant True.\nSpent 48 casting skill and 72 mana."},
	} {
		p.Mana, a.ManaPool, a.Casted = 81, 48, false
		m.finishCounter(a, nil, s, tc.result, func(ok bool) {
			if ok || a.Casted {
				t.Fatal("counter succeeded or charged twice")
			}
			m.payWizard(a, s, tc.result)
		})
		check(tc.message)
	}
	u := a.AddUnit(units.MakeOverworldUnitFromUnit(units.OrcMagicians, 0, 0, data.PlaneArcanus, data.BannerGreen, &units.NoExperienceInfo{}, &units.NoEnchantments{}))
	base := spellbook.Spell{Name: "Fireball", CastCost: 15, SpellType: 18}
	boosted := base
	boosted.OverrideCost = 20
	u.SpellCharges = map[spellbook.Spell]int{base: 1}
	u.CastingSkill = 24
	for _, cost := range []string{"one charge", "20 casting skill"} {
		m.finishCounter(a, u, boosted, counteredByArmy, func(ok bool) { m.doUnitCast(u, boosted) })
		check("Counter Magic stopped Fireball.\nOrc Magicians spent " + cost + ".")
	}
	if p.Mana != 9 || u.CastingSkill != 4 {
		t.Fatal("unit used wrong resources")
	}
	a.Auto = true
	m.finishCounter(a, u, base, counteredByNode, func(ok bool) { m.doUnitCast(u, base) })
	if len(m.Events) != 0 || u.CastingSkill != 0 {
		t.Fatal("auto must pay without prompting")
	}
}

func TestBattleBookInExile(t *testing.T) {
	p := makeTestCombatPlayer(true)
	p.CastingSkillPower = 601
	p.Mana = 1000
	a := &Army{Player: p, Range: fraction.FromInt(1)}
	s := spellbook.Spell{SpellType: 1, Magic: data.NatureMagic, CastCost: 5}
	for _, flag := range []string{"banished", "order", "back"} {
		p.Banished = flag == "banished"
		p.CastingSpell = spellbook.Spell{}
		if flag == "order" {
			p.CastingSpell.Name = "Spell of Return"
		}
		a.ManaPool = initialSkill(p)
		book := a.battleBook()
		if book.Exiled != (flag != "back") || book.CanAfford(s) != (flag == "back") {
			t.Fatal(flag, book.Exiled, a.ManaPool)
		}
	}
}
