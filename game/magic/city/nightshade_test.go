package city

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

func TestNightshadeChangesWithoutAdvancingTurn(t *testing.T) {
	area := makeScenarioMap()
	a, b := area[image.Pt(0, 1)].Extras, area[image.Pt(2, 0)].Extras
	for _, m := range []map[maplib.ExtraKind]maplib.ExtraTile{a, b} {
		m[maplib.ExtraKindBonus] = &maplib.ExtraBonus{Bonus: data.BonusNightshade}
	}
	c := MakeCity("Town", 4, 5, data.RaceOrc, nil, &Catchment{Map: area}, &NoCities{}, &NoReign{})
	check := func(usable, dead, strength int) {
		t.Helper()
		n := c.Nightshade()
		if n.Usable != usable || n.Corrupted != dead || n.Strength() != strength || c.EffectiveNightshade()*100 != strength {
			t.Fatalf("nightshade %+v, expected %d usable, %d corrupted, strength %d", n, usable, dead, strength)
		}
		// A zero-cost check succeeds whenever any protection is active.
		if c.CheckSpellCounters(spellbook.Spell{Magic: data.DeathMagic}, 0, nil).Nightshade != (strength > 0) {
			t.Fatal("defense and status disagree")
		}
	}
	c.Buildings.Insert(building.BuildingLibrary)
	check(2, 0, 0)
	c.Buildings.Insert(building.BuildingShrine)
	check(2, 0, 200)
	c.Buildings.Insert(building.BuildingSagesGuild)
	check(2, 0, 200)
	a[maplib.ExtraKindCorruption] = &maplib.ExtraCorruption{}
	check(1, 1, 100)
	b[maplib.ExtraKindCorruption] = &maplib.ExtraCorruption{}
	check(0, 2, 0)
	delete(a, maplib.ExtraKindCorruption)
	c.Buildings.Remove(building.BuildingShrine)
	check(1, 1, 100)
	c.Buildings.Remove(building.BuildingSagesGuild)
	check(1, 1, 0)
	c.Buildings.Insert(building.BuildingAnimistsGuild)
	c.Outpost = true
	check(0, 0, 0)
	c.Outpost = false
	check(1, 1, 100)
}
