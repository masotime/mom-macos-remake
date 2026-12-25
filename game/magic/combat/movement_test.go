package combat

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
	"github.com/kazzmir/master-of-magic/lib/set"
)

func movementField(raw units.Unit) (*CombatModel, *ArmyUnit) {
	m := strategicFixture(true, raw, units.HighMenSwordsmen)
	u := m.AttackingArmy.units[0]
	m.Tiles = makeTiles(30, 30, CombatLandscapeGrass, data.PlaneArcanus, ZoneType{})
	u.X, u.Y, u.MovesLeft = 5, 5, fraction.FromInt(3)
	m.setTileUnit(5, 5, u)
	return m, u
}

func TestNewPhantomsCrossCityWalls(t *testing.T) {
	for _, raw := range []units.Unit{units.PhantomWarrior, units.PhantomBeast} {
		sections := 0
		for y := 8; y <= 11; y++ {
			for x := 9; x <= 12; x++ {
				a := strategicFixture(true, units.HighMenSpearmen, units.HighMenSpearmen)
				zone := ZoneType{Site: &BattleSite{}, City: &city.City{Buildings: set.NewSet(building.BuildingCityWalls), Enchantments: set.MakeSet[city.Enchantment]()}}
				m := MakeCombatModel(spellbook.Spells{}, a.DefendingArmy, a.AttackingArmy, CombatLandscapeGrass, data.PlaneArcanus, zone, data.MagicNone, 3, 9, make(chan CombatEvent, 100), nil)
				defer m.DefendingArmy.Cleanup()
				defer m.AttackingArmy.Cleanup()
				if !m.ContainsWall(x, y) || m.IsCityWallGate(x, y) || m.ContainsWallTower(x, y) {
					continue
				}
				sections++
				outside := image.Pt(x, y)
				switch {
				case x == 9:
					outside.X--
				case x == 12:
					outside.X++
				case y == 8:
					outside.Y--
				case y == 11:
					outside.Y++
				}
				// A defender on this square must be defeated first.
				m.setTileUnit(x, y, nil)
				u := m.addNewUnit(m.AttackingArmy.Player, outside.X, outside.Y, raw, units.FacingDown, true)
				m.Turn = TeamAttacker
				for _, goal := range []image.Point{image.Pt(x, y), outside} {
					u.MovesLeft = fraction.FromInt(1)
					p, ok := m.FindPath(u, goal.X, goal.Y, false)
					if !ok || len(p) != 2 || !m.CanMoveTo(u, goal.X, goal.Y, false) {
						t.Fatalf("%s cannot cross %d,%d to %v via %v", raw.Name, u.X, u.Y, goal, p)
					}
					// Exercise the actual left-click dispatch as well as the cursor.
					m.SelectedUnit = u
					m.Update(nil, &ProxyActions{Model: m}, true, goal.X, goal.Y)
					if m.GetUnit(goal.X, goal.Y) != u {
						t.Fatalf("%s did not reach %v", raw.Name, goal)
					}
				}
				if m.CanMoveTo(u, 9, 8, true) {
					t.Error("corner tower accepted a unit")
				}
			}
		}
		if sections != 7 {
			t.Fatalf("tested %d straight sections", sections)
		}
	}
}

func TestWraithFormInvalidatesSwimmerWallPath(t *testing.T) {
	m, u := movementField(units.LizardSpearmen)
	createCityWall(m.Tiles, 5, 3, 4)
	u.MovesLeft = fraction.FromInt(1)
	if m.CanMoveTo(u, 5, 4, false) {
		t.Fatal("ordinary swimming bypassed stone")
	}
	u.AddEnchantment(data.UnitEnchantmentWraithForm)
	if !m.CanMoveTo(u, 5, 4, false) {
		t.Fatal("Wraith Form retained the detour to the gate")
	}
	u.Enchantments = nil
	if m.CanMoveTo(u, 5, 4, false) {
		t.Fatal("lost Wraith Form but retained its path")
	}
}

