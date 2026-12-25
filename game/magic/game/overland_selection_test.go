package game

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func freshArmy(p *player.Player, x, y int, plane data.Plane) *player.UnitStack {
	return p.AddStack(player.MakeUnitStackFromUnits([]units.StackUnit{units.MakeOverworldUnit(units.Sprites, x, y, plane)}))
}

func TestNextMapArmy(t *testing.T) {
	g, p, first := routeWorld(units.Sprites)
	p.Human = true
	away := freshArmy(p, 29, 5, data.PlaneMyrror)
	far := freshArmy(p, 14, 4, data.PlaneArcanus)
	near := freshArmy(p, 0, 6, data.PlaneArcanus)
	tied := freshArmy(p, 28, 5, data.PlaneArcanus)
	p.Stacks[3], p.Stacks[4] = tied, near
	g.doneSelection(p)
	if p.SelectedStack != near {
		t.Fatal("expected earlier recruit one step across seam before the other plane, distant army and later recruit")
	}
	g.doneSelection(p)
	if p.SelectedStack != tied {
		t.Fatal("missed second nearby unit")
	}
	g.doneSelection(p)
	if p.SelectedStack != far {
		t.Fatal("changed planes with orders left")
	}
	g.doneSelection(p)
	if p.SelectedStack != away {
		t.Fatal("no switch to other plane")
	}
	g.doneSelection(p)
	if p.SelectedStack != nil || first.HasMoves() {
		t.Fatal("no orders left")
	}
}

func TestWaitOnSamePlaneBeforeChangingPlanes(t *testing.T) {
	g, p, s := routeWorld(units.Sprites)
	p.Human = true
	other := freshArmy(p, 29, 5, data.PlaneMyrror)
	a := freshArmy(p, 3, 2, data.PlaneArcanus)
	b := freshArmy(p, 23, 3, data.PlaneArcanus)
	u := s.Leader()
	other.Leader().SetWaiting(true)
	before := u.GetMovesLeft(true)
	g.deferSelection(p, false)
	if !u.Waiting() || p.SelectedStack != a {
		t.Fatal("did not defer army")
	}
	g.deferSelection(p, false)
	if p.SelectedStack != b || !a.Leader().Waiting() {
		t.Fatal("skipped last ready army")
	}
	g.doneSelection(p)
	if p.SelectedStack != s || other.Leader().Waiting() || a.Leader().Waiting() || u.Waiting() || !u.GetMovesLeft(true).Equals(before) {
		t.Fatal("return to nearest waiting army must release all waits and keep movement")
	}
	g.deferSelection(p, true)
	if p.SelectedStack != a || u.GetBusy() != units.BusyStatusPatrol || !u.GetMovesLeft(true).Equals(before) {
		t.Fatal("patrol spent movement or skipped a local army")
	}
}

func TestOrderAtSharedTower(t *testing.T) {
	g, p, _, _ := turnWorld()
	towerAt(g.Model, 3)
	at := freshArmy(p, 3, 4, data.PlaneMyrror)
	freshArmy(p, 9, 4, data.PlaneArcanus)
	next, z := g.nearestArmy(p, image.Pt(2, 4), data.PlaneArcanus)
	if next != at || z != data.PlaneArcanus {
		t.Fatal("unit in shared tower on current plane was missed")
	}
}

func TestStandDownSomeMarchers(t *testing.T) {
	for _, patrol := range []bool{false, true} {
		g, p, s := routeWorld(units.Sprites, units.Sprites)
		p.Human = true
		a, b := s.Units()[0], s.Units()[1]
		s.ToggleActive(a)
		s.CurrentPath = pathfinding.Path{{0, 5}, {1, 5}}
		g.deferSelection(p, patrol)
		other := p.FindStackByUnit(a)
		if p.SelectedStack != s || s.Size() != 1 || s.Leader() != b || len(s.CurrentPath) != 2 || other == nil || len(other.CurrentPath) != 0 || a.Waiting() == patrol || (a.GetBusy() == units.BusyStatusPatrol) != patrol {
			t.Fatalf("wrong party interrupted (patrol %v)", patrol)
		}
	}
}

func TestStandDownNoOrder(t *testing.T) {
	g, p, s := routeWorld(units.Sprites)
	u := s.Leader()
	s.ExhaustMoves()
	s.SetActive(u, true)
	g.deferSelection(p, true)
	g.deferSelection(p, false)
	if p.SelectedStack != nil || u.Waiting() || u.GetBusy() != units.BusyStatusNone {
		t.Fatal("issued orders with exhausted or missing selection")
	}
}

func TestCampaignWaitSelection(t *testing.T) {
	campaignMarches(t, func(t *testing.T, m *GameModel, z data.Plane) {
		start := emptyLane(t, m, z)
		p := m.GetHumanPlayer()
		p.AddUnit(units.MakeOverworldUnit(units.Sprites, start.X, start.Y, z))
		p.AddUnit(units.MakeOverworldUnit(units.Sprites, start.X+1, start.Y, z))
		m = roundTripFieldwork(t, m)
		p = m.GetHumanPlayer()
		m.Plane = z
		p.SelectedStack = p.FindStack(start.X, start.Y, z)
		p.SelectedStack.EnableMovers()
		(&Game{Model: m}).deferSelection(p, false)
		m = roundTripFieldwork(t, m)
		p = m.GetHumanPlayer()
		u := p.FindStack(start.X, start.Y, z).Leader()
		if !u.Waiting() {
			t.Fatal("wait lost after save")
		}
		refreshMoves(p)
		if u.Waiting() {
			t.Fatal("wait leaked into new turn")
		}
	})
}
