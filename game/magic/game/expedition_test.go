package game

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestRivalMilitaryTargets(t *testing.T) {
	g, h, p, _ := turnWorld()
	m := g.Model
	p.LiftFogAll(data.PlaneArcanus)
	controller := ai.MakeEnemy2AI()
	p.AIBehavior = controller
	a := armyMember(p, units.OrcSwordsmen, 2)
	armyMember(p, units.OrcSwordsmen, 2)
	b := armyMember(p, units.OrcSwordsmen, 4)
	armyMember(p, units.OrcSwordsmen, 4)
	p.AwarePlayer(h)
	r := p.PlayerRelations[h]
	r.Hostility = player.HostilityAnnoyed
	count := func(x int) int {
		ds := controller.Update(p, m)
		count := 0
		for _, u := range []units.StackUnit{a, b} {
			if o := orderFor(t, ds, u); o != nil && o.Target == image.Pt(x, 4) {
				count++
			}
		}
		return count
	}
	if n := count(6); n != 0 {
		t.Fatal("annoyed city target", n)
	}
	armyMember(h, units.OrcSpearmen, 5)
	if n := count(5); n != 1 {
		t.Fatal("field unit", n)
	}
	p.DeclareWar(h)
	if n := count(6); n != 1 {
		t.Fatal("war target and reservation", n)
	}
	h.PlayerRelations[p].PeaceCounter = 1
	if count(6)+count(5) != 0 {
		t.Fatal("peace")
	}
	h.PlayerRelations[p].PeaceCounter = 0
	r.Treaty = data.TreatyPact
	if count(6)+count(5) != 0 {
		t.Fatal("pact")
	}
}

func TestRivalGarrisonDraft(t *testing.T) {
	g, h, p, _ := turnWorld()
	p.GetCities()[0].AddBuilding(building.BuildingFortress)
	p.LiftFogAll(data.PlaneArcanus)
	p.DeclareWar(h)
	controller := ai.MakeEnemy2AI()
	var soldiers []units.StackUnit
	for range 5 {
		soldiers = append(soldiers, armyMember(p, units.OrcSpearmen, 0))
	}
	armyMember(p, units.OrcEngineers, 0)
	armyMember(p, units.OrcSettlers, 0)
	draft := func(want int) {
		t.Helper()
		orders := controller.Update(p, g.Model)
		left := 0
		for _, u := range soldiers {
			if orderFor(t, orders, u) != nil {
				left++
			}
		}
		if left != want {
			t.Fatalf("turn %d, sent %d expected %d", g.Model.TurnNumber, left, want)
		}
	}
	draft(0)
	for range 2 {
		soldiers = append(soldiers, armyMember(p, units.OrcSwordsmen, 0))
	}
	draft(2)
	g.Model.TurnNumber = 100
	draft(0)
}

func TestRivalLairMargin(t *testing.T) {
	g, _, p, _ := turnWorld()
	p.LiftFogAll(data.PlaneArcanus)
	controller := ai.MakeEnemy2AI()
	a := armyMember(p, units.OrcSwordsmen, 2)
	armyMember(p, units.OrcSwordsmen, 2)
	pt := image.Pt(3, 4)
	e := &maplib.ExtraEncounter{Units: []units.Unit{units.OrcSwordsmen, units.OrcSwordsmen}}
	g.Model.ArcanusMap.ExtraMap[pt] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindEncounter: e}
	check := func(expect bool) {
		t.Helper()
		o := orderFor(t, controller.Update(p, g.Model), a)
		if (o != nil && o.Target == pt) != expect || controller.ConfirmEncounter(p.FindStackByUnit(a), e) != expect {
			t.Fatalf("disagree about %d guards, order %+v", len(e.Units), o)
		}
	}
	check(true)
	e.Units = append(e.Units, units.OrcSwordsmen)
	check(false)
}
