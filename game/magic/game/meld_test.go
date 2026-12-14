package game

import (
	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
	"github.com/kazzmir/master-of-magic/lib/set"
	"image"
	"testing"
)

func TestMeldSelection(t *testing.T) {
	m, _, _ := raidWorld()
	g, p := &Game{Model: m}, m.Players[0]
	point := image.Pt(4, 4)
	n := &maplib.ExtraMagicNode{}
	m.ArcanusMap.ExtraMap[point] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindMagicNode: n}
	spirit := armyMember(p, units.MagicSpirit, 4)
	guard := armyMember(p, units.GuardianSpirit, 4)
	s := p.FindStackByUnit(guard)
	p.SelectedStack = s
	if s.Size() != 2 {
		t.Fatal("setup")
	}
	s.SetActive(guard, false)
	if !g.tryMeldNode(s, p) || n.GuardianSpiritMeld || p.FindStackByUnit(spirit) != nil || s.Size() != 1 {
		t.Fatal("inactive guardian")
	}
	s.SetActive(guard, true)
	guard.SetMovesLeft(true, fraction.Zero())
	if _, ok := g.buildAction(p); ok || g.tryMeldNode(s, p) || s.Size() != 1 {
		t.Fatal("spent spirit")
	}
	guard.ResetMoves()
	if a, ok := g.buildAction(p); !ok || !a.Meld || !g.tryMeldNode(s, p) || !n.GuardianSpiritMeld || p.SelectedStack != nil {
		t.Fatal("upgrade failed")
	}
	extra := armyMember(p, units.GuardianSpirit, 4)
	if g.tryMeldNode(p.FindStackByUnit(extra), p) || p.FindStackByUnit(extra) == nil {
		t.Fatal("wasted second guardian")
	}
	n.MeldingWizard = nil
	n.GuardianSpiritMeld = false
	ordinary := armyMember(p, units.MagicSpirit, 4)
	s = p.FindStackByUnit(ordinary)
	if !g.tryMeldNode(s, p) || !n.GuardianSpiritMeld || p.FindStackByUnit(ordinary) == nil {
		t.Fatal("guardian should take priority")
	}
}

func TestRivalSpiritRoute(t *testing.T) {
	g, p, rival, _ := turnWorld()
	m := g.Model
	n := &maplib.ExtraMagicNode{MeldingWizard: p}
	m.ArcanusMap.ExtraMap[image.Pt(13, 4)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindMagicNode: n}
	spirit := armyMember(rival, units.MagicSpirit, 0)
	armyMember(rival, units.OrcSpearmen, 0)
	controller := ai.MakeEnemy2AI()
	plan := func() []player.AIDecision {
		orders, _ := controller.GoalDecisions(rival, m, ai.EnemyGoal{Goal: ai.GoalMeldNodes}, set.MakeSet[ai.GoalType](), &ai.AIData{})
		return orders
	}
	if len(plan()) != 0 {
		t.Fatal("unexplored node")
	}
	rival.LiftFogAll(data.PlaneArcanus)
	orders := plan()
	if len(orders) != 1 {
		t.Fatalf("no route to unguarded rival node %v", orders)
	}
	order := orders[0].(*player.AIMoveStackDecision)
	if len(order.Units) != 1 || order.Units[0] != spirit || len(order.Path) != 1 {
		t.Fatal("escorts should stay home")
	}
	defender := armyMember(p, units.OrcSpearmen, 13)
	if len(plan()) > 0 {
		t.Fatal("sent spirit into garrison")
	}
	p.RemoveUnit(defender)
	n.Warped = true
	if len(plan()) > 0 {
		t.Fatal("warped")
	}
}
