package game

import (
	"errors"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/settings"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestWorldMagicAlwaysAnnounced(t *testing.T) {
	g, _, p, _ := conquestFixture()
	g.Settings = settings.MakeSettings(nil)
	g.Settings.EnemySpells = false
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	frames, effects := 0, 0
	g.Events <- &GameEventCastGlobalEnchantment{Player: p, Enchantment: data.DeathWish, After: func() { effects++ }}
	g.ProcessEvents(func() error { frames++; return errors.New("stop after first frame") })
	if frames != 1 || effects != 1 || len(g.Drawers) != 0 || len(g.hd.layers) != 0 {
		t.Fatal(frames, effects, len(g.Drawers), len(g.hd.layers))
	}
}

func TestDetectTownAndSummon(t *testing.T) {
	for _, tc := range []struct {
		vision, contact, detect, enabled, town, summon bool
	}{
		{true, false, true, true, true, false},
		{false, true, true, true, false, true},
		{true, true, false, true, false, false},
		{true, true, true, false, false, false},
		{true, true, true, true, true, true},
	} {
		g, h, p, _ := conquestFixture()
		g.Settings = settings.MakeSettings(nil)
		g.Settings.EnemySpells = tc.enabled
		p.Wizard.Name = "Sol"
		c := conquestTown(p, 2, true)
		c.Plane = data.PlaneMyrror
		if tc.vision {
			h.ExploreFogSquare(c.X, c.Y, 0, c.Plane)
		} else {
			h.LiftFogAll(data.PlaneArcanus)
		}
		if tc.contact {
			h.AwarePlayer(p)
		}
		if tc.detect {
			h.AddEnchantment(data.EnchantmentDetectMagic)
		}
		for _, name := range []string{"Wall of Stone", "Prosperity"} {
			g.doCastSpell(p, spellbook.Spell{Name: name})
			if (len(g.Events) == 1) != tc.town {
				t.Fatal(name, tc, len(g.Events))
			}
			if tc.town {
				e, ok := (<-g.Events).(*GameEventScroll)
				if !ok || !strings.Contains(e.Text, name) || !strings.Contains(e.Text, c.Name) || strings.Contains(e.Text, p.Wizard.Name) != tc.contact {
					t.Fatal(tc, e)
				}
			}
		}
		if !c.HasEnchantment(data.CityEnchantmentProsperity) || g.CastingDetectableByHuman(p) != tc.summon || h.IsVisible(c.X, c.Y, c.Plane) || h.IsAwareOf(p) != tc.contact || g.Model.Plane != data.PlaneArcanus {
			t.Fatal(tc)
		}
	}
}

func TestReportsRespectSight(t *testing.T) {
	g, h, p, _ := conquestFixture()
	g.Settings = settings.MakeSettings(nil)
	pos := data.PlanePoint{X: 2, Y: 1, Plane: data.PlaneMyrror}
	test := func(name string, want bool) {
		t.Helper()
		g.reportMapSpell(p, spellbook.Spell{Name: name}, pos)
		if (len(g.Events) > 0) != want {
			t.Fatal(name, want)
		}
		if want {
			<-g.Events
		}
	}
	test("Raise Volcano", false)
	h.ExploreFogSquare(pos.X, pos.Y, 0, pos.Plane)
	test("Transmute", false)
	test("Enchant Road", true)
	test("Raise Volcano", true)
	h.AddEnchantment(data.EnchantmentDetectMagic)
	test("Transmute", true)
	test("Ice Storm", false)
	test("Black Wind", false)
	h.LiftFogSquare(pos.X, pos.Y, 0, pos.Plane)
	test("Ice Storm", true)
	test("Black Wind", true)
	test("Earth Lore", false)
	g.Settings.EnemySpells = false
	test("Ice Storm", false)
	test("Corruption", false)
	test("Black Wind", true)
}

