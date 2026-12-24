package combat

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func siegeField(kind units.Unit, distance int) (*CombatModel, *ArmyUnit, int, int) {
	m, u := movementField(kind)
	createCityWall(m.Tiles, TownCenterX, TownCenterY, 4)
	m.setTileUnit(u.X, u.Y, nil)
	m.DefendingArmy.units = nil
	x, y := m.GetCityGateCoordinates()
	u.X, u.Y = x, y+distance
	u.RangedAttacks = kind.RangedAttacks
	m.setTileUnit(u.X, u.Y, u)
	return m, u, x, y
}

func TestWallCrusher(t *testing.T) {
	m, u, x, y := siegeField(units.Colossus, 1)
	if m.wallAttack(u, x+1, y) != 50 || m.wallAttack(u, x, y) != 50 || m.wallAttack(u, x, y+2) != 0 {
		t.Fatal("wrong adjacent wall action")
	}
	m.meleeAttackWall(u, x+1, y)
	if u.RangedAttacks != 2 || u.MovesLeft.ToInt() != 2 {
		t.Fatal("adjacent wall spent ammunition or excess moves", u.RangedAttacks, u.MovesLeft)
	}
	if m.wallAttack(u, x, y-3) != 25 {
		t.Fatal("wrong distant wall action")
	}
	u.RangedAttacks = 0
	if m.wallAttack(u, x, y-3) != 0 || m.wallAttack(u, x, y) != 50 {
		t.Fatal("out of ammunition")
	}
	d := fieldOpponent(m, units.HighMenSpearmen, x, y)
	if m.wallAttack(u, x, y) != 0 || m.breachThreshold(u, x, y) != 50 || !m.canMeleeAttack(u, d, true) {
		t.Fatal("gate defender")
	}
	if !m.DestroyWall(x, y) || m.breachThreshold(u, x, y) != 0 {
		t.Fatal("destroyed wall")
	}
	u.Team = TeamDefender
	u.RangedAttacks = 2
	if m.wallAttack(u, x, y-3) != 0 || m.breachThreshold(u, x, y-3) != 0 {
		t.Fatal("defender attacking own walls")
	}
}

func TestCloseAttack(t *testing.T) {
	archer := units.HighMenBowmen
	archer.MeleeAttackPower = 6
	archer.RangedAttackPower = 3
	m, u, x, y := siegeField(archer, 1)
	d := fieldOpponent(m, units.HighMenSpearmen, x, y)
	if m.canRangeAttack(u, d) {
		t.Fatal("weak shot at point blank")
	}
	u.Y++
	if !m.canRangeAttack(u, d) {
		t.Fatal("weak shot at range")
	}
	archer.RangedAttackPower = 4
	m, u, x, y = siegeField(archer, 1)
	d = fieldOpponent(m, units.HighMenSpearmen, x, y)
	if !m.canRangeAttack(u, d) {
		t.Fatal("strong shot at point blank")
	}
	immune := units.HighMenSpearmen
	immune.Abilities = []data.Ability{data.MakeAbility(data.AbilityMissileImmunity)}
	d = fieldOpponent(m, immune, x, y)
	if m.canRangeAttack(u, d) {
		t.Fatal("missile immune at point blank")
	}
	u.Y++
	if !m.canRangeAttack(u, d) {
		t.Fatal("distant immune target")
	}
}

func TestSiegeBlockedGate(t *testing.T) {
	// Normally the gate takes priority over the sheltered target. Also
	// exercise HD's fallback by making the guard unattractive to attack.
	t.Run("guard preferred", func(t *testing.T) { checkBlockedGate(t, false) })
	t.Run("guard blocks preferred target", func(t *testing.T) { checkBlockedGate(t, true) })
}

func checkBlockedGate(t *testing.T, reinforced bool) {
	m, u, x, y := siegeField(units.Colossus, 4)
	u.RangedAttacks = 0
	kind := units.Colossus
	if reinforced {
		kind.Defense = 60
	}
	guard := fieldOpponent(m, kind, x, y)
	target := fieldOpponent(m, units.Warlocks, x, y-1)
	u.previousTarget = target
	want := guard
	if reinforced {
		want = target
	}
	if m.chooseOpponent(u, m.DefendingArmy, false, false) != want {
		t.Fatal("target scores", m.targetPriority(u, guard, false), m.targetPriority(u, target, false))
	}
	actions := &trackAction{}
	if !doAIMovementPathfinding(m, actions, u, m.DefendingArmy) || len(actions.path) == 0 {
		t.Fatal("refused to approach blocked gate")
	}
	p := actions.path[len(actions.path)-1]
	if distanceTo(p.X, p.Y, guard) != 1 || p == image.Pt(x, y) {
		t.Fatalf("wrong gate approach %v", actions.path)
	}
	m.setTileUnit(u.X, u.Y, nil)
	u.X, u.Y = p.X, p.Y
	m.setTileUnit(u.X, u.Y, u)
	u.MovesLeft = fraction.FromInt(2)
	actions = &trackAction{}
	if !doAIMovementPathfinding(m, actions, u, m.DefendingArmy) || actions.hit != guard {
		t.Fatal("did not engage gate guard")
	}
}

func TestSiegeGuardMustBeVisible(t *testing.T) {
	m, u, x, y := siegeField(units.Colossus, 4)
	u.RangedAttacks = 0
	guard := fieldOpponent(m, units.Colossus, x, y)
	guard.AddEnchantment(data.UnitEnchantmentInvisibility)
	u.previousTarget = fieldOpponent(m, units.Warlocks, x, y-1)
	actions := &trackAction{}
	if doAIMovementPathfinding(m, actions, u, m.DefendingArmy) || actions.hit != nil || len(actions.path) != 0 || u.previousTarget == guard {
		t.Fatal("identified a hidden guard")
	}
}

type siegeVolleys []bool

func (v *siegeVolleys) CreateRangeAttack(_ *ArmyUnit, _ RangeTarget, first bool) {
	*v = append(*v, first)
}

func TestSiegeHaste(t *testing.T) {
	m, u, x, y := siegeField(units.Colossus, 4)
	u.AddEnchantment(data.UnitEnchantmentHaste)
	d := fieldOpponent(m, units.HighMenSpearmen, x, y)
	var volleys siegeVolleys
	m.rangeAttack(u, d, &volleys)
	if len(volleys) != 2 || !volleys[0] || volleys[1] || u.RangedAttacks != 0 || d.Attacked != 1 {
		t.Fatal("occupied square", volleys)
	}
	m, u, x, y = siegeField(units.Colossus, 4)
	u.AddEnchantment(data.UnitEnchantmentHaste)
	volleys = nil
	m.rangeAttack(u, &WallTarget{X: x, Y: y}, &volleys)
	if len(volleys) != 1 || !volleys[0] || u.RangedAttacks != 1 {
		t.Fatal("empty wall", volleys)
	}
}
