package game

import (
	"image"
	"math/bits"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/camera"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func TestCenterOnUnit(t *testing.T) {
	useHDMap(t)
	g, p, s := routeWorld(units.HighMenSpearmen)
	world := g.Model.CurrentMap()
	world.Map = terrain.MakeMap(60, 30)
	s.SetY(30)
	s.CurrentPath = pathfinding.Path{{0, 30}, {1, 30}}
	for z := hdMinZoom; z <= camera.ZoomMax; z++ {
		g.hd.setZoom(z)
		g.Camera = camera.MakeCameraAt(0, s.Y())
		g.centerOnUnit(s)
		g.ProcessEvents(func() error {
			if x := g.Camera.GetOffsetX(); x > 0 || x < -.5 {
				t.Fatalf("panned the long way across the seam at %v", x)
			}
			return nil
		})
		cam := g.hd.project(g.Camera, world.Height())
		view := g.hd.mapRect()
		center := view.Min.Add(view.Size().Div(2))
		r := g.hd.tileRect(cam, s.X(), s.Y())
		d := r.Min.Add(r.Size().Div(2)).Sub(center)
		x, y := g.ScreenToTile(float64(center.X), float64(center.Y))
		if absHD(d.X) > 1 || absHD(d.Y) > 1 || x != s.X() || y != s.Y() || g.hd.zoomLevel() != z {
			t.Fatalf("zoom %d tile %v at %v picked (%d,%d)", z, r, center, x, y)
		}
		inset := g.hd.insetLayout(world)
		boxes := inset.focus(cam)
		// The selected tile is in the last column, even when the viewport
		// wraps or is wider than this small test world.
		tile := image.Pt(inset.rect.Dx()-1, inset.rect.Dy()/2)
		if !tile.In(boxes[0]) && !tile.In(boxes[1]) {
			t.Fatalf("zoom %d inset lost the selected tile %v / %v", z, tile, boxes)
		}
	}

	view := g.saveMapView()
	g.Camera.Center(0, 0)
	g.restoreMapView(view)
	if g.Camera.GetOffsetX() != 29.5 || g.Camera.GetOffsetY() != 30.5 {
		t.Fatal("save lost the centered tile")
	}
	g.doMoveCamera(func() error { return nil }, 0, 30)
	if g.Camera.GetOffsetX() != 0 || g.Camera.GetOffsetY() != 30 {
		t.Fatal("an ordinary pan inherited a half-tile shift")
	}
	g.Model.Plane = data.PlaneMyrror
	g.centerOnUnit(s)
	g.ProcessEvents(func() error {
		t.Fatal("panned between planes")
		return nil
	})
	if g.Model.Plane != s.Plane() || g.Camera.GetOffsetX() != 29.5 || g.Camera.GetOffsetY() != 30.5 ||
		p.SelectedStack != s || p.MovedStacksThisTurn != 0 || !slices.Equal(s.CurrentPath, pathfinding.Path{{0, 30}, {1, 30}}) {
		t.Fatal("centering across planes lost the focus or changed orders")
	}
}

func TestPortraitDoubleClick(t *testing.T) {
	useHDMap(t)
	for _, variant := range []string{"all", "partial", "patrol", "stasis", "exhausted", "road", "wait"} {
		t.Run(variant, func(t *testing.T) {
			g, p, s := routeWorld(units.HighMenSpearmen, units.OrcEngineers, units.HighMenCavalry)
			group := s.Units()
			u := group[1]
			if variant != "all" {
				s.SetActive(u, false)
			}
			path := pathfinding.Path{{0, 5}, {1, 5}}
			switch variant {
			case "patrol":
				u.SetBusy(units.BusyStatusPatrol)
			case "wait":
				u.SetWaiting(true)
			case "road":
				u.SetBusy(units.BusyStatusBuildRoad)
				u.SetWorkTurns(3)
				u.SetBuildRoadPath(slices.Clone(path))
			case "stasis":
				u.SetBusy(units.BusyStatusStasis)
			case "exhausted":
				u.SetMovesLeft(true, fraction.Zero())
			}
			busy, moves := u.GetBusy(), u.GetMovesLeft(true)
			s.CurrentPath = slices.Clone(path)
			g.clickPortrait(s, u)
			if variant == "all" && (len(s.ActiveUnits()) != 1 || !s.IsActive(u)) {
				t.Fatal("first press should immediately isolate the clicked unit")
			}
			g.Counter += uilib.DoubleClickThreshold - 1
			g.clickPortrait(s, u)
			if !s.IsActive(group[0]) || !s.IsActive(group[2]) || s.IsActive(u) != (variant == "all") ||
				u.GetBusy() != busy || !u.GetMovesLeft(true).Equals(moves) || !slices.Equal(s.CurrentPath, path) || p.SelectedStack != s {
				t.Fatal("double-click changed the group or its orders")
			}
			if u.Waiting() != (variant == "wait") {
				t.Fatal("double-click changed Wait")
			}
			if variant == "road" && (u.WorkTurns() != 3 || !slices.Equal(u.GetBuildRoadPath(), path)) {
				t.Fatal("double-click changed the road order")
			}
			focus := 0
			for len(g.Events) > 0 {
				switch event := (<-g.Events).(type) {
				case *GameEventRefreshUI:
				case *GameEventMoveCamera:
					focus++
				default:
					t.Fatalf("unexpected command %T", event)
				}
			}
			if focus != 1 {
				t.Fatalf("expected one camera command, got %d", focus)
			}
		})
	}
}

