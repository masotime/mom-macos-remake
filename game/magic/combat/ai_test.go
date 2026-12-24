package combat

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

type trackAction struct {
	noopAIActions
	shot RangeTarget
	hit  *ArmyUnit
	path pathfinding.Path
}

func (a *trackAction) RangeAttack(_ *ArmyUnit, d RangeTarget)   { a.shot = d }
func (a *trackAction) MeleeAttack(_, d *ArmyUnit)               { a.hit = d }
func (a *trackAction) MoveUnit(_ *ArmyUnit, p pathfinding.Path) { a.path = p }

func fieldOpponent(m *CombatModel, kind units.Unit, x, y int) *ArmyUnit {
	d := m.DefendingArmy.AddUnit(units.MakeOverworldUnit(kind, 1, 1, data.PlaneArcanus))
	d.Team, d.Model, d.X, d.Y = TeamDefender, m, x, y
	d.RangedAttacks = kind.RangedAttacks
	d.MovesLeft = fraction.FromInt(2)
	m.setTileUnit(x, y, d)
	return d
}

func TestTacticalTargetPriorities(t *testing.T) {
	m, u := movementField(units.HighMenBowmen)
	u.RangedAttacks = 2
	m.DefendingArmy.units = nil
	immune := units.HighMenSpearmen
	immune.Abilities = []data.Ability{data.MakeAbility(data.AbilityMissileImmunity)}
	d := fieldOpponent(m, immune, 6, 5)
	far := fieldOpponent(m, units.HighMenBowmen, 10, 9)
	actions := &trackAction{}
	doAI(m, nil, actions, u)
	if actions.shot != far || u.previousTarget != far {
		t.Fatal("did not shoot exposed archer")
	}
	far.Unit.AddEnchantment(data.UnitEnchantmentInvisibility)
	actions = &trackAction{}
	doAI(m, nil, actions, u)
	if actions.shot != nil || actions.hit != d {
		t.Fatal("failed to switch to melee against missile immunity")
	}
	if m.AttackingArmy.sees(far) {
		t.Fatal("tracked invisible archer")
	}
	u.X, u.Y = 9, 9
	if !m.AttackingArmy.sees(far) {
		t.Fatal("did not reveal adjacent invisible opponent")
	}
}

func TestTacticalHealthTies(t *testing.T) {
	m, u := movementField(units.HighMenBowmen)
	u.RangedAttacks = 3
	m.DefendingArmy.units = nil
	a := fieldOpponent(m, units.HighMenSpearmen, 6, 4)
	b := fieldOpponent(m, units.HighMenSpearmen, 6, 6)
	b.TakeDamage(1, DamageNormal)
	if m.chooseOpponent(u, m.DefendingArmy, true, false) != b {
		t.Fatal("archers should finish wounded enemies")
	}
	if m.chooseOpponent(u, m.DefendingArmy, false, false) != a {
		t.Fatal("melee should favor stronger formation")
	}
	u.previousTarget = b
	if m.chooseOpponent(u, m.DefendingArmy, false, false) != b {
		t.Fatal("lost engaged target")
	}
}

