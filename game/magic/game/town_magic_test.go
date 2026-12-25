package game

import (
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func TestRivalTownCasts(t *testing.T) {
	g, h, p, _ := conquestFixture()
	home := conquestTown(p, 0, true)
	remote := conquestTown(p, 1, false)
	remote.Plane = data.PlaneMyrror
	g.Model.TurnNumber = 80
	h.Wizard.Books = []data.WizardBook{{Magic: data.DeathMagic, Count: 7}, {Magic: data.ChaosMagic, Count: 4}}
	h.OpeningRealms = player.InitialRealms(h.Wizard)
	for _, name := range []string{"Wall of Stone", "Prosperity", "Prosperity", "Spell Ward", "Spell Ward", "Dark Rituals"} {
		g.doCastSpell(p, spellbook.Spell{Name: name})
	}
	if !home.Buildings.Contains(building.BuildingCityWalls) || !home.HasEnchantment(data.CityEnchantmentProsperity) || !remote.HasEnchantment(data.CityEnchantmentProsperity) {
		t.Fatal("fortress and then other plane")
	}
	if home.HasEnchantment(data.CityEnchantmentDarkRituals) || !home.HasEnchantment(data.CityEnchantmentDeathWard) || !home.HasEnchantment(data.CityEnchantmentChaosWard) {
		t.Fatal("Temple and ward checks", home.Enchantments)
	}
	remote.AddBuilding(building.BuildingTemple)
	remote.AddEnchantment(data.CityEnchantmentCursedLands, h.GetBanner())
	g.doCastSpell(p, spellbook.Spell{Name: "Dark Rituals"})
	home.AddEnchantment(data.CityEnchantmentConsecration, p.GetBanner())
	g.doCastSpell(p, spellbook.Spell{Name: "Consecration"})
	if !remote.HasEnchantment(data.CityEnchantmentDarkRituals) || remote.HasEnchantment(data.CityEnchantmentCursedLands) {
		t.Fatal("missing callback effects")
	}
	if len(g.Events) > 0 || g.Model.Plane != data.PlaneArcanus {
		t.Fatal("human UI disturbed")
	}
}
func TestRivalCurseRespectsKnowledgeAndWards(t *testing.T) {
	g, h, p, n := conquestFixture()
	fort := conquestTown(h, 1, true)
	target := conquestTown(h, 2, false)
	target.Plane = data.PlaneMyrror
	conquestTown(n, 3, true)
	s := spellbook.Spell{Name: "Famine", Magic: data.DeathMagic, CastCost: 100}
	p.DeclareWar(h)
	if ai.EnemyTown(p, g.Model, s) != nil {
		t.Fatal("unknown towns")
	}
	p.ExploreFogSquare(2, 1, 2, data.PlaneMyrror)
	p.ExploreFogSquare(2, 1, 2, data.PlaneArcanus)
	if ai.EnemyTown(p, g.Model, s) != fort {
		t.Fatal("strongest target")
	}
	fort.AddEnchantment(data.CityEnchantmentDeathWard, h.GetBanner())
	g.doCastSpell(p, s)
	if !target.HasEnchantment(data.CityEnchantmentFamine) || ai.EnemyTown(p, g.Model, s) != nil {
		t.Fatal("duplicate or protected")
	}
	if _, ok := (<-g.Events).(*GameEventNotice); !ok || g.Model.Plane != data.PlaneArcanus {
		t.Fatal("should notify without moving camera")
	}
}

func TestCounteredCurseReaction(t *testing.T) {
	for _, charismatic := range []bool{false, true} {
		g, h, p, _ := conquestFixture()
		if charismatic {
			h.Wizard.Retorts = []data.Retort{data.RetortCharismatic}
		}
		g.Model.Settings.Difficulty = data.DifficultyAverage
		p.Personality = player.Ruthless
		p.AwarePlayer(h)
		h.AwarePlayer(p)
		r, _ := p.GetDiplomaticRelation(h)
		r.VisibleRelation = 0
		c := conquestTown(p, 1, false)
		h.LiftFogSquare(c.X, c.Y, 1, c.Plane)
		c.AddEnchantment(data.CityEnchantmentDeathWard, p.GetBanner())
		c.AddEnchantment(data.CityEnchantmentConsecration, p.GetBanner())
		g.doCastSpell(h, spellbook.Spell{Name: "Famine", Magic: data.DeathMagic, CastCost: 200})
		if len(g.Events) != 1 {
			t.Fatal("missing target prompt")
		}
		choose := (<-g.Events).(*GameEventSelectLocationForSpell)
		choose.SelectedFunc(nil, c.X, c.Y)
		want := -5
		if charismatic {
			want = -2
		}
		if c.HasEnchantment(data.CityEnchantmentFamine) || r.VisibleRelation != want || len(g.Events) != 1 {
			t.Fatalf("blocked curse, charismatic %t, relation %d, events %d", charismatic, r.VisibleRelation, len(g.Events))
		}
		if got := (<-g.Events).(*GameEventNotice).Message; got != "Consecration and Death Ward stopped Famine at Tower." {
			t.Fatal(got)
		}
	}
}

func TestEvilPresenceRepick(t *testing.T) {
	g, h, p, _ := conquestFixture()
	c := conquestTown(p, 1, false)
	p.Wizard.Books = []data.WizardBook{{Magic: data.DeathMagic, Count: 1}}
	p.AwarePlayer(h)
	r, _ := p.GetDiplomaticRelation(h)
	before := *r
	c.AddEnchantment(data.CityEnchantmentConsecration, p.GetBanner())
	s := spellbook.Spell{Name: "Evil Presence", Magic: data.DeathMagic, CastCost: 100}
	g.doCastSpell(h, s)
	if len(g.Events) != 1 {
		t.Fatal("expected target selection")
	}
	choice := (<-g.Events).(*GameEventSelectLocationForSpell)
	choice.SelectedFunc(nil, c.X, c.Y)
	if len(g.Events) != 2 || c.HasEnchantment(data.CityEnchantmentEvilPresence) || *r != before {
		t.Fatal("invalid target consumed a curse or damaged relations")
	}
	if !strings.Contains((<-g.Events).(*GameEventNotice).Message, "Death books") {
		t.Fatal("missing explanation")
	}
	next := (<-g.Events).(*GameEventSelectLocationForSpell)
	if next.Spell != s || next.Player != h || next.LocationType != LocationTypeEnemyCity {
		t.Fatal("wrong repick")
	}
}

func TestClassicAITownWardFilters(t *testing.T) {
	g, h, p, _ := conquestFixture()
	c := conquestTown(h, 1, false)
	p.DeclareWar(h)
	p.LiftFogSquare(c.X, c.Y, 1, c.Plane)
	quake := spellbook.Spell{Name: "Earthquake", Magic: data.NatureMagic}
	evil := spellbook.Spell{Name: "Evil Presence", Magic: data.DeathMagic}
	c.AddEnchantment(data.CityEnchantmentNatureWard, h.GetBanner())
	if ai.EnemyTown(p, g.Model, quake) != c || ai.EnemyTown(p, g.Model, evil) != nil {
		t.Fatal("rival rejected Nature Ward or targeted a ruler without Death books")
	}
	h.Wizard.Books = []data.WizardBook{{Magic: data.DeathMagic, Count: 1}}
	c.AddEnchantment(data.CityEnchantmentChaosWard, h.GetBanner())
	if ai.EnemyTown(p, g.Model, quake) != nil || ai.EnemyTown(p, g.Model, evil) != c {
		t.Fatal("rival ignored Chaos Ward or rejected a ruler with Death books")
	}
}

func TestTownCounterVisibility(t *testing.T) {
	m, n, _ := raidWorld()
	g := &Game{Model: m, Events: make(chan GameEvent, 5)}
	h := m.GetHumanPlayer()
	c := n.GetCities()[0]
	c.AddBuilding(building.BuildingShrine)
	m.ArcanusMap.SetBonus(1, 4, data.BonusNightshade)
	s := spellbook.Spell{Name: "Black Wind", Magic: data.DeathMagic}
	// A zero-cost order makes Nightshade certain. Exploring the town is
	// insufficient to reveal current protections or unscouted deposits.
	h.ExploreFogSquare(c.X, c.Y, 2, c.Plane)
	for stage, want := range []string{"The spell Black Wind has fizzled.", "Local defenses stopped Black Wind at Town.", "Nightshade stopped Black Wind at Town.", "Consecration, Death Ward and Nightshade stopped Black Wind at Town."} {
		switch stage {
		case 1:
			h.ArcanusFog[c.X][c.Y] = data.FogTypeVisible
		case 2:
			h.ArcanusFog[1][4] = data.FogTypeVisible
		case 3:
			c.AddEnchantment(data.CityEnchantmentConsecration, n.GetBanner())
			c.AddEnchantment(data.CityEnchantmentDeathWard, n.GetBanner())
		}
		if !g.townBlocksSpell(h, c, s, 0) || len(g.Events) != 1 {
			t.Fatalf("stage %d check", stage)
		}
		if got := (<-g.Events).(*GameEventNotice).Message; got != want {
			t.Errorf("stage %d got %q, want %q", stage, got, want)
		}
	}
}

func TestTownCounterDefenderNotices(t *testing.T) {
	g, h, p, _ := conquestFixture()
	c := conquestTown(h, 1, false)
	c.AddEnchantment(data.CityEnchantmentConsecration, h.GetBanner())
	c.AddEnchantment(data.CityEnchantmentSorceryWard, h.GetBanner())
	for name, realm := range map[string]data.MagicType{
		"Black Wind": data.DeathMagic, "Stasis": data.SorceryMagic,
		"Call the Void": data.ChaosMagic, "Raise Volcano": data.ChaosMagic, "Corruption": data.ChaosMagic,
		"Famine": data.DeathMagic, "Chaos Rift": data.ChaosMagic,
	} {
		s := spellbook.Spell{Name: name, Magic: realm}
		if !g.townBlocksSpell(p, c, s, 200) {
			t.Fatal(name, "was not blocked")
		}
		if name == "Famine" || name == "Chaos Rift" {
			if len(g.Events) != 0 {
				t.Fatal(name, "disclosed a countered curse")
			}
			continue
		}
		if len(g.Events) != 1 || !strings.Contains((<-g.Events).(*GameEventNotice).Message, name) {
			t.Fatal(name, "defender feedback")
		}
	}
}

func TestConsecrationOnCastAndEachMonth(t *testing.T) {
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		g, h, p, _ := turnWorld()
		// Make the rival choose Consecration deterministically.
		h.Wizard.Books = []data.WizardBook{{Magic: data.DeathMagic, Count: 7}, {Magic: data.ChaosMagic, Count: 4}}
		h.OpeningRealms = player.InitialRealms(h.Wizard)
		g.Model.TurnNumber = 80
		c := p.GetCities()[0]
		c.Plane = plane
		c.AddBuilding(building.BuildingFortress)
		world := g.GetMap(plane)
		for pass := range 2 {
			for x := -2; x <= 3; x++ {
				for y := -2; y <= 2; y++ {
					world.SetCorruption(world.WrapX(c.X+x), c.Y+y)
				}
			}
			c.AddEnchantment(data.CityEnchantmentCursedLands, h.GetBanner())
			if pass == 0 {
				g.doCastSpell(p, spellbook.Spell{Name: "Consecration"})
			} else {
				g.advanceCities(p)
			}
			if !c.HasEnchantment(data.CityEnchantmentConsecration) || c.HasEnchantment(data.CityEnchantmentCursedLands) {
				t.Errorf("curse survived pass %d on %v", pass, plane)
			}
			for x := -2; x <= 3; x++ {
				for y := -2; y <= 2; y++ {
					if world.HasCorruption(world.WrapX(c.X+x), c.Y+y) != (x == 3) {
						t.Fatalf("wrong cleanup on %v pass %d at offset (%d,%d)", plane, pass, x, y)
					}
				}
			}
		}
	}
}
