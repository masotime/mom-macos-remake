package game

import (
	"os"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/settings"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestDetectedTownScene(t *testing.T) {
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	for _, tc := range []struct {
		explored, enabled, detect, contact, show bool
	}{
		{false, true, true, true, false},
		{true, false, true, true, false},
		{true, true, false, true, false},
		{true, true, true, false, true},
		{true, true, true, true, true},
	} {
		g, h, other, _ := conquestFixture()
		g.Settings = settings.MakeSettings(nil)
		g.Settings.EnemySpells = tc.enabled
		other.Wizard.Name = "Sun"
		town := conquestTown(other, 2, true)
		town.Plane = data.PlaneMyrror
		if tc.explored {
			h.ExploreFogSquare(town.X, town.Y, 0, town.Plane)
		} else {
			h.LiftFogAll(data.PlaneArcanus)
		}
		if tc.detect {
			h.AddEnchantment(data.EnchantmentDetectMagic)
		}
		if tc.contact {
			h.AwarePlayer(other)
		}
		for _, name := range []string{"Wall of Fire", "Wall of Stone"} {
			g.doCastSpell(other, spellbook.Spell{Name: name})
			if !tc.show {
				if len(g.Events) != 0 {
					t.Fatalf("unseen cast reported, %+v", tc)
				}
				continue
			}
			if len(g.Events) != 1 {
				t.Fatalf("expected one town event, %d for %q", len(g.Events), name)
			}
			e, ok := (<-g.Events).(*GameEventTownSpell)
			if !ok || !e.Detected || e.Scene.Name != name || !strings.Contains(e.Caption, name) || strings.Contains(e.Caption, other.Wizard.Name) != tc.contact {
				t.Fatalf("wrong event for %+v: %+v", tc, e)
			}
			if name == "Wall of Fire" {
				if e.Scene.Before.HasEnchantment(data.CityEnchantmentWallOfFire) || !e.Scene.After.HasEnchantment(data.CityEnchantmentWallOfFire) {
					t.Error("fire must appear only on the second layer")
				}
			} else if e.Scene.Before.Buildings.Contains(building.BuildingCityWalls) || !e.Scene.After.Buildings.Contains(building.BuildingCityWalls) {
				t.Error("wall was already raised before cast")
			}
		}
		if !town.HasEnchantment(data.CityEnchantmentWallOfFire) || !town.Buildings.Contains(building.BuildingCityWalls) ||
			g.Model.Plane != data.PlaneArcanus || h.IsVisible(town.X, town.Y, town.Plane) || h.IsAwareOf(other) != tc.contact {
			t.Errorf("animation affected resolution or sight, %+v", tc)
		}
	}
}

func TestHostileTownSceneWithoutDetection(t *testing.T) {
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	g, h, other, _ := conquestFixture()
	g.Settings = settings.MakeSettings(nil)
	g.Settings.EnemySpells = false
	town := conquestTown(h, 2, true)
	other.DeclareWar(h)
	other.ExploreFogSquare(town.X, town.Y, 1, town.Plane)
	g.doCastSpell(other, spellbook.Spell{Name: "Chaos Rift", Magic: data.ChaosMagic, SpellType: 3})
	if len(g.Events) == 0 {
		t.Fatal("attack not shown")
	}
	e, ok := (<-g.Events).(*GameEventTownSpell)
	if !ok || e.Detected || e.Scene.Name != "Chaos Rift" || !e.Scene.After.HasEnchantment(data.CityEnchantmentChaosRift) {
		t.Fatalf("missing hostile animation %+v", e)
	}
	for len(g.Events) > 0 {
		if _, ok := (<-g.Events).(*GameEventRefreshUI); !ok {
			t.Fatal("duplicate report")
		}
	}
}

func TestTownSceneResolution(t *testing.T) {
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	g, h, other, _ := conquestFixture()
	c := conquestTown(h, 1, false)
	c.AddEnchantment(data.CityEnchantmentFamine, other.GetBanner())
	calls := 0
	g.applyTownSpell(h, c, spellbook.Spell{Name: "Consecration"}, data.CityEnchantmentConsecration, building.BuildingNone, func(town *city.City) bool {
		calls++
		town.RemoveEnchantments(data.CityEnchantmentFamine)
		return true
	})
	if len(g.Events) == 0 {
		t.Fatal("missing town scene")
	}
	e := (<-g.Events).(*GameEventTownSpell)
	c.Enchantments.Clear()
	if e.Caption != "You cast Consecration" || calls != 1 || !e.Scene.Before.HasEnchantment(data.CityEnchantmentFamine) || e.Scene.After.HasEnchantment(data.CityEnchantmentFamine) || !e.Scene.After.HasEnchantment(data.CityEnchantmentConsecration) {
		t.Fatal("missing pre-cast curse or post-cast blessing", e)
	}
	g.applyTownSpell(h, c, spellbook.Spell{Name: "Spell Ward"}, data.CityEnchantmentChaosWard, building.BuildingNone, noCityCallback)
	for len(g.Events) > 0 {
		if ward, ok := (<-g.Events).(*GameEventTownSpell); ok && ward.Scene.Name == "Chaos Ward" && ward.Caption == "You cast Chaos Ward" {
			return
		}
	}
	t.Fatal("ward needs the selected realm")
}

func TestTownCastMusic(t *testing.T) {
	path := os.Getenv("MOM_DATA")
	if path == "" {
		t.Skip("set MOM_DATA to check the original spell table")
	}
	spells, err := spellbook.ReadSpellsFromCache(lbx.CacheFromPath(path))
	if err != nil {
		t.Fatal(err)
	}
	for cue, names := range map[music.Song][]string{
		music.SongSummoningCircle: {"Summoning Circle"},
		music.SongWallOfFire:      {"Wall of Fire"},
		music.SongDarkRituals:     {"Wall of Darkness", "Dark Rituals", "Cloud of Shadow"},
		music.SongHeavenlyLight:   {"Heavenly Light", "Prosperity", "Altar of Battle", "Stream of Life", "Inspirations", "Astral Gate", "Consecration"},
		music.SongWallOfStone:     {"Wall of Stone", "Nature's Eye", "Earthquake", "Gaia's Blessing", "Move Fortress", "Earth Gate"},
		music.SongSpellWard:       {"Spell Ward", "Flying Fortress"},
		music.SongChaosRift:       {"Chaos Rift"},
		music.SongEvilPresence:    {"Evil Presence", "Famine", "Cursed Lands", "Pestilence"},
	} {
		for _, name := range names {
			s := spells.FindByName(name)
			if s.Name != name || townSong(s) != cue {
				t.Errorf("track for %s was %d, want %d", name, townSong(s), cue)
			}
		}
	}
}

func TestDetectedEarthquakeDoesNotRevealGarrison(t *testing.T) {
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	g, h, rival, n := conquestFixture()
	c := conquestTown(n, 1, false)
	c.Outpost = true
	c.Population = 300
	h.ExploreFogSquare(c.X, c.Y, 0, c.Plane)
	h.AddEnchantment(data.EnchantmentDetectMagic)
	g.strikeTown(rival, n, c, spellbook.Spell{Name: "Earthquake", Magic: data.NatureMagic})
	if len(g.Events) != 1 || n.OwnsCity(c) {
		t.Fatal("expected a single scene for the destroyed outpost")
	}
	e, ok := (<-g.Events).(*GameEventTownSpell)
	if !ok || !e.Detected || !e.Scene.HideResidents || e.Scene.Name != "Earthquake" || e.Scene.After == nil {
		t.Fatalf("unexpected earthquake report %#v", e)
	}
}