func TestTownRadiusSpellReport(t *testing.T) {
	m, p, _ := raidWorld()
	p.Wizard.Banner = data.BannerGreen
	g := &Game{Model: m, Events: make(chan GameEvent, 4), Settings: settings.MakeSettings(nil)}
	g.Settings.EnemySpells = false
	h := m.GetHumanPlayer()
	c := h.GetCities()[0]
	c.X = 0
	h.AwarePlayer(p)
	for _, x := range []int{11, 12} {
		pos := data.PlanePoint{X: x, Y: c.Y + 2, Plane: c.Plane}
		g.reportMapSpell(p, spellbook.Spell{Name: "Corruption"}, pos)
		if x == 11 && len(g.Events) != 0 {
			t.Fatal("reported distant attack")
		}
		pos.Plane = pos.Plane.Opposite()
		g.reportMapSpell(p, spellbook.Spell{Name: "Corruption"}, pos)
	}
	if len(g.Events) != 1 {
		t.Fatal(len(g.Events))
	}
	event := (<-g.Events).(*GameEventScroll)
	if !strings.Contains(event.Text, c.Name) || !strings.Contains(event.Text, "(12, 6)") || h.IsTileExplored(12, 6, c.Plane) {
		t.Fatal(event)
	}
}

func TestDetectUnitSpell(t *testing.T) {
	for _, tc := range []struct {
		name                                                    string
		contact, detect, enabled, sight, invisible, watch, want bool
	}{
		{"known", true, true, true, true, false, false, true},
		{"stranger", false, true, true, true, false, false, true},
		{"explored only", true, true, true, false, false, false, false},
		{"invisible beside visible", true, true, true, true, true, false, false},
		{"no detection", true, false, true, true, false, false, false},
		{"muted", true, true, false, true, false, false, false},
		{"watch", true, true, true, true, false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, h, p, _ := conquestFixture()
			g.WatchMode = tc.watch
			p.Wizard.Name = "Raven"
			g.Settings = settings.MakeSettings(nil)
			g.Settings.EnemySpells = tc.enabled
			if tc.contact {
				h.AwarePlayer(p)
			}
			if tc.detect {
				h.AddEnchantment(data.EnchantmentDetectMagic)
			}
			const z = data.PlaneMyrror
			h.LiftFogAll(data.PlaneArcanus)
			h.ExploreFogSquare(2, 1, 0, z)
			if tc.sight {
				h.LiftFogSquare(2, 1, 0, z)
			}
			target := p.AddUnit(units.MakeOverworldUnitFromUnit(units.OrcSwordsmen, 2, 1, z, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
			p.AddUnit(units.MakeOverworldUnitFromUnit(units.OrcSpearmen, 2, 1, z, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
			if tc.invisible {
				target.AddEnchantment(data.UnitEnchantmentInvisibility)
			}
			p.CastingSpellTarget = target
			spell := spellbook.Spell{Name: "Chaos Channels", Magic: data.ChaosMagic}
			g.doCastSpell(p, spell)
			if units.AcceptsOverlandSpell(target, spell) {
				t.Fatal("missed the actual mutation")
			}
			if (len(g.Events) == 1) != tc.want || len(g.Events) > 1 || h.IsAwareOf(p) != tc.contact || h.IsVisible(2, 1, z) != tc.sight || g.Model.Plane != data.PlaneArcanus {
				t.Fatal("changed sight, contact, plane or report count", len(g.Events))
			}
			if tc.want {
				e, ok := (<-g.Events).(*GameEventUnitSpell)
				if !ok || e.Target != "Orc Swordsmen" || e.Portrait != units.OrcSwordsmen.GetId() || e.Pos.Plane != z || e.Animation != 2 || e.Spell != spell || strings.Contains(e.caption(), "Raven") != tc.contact {
					t.Fatal(e)
				}
			}
		})
	}
}

func TestDetectedUnitBox(t *testing.T) {
	field := new(hdView).mapRect()
	var world Overworld
	for _, x := range []int{field.Min.X, field.Dx()/2 - 75, field.Max.X - 150} {
		for _, y := range []int{field.Min.Y, 700, field.Max.Y - 135} {
			tile := bounds(x, y, 150, 135)
			for _, width := range []int{580, 850} {
				box := world.detectedUnitBox(field, tile, data.PlanePoint{}, width)
				cy := (tile.Min.Y + tile.Max.Y) / 2
				if !box.In(field) || box.Overlaps(tile.Inset(-tile.Dx()/2)) || cy-21 < box.Min.Y || cy+21 >= box.Max.Y {
					t.Errorf("notice %v does not fit beside tile %v", box, tile)
				}
			}
		}
	}
}

func TestDetectedUnitBoxRespectsSightAcrossSeam(t *testing.T) {
	g, h, rival, _ := conquestFixture()
	g.Model.ArcanusMap = &maplib.Map{Map: terrain.MakeMap(6, 6)}
	pos := data.PlanePoint{X: 5, Y: 1, Plane: data.PlaneArcanus}
	field, tile := g.hd.mapRect(), bounds(975, 700, 150, 135)
	onRight := func() bool {
		world := g.currentOverworld()
		return world.detectedUnitBox(field, tile, pos, 650).Min.X > tile.Max.X
	}
	city := conquestTown(rival, 0, false)
	rival.AddUnit(units.MakeOverworldUnitFromUnit(units.OrcSpearmen, 4, 1, pos.Plane, rival.GetBanner(), rival.MakeExperienceInfo(), rival.MakeUnitEnchantmentProvider()))
	if !onRight() {
		t.Fatal("an undiscovered town affected the notice")
	}
	h.ExploreFogSquare(city.X, city.Y, 0, pos.Plane)
	if onRight() {
		t.Fatal("covered an explored town to avoid a hidden army")
	}
	h.LiftFogSquare(4, 1, 0, pos.Plane)
	if !onRight() {
		t.Fatal("visible stack did not count when choosing between sides")
	}
}

func TestDetectUsesVisibilityBeforeInvisibility(t *testing.T) {
	g, h, p, _ := conquestFixture()
	h.AddEnchantment(data.EnchantmentDetectMagic)
	u := p.AddUnit(units.MakeOverworldUnitFromUnit(units.OrcSwordsmen, 2, 1, data.PlaneArcanus, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
	h.LiftFogAll(data.PlaneArcanus)
	p.CastingSpellTarget = u
	g.doCastSpell(p, spellbook.Spell{Name: "Invisiblity", Magic: data.SorceryMagic})
	if !u.IsInvisible() || len(g.Events) != 1 {
		t.Fatal("should see disappearance")
	}
	e := (<-g.Events).(*GameEventUnitSpell)
	if e.Target != "Orc Swordsmen" || e.Spell.DisplayName() != "Invisibility" {
		t.Fatal(e)
	}
}

func TestDetectRecallOnlyShowsOrigin(t *testing.T) {
	g, h, p, _ := conquestFixture()
	home := conquestTown(p, 4, true)
	h.AddEnchantment(data.EnchantmentDetectMagic)
	u := p.AddUnit(units.MakeOverworldUnitFromUnit(units.OrcSwordsmen, 2, 1, data.PlaneMyrror, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
	h.LiftFogSquare(2, 1, 0, data.PlaneMyrror)
	p.CastingSpellTarget = u
	g.doCastSpell(p, spellbook.Spell{Name: "Word of Recall", Magic: data.SorceryMagic})
	if len(g.Events) != 1 || u.GetX() != home.X || u.GetPlane() != home.Plane {
		t.Fatal("recall or report count")
	}
	e := (<-g.Events).(*GameEventUnitSpell)
	if e.Pos != (data.PlanePoint{X: 2, Y: 1, Plane: data.PlaneMyrror}) || h.IsTileExplored(home.X, home.Y, home.Plane) {
		t.Fatal("recall revealed arrival", e)
	}
}