func TestTacticalGate(t *testing.T) {
	m, u := movementField(units.HighMenSpearmen)
	createCityWall(m.Tiles, TownCenterX, TownCenterY, 4)
	m.setTileUnit(5, 5, nil)
	m.DefendingArmy.units = nil
	x, y := m.GetCityGateCoordinates()
	d := fieldOpponent(m, units.HighMenSpearmen, x+1, y)
	u.X, u.Y = x+1, y+1
	m.setTileUnit(u.X, u.Y, u)
	if m.canMeleeAttack(u, d, true) || !m.canMeleeAttack(d, u, true) {
		t.Fatal("strike across intact wall in wrong direction")
	}
	actions := &trackAction{}
	doAIMovementPathfinding(m, actions, u, m.DefendingArmy)
	if len(actions.path) != 1 || actions.path[0] != image.Pt(x, y) || m.GetUnit(d.X, d.Y) != d {
		t.Fatalf("gate path %v", actions.path)
	}
	m.setTileUnit(u.X, u.Y, nil)
	u.Y = y + 4
	m.setTileUnit(u.X, u.Y, u)
	actions = &trackAction{}
	doAIMovementPathfinding(m, actions, d, m.AttackingArmy)
	if len(actions.path) != 1 || actions.path[0] != image.Pt(x, y) {
		t.Fatalf("defender did not hold gate %v", actions.path)
	}
	ghost := fieldOpponent(m, units.MagicSpirit, x+1, y+1)
	ghost.Team = TeamAttacker
	if !ghost.CanTraverseWall() || !m.canMeleeAttack(ghost, d, true) {
		t.Fatal("stone wall blocked noncorporeal unit")
	}
}

func TestTacticalDarkness(t *testing.T) {
	kind := units.HighMenBowmen
	kind.Abilities = []data.Ability{data.MakeAbility(data.AbilityIllusionsImmunity)}
	m, u := movementField(kind)
	u.RangedAttacks = 3
	m.DefendingArmy.units = nil
	createWallOfDarkness(m.Tiles, TownCenterX, TownCenterY, 4, 0)
	d := fieldOpponent(m, units.HighMenSpearmen, TownCenterX, TownCenterY)
	if m.chooseOpponent(u, m.DefendingArmy, true, false) != nil {
		t.Fatal("ghost vision bypassed darkness")
	}
	u.Unit.AddEnchantment(data.UnitEnchantmentTrueSight)
	if m.chooseOpponent(u, m.DefendingArmy, true, false) != d {
		t.Fatal("True Sight blocked by darkness")
	}
}

func TestStalledRaider(t *testing.T) {
	m, u := movementField(units.HighMenSpearmen)
	difficulty := data.DifficultyAverage
	m.CampaignDifficulty = &difficulty
	m.aiImmobile = 4
	if m.stuckRaid() {
		t.Fatal("disbanded a wizard army")
	}
	m.AttackingArmy, m.DefendingArmy = m.DefendingArmy, m.AttackingArmy
	u = m.AttackingArmy.units[0]
	u.Team = TeamAttacker
	m.acted(u)
	if m.aiImmobile != -1 || m.stuckRaid() {
		t.Fatal("failed to reset after attack")
	}
	m.aiImmobile = 4
	if !m.stuckRaid() || len(m.AttackingArmy.units) != 0 || u.GetHealth() != 0 {
		t.Fatal("stalled neutrals")
	}
}

func TestTacticalThreatAndWalls(t *testing.T) {
	m, u := movementField(units.StormGiant)
	d := fieldOpponent(m, units.ChaosSpawn, 15, 5)
	if got := m.targetPriority(u, d, false); got != 9 {
		t.Errorf("gaze underestimated, got %d", got)
	}

	m, u = movementField(units.HighMenSpearmen)
	createCityWall(m.Tiles, TownCenterX, TownCenterY, 4)
	d = fieldOpponent(m, units.HighMenSpearmen, TownCenterX, TownCenterY)
	if got := m.targetPriority(u, d, false); got != -20 {
		t.Errorf("inner city melee target scored %d", got)
	}
	if got := m.targetPriority(d, u, false); got == -20 {
		t.Error("wall also penalized defender")
	}
}

func TestMeldPriorityByBackdrop(t *testing.T) {
	m, spirit := movementField(units.MagicSpirit)
	d := fieldOpponent(m, units.GreatDrake, 15, 5)
	base := m.targetPriority(d, spirit, false)
	for _, z := range []ZoneEncounter{ZoneChaosNode, ZoneFallenTemple} {
		m.Zone.Encounter = z
		if got := m.targetPriority(d, spirit, false); got != base+3 {
			t.Errorf("backdrop %v: got %d, want %d", z, got, base+3)
		}
	}
}
