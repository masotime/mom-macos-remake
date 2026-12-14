package combat

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func movementField(raw units.Unit) (*CombatModel, *ArmyUnit) {
	m := strategicFixture(true, raw, units.HighMenSwordsmen)
	u := m.AttackingArmy.units[0]
	m.Tiles = makeTiles(30, 30, CombatLandscapeGrass, data.PlaneArcanus, ZoneType{})
	u.X, u.Y, u.MovesLeft = 5, 5, fraction.FromInt(3)
	m.setTileUnit(5, 5, u)
	return m, u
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
