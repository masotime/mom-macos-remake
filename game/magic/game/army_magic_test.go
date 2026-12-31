package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/diplomacy/dialogue"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"strings"
	"testing"
)

func armyMember(p *player.Player, raw units.Unit, x int) units.StackUnit {
	return p.AddUnit(units.MakeOverworldUnitFromUnit(raw, x, 4, data.PlaneArcanus, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
}
func TestRivalAreaSpellFieldArmies(t *testing.T) {
	for _, z := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		t.Run(z.String(), func(t *testing.T) {
			m, _, _ := raidWorld()
			m.Events = make(chan GameEvent, 30)
			g := &Game{Model: m, Events: m.Events}
			h := m.Players[0]
			p := player.MakePlayer(setup.WizardCustom{Banner: data.BannerRed}, false, 14, 10, nil, m)
			m.Players = append(m.Players, p)
			p.DeclareWar(h)
			p.LiftFogAll(z)
			add := func(owner *player.Player, kind units.Unit, x, y int) units.StackUnit {
				return owner.AddUnit(units.MakeOverworldUnitFromUnit(kind, x, y, z, owner.GetBanner(), owner.MakeExperienceInfo(), owner.MakeUnitEnchantmentProvider()))
			}
			add(p, units.HighMenSpearmen, 6, 3)
			alone := add(h, units.HighMenSwordsmen, 5, 4)
			first := add(h, units.HighMenSwordsmen, 7, 4)
			second := add(h, units.HighMenSwordsmen, 7, 4)
			h.SplitStack(h.FindStackByUnit(second), []units.StackUnit{second})
			if h.FindStackByUnit(first) == h.FindStackByUnit(second) {
				t.Fatal("expected separate orders")
			}
			check := func(label string, want units.StackUnit) {
				t.Helper()
				got := ai.EnemyArmy(p, m, false)
				if got == nil || !got.ContainsUnit(want) {
					t.Errorf("%s: expected army at %d,%d", label, want.GetX(), want.GetY())
				}
			}
			check("two companies", first)
			second.AddEnchantment(data.UnitEnchantmentInvisibility)
			check("hidden company leaves a tie won by the older unit", alone)
			second.RemoveEnchantment(data.UnitEnchantmentInvisibility)
			add(h, units.Trireme, 5, 4)
			add(h, units.HighMenEngineer, 5, 4)
			add(h, units.HighMenSettlers, 5, 4)
			check("ignore civilian and transport strength", first)
			guard := add(h, units.GreatDrake, 6, 4)
			if z == data.PlaneMyrror {
				check("town on the other plane", guard)
				camp := city.MakeCity("Camp", 6, 4, data.RaceOrc, m.BuildingInfo, m.MyrrorMap, m, h)
				camp.Plane = z
				h.AddCity(camp)
			}
			hidden := add(h, units.GreatDrake, 7, 4)
			hidden.AddEnchantment(data.UnitEnchantmentInvisibility)
			check("exclude garrisons", first)
			g.doCastSpell(p, spellbook.Spell{Name: "Stasis", Magic: data.SorceryMagic})
			if first.GetBusy() != units.BusyStatusStasis || second.GetBusy() != units.BusyStatusStasis ||
				hidden.GetBusy() != units.BusyStatusStasis || guard.GetBusy() == units.BusyStatusStasis ||
				alone.GetBusy() == units.BusyStatusStasis {
				t.Fatal("Stasis did not hit exactly the selected field army")
			}
			if ai.EnemyArmy(p, m, true) != h.FindStackByUnit(alone) {
				t.Fatal("repeated Stasis on a fully disabled army")
			}
		})
	}
}

func TestNatureCuresTiedWounds(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.Players[0]
	older := armyMember(p, units.HighMenSpearmen, 3)
	armyMember(p, units.HighMenSpearmen, 3)
	newer := armyMember(p, units.HighMenSwordsmen, 4)
	older.AdjustHealth(-2)
	newer.AdjustHealth(-2)
	party := p.SplitStack(p.FindStackByUnit(older), []units.StackUnit{older})
	if ai.CureTarget(p) != party {
		t.Fatal("changing formation changed the first equal wound")
	}
	newer.AdjustHealth(-1)
	if ai.CureTarget(p) != p.FindStackByUnit(newer) {
		t.Fatal("larger wound should override recruitment order")
	}
}

func TestVisibleArmiesAndCures(t *testing.T) {
	m, _, _ := raidWorld()
	m.Events = make(chan GameEvent, 30)
	g := &Game{Model: m, Events: m.Events}
	human := m.Players[0]
	p := player.MakePlayer(setup.WizardCustom{Banner: data.BannerRed}, false, 14, 10, nil, m)
	m.Players = append(m.Players, p)
	p.DeclareWar(human)
	ours := armyMember(p, units.HighMenSwordsmen, 0)
	far := armyMember(human, units.GreatDrake, 5)
	near := armyMember(human, units.HighMenSwordsmen, 13)
	if ai.EnemyArmy(p, m, true) != nil {
		t.Fatal("unseen")
	}
	p.LiftFogAll(data.PlaneArcanus)
	if ai.EnemyArmy(p, m, true) != human.FindStackByUnit(near) {
		t.Fatal("attack range across seam")
	}
	near.AddEnchantment(data.UnitEnchantmentInvisibility)
	if ai.EnemyArmy(p, m, true) != nil {
		t.Fatal("invisible")
	}
	near.RemoveEnchantment(data.UnitEnchantmentInvisibility)
	s := spellbook.Spell{Name: "Stasis", Magic: data.SorceryMagic}
	g.doCastSpell(p, s)
	if near.GetBusy() != units.BusyStatusStasis || far.GetBusy() == units.BusyStatusStasis || ai.EnemyArmy(p, m, true) != nil {
		t.Fatal("stasis target or repeat")
	}
	select {
	case e := <-g.Events:
		if _, ok := e.(*GameEventNotice); !ok {
			t.Fatalf("notify %T", e)
		}
	default:
		t.Fatal("no notice")
	}
	ours.AdjustHealth(-2)
	also := armyMember(p, units.HighMenSpearmen, 0)
	also.AdjustHealth(-1)
	dead := armyMember(p, units.HighMenSwordsmen, 0)
	dead.SetUndead()
	dead.AdjustHealth(-3)
	g.doCastSpell(p, spellbook.Spell{Name: "Nature's Cures", Magic: data.NatureMagic})
	if ours.GetDamage() != 0 || also.GetDamage() != 0 || dead.GetDamage() != 3 || ai.CureTarget(p) != nil {
		t.Fatal("healing exclusions")
	}
}

func TestBlackWindPerFigure(t *testing.T) {
	u := units.MakeOverworldUnit(units.HighMenSpearmen, 1, 1, data.PlaneMyrror)
	u.AdjustHealth(-1)
	start := u.GetHealth()
	rolls := 0
	strikeUnit(u, "Black Wind", func(n int) int {
		rolls++
		if rolls%2 == 0 {
			return 9
		}
		return 0
	})
	if rolls != start || u.GetHealth() != start-start/2 {
		t.Fatal(rolls, u.GetHealth(), start)
	}
	u.AddEnchantment(data.UnitEnchantmentRighteousness)
	start = u.GetHealth()
	strikeUnit(u, "Black Wind", func(int) int { return 9 })
	if u.GetHealth() != start {
		t.Fatal("righteousness")
	}
}

func TestCallTheVoidGarrison(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.Players[0]
	c := p.GetCities()[0]
	drake := armyMember(p, units.GreatDrake, c.X)
	for range 5 {
		armyMember(p, units.HighMenSwordsmen, c.X)
	}
	holy := armyMember(p, units.HighMenSwordsmen, c.X)
	holy.AddEnchantment(data.UnitEnchantmentRighteousness)
	regen := armyMember(p, units.HighMenSwordsmen, c.X)
	regen.AddEnchantment(data.UnitEnchantmentRegeneration)
	_, dead, _ := m.doCallTheVoid(c, p)
	if dead != 5 || drake.GetDamage() != 10 || holy.GetDamage() != 0 || regen.GetDamage() != 0 {
		t.Fatal(dead, drake.GetDamage(), holy.GetDamage(), regen.GetDamage())
	}
	c.Outpost = true
	c.Population = 500
	m.doCallTheVoid(c, p)
	if len(p.Cities) != 0 {
		t.Fatal("outpost")
	}
}

func TestSpellDeathsAtSea(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.Players[0]
	m.Events = make(chan GameEvent, 5)
	m.ArcanusMap.Map.Terrain[2][4] = 0
	ship := armyMember(p, units.Trireme, 2)
	h := p.HeroPool[hero.HeroBrax]
	p.AddHero(h, 2, 4, data.PlaneArcanus)
	h.SetStatus(hero.StatusEmployed)
	item := &artifact.Artifact{Type: artifact.ArtifactTypeSword}
	h.Equipment[0] = item
	h.AddEnchantment(data.UnitEnchantmentRighteousness)
	lost := m.strikeArmy(p, p.FindStackByUnit(ship), "Black Wind", func(int) int { return 9 })
	if lost != 2 || len(p.GetDeadHeroes()) != 1 || h.Status != hero.StatusDead || h.Equipment[0] != nil {
		t.Fatal("stranded hero", lost, h.Status)
	}
	select {
	case event := <-m.Events:
		if v, ok := event.(*GameEventVault); !ok || v.CreatedArtifact != item {
			t.Fatal("wrong item")
		}
	default:
		t.Fatal("missing item")
	}
}

func TestBlackWindUsesUnmodifiedDeathSave(t *testing.T) {
	u := units.MakeOverworldUnit(units.Skeleton, 1, 1, data.PlaneArcanus)
	life := u.GetHealth()
	if !u.HasAbility(data.AbilityDeathImmunity) {
		t.Fatal("missing immunity")
	}
	// Resistance five becomes four. Only the first figure rolls five.
	n := 0
	strikeUnit(u, "Black Wind", func(int) int {
		n++
		if n == 1 {
			return 4
		}
		return 3
	})
	if u.GetHealth() != life-1 || n != life {
		t.Fatalf("%d figures, %d left", n, u.GetHealth())
	}
	u.AddEnchantment(data.UnitEnchantmentMagicImmunity)
	strikeUnit(u, "Black Wind", func(int) int { return 9 })
	if u.GetHealth() != life-1 {
		t.Fatal("magic immunity ignored")
	}
}

func TestArmyReportUsesOnlyObservedHits(t *testing.T) {
	m, owner, _ := raidWorld()
	caster := m.GetHumanPlayer()
	z := data.PlaneArcanus
	const x, y = 3, 4
	a := armyMember(owner, units.HighMenSpearmen, x)
	b := armyMember(owner, units.HighMenSwordsmen, x)
	c := armyMember(owner, units.WarBear, x)
	c.AddEnchantment(data.UnitEnchantmentInvisibility)
	owner.SplitStack(owner.FindStackByUnit(c), []units.StackUnit{c})
	if m.visibleEnemyArmy(caster, x, y, z) != nil {
		t.Fatal("fog should hide every group")
	}
	caster.LiftFogSquare(x, y, 1, z)
	if m.visibleEnemyArmy(owner, x, y, z) != nil || m.visibleEnemyArmy(caster, x, y, z) == nil {
		t.Fatal("a hidden last group must not mask visible enemies")
	}
	a.AdjustHealth(1 - a.GetHealth())
	seen := observeArmy(m.visibleEnemyArmy(caster, x, y, z))
	if len(seen.units) != 2 || seen.result("Ice Storm") != "No visible damage." || seen.result("Stasis") != "2 units immobilized." {
		t.Fatal("wrong view before strike")
	}
	ours := observeArmy(owner.ArmyAt(x, y, z))
	m.spellCasualty(owner, a)
	m.spellCasualty(owner, c)
	b.AdjustHealth(-2)
	if got := seen.result("Ice Storm"); got != "3 HP damage · 1 unit lost\nHigh Men Spearmen" {
		t.Fatal(got)
	}
	if got := ours.result("Ice Storm"); !strings.Contains(got, "2 units lost") || !strings.Contains(got, c.GetName()) {
		t.Fatal(got)
	}
	wounded := observeArmy(owner.ArmyAt(x, y, z))
	m.strikeArmy(owner, owner.ArmyAt(x, y, z), "Nature's Cures", nil)
	if got := wounded.result("Nature's Cures"); got != "2 HP restored." {
		t.Fatal(got)
	}
	b.AddEnchantment(data.UnitEnchantmentInvisibility)
	if m.visibleEnemyArmy(caster, x, y, z) != nil {
		t.Fatal("entirely hidden formation")
	}
}

func TestStormResolvesSplitPassengersBeforeDrowning(t *testing.T) {
	run := func(split bool) int {
		m, _, _ := raidWorld()
		p := m.GetHumanPlayer()
		m.ArcanusMap.Map.Terrain[2][4] = 0
		raw := units.Trireme
		raw.Defense, raw.HitPoints = 0, 1
		ship := armyMember(p, raw, 2)
		soldiers := armyMember(p, units.HighMenSpearmen, 2)
		if split {
			p.SplitStack(p.FindStackByUnit(ship), []units.StackUnit{soldiers})
		}
		observed := observeArmy(p.ArmyAt(2, 4, data.PlaneArcanus))
		calls := 0
		g := Game{Model: m, Events: make(chan GameEvent, 4)}
		g.meteorStorm(p, func(n int) int { calls++; return n - 1 })
		if p.UnitCount() != 0 || !strings.Contains(observed.result("Meteor Storm"), "2 units lost") || len(g.Events) != 1 {
			t.Fatal("ship and passengers", split, p.UnitCount(), len(g.Events))
		}
		msg := (<-g.Events).(*GameEventScroll).Text
		if strings.Count(msg, "perished") != 2 {
			t.Fatal(msg)
		}
		return calls
	}
	if together, split := run(false), run(true); together <= 4 || together != split {
		t.Fatal("split orders changed the number of rolls", together, split)
	}
}

func TestHumanStasisNeedsAnUnfrozenTarget(t *testing.T) {
	m, defender, _ := raidWorld()
	caster := m.GetHumanPlayer()
	const x, y = 3, 4
	plane := data.PlaneArcanus
	canAim := func(spell string) bool {
		return m.canTargetEnemyArmy(caster, spell, x, y, plane)
	}
	troop := armyMember(defender, units.OrcSwordsmen, x)
	if canAim("Stasis") {
		t.Fatal("targeted through fog")
	}
	caster.LiftFogSquare(x, y, 1, plane)
	if !canAim("Stasis") {
		t.Fatal("first cast refused")
	}
	applyStasis(defender.FindStackByUnit(troop))
	for _, turns := range []int{1, 0} {
		troop.SetWorkTurns(turns)
		if canAim("Stasis") || !canAim("Fire Storm") || troop.WorkTurns() != turns {
			t.Fatalf("invalid targeting in Stasis phase %d", turns)
		}
	}
	hidden := armyMember(defender, units.WarBear, x)
	hidden.AddEnchantment(data.UnitEnchantmentInvisibility)
	defender.SplitStack(defender.FindStackByUnit(hidden), []units.StackUnit{hidden})
	if canAim("Stasis") {
		t.Fatal("offered a cast because of an invisible troop")
	}
	armyMember(defender, units.OrcSpearmen, x)
	if !canAim("Stasis") {
		t.Fatal("missed a visible mobile unit on the same square")
	}
}

func TestArmySpellReaction(t *testing.T) {
	for _, name := range []string{"Black Wind", "Fire Storm", "Ice Storm", "Stasis", "Nature's Cures"} {
		g, caster, owner, _ := conquestFixture()
		g.Model.MakeWizardContact(caster, owner)
		owner.Personality = player.Aggressive
		g.Model.armySpellReaction(caster, owner, name)
		r := caster.PlayerRelations[owner]
		if name == "Stasis" || name == "Nature's Cures" {
			if r.Dialogue.Pending.Group != 0 || r.ActionStrength != 0 {
				t.Fatal(name, r)
			}
		} else if r.Dialogue.Pending.Group != dialogue.Attack || r.ActionStrength != -3 {
			t.Fatal(name, r)
		}
	}
}
