package combat

import (
	"fmt"
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
	"github.com/kazzmir/master-of-magic/lib/lbx"
	"github.com/kazzmir/master-of-magic/lib/set"
)

// Test the same model loop as Run, including the turns after the spell or
// attack resolves. Check living slots before FinishCombat retires summons.
func finishTacticalBattle(t *testing.T, m *CombatModel, label string) {
	t.Helper()
	actions := &ProxyActions{Model: m}
	spells := &ProxySpellSystem{Model: m}
	for step := 0; m.FinalState() == CombatStateRunning; step++ {
		if step > 52*MAX_TURNS {
			t.Fatalf("%s stuck on turn %d", label, m.CurrentTurn)
		}
		m.Update(spells, actions, false, 0, 0)
		for len(m.Events) > 0 {
			switch (<-m.Events).(type) {
			case *CombatSelectTargets, *CombatEventSelectTile, *CombatEventSelectUnit:
				t.Fatalf("%s requested manual targeting on turn %d", label, m.CurrentTurn)
			}
		}
		for _, army := range []*Army{m.AttackingArmy, m.DefendingArmy} {
			for _, u := range army.units {
				if m.GetUnit(u.X, u.Y) != u || u.GetHealth() <= 0 || u.GetHealth() > u.GetMaxHealth() {
					t.Fatalf("%s turn %d, %s at (%d,%d), on tile %v, HP %d/%d", label, m.CurrentTurn,
						u.Unit.GetName(), u.X, u.Y, m.GetUnit(u.X, u.Y) == u, u.GetHealth(), u.GetMaxHealth())
				}
			}
		}
	}
}

func TestRetailTacticalRoster(t *testing.T) {
	root := os.Getenv("MOM_DATA")
	if root == "" || testing.Short() {
		t.Skip("set MOM_DATA and run without -short for tactical battles")
	}
	all, err := spellbook.ReadSpellsFromCache(lbx.CacheFromPath(root))
	if err != nil {
		t.Fatal(err)
	}
	member := func(i int, plane data.Plane) units.StackUnit {
		raw := units.AllUnits[i%len(units.AllUnits)]
		for _, kind := range hero.AllHeroTypes() {
			if raw.Equals(kind.GetUnit()) {
				return hero.MakeHeroSimple(kind)
			}
		}
		return units.MakeOverworldUnit(raw, 1, 1, plane)
	}
	sites := []ZoneEncounter{ZoneChaosNode, ZoneNatureNode, ZoneSorceryNode}
	for i, lead := range units.AllUnits {
		plane := data.PlaneArcanus
		if i%2 == 1 {
			plane = data.PlaneMyrror
		}
		z := ZoneType{Site: &BattleSite{Hills: i%3 == 0, Forest: i%3 == 1}}
		switch location := i % 5; location {
		case 0:
			z.City = &city.City{Buildings: set.NewSet(building.BuildingCityWalls), Enchantments: set.MakeSet[city.Enchantment]()}
		case 1, 2, 3:
			z.Encounter = sites[location-1]
		}
		var armies [2]*Army
		for side, banner := range []data.BannerType{data.BannerBlue, data.BannerRed} {
			p := makeTestCombatPlayer(false)
			p.Wizard.Banner, p.Mana = banner, 500
			if i%3 != 0 {
				for _, s := range all.CombatSpells(z.City != nil).Spells {
					if s.Valid() && (s.Index+i+2*side)%7 == 0 {
						p.KnownSpells.AddSpell(s)
					}
				}
			}
			a := &Army{Player: p}
			for slot := range 1 + i%data.MaxUnitsInStack {
				a.AddUnit(member(i+51*side+17*slot, plane))
			}
			armies[side] = a
		}
		m := MakeCombatModel(all, armies[1], armies[0], CombatLandscapeGrass, plane, z, z.GetMagic(),
			i%60, i/9, make(chan CombatEvent, 1024), nil)
		for _, a := range armies {
			a.ManaPool, a.Range = 125, fraction.FromInt(1)
		}
		finishTacticalBattle(t, m, fmt.Sprintf("roster %d (%s)", i, lead.DisplayName()))
	}
}