func TestBattlePathCosts(t *testing.T) {
	m, u := movementField(units.HighMenSpearmen)
	if !m.CanMoveTo(u, 8, 5, false) {
		t.Fatal("clear path")
	}
	m.GetTile(7, 6).Rough = true
	m.CreateEarthToMud(8, 5)
	if !m.GetTile(6, 5).Mud || m.GetTile(7, 6).Mud || m.GetTile(5, 5).Mud || m.CanMoveTo(u, 8, 5, false) {
		t.Fatal("wrong footprint, stale route or mud did not slow movement")
	}
	if !m.CanMoveTo(u, 6, 5, false) {
		t.Fatal("last step into mud")
	}
	u.AddEnchantment(data.UnitEnchantmentFlight)
	if !m.CanMoveTo(u, 8, 5, false) {
		t.Fatal("flight over mud")
	}
	u.AddCurse(data.UnitCurseWeb)
	if m.CanMoveTo(u, 8, 5, false) {
		t.Fatal("grounded unit could fly over mud")
	}
	u.MovesLeft = fraction.FromInt(8)
	m.MoveUnit(u, 6, 5)
	if u.X != 6 || !u.MovesLeft.Equals(fraction.FromInt(2)) {
		t.Fatalf("mud cost %d %v", u.X, u.MovesLeft)
	}
	u.MovesLeft = fraction.Make(1, 2)
	if m.CanMoveTo(u, 7, 6, false) || !m.CanMoveTo(u, 7, 5, false) {
		t.Fatal("diagonal fee ignored")
	}
	m.MoveUnit(u, 7, 5)
	if u.X != 7 || !u.MovesLeft.IsZero() {
		t.Fatal("failed last step")
	}
}

func TestAutoDiagonalOnFinalHalfMove(t *testing.T) {
	for _, distance := range []int{1, 2, 3} {
		m, u := movementField(units.HighMenSpearmen)
		goal := image.Pt(u.X+distance, u.Y+distance)
		start := image.Pt(u.X, u.Y)
		budget := fraction.Make(3*(distance-1)+1, 2)
		u.MovesLeft = budget
		actions := &ProxyActions{Model: m}
		m.orderMove(actions, u, goal.X, goal.Y, false)
		if image.Pt(u.X, u.Y) != start || !u.MovesLeft.Equals(budget) {
			t.Fatalf("manual order could not afford the last diagonal to %v", goal)
		}
		// Even a single half-point buys Auto one more step, never two.
		dest := goal.Add(image.Pt(1, 1))
		if !m.approach(u, actions, func(p image.Point) bool { return p == dest }) ||
			image.Pt(u.X, u.Y) != goal || !u.MovesLeft.IsZero() || m.GetUnit(goal.X, goal.Y) != u {
			t.Fatalf("Auto with %v reached %d,%d with %v remaining, want %v", budget, u.X, u.Y, u.MovesLeft, goal)
		}
		if m.approach(u, actions, func(p image.Point) bool { return p == dest }) {
			t.Fatal("Auto kept moving at zero")
		}
	}
}

func TestBattleTerrainAndReroute(t *testing.T) {
	m, u := movementField(units.HighMenSpearmen)
	m.GetTile(6, 5).Mud = true
	m.GetTile(6, 4).Road = true
	m.GetTile(7, 5).Road = true
	path, ok := m.FindPath(u, 7, 5, false)
	if !ok || len(path) != 3 || path[1] != image.Pt(6, 4) {
		t.Fatalf("bad detour %v", path)
	}
	(&ProxyActions{Model: m}).MoveUnit(u, path[1:])
	if !u.MovesLeft.Equals(fraction.FromInt(1)) || u.X != 7 || u.Y != 5 {
		t.Fatalf("diagonal road %v %d %d", u.MovesLeft, u.X, u.Y)
	}
	m.GetTile(7, 6).Rough = true
	m.MoveUnit(u, 7, 6)
	if u.Y != 6 || !u.MovesLeft.IsZero() {
		t.Fatal("rough ground final step")
	}
	for _, test := range []struct {
		raw units.Unit
		can bool
	}{{units.OrcSpearmen, false}, {units.Trireme, true}, {units.LizardSpearmen, true}, {units.MagicSpirit, true}} {
		m, u := movementField(test.raw)
		m.Landscape = CombatLandscapeWater
		m.CreateEarthToMud(6, 5)
		if m.GetTile(6, 5).Mud || m.CanMoveTo(u, 6, 5, false) != test.can {
			t.Errorf("water movement %s", test.raw.Name)
		}
	}
}