func TestSeparatePortraitClicks(t *testing.T) {
	useHDMap(t)
	g, _, s := routeWorld(units.HighMenSwordsmen, units.HighMenSwordsmen, units.HighMenCavalry)
	first, second := s.Units()[0], s.Units()[1]
	g.clickPortrait(s, first)
	g.Counter++
	g.clickPortrait(s, second)
	if len(s.ActiveUnits()) != 2 || !s.IsActive(first) || !s.IsActive(second) {
		t.Fatal("different portraits of the same type should toggle independently")
	}
	g.Counter += uilib.DoubleClickThreshold
	g.clickPortrait(s, second)
	if len(s.ActiveUnits()) != 1 || !s.IsActive(first) {
		t.Fatal("slow clicks should toggle independently")
	}
	for len(g.Events) > 0 {
		event := <-g.Events
		if _, ok := event.(*GameEventRefreshUI); !ok {
			t.Fatalf("single clicks sent %T", event)
		}
	}
}

func TestSelectLandingParty(t *testing.T) {
	g, _, s := routeWorld(units.Galley, units.HighMenSpearmen, units.HighMenCavalry, units.HighMenSwordsmen, units.Sprites)
	ship, a, b, c, flyer := s.Units()[0], s.Units()[1], s.Units()[2], s.Units()[3], s.Units()[4]
	s.CurrentPath = pathfinding.Path{{1, 5}}
	c.SetBusy(units.BusyStatusStasis)
	if !g.hd.focusControls(s, true).toggle.Empty() {
		t.Fatal("offered disembarkation in port")
	}
	f := g.hd.focusControls(s, false)
	if f.title != "Passengers" || f.toggle.Overlaps(f.center) || f.toggle.Union(f.center) != g.hd.centerUnit() || !f.apply(s) {
		t.Fatal("inconsistent fleet controls", f)
	}
	party, now := movingParty(s, false)
	if !now || !slices.Equal(party.Units(), []units.StackUnit{a, b}) || s.IsActive(flyer) || c.GetBusy() != units.BusyStatusStasis {
		t.Fatal("expected just the two eligible passengers")
	}
	ship.SetBusy(units.BusyStatusPatrol)
	f = g.hd.focusControls(s, false)
	if f.title != "Ships" || !f.apply(s) || !slices.Equal(s.ActiveUnits(), []units.StackUnit{ship}) || ship.GetBusy() != units.BusyStatusNone {
		t.Fatal("cannot resume sailing")
	}
	b.SetMovesLeft(true, fraction.Zero())
	a.SetMovesLeft(true, fraction.Zero())
	f = g.hd.focusControls(s, false)
	if f.apply(s) || !s.IsActive(ship) || len(s.CurrentPath) != 1 || len(g.Events) != 0 {
		t.Fatal("empty selection changed fleet or orders")
	}
	for _, raw := range []units.Unit{units.HighMenSpearmen, units.Galley} {
		_, _, one := routeWorld(raw)
		f := g.hd.focusControls(one, false)
		if !f.toggle.Empty() || f.center != g.hd.centerUnit() {
			t.Fatal("split ordinary center button")
		}
	}
}

func TestPortraitFreshGroup(t *testing.T) {
	useHDMap(t)
	g, _, s := routeWorld(units.HighMenSpearmen, units.OrcEngineers, units.HighMenCavalry)
	a, b, c := s.Units()[0], s.Units()[1], s.Units()[2]
	b.SetBusy(units.BusyStatusPatrol)
	s.EnableMovers()
	g.clickPortrait(s, a)
	if !s.IsActive(a) || s.IsActive(b) || s.IsActive(c) {
		t.Fatal("inactive patrol prevented first-click isolation")
	}
	g.clickPortrait(s, b)
	g.clickPortrait(s, c)
	g.clickPortrait(s, a)
	if s.IsActive(a) || !s.IsActive(b) || !s.IsActive(c) {
		t.Fatal("later click isolated again")
	}
	s.EnableMovers()
	g.Counter += uilib.DoubleClickThreshold
	g.clickPortrait(s, c)
	g.clickPortrait(s, c)
	g.clickPortrait(s, b)
	if len(s.ActiveUnits()) != 1 || !s.IsActive(b) {
		t.Fatal("centering consumed the first click")
	}
}

func TestOverlandPortraitMasks(t *testing.T) {
	for count := 1; count <= data.MaxUnitsInStack; count++ {
		choices := make([]units.Unit, count)
		for i := range choices {
			choices[i] = units.HighMenSpearmen
		}
		_, _, s := routeWorld(choices...)
		members := s.Units()
		for mask := range 1 << count {
			for _, edited := range []bool{false, true} {
				for index, target := range members {
					s.SelectionEdited = edited
					for i, u := range members {
						s.SetActive(u, mask&(1<<i) != 0)
					}
					s.ToggleActive(target)
					want := mask ^ (1 << index)
					if !edited && bits.OnesCount(uint(mask)) > 1 {
						want = 1 << index
					}
					for i, u := range members {
						if !s.SelectionEdited || s.IsActive(u) != (want&(1<<i) != 0) {
							t.Fatalf("size %d, mask %b, edited %v, click %d: expected %b", count, mask, edited, index, want)
						}
					}
				}
			}
		}
	}
}
