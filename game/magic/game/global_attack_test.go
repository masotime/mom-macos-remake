package game

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestGlobalSpellClassification(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.GetHumanPlayer()
	roll := func(int) int { return 9 }
	channeled := armyMember(p, units.HighMenSpearmen, 6)
	channeled.AddEnchantment(data.UnitEnchantmentChaosChannelsDemonSkin)
	if !globalVictim(channeled, true, roll) || globalVictim(channeled, false, roll) {
		t.Fatal("Chaos Channels")
	}
	undead := armyMember(p, units.HighMenSpearmen, 6)
	undead.SetUndead()
	if globalVictim(undead, true, roll) || !globalVictim(undead, false, roll) {
		t.Fatal("undead")
	}
	undead.AddEnchantment(data.UnitEnchantmentSpellLock)
	if globalVictim(undead, false, roll) {
		t.Fatal("Spell Lock")
	}
	spirit := units.MagicSpirit
	spirit.Resistance = 8
	u := armyMember(p, spirit, 6)
	if globalVictim(u, true, roll) || globalVictim(u, false, func(int) int { return 4 }) || !globalVictim(u, false, func(int) int { return 5 }) {
		t.Fatal("fantastic save boundary")
	}
}

func TestOneProtectionCheckPerTown(t *testing.T) {
	m, p, _ := raidWorld()
	g := &Game{Model: m}
	h := m.GetHumanPlayer()
	a := armyMember(h, units.HighMenSpearmen, 6)
	armyMember(h, units.HighMenSpearmen, 6)
	h.SplitStack(h.FindStackByUnit(a), []units.StackUnit{a})
	if len(h.FindAllStacks(6, 4, data.PlaneArcanus)) != 2 {
		t.Fatal("split setup")
	}
	armyMember(p, units.HighMenSpearmen, 0)
	checks := 0
	spell := spellbook.Spell{Name: "Death Wish", Magic: data.DeathMagic}
	g.globalAttack(p, spell, func(c *city.City) bool {
		if c.X == 6 {
			checks++
			return checks == 1
		}
		return false
	}, func(int) int { return 9 })
	if checks != 1 || h.UnitCount() != 2 {
		t.Fatal("protection across split companies", checks)
	}
	g.globalAttack(p, spell, func(*city.City) bool { return false }, func(int) int { return 9 })
	if h.UnitCount() != 0 || p.UnitCount() != 1 {
		t.Fatal("enemy-only loss")
	}
	armyMember(p, units.HellHounds, 0)
	g.globalAttack(p, spellbook.Spell{Name: "Great Unsummoning", Magic: data.SorceryMagic}, func(*city.City) bool { return false }, func(int) int { return 9 })
	if p.UnitCount() != 1 {
		t.Fatal("caster kept unprotected summon")
	}
}

func TestWrathAndEarthquakeGarrisons(t *testing.T) {
	for faces, hits := range map[int]int{100: 15, 4: 1} {
		m, _, _ := raidWorld()
		p := m.GetHumanPlayer()
		a := armyMember(p, units.HighMenSpearmen, 6)
		armyMember(p, units.HighMenSpearmen, 6)
		flyer := armyMember(p, units.HighMenSpearmen, 6)
		flyer.AddEnchantment(data.UnitEnchantmentFlight)
		ghost := armyMember(p, units.MagicSpirit, 6)
		p.SplitStack(p.FindStackByUnit(a), []units.StackUnit{a})
		c := p.GetCities()[0]
		g := &Game{Model: m}
		run := func(face int) {
			t.Helper()
			rolls := 0
			roll := func(n int) int {
				if n != faces {
					t.Fatalf("used d%d instead of d%d", n, faces)
				}
				rolls++
				return face
			}
			if faces == 4 {
				m.earthquake(c, p, roll)
			} else {
				g.naturesWrath(p, roll)
			}
			if rolls != 2 {
				t.Fatalf("d%d rolled %d times", faces, rolls)
			}
		}
		run(hits)
		if p.UnitCount() != 4 {
			t.Fatal("threshold")
		}
		run(hits - 1)
		if p.UnitCount() != 2 || p.FindStackByUnit(ghost) == nil || p.FindStackByUnit(flyer) == nil {
			t.Fatal("split garrison or immunity")
		}
	}
	m, _, _ := raidWorld()
	p := m.GetHumanPlayer()
	a := armyMember(p, units.HighMenSpearmen, 6)
	armyMember(p, units.HighMenSpearmen, 6)
	p.SplitStack(p.FindStackByUnit(a), []units.StackUnit{a})
	if _, lost, _ := m.doCallTheVoid(p.GetCities()[0], p); lost != 2 {
		t.Fatalf("lost %d stacks", lost)
	}
}

