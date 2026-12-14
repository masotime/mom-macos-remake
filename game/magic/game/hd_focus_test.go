package game

import (
	"image"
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
		mini := g.hd.miniRect()
		origin, box := g.hd.insetLayout(cam, world)
		if origin != image.Pt(x, y) || !box.In(mini.Sub(mini.Min)) {
			t.Fatalf("zoom %d inset shifted to %v / %v", z, origin, box)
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
	for _, variant := range []string{"all", "partial", "patrol", "stasis", "exhausted", "road"} {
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
			case "road":
				u.SetBusy(units.BusyStatusBuildRoad)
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
			if variant == "road" && !slices.Equal(u.GetBuildRoadPath(), path) {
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
