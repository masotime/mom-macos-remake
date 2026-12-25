package maplib

import (
	"encoding/json"
	"image"
	"math/rand/v2"
	"reflect"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func encounterDice(t *testing.T, values ...int) func(int) int {
	return func(n int) int {
		t.Helper()
		if len(values) == 0 || values[0] < 0 || values[0] >= n {
			t.Fatalf("expected another roll in [0,%d), remaining %v", n, values)
		}
		v := values[0]
		values = values[1:]
		return v
	}
}

func TestLifeGuardExcludesTorin(t *testing.T) {
	// Both the Chosen and Angels fit. The search starts after the heroes.
	best := pickGuard(units.UnitsByRealm(data.LifeMagic), 700, 4, units.UnitNone, func(int) int { return 0 })
	if !best.Equals(units.Angel) {
		t.Errorf("life guard = %v, want Angel", best.Name)
	}
}

func TestGuardSearchCutoff(t *testing.T) {
	for _, firstFit := range []int{199, 200, 201} {
		calls := 0
		roll := func(n int) int {
			calls++
			if calls >= firstFit {
				return 0
			}
			return n - 1
		}
		guard := pickGuard([]units.Unit{units.EarthElemental}, 200, 4, units.UnitNone, roll)
		if calls != min(firstFit, 200) || guard.IsNone() != (firstFit >= 200) {
			t.Errorf("first fit %d got %v after %d attempts", firstFit, guard.Name, calls)
		}
	}
	calls := 0
	pickGuard(nil, 1, 4, units.UnitNone, func(int) int {
		calls++
		return 0
	})
	if calls != 200 {
		t.Errorf("empty roster used %d rolls, want 200", calls)
	}
}

func TestGuardianBudget(t *testing.T) {
	low := func(int) int { return 0 }
	e := populateEncounter(EncounterTypeNatureNode, data.DifficultyHard, data.PlaneArcanus, 70, low)
	if len(e.Units) != 0 || e.Budget != 50 {
		t.Fatal("strict price limit, minimum loot", e)
	}
	e = populateEncounter(EncounterTypeNatureNode, data.DifficultyHard, data.PlaneArcanus, 200, low)
	if len(e.Units) != 1 || !e.Units[0].Equals(units.EarthElemental) || e.Budget != 80 {
		t.Fatal("elemental strategic value", e)
	}
	// 600 / 2 -> cockatrices, minus one. Secondary takes a different type.
	e = populateEncounter(EncounterTypeNatureNode, data.DifficultyHard, data.PlaneArcanus, 600, encounterDice(t, 1, 0, 0, 50, 0, 19, 0, 19, 0, 19))
	if len(e.Units) != 2 || !e.Units[0].Equals(units.Cockatrices) || !e.Units[1].Equals(units.GiantSpiders) || e.Budget != 375 {
		t.Fatal("half secondary credit", e)
	}
	e = populateEncounter(EncounterTypeSorceryNode, data.DifficultyHard, data.PlaneMyrror, 51, low)
	if len(e.Units) != 1 || !e.Units[0].Equals(units.PhantomWarrior) {
		t.Fatal("island or repeated primary", e.Units)
	}
	for _, d := range []data.DifficultySetting{data.DifficultyIntro, data.DifficultyAverage, data.DifficultyHard, data.DifficultyImpossible} {
		for range 200 {
			e = populateEncounter(EncounterTypeChaosNode, d, data.PlaneMyrror, 9000, rand.IntN)
			if len(e.Units) > 9 || e.Budget < 50 || len(e.Treasure.Items) > 3 {
				t.Fatal("overfull site", e)
			}
			if len(e.Units) == 9 && e.Units[8].Equals(e.Units[0]) {
				t.Fatal("nine primary guards")
			}
		}
	}
}

func TestHoardRolls(t *testing.T) {
	for _, c := range []struct {
		budget int
		site   EncounterType
		rolls  []int
		want   TreasurePlan
	}{
		// Too expensive item, prisoner, spell and book rolls leave the budget intact.
		{50, EncounterTypeCave, []int{4, 9, 11, 1, 13, 3, 1, 19}, TreasurePlan{Gold: 50}},
		{460, EncounterTypeCave, []int{0, 19, 0, 1, 2, 19}, TreasurePlan{Gold: 220, Mana: 60}},
		{400, EncounterTypeDungeon, []int{9}, TreasurePlan{Prisoner: true}},
		{1359, EncounterTypeCave, []int{4, 0, 7, 0, 8, 26}, TreasurePlan{Items: []int{400, 400, 550}}},
		{250, EncounterTypeCave, []int{10, 1, 12, 0}, TreasurePlan{SpellRank: 3}},
		{50, EncounterTypePlaneTower, []int{3}, TreasurePlan{SpellRank: 4}},
		{50, EncounterTypePlaneTower, []int{0, 0, 19}, TreasurePlan{SpellRank: 1, Gold: 100}},
		{1200, EncounterTypeCave, []int{0, 9, 13, 0}, TreasurePlan{Picks: 1}},
		{2400, EncounterTypeCave, []int{6, 0, 14, 3}, TreasurePlan{Picks: 2}},
	} {
		p := rollTreasure(c.site, c.budget, encounterDice(t, c.rolls...))
		if !reflect.DeepEqual(*p, c.want) {
			t.Errorf("%d got %+v want %+v", c.budget, *p, c.want)
		}
	}
}

func TestEncounterRoundTrip(t *testing.T) {
	e := makeEncounter(EncounterTypePlaneTower, data.DifficultyAverage, false, data.PlaneArcanus)
	e.Slot = 8
	e.Treasure = &TreasurePlan{Gold: 110, Mana: 40, SpellRank: 2, Prisoner: true, Items: []int{400, 800}}
	wire, err := json.Marshal(e.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err = json.Unmarshal(wire, &raw); err != nil {
		t.Fatal(err)
	}
	restored := e.Reconstruct(raw, nil)
	if restored.Slot != e.Slot || !reflect.DeepEqual(restored.RollLegacyTreasure(), e.Treasure) || len(restored.Units) != len(e.Units) {
		t.Fatalf("hoard changed: %+v", restored)
	}
	delete(raw, "treasure")
	delete(raw, "lair_slot")
	old := e.Reconstruct(raw, nil)
	first := old.RollLegacyTreasure()
	if old.Slot != 0 || old.RollLegacyTreasure() != first {
		t.Fatal("rerolled old hoard")
	}
}

func TestScoutedAndFoughtGuards(t *testing.T) {
	a, b := nodeOwner(data.BannerBlue), nodeOwner(data.BannerGreen)
	e := &ExtraEncounter{Type: EncounterTypePlaneTower, Units: []units.Unit{units.Wraith, units.Wraith, units.Ghoul}}
	report := func(w Wizard, want ...string) {
		t.Helper()
		if got := e.GuardReport(w); !reflect.DeepEqual(got, want) {
			t.Fatal(w, got, want)
		}
	}
	report(a, "Unexplored")
	e.Scout(a, false)
	report(a, units.Wraith.Name)
	e.Scout(a, true)
	e.Scout(a, false)
	e.Scout(b, false)
	report(a, units.Wraith.Name, units.Ghoul.Name)
	report(b, units.Wraith.Name)
	buf, err := json.Marshal(e.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err = json.Unmarshal(buf, &raw); err != nil {
		t.Fatal(err)
	}
	wizards := []Wizard{b, a}
	e = e.Reconstruct(raw, wizards)
	report(a, units.Wraith.Name, units.Ghoul.Name)
	report(b, units.Wraith.Name)
	e.Units = e.Units[2:]
	report(a, units.Ghoul.Name)
	e.Units = nil
	report(a, "Empty")
	delete(raw, "fought_by")
	e = e.Reconstruct(raw, wizards)
	report(a, units.Wraith.Name)
}

func TestUnnumberedAndClearedEncounters(t *testing.T) {
	a := &Map{Plane: data.PlaneArcanus, ExtraMap: make(map[image.Point]map[ExtraKind]ExtraTile)}
	b := &Map{Plane: data.PlaneMyrror, ExtraMap: make(map[image.Point]map[ExtraKind]ExtraTile)}
	add := func(m *Map, x int, kind EncounterType, slot int) *ExtraEncounter {
		e := &ExtraEncounter{Type: kind, Slot: slot}
		m.ExtraMap[image.Pt(x, 1)] = map[ExtraKind]ExtraTile{ExtraKindEncounter: e}
		return e
	}
	tower := add(b, 3, EncounterTypePlaneTower, 0)
	node := add(a, 1, EncounterTypeChaosNode, 0)
	high := add(a, 7, EncounterTypeRuins, 2)
	low := add(a, 2, EncounterTypeRuins, 2)
	next := add(b, 8, EncounterTypeRuins, 0)
	records := IndexEncounters(a, b)
	if len(records) != EncounterSlots || tower.Slot != 1 || low.Slot != 2 || node.Slot != 3 || high.Slot != 4 || next.Slot != 5 {
		t.Fatal("unstable assignments", tower.Slot, low.Slot, node.Slot, high.Slot, next.Slot)
	}
	delete(a.ExtraMap, image.Pt(2, 1))
	records = IndexEncounters(a, b)
	if records[1].Site != nil || records[2].Site != node || records[4].Site != next {
		t.Fatal("clearing a site shifted the remaining rolls")
	}
	for i := 10; i < 620; i++ {
		add(b, i, EncounterTypeRuins, 0)
	}
	if records = IndexEncounters(a, b); len(records) != 614 || records[613].Site.Slot != 614 {
		t.Fatal("truncated large map", len(records))
	}
}
