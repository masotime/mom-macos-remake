package combat

import (
	"image"
	"math"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
	"github.com/kazzmir/master-of-magic/lib/set"
)

func TestBattlefieldProjection(t *testing.T) {
	var cam ebiten.GeoM
	cam.Rotate(-math.Pi / 4)
	cam.Scale(22, 11)
	cam.Translate(-220, 80)
	c := CombatScreen{Coordinates: cam}
	c.fitSite()
	n := 0
	for y := range 30 {
		for x := range 30 {
			if !inBattle(x, y) {
				continue
			}
			n++
			for _, dx := range []float64{-.5, .5} {
				for _, dy := range []float64{-.5, .5} {
					a, b := c.Coordinates.Apply(float64(x)+dx, float64(y)+dy)
					if a < 0 || a > 320 || b < 0 || b >= 166 {
						t.Fatalf("unreachable %d,%d -> %.1f,%.1f", x, y, a, b)
					}
				}
			}
		}
	}
	if n != 200 {
		t.Fatal(n)
	}
	beforeX, beforeY := c.Coordinates.Apply(11, 12)
	for _, z := range []float64{-1, 10, 1.2, .01} {
		c.zoom(z, beforeX, beforeY)
		afterX, afterY := c.Coordinates.Apply(11, 12)
		if math.Abs(beforeX-afterX)+math.Abs(beforeY-afterY) > .001 || !c.Coordinates.IsInvertible() {
			t.Fatal("zoom drift")
		}
	}
}

func TestDeployBattleSites(t *testing.T) {
	for _, where := range []string{"fortress", "plain", "tower", "sea"} {
		t.Run(where, func(t *testing.T) {
			m := strategicFixture(true, units.HighMenBowmen, units.HighMenBowmen)
			site := &BattleSite{Roads: [9]bool{true, true, true, true, true, true, true, true, true}}
			zone := ZoneType{Site: site}
			land := CombatLandscapeGrass
			switch where {
			case "fortress":
				zone.City = &city.City{Buildings: set.NewSet(building.BuildingCityWalls, building.BuildingFortress), Enchantments: set.MakeSet[city.Enchantment]()}
			case "tower":
				zone.Encounter = ZoneTower
			case "sea":
				land = CombatLandscapeWater
			}
			for _, a := range []*Army{m.AttackingArmy, m.DefendingArmy} {
				for range 8 {
					a.AddUnit(units.MakeOverworldUnit(units.HighMenSpearmen, 0, 0, data.PlaneArcanus))
				}
				if where == "sea" {
					a.Island = true
					for _, u := range a.units {
						u.OnFloatingIsland = true
					}
				}
			}
			m = MakeCombatModel(spellbook.Spells{}, m.DefendingArmy, m.AttackingArmy, land, data.PlaneArcanus, zone, data.MagicNone, 3, 9, make(chan CombatEvent, 100), nil)
			for _, a := range []*Army{m.AttackingArmy, m.DefendingArmy} {
				defer a.Cleanup()
				for i, u := range a.units {
					tile := m.GetTile(u.X, u.Y)
					if tile == nil || tile.Unit != u || m.structureAt(u.X, u.Y) || m.ContainsWallTower(u.X, u.Y) {
						t.Fatalf("blocked deployment %d,%d", u.X, u.Y)
					}
					if !m.IsOnSide(u.X, u.Y, m.GetSideForPlayer(a.Player)) {
						t.Fatal("wrong side")
					}
					if i == 0 && u.Y >= 11 && u.Y <= 17 {
						t.Fatal("archers on front line")
					}
					if land == CombatLandscapeWater && (!tile.Island || !u.IsIslandBound()) {
						t.Fatal("island passenger at sea")
					}
				}
			}
			if where == "fortress" {
				gate := boardPoint(8, 12)
				if !m.IsCityWallGate(gate.X, gate.Y) || m.GetUnit(gate.X, gate.Y) != m.DefendingArmy.units[1] {
					t.Fatal("undefended gate")
				}
			}
			if m.TileIsEmpty(0, 0) || m.canOccupy(0, 0) || m.IsOnSide(0, 0, MapSideDefender) {
				t.Fatal("out-of-bounds usable")
			}
			if m.IsOnSide(12, 13, MapSideAttacker) || !m.IsOnSide(12, 14, MapSideAttacker) {
				t.Fatal("summoning line")
			}
		})
	}
}

