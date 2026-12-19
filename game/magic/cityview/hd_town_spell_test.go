package cityview

import (
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

func TestTownCastCatalog(t *testing.T) {
	if townShader() == nil {
		t.Fatal("town cast shader did not compile")
	}
	seen := map[townEffect]string{}
	check := func(name string) {
		style := townEffects[name]
		if style.mode == 0 || style.light == 0 {
			t.Errorf("no cast for %q", name)
		}
		if other, found := seen[style]; found {
			t.Errorf("%s indistinguishable from %s", name, other)
		}
		seen[style] = name
	}
	for e := data.CityEnchantmentNone + 1; e <= data.CityEnchantmentWallOfFire; e++ {
		check(e.Name())
	}
	for _, spell := range []string{"Move Fortress", "Summoning Circle", "Wall of Stone", "Earthquake"} {
		check(spell)
	}
}

func TestTownCastStablePlots(t *testing.T) {
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	c := city.MakeCity("Port", 5, 5, data.RaceHighMen, nil, productionValley{}, productionValley{}, recruitTown{})
	c.AddBuilding(building.BuildingBarracks)
	for e, b := range building.EnchantmentBuildings() {
		after := TownSnapshot(c)
		after.AddEnchantment(e, data.BannerBlue)
		r := (&TownSpell{Before: c, After: after, Building: b, Name: e.Name()}).renderer()
		if len(r.earlier) == 0 || len(r.later) != len(r.earlier)+1 || c.HasEnchantment(e) {
			t.Errorf("bad %v before/after plots", e.Name())
		}
		for _, s := range r.earlier {
			if s.Building == b || !slices.Contains(r.later, s) {
				t.Errorf("%v jumped at %s", s, e.Name())
			}
		}
	}
	after := TownSnapshot(c)
	after.AddBuilding(building.BuildingFortress)
	after.AddBuilding(building.BuildingSummoningCircle)
	r := (&TownSpell{Before: c, After: after, Building: building.BuildingFortress, Name: "Move Fortress"}).renderer()
	if len(r.later) != len(r.earlier)+2 {
		t.Fatal("fortress or circle was already visible")
	}
	destroyed := TownSnapshot(after)
	destroyed.RemoveBuilding(building.BuildingBarracks)
	r = (&TownSpell{Before: after, After: destroyed, Name: "Earthquake"}).renderer()
	rubble := 0
	for i, s := range r.later {
		if s.Point != r.earlier[i].Point || r.earlier[i].IsRubble {
			t.Errorf("unstable plot %v", s)
		}
		if s.IsRubble {
			rubble++
			if s.Building != building.BuildingBarracks {
				t.Error("surviving building in ruins")
			}
		}
	}
	if rubble != 1 {
		t.Errorf("lost %d plots, want 1", rubble)
	}
}

func TestTownCastOutpost(t *testing.T) {
	c := city.MakeCity("Camp", 1, 1, data.RaceHighMen, nil, productionValley{}, productionValley{}, recruitTown{})
	c.Outpost = true
	c.Population = 300
	scene := TownSpell{Before: c, After: TownSnapshot(c), Name: "Earthquake"}
	r := scene.renderer()
	if len(r.earlier) != 3 || len(r.later) != 3 || !r.later[0].IsRubble {
		t.Fatal("expected exactly the outpost's three houses to collapse")
	}
	scene.HideResidents = true
	r = scene.renderer()
	if len(r.earlier)+len(r.later) != 0 {
		t.Fatal("outpost houses visible through fog")
	}
}
