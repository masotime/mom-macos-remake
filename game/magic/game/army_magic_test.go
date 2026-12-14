package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"testing"
)

func armyMember(p *player.Player, raw units.Unit, x int) units.StackUnit {
	return p.AddUnit(units.MakeOverworldUnitFromUnit(raw, x, 4, data.PlaneArcanus, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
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
