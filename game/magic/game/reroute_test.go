package game

import (
	"image"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

// A lake straddles the east-west seam. The land route takes six steps,
// the direct crossing four. Use a land-only road detour for Path Finding.
func detour(t *testing.T, lake bool, roster ...units.Unit) (*Game, *player.Player, *player.UnitStack) {
	t.Helper()
	g, p, s := routeWorld(roster...)
	w := g.Model.CurrentMap()
	barrier := 0 // forest in navigationWorld
	if lake {
		barrier = 1
	}
	for x := 0; x < 3; x++ {
		for y := 4; y <= 6; y++ {
			w.Map.Terrain[x][y] = barrier
		}
	}
	if !lake {
		for _, pt := range []image.Point{{29, 4}, {0, 3}, {1, 3}, {2, 3}, {3, 4}, {3, 5}} {
			w.SetRoad(pt.X, pt.Y, false)
		}
	}
	route, ok := g.Model.FindPath(29, 5, 3, 5, p, s, p.ArcanusFog)
	if !ok || len(route) <= 4 {
		t.Fatalf("missing detour %v", route)
	}
	s.CurrentPath = route
	p.SelectedStack = nil
	return g, p, s
}

func castTravel(g *Game, p *player.Player, target units.StackUnit, effect data.UnitEnchantment) {
	// Preselection goes through the same cast callback as manual targeting.
	p.CastingSpellTarget = target
	g.doCastUnitEnchantment(p, spellbook.Spell{Name: effect.SpellName()}, effect)
}

func TestMovementSpellsRefreshRouteImmediately(t *testing.T) {
	for _, e := range []data.UnitEnchantment{data.UnitEnchantmentFlight, data.UnitEnchantmentWaterWalking, data.UnitEnchantmentPathFinding, data.UnitEnchantmentWindWalking, data.UnitEnchantmentWraithForm} {
		t.Run(e.SpellName(), func(t *testing.T) {
			g, p, s := detour(t, e != data.UnitEnchantmentPathFinding, units.HighMenSwordsmen)
			u := s.Units()[0]
			u.SetMovesLeft(true, fraction.Zero())
			s.EnableMovers()
			castTravel(g, p, u, e)
			if !u.HasEnchantment(e) || len(s.CurrentPath) != 4 || s.CurrentPath[3] != image.Pt(3, 5) {
				t.Fatalf("no shortcut, mode %+v, route %v", s.Travel(), s.CurrentPath)
			}
			if p.SelectedStack != nil || s.X() != 29 || s.Y() != 5 || !s.OutOfMoves() || s.IsActive(u) {
				t.Fatal("planning changed selection, position or movement")
			}
			if e == data.UnitEnchantmentPathFinding {
				x, y := s.X(), s.Y()
				for _, pt := range s.CurrentPath {
					cost, ok := g.Model.ComputeTerrainCost(s, x, y, pt.X, pt.Y, g.Model.CurrentMap(), nil)
					if !ok || !cost.Equals(fraction.Make(1, 2)) {
						t.Fatalf("%v cost %v", pt, cost)
					}
					x, y = pt.X, pt.Y
				}
			}
		})
	}
}

func TestMovementSpellNeedsWholeParty(t *testing.T) {
	g, p, s := detour(t, true, units.HighMenSwordsmen, units.HighMenSpearmen)
	long := slices.Clone(s.CurrentPath)
	castTravel(g, p, s.Units()[0], data.UnitEnchantmentFlight)
	if !slices.Equal(s.CurrentPath, long) {
		t.Fatal("abandoned the walkers")
	}
	castTravel(g, p, s.Units()[1], data.UnitEnchantmentWaterWalking)
	if len(s.CurrentPath) != 4 {
		t.Fatalf("both can cross: %v", s.CurrentPath)
	}
	// Old orders or lost enchantments can invalidate a cached shortcut.
	s.Units()[1].RemoveEnchantment(data.UnitEnchantmentWaterWalking)
	if !g.Model.checkMarch(p, s, 0, g.Model.ComputeCityStackInfo()) || !slices.Equal(s.CurrentPath, long) {
		t.Fatalf("failed to recover the land route: %v", s.CurrentPath)
	}
}

func TestMovementSpellKeepsRoadLine(t *testing.T) {
	g, p, s := detour(t, true, units.OrcEngineers)
	original := slices.Clone(s.CurrentPath)
	line := pathfinding.Path{{3, 5}, {4, 5}}
	s.SetBuildRoadPath(line)
	castTravel(g, p, s.Units()[0], data.UnitEnchantmentFlight)
	if !g.Model.checkMarch(p, s, 0, g.Model.ComputeCityStackInfo()) || !slices.Equal(s.CurrentPath, original) || !slices.Equal(s.Units()[0].GetBuildRoadPath(), line) {
		t.Fatal("planned a shortcut through a construction order")
	}
}

func TestMovementGearRefreshesRoute(t *testing.T) {
	g, p, s := detour(t, true, units.HighMenSwordsmen)
	h := hero.MakeHeroSimple(hero.HeroBrax)
	h.SetX(s.X())
	h.SetY(s.Y())
	h.SetPlane(s.Plane())
	s.AddUnit(h)
	s.RemoveUnit(s.Units()[0])
	site := h.GetPlanePoint()
	charm := &artifact.Artifact{Type: artifact.ArtifactTypeMisc, Powers: []artifact.Power{{Type: artifact.PowerTypeAbility1, Ability: data.ItemAbilityFlight}}}
	c := pickup(p, charm, &site)
	if !c.equip(g.Model, p, h, 2) || len(s.CurrentPath) != 4 {
		t.Fatalf("equipping flight: %v", s.CurrentPath)
	}
	if !c.equip(g.Model, p, h, 2) || len(s.CurrentPath) <= 4 {
		t.Fatalf("removing flight: %v", s.CurrentPath)
	}
}

func TestCampaignTravelEnchantment(t *testing.T) {
	hd, wide := scale.HD, scale.Wide
	scale.HD, scale.Wide = true, true
	defer func() { scale.HD, scale.Wide = hd, wide }()
	campaignMarches(t, func(t *testing.T, m *GameModel, plane data.Plane) {
		// Create a small known crossing on the private in-memory copy.
		start := emptyLane(t, m, plane)
		goal := start.Add(image.Pt(3, 0))
		w := m.GetMap(plane)
		for x := start.X; x <= goal.X; x++ {
			for y := start.Y - 2; y <= start.Y+2; y++ {
				tile := terrain.TileGrasslands1
				if x > start.X && x < goal.X && y > start.Y-2 && y < start.Y+2 {
					tile = terrain.TileOcean
				}
				w.Map.Terrain[x][y] = tile.Index(plane)
			}
		}
		p := m.GetHumanPlayer()
		p.LiftFogSquare(start.X, start.Y, 4, plane)
		p.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, start.X, start.Y, plane))
		s := p.FindStack(start.X, start.Y, plane)
		path, ok := m.FindPath(start.X, start.Y, goal.X, goal.Y, p, s, p.GetFog(plane))
		if !ok || len(path) <= 3 {
			t.Fatalf("%v no detour: %v", plane, path)
		}
		s.CurrentPath = path
		m = roundTripFieldwork(t, m)
		p = m.GetHumanPlayer()
		s = p.FindStack(start.X, start.Y, plane)
		if s == nil || !slices.Equal(path, s.CurrentPath) {
			t.Fatalf("%v lost original order", plane)
		}
		g := &Game{Model: m, Events: make(chan GameEvent, 16)}
		g.Camera.Center(start.X, start.Y)
		g.doCastUnitEnchantment(p, spellbook.Spell{Name: "Water Walking"}, data.UnitEnchantmentWaterWalking)
		event, ok := (<-g.Events).(*GameEventSelectLocationForSpell)
		if !ok {
			t.Fatal("expected human unit selection")
		}
		event.SelectedFunc(func() error { return nil }, start.X, start.Y)
		if len(s.CurrentPath) != 3 || s.CurrentPath[2] != goal {
			t.Fatalf("%v shortcut: %v", plane, s.CurrentPath)
		}
		next := s.CurrentPath[0]
		w = m.GetMap(plane)
		cost, ok := m.ComputeTerrainCost(s, s.X(), s.Y(), next.X, next.Y, w, nil)
		if !ok || w.Map.Terrain[next.X][next.Y] != terrain.TileOcean.Index(plane) {
			t.Fatalf("%v cannot cross water", plane)
		}
		s.Move(next.X-s.X(), next.Y-s.Y(), cost, m.GetNormalizeCoordinateFunc())
		s.CurrentPath = s.CurrentPath[1:]
		m = roundTripFieldwork(t, m)
		s = m.GetHumanPlayer().FindStack(next.X, next.Y, plane)
		if s == nil || len(s.CurrentPath) != 2 || s.CurrentPath[1] != goal || !s.OutOfMoves() || !s.Travel().Swimming {
			t.Fatalf("%v lost crossing, queued destination or movement on reload", plane)
		}
		t.Logf("%v %dx%d: %d steps became 3, crossed water and restored remaining order", plane, w.Width(), w.Height(), len(path))
	})
}
