package game

import (
	"image"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func orderFor(t *testing.T, orders []player.AIDecision, u units.StackUnit) *ai.FieldOrder {
	t.Helper()
	var found *ai.FieldOrder
	for _, o := range orders {
		if d, ok := o.(*ai.FieldOrder); ok && slices.Contains(d.Members, u) {
			if found != nil {
				t.Fatalf("conflicting orders %+v and %+v", found, d)
			}
			found = d
		}
	}
	return found
}

func TestConcurrentFieldOrders(t *testing.T) {
	g, _, p, _ := turnWorld()
	m := g.Model
	z := data.PlaneArcanus
	p.LiftFogAll(z)
	controller := ai.MakeEnemy2AI()
	p.AIBehavior = controller
	w := m.ArcanusMap
	w.SetRoad(0, 4, false)
	w.SetRoad(6, 4, false)
	w.SetCorruption(0, 4)
	node := &maplib.ExtraMagicNode{}
	w.ExtraMap[image.Pt(13, 4)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindMagicNode: node}
	soldier := armyMember(p, units.OrcSpearmen, 0)
	spirit := armyMember(p, units.GuardianSpirit, 0)
	priest := armyMember(p, units.HighMenPriest, 0)
	engineer := armyMember(p, units.OrcEngineers, 0)
	settler := armyMember(p, units.OrcSettlers, 0)
	frozen := armyMember(p, units.OrcSwordsmen, 0)
	frozen.SetBusy(units.BusyStatusStasis)
	orders := controller.Update(p, m)
	for u, act := range map[units.StackUnit]ai.FieldAction{priest: ai.Cleanse, spirit: ai.March, engineer: ai.LayRoad, settler: ai.March} {
		o := orderFor(t, orders, u)
		if o == nil || o.Action != act || len(o.Members) != 1 {
			t.Fatalf("%s wanted %d, got %+v", u.GetRawUnit().Name, act, o)
		}
	}
	if orderFor(t, orders, frozen) != nil {
		t.Fatal("released stasis")
	}
	for _, raw := range orders {
		if o, ok := raw.(*ai.FieldOrder); ok {
			g.applyFieldOrder(p, o)
		}
	}
	if priest.GetBusy() != units.BusyStatusPurify || !priest.GetMovesLeft(true).IsZero() || soldier.GetBusy() != units.BusyStatusNone || frozen.GetBusy() != units.BusyStatusStasis {
		t.Fatal("mixed garrison assignments")
	}
	if s := p.FindStackByUnit(spirit); s.Size() != 1 || len(s.CurrentPath) != 1 || s.CurrentPath[0] != image.Pt(13, 4) {
		t.Fatal("spirit party", s.CurrentPath)
	}
	if path := engineer.GetBuildRoadPath(); len(path) == 0 || path[len(path)-1] == image.Pt(6, 4) {
		t.Fatal("engineer sent into foreign town", path)
	}
	if p.UnitCount() != 6 {
		t.Fatal("extra or missing units")
	}
	g.applyFieldOrder(p, &ai.FieldOrder{From: data.PlanePoint{X: 0, Y: 4, Plane: z}, Members: []units.StackUnit{spirit, engineer}, Action: ai.March, Route: []image.Point{image.Pt(1, 4)}})
	if p.FindStackByUnit(spirit).CurrentPath[0].X != 13 {
		t.Fatal("stale order accepted")
	}
	for i := 0; i < 5; i++ {
		m.DoPurify(p)
	}
	if w.HasCorruption(0, 4) || priest.GetBusy() != units.BusyStatusNone {
		t.Fatal("cleaning incomplete")
	}
}

func TestRivalSurveyChoosesBonusAndDistance(t *testing.T) {
	g, _, p, _ := turnWorld()
	m := g.Model
	world := m.ArcanusMap
	p.LiftFogAll(data.PlaneArcanus)
	controller := ai.MakeEnemy2AI()
	settler := armyMember(p, units.OrcSettlers, 0)
	armyMember(p, units.OrcSpearmen, 0)
	world.SetBonus(0, 0, data.BonusAdamantiumOre)
	world.SetBonus(0, 1, data.BonusGem)
	// Northern sites lose a row to the pole, and at x=0 share one
	// more grassland with the capital than at x=1.
	world.SetBonus(1, 0, data.BonusCrysxCrystal)
	world.SetBonus(0, 8, data.BonusNightshade)
	o := orderFor(t, controller.Update(p, m), settler)
	if o == nil || o.Target != image.Pt(1, 0) {
		t.Fatalf("better deposits were ignored %+v", o)
	}
	p.ArcanusFog[0][0] = data.FogTypeUnexplored
	o = orderFor(t, controller.Update(p, m), settler)
	if o == nil || o.Target != image.Pt(1, 8) {
		t.Fatalf("hidden deposits affected selection %+v", o)
	}
}

func TestRoadPartyKeepsIntermediateLegs(t *testing.T) {
	g, _, p, _ := turnWorld()
	controller := ai.MakeEnemy2AI()
	p.AIBehavior = controller
	guard := armyMember(p, units.OrcSpearmen, 0)
	worker := armyMember(p, units.OrcEngineers, 0)
	crew := p.SplitStack(p.FindStackByUnit(guard), []units.StackUnit{worker})
	worker.SetBuildRoadPath([]image.Point{image.Pt(3, 4)})
	crew.CurrentPath = []image.Point{image.Pt(1, 4), image.Pt(2, 4), image.Pt(3, 4)}
	controller.PostUpdate(p, g.Model)
	if p.FindStackByUnit(guard) == crew || p.FindStackByUnit(worker) != crew || len(crew.CurrentPath) != 3 {
		t.Fatal("lost engineer path")
	}
	crew.CurrentPath = crew.CurrentPath[2:]
	if next := g.Model.doAiMoveUnit(nil, p, crew); len(next) != 0 || crew.X() != 0 || len(worker.GetBuildRoadPath()) != 0 {
		t.Fatal("jumped to work site")
	}
}