func TestBattleTeleportRange(t *testing.T) {
	for _, kind := range []units.Unit{units.Unicorn, units.GreatWyrm} {
		m, u := movementField(kind)
		for _, test := range []struct {
			dx, dy int
			want   bool
		}{{10, 0, true}, {11, 0, false}, {10, 1, true}, {10, 2, false}, {9, 3, true}, {7, 7, true}, {8, 6, false}, {-6, 0, false}} {
			if m.CanMoveTo(u, 5+test.dx, 5+test.dy, false) != test.want {
				t.Errorf("%s range %+v", kind.Name, test)
			}
		}
		m.Zone.Encounter = ZoneTower
		if m.CanMoveTo(u, TownCenterX, TownCenterY, false) {
			t.Fatal("into structure")
		}
		m.setTileUnit(7, 5, m.DefendingArmy.units[0])
		m.Teleport(u, 7, 5)
		if u.X != 5 {
			t.Fatal("displaced defender")
		}
		m.Teleport(u, 12, 12)
		if u.X != 12 || u.Y != 12 || !u.MovesLeft.Equals(fraction.FromInt(2)) {
			t.Fatalf("teleport cost %v", u.MovesLeft)
		}
	}
}

func TestWallOrdersDependOnStart(t *testing.T) {
	m, u := movementField(units.HighMenSpearmen)
	createCityWall(m.Tiles, 5, 3, 4) // gate at (4,4)
	// Outside with plenty of movement. The order can go through the
	// gate to the center but cannot then finish on an intact section.
	if !m.CanMoveTo(u, 5, 3, true) || m.CanMoveTo(u, 5, 4, true) {
		t.Error("wrong reach entering from outside")
	}
	m.setTileUnit(5, 5, nil)
	u.X, u.Y = 4, 4
	m.setTileUnit(4, 4, u)
	if !m.CanMoveTo(u, 4, 5, true) || !m.CanMoveTo(u, 5, 4, true) || m.CanMoveTo(u, 5, 5, true) {
		t.Error("gate must open straight out, but the neighboring section still shields its approach")
	}
	if !m.DestroyWall(5, 4) || !m.CanMoveTo(u, 5, 5, true) || m.CanMoveTo(u, 6, 5, true) {
		t.Error("a breach should expose just its own approach")
	}
	if !m.DestroyWall(6, 4) || !m.CanMoveTo(u, 7, 5, true) || !m.CanMoveTo(u, 7, 4, true) {
		t.Error("a destroyed corner should expose both faces and the diagonal")
	}
}