func TestSiteGeneration(t *testing.T) {
	sample := func(x, y int, kind CombatLandscape, site BattleSite) map[image.Point]int {
		m := CombatModel{Zone: ZoneType{Site: &site}, Landscape: kind, Tiles: makeTiles(30, 30, kind, data.PlaneArcanus, ZoneType{})}
		m.prepareSite(x, y)
		out := map[image.Point]int{}
		for y, row := range m.Tiles {
			for x, sq := range row {
				if sq.Rough && sq.Road {
					t.Fatal("road left rough")
				}
				if sq.Rough {
					out[image.Pt(x, y)] = 4
				}
				if sq.Road {
					out[image.Pt(x, y)] = 1
				}
			}
		}
		return out
	}
	var plains, hills, peaks int
	for i := range 60 {
		a := sample(i, 11, CombatLandscapeGrass, BattleSite{})
		b := sample(i, 11, CombatLandscapeGrass, BattleSite{})
		if len(a) != len(b) {
			t.Fatal("different layouts")
		}
		for k, c := range a {
			if b[k] != c {
				t.Fatal("same location had different costs")
			}
		}
		plains += len(a)
		hills += len(sample(i, 11, CombatLandscapeGrass, BattleSite{Hills: true}))
		peaks += len(sample(i, 11, CombatLandscapeMountain, BattleSite{}))
	}
	if plains <= 0 || hills <= plains || peaks <= hills {
		t.Fatal(plains, hills, peaks)
	}
	roads := sample(7, 25, CombatLandscapeGrass, BattleSite{Roads: [9]bool{false, false, false, false, true, true}})
	if roads[boardPoint(10, 10)] != 1 || roads[boardPoint(12, 10)] != 1 {
		t.Fatal("missing approach")
	}
}

func TestWalkingOnFloatingIsland(t *testing.T) {
	m := strategicFixture(true, units.Trireme, units.HighMenSpearmen)
	d := m.DefendingArmy
	d.Island = true
	u := d.units[0]
	u.OnFloatingIsland = true
	m = MakeCombatModel(spellbook.Spells{}, d, m.AttackingArmy, CombatLandscapeWater, data.PlaneArcanus, ZoneType{Site: &BattleSite{}}, data.MagicNone, 2, 2, make(chan CombatEvent, 100), nil)
	defer d.Cleanup()
	defer m.AttackingArmy.Cleanup()
	u.MovesLeft = fraction.FromInt(2)
	from, deck, sea := boardPoint(8, 12), boardPoint(7, 12), boardPoint(8, 13)
	if image.Pt(u.X, u.Y) != from || !m.GetTile(deck.X, deck.Y).Island || m.GetTile(sea.X, sea.Y).Island {
		t.Fatalf("bad starting squares %v", image.Pt(u.X, u.Y))
	}
	if !m.CanMoveTo(u, deck.X, deck.Y, false) || m.CanMoveTo(u, sea.X, sea.Y, true) || u.CanFollowPath([]image.Point{from, sea}, true) {
		t.Fatal("a walking passenger can change deck squares, never enter open water")
	}
	actions := &trackAction{}
	if !m.approach(u, actions, func(p image.Point) bool { return p == deck }) || len(actions.path) != 1 || actions.path[0] != deck {
		t.Fatalf("deck path %v", actions.path)
	}
	m.MoveUnit(u, deck.X, deck.Y)
	m.MoveUnit(u, sea.X, sea.Y)
	if image.Pt(u.X, u.Y) != deck || !u.MovesLeft.Equals(fraction.Make(3, 2)) {
		t.Fatalf("deck step should cost half a move, left %v", u.MovesLeft)
	}
	u.Unit.AddEnchantment(data.UnitEnchantmentFlight)
	if u.IsIslandBound() || !m.CanMoveTo(u, sea.X, sea.Y, true) {
		t.Fatal("new Flight must let a passenger leave the deck")
	}
}