func TestWrathTriggeredOnlyOnCompletion(t *testing.T) {
	m, rival, _ := raidWorld()
	p := m.GetHumanPlayer()
	g := &Game{Model: m, Events: make(chan GameEvent, 20)}
	c := p.GetCities()[0]
	c.Outpost = true
	c.Population = 400
	rival.AddEnchantment(data.EnchantmentNaturesWrath)
	s := spellbook.Spell{Name: "Corruption", Magic: data.ChaosMagic}
	g.doCastSpell(p, s)
	if _, ok := (<-g.Events).(*GameEventSelectLocationForSpell); !ok || len(p.Cities) != 1 {
		t.Fatal("triggered before target selection")
	}
	g.completedMagic(p, spellbook.Spell{Name: "Earth Lore", Magic: data.NatureMagic})
	if len(p.Cities) != 1 {
		t.Fatal("friendly realm")
	}
	g.completedMagic(p, s)
	if len(p.Cities) != 0 || len(g.Events) != 1 {
		t.Fatal("cast completion should trigger")
	}
	rival.RemoveEnchantment(data.EnchantmentNaturesWrath)
	p.AddCity(c)
	p.AddEnchantment(data.EnchantmentNaturesWrath)
	g.completedMagic(p, s)
	if len(p.Cities) != 1 {
		t.Fatal("own Wrath")
	}
}

func TestRivalGlobalBeforeReplanning(t *testing.T) {
	for _, name := range []string{"Holy Arms", "Death Wish", "Great Unsummoning"} {
		t.Run(name, func(t *testing.T) {
			g, h, p, _ := turnWorld()
			u := armyMember(p, units.OrcSpearmen, 4)
			u.AddEnchantment(data.UnitEnchantmentHolyWeapon)
			kind := units.HighMenSpearmen
			if name == "Great Unsummoning" {
				kind = units.MagicSpirit
			}
			kind.Resistance = 0
			victim := armyMember(h, kind, 6)
			p.CastingSpell = spellbook.Spell{Name: name, CastCost: 500, Eligibility: spellbook.EligibilityOverlandOnly}
			p.CastingSpellProgress = 500
			if !g.resolvePaidOrder(p) {
				t.Fatal("paid order did not resolve")
			}
			if name == "Holy Arms" {
				if !p.HasEnchantment(data.EnchantmentHolyArms) || len(u.GetUpkeepEnchantments()) != 0 {
					t.Fatal("next order still sees the weapon bill")
				}
			} else if h.FindStackByUnit(victim) != nil {
				t.Fatal("target still present for the next plan")
			}
			scenes := 0
			for len(g.Events) > 0 {
				if e, ok := (<-g.Events).(*GameEventCastGlobalEnchantment); ok {
					scenes++
					if e.After != nil || e.Enchantment != data.GetEnchantmentByName(name) {
						t.Fatal("announcement could apply the effect again")
					}
				}
			}
			if scenes != 1 {
				t.Fatalf("got %d announcements", scenes)
			}
		})
	}
}

func TestHumanGlobalStillRevealsBeforeLosses(t *testing.T) {
	g, h, p, _ := turnWorld()
	raw := units.OrcSpearmen
	raw.Resistance = 0
	target := armyMember(p, raw, 6)
	g.doCastSpell(h, spellbook.Spell{Name: "Death Wish", CastCost: 500})
	if p.FindStackByUnit(target) == nil || len(g.Events) == 0 {
		t.Fatal("losses preceded the reveal")
	}
	event := (<-g.Events).(*GameEventCastGlobalEnchantment)
	event.After()
	if p.FindStackByUnit(target) != nil {
		t.Fatal("no casualties after the reveal")
	}
}