func TestRoutesAfterBattlefieldChanges(t *testing.T) {
	m, u := movementField(units.HighMenSpearmen)
	v := &MagicVortex{X: 7, Y: 5}
	if !m.CanMoveTo(u, 8, 5, false) {
		t.Fatal("no initial route")
	}
	m.addVortex(v)
	if m.CanMoveTo(u, 8, 5, false) {
		t.Error("cached path crossed a new vortex")
	}
	m.MoveMagicVortex(v, &ProxyActions{Model: m}, &FakeDamageIndicators{}, true, 7, 6)
	if !m.CanMoveTo(u, 8, 5, false) {
		t.Error("previous vortex location still blocked")
	}
	m.MoveMagicVortex(v, &ProxyActions{Model: m}, &FakeDamageIndicators{}, true, 7, 5)
	if m.CanMoveTo(u, 8, 5, false) {
		t.Error("cached path crossed the vortex")
	}
	m.clearPaths()
	if m.CanMoveTo(u, 8, 5, false) {
		t.Fatal("detour should take more than three moves")
	}
	m.applyBattleDispel(&RemoteDispelEvent{VortexId: v.Id})
	if !m.CanMoveTo(u, 8, 5, false) {
		t.Error("vortex still blocked the path after dispel")
	}

	m.Zone.City = &city.City{Enchantments: set.MakeSet[city.Enchantment]()}
	m.Zone.City.AddEnchantment(data.CityEnchantmentFlyingFortress, data.BannerRed)
	for y := 1; y < 5; y++ {
		for x := 3; x < 7; x++ {
			m.Tiles[y][x].Flying = true
		}
	}
	if m.CanMoveTo(u, 5, 4, false) {
		t.Fatal("entered a flying city on foot")
	}
	m.applyBattleDispel(&RemoteDispelEvent{Town: true, Enchantment: data.CityEnchantmentFlyingFortress, Owner: data.BannerRed})
	if !m.CanMoveTo(u, 5, 4, false) {
		t.Error("could not enter a grounded city")
	}
}

func TestCampaignAutoApproachIncludesAttackSquare(t *testing.T) {
	m, u := movementField(units.HighMenSpearmen)
	m.Zone.Site = &BattleSite{}
	for y := range m.Tiles {
		clear(m.Tiles[y])
	}
	u.X, u.Y, u.MovesLeft = 5, 12, fraction.FromInt(4)
	m.setTileUnit(u.X, u.Y, u)
	d := fieldOpponent(m, units.HighMenSwordsmen, 6, 16)
	a := &trackAction{}
	if !m.followMeleeOrder(a, u, m.DefendingArmy, d) ||
		len(a.path) != 3 || a.path[0] != image.Pt(6, 13) || a.path[2] != image.Pt(6, 15) {
		t.Fatalf("wanted a first-step diagonal, followed by two straight steps, got %v", a.path)
	}
	if _, ok := m.FindPath(u, d.X, d.Y, true); ok {
		t.Fatal("a normal move could end on an occupied square")
	}

	m.Landscape = CombatLandscapeWater
	for y := u.Y; y < d.Y; y++ {
		m.GetTile(5, y).Island = true
	}
	a = &trackAction{}
	if !m.followMeleeOrder(a, u, m.DefendingArmy, d) || len(a.path) != 3 || a.path[2] != image.Pt(5, 15) {
		t.Fatalf("could not approach the water from the deck, got %v", a.path)
	}
}

func TestCampaignBattleRouteTies(t *testing.T) {
	m, u := movementField(units.HighMenSpearmen)
	m.Zone.Site = &BattleSite{}
	for y := range m.Tiles {
		clear(m.Tiles[y])
	}
	start, end := boardPoint(3, 11), boardPoint(15, 9)
	u.X, u.Y = start.X, start.Y
	m.setTileUnit(u.X, u.Y, u)
	path, ok := m.FindPath(u, end.X, end.Y, true)
	// Open terrain. The two diagonals belong at opposite ends.
	if !ok || len(path) != 13 || path[0] != start || path[12] != end {
		t.Fatalf("unexpected path %v", path)
	}
	for i := 1; i < 12; i++ {
		if path[i] != boardPoint(3+i, 10) {
			t.Fatalf("unexpected route across the field %v", path)
		}
	}
	// Keep the HD edge reachable even though DOS stops one row short.
	edge := boardPoint(11, 20)
	if _, ok := m.FindPath(u, edge.X, edge.Y, true); !ok {
		t.Fatal("last playable row was cut off")
	}
}
