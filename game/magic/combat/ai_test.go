package combat

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

// Make a single decision in isolation. Multi-action orders use Update.
func doAI(m *CombatModel, spells SpellSystem, actions AIUnitActionsInterface, u *ArmyUnit) bool {
	var order aiOrder
	return order.step(m, spells, actions, u)
}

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

func TestSiegeDefendersLeaveShelter(t *testing.T) {
	for _, tc := range []struct {
		name           string
		spell          data.CombatEnchantment
		neutral, leave bool
	}{
		{"wizard", data.CombatEnchantmentManaLeak, false, true},
		{"raiders", data.CombatEnchantmentManaLeak, true, false},
		{"wrack", data.CombatEnchantmentWrack, true, true},
		{"lightning", data.CombatEnchantmentCallLightning, false, true},
		{"vortex", 0, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, _ := movementField(units.HighMenSpearmen)
			createCityWall(m.Tiles, TownCenterX, TownCenterY, 4)
			if !tc.neutral {
				m.DefendingArmy.Player.GetWizard().Banner = data.BannerRed
			}
			d := fieldOpponent(m, units.HighMenSpearmen, TownCenterX, TownCenterY)
			if tc.spell != 0 {
				m.AttackingArmy.AddEnchantment(tc.spell)
			} else {
				m.MagicVortexes = []*MagicVortex{{Team: TeamAttacker, X: 2, Y: 2}}
			}
			for turn := 1; turn <= 2; turn++ {
				m.CurrentTurn = turn
				doAI(m, nil, &trackAction{}, d)
				if (d.previousTarget != nil) != tc.leave {
					t.Fatalf("target outside on turn %d, expected %v", turn, tc.leave)
				}
				m.MagicVortexes = nil
				m.AttackingArmy.RemoveEnchantment(tc.spell)
				d.MovesLeft = fraction.FromInt(2)
			}
		})
	}
}

func TestSiegeFirepowerOrders(t *testing.T) {
	for _, tc := range []struct {
		attack    int
		guardShot bool
		leave     bool
	}{
		{30, false, false},
		{31, false, true},
		{31, true, false},
	} {
		kind := units.HighMenBowmen
		kind.RangedAttackPower = tc.attack
		m, attacker := movementField(kind)
		attacker.RangedAttacks = 1
		createCityWall(m.Tiles, TownCenterX, TownCenterY, 4)
		d := fieldOpponent(m, units.HighMenSpearmen, TownCenterX, TownCenterY)
		var archer *ArmyUnit
		if tc.guardShot {
			archer = fieldOpponent(m, units.HighMenBowmen, TownCenterX+1, TownCenterY)
			archer.RangedAttacks = 1
		}
		check := func(stage string, leave bool) {
			t.Helper()
			d.MovesLeft = fraction.FromInt(2)
			doAI(m, nil, &trackAction{}, d)
			if (d.previousTarget == attacker) != leave {
				t.Fatalf("%+v %s: expected advance %t", tc, stage, leave)
			}
		}
		m.CurrentTurn = 1
		check("opening", tc.leave)
		if archer != nil {
			archer.RangedAttacks = 0
			check("last defensive shot", false)
			m.NextTurn()
			check("unanswered fire", true)
		}
		attacker.RangedAttacks = 0
		m.NextTurn()
		check("attacker out of arrows", tc.attack > 30)
	}
}

func TestSiegeAttackerKeepsTargetOutsideWalls(t *testing.T) {
	m, u := movementField(units.HighMenBowmen)
	u.RangedAttacks = 2
	m.DefendingArmy.units = nil
	near := fieldOpponent(m, units.HighMenSpearmen, 7, 5)
	far := fieldOpponent(m, units.HighMenSpearmen, 11, 5)
	u.previousTarget = far
	if m.chooseOpponent(u, m.DefendingArmy, true, false) != near {
		t.Fatal("open field should switch to nearer identical enemy")
	}
	createCityWall(m.Tiles, TownCenterX, TownCenterY, 4)
	if m.chooseOpponent(u, m.DefendingArmy, true, false) != far {
		t.Fatal("siege attacker switched its chosen target outside the walls")
	}
}

func TestConcentrateMeleeInFriendlyOrder(t *testing.T) {
	m, first := movementField(units.HighMenSpearmen)
	m.DefendingArmy.units = nil
	a := fieldOpponent(m, units.OrcSwordsmen, 10, 5)
	b := fieldOpponent(m, units.OrcSwordsmen, 9, 6)
	add := func(y int) *ArmyUnit {
		f := m.AttackingArmy.AddUnit(units.MakeOverworldUnit(units.HighMenSpearmen, 1, 1, data.PlaneArcanus))
		f.Team, f.Model, f.X, f.Y = TeamAttacker, m, 5, y
		f.MovesLeft = fraction.FromInt(2)
		m.setTileUnit(f.X, f.Y, f)
		return f
	}
	second, third := add(6), add(7)
	first.previousTarget, second.previousTarget = b, a
	if m.chooseOpponent(third, m.DefendingArmy, false, false) != a {
		t.Fatal("should follow the last previous ally, even when its target is listed first")
	}
	second.previousTarget = nil
	if m.chooseOpponent(third, m.DefendingArmy, false, false) != b {
		t.Fatal("ally with no target overrode an earlier order")
	}
}

func TestMagiciansSaveChargeForBetterTarget(t *testing.T) {
	ball := spellbook.Spell{Name: "Fireball", Index: 96, Magic: data.ChaosMagic, CastCost: 15, SpellType: 22}
	for _, shot := range []bool{false, true} {
		m, u := movementField(units.OrcMagicians)
		m.AttackingArmy.Auto = true
		m.DefendingArmy.units = nil
		foe := units.HighMenSpearmen
		x := 6
		u.RangedAttacks = 0
		if shot {
			x = 9
			foe.Abilities = []data.Ability{data.MakeAbility(data.AbilityFireImmunity)}
			u.RangedAttacks = 2
		}
		d := fieldOpponent(m, foe, x, 5)
		u.SpellCharges = map[spellbook.Spell]int{ball: 1}
		a := &trackAction{}
		doAI(m, &ProxySpellSystem{Model: m}, a, u)
		if u.SpellCharges[ball] != 1 || u.Casted || (shot && a.shot != d) || (!shot && a.hit != d) {
			t.Errorf("ranged=%v, expected regular attack with Fireball left", shot)
		}
	}
}

func TestAutoInnateTargetAndTies(t *testing.T) {
	m, u := movementField(units.OrcMagicians)
	m.AttackingArmy.Auto = true
	m.DefendingArmy.units = nil
	a := fieldOpponent(m, units.OrcSwordsmen, 10, 5)
	b := fieldOpponent(m, units.OrcSwordsmen, 9, 6)
	b.TakeDamage(1, DamageNormal)
	for _, test := range []struct {
		shoot bool
		value int
		other *ArmyUnit
		use   bool
	}{
		{true, 27, b, false},
		{true, 26, b, true},
		{true, 33, a, true},
		{true, 34, a, false},
		{false, 30, b, true},
		{false, 31, b, false},
	} {
		pick := attackChoice{target: a, score: 30, charge: true}
		pick.consider(test.other, test.value, test.shoot)
		if pick.charge != test.use {
			t.Errorf("ranged=%v value=%d used the charge=%v", test.shoot, test.value, pick.charge)
		}
	}
	ball := spellbook.Spell{Name: "Fireball", Magic: data.ChaosMagic, CastCost: 15, SpellType: 22}
	u.SpellCharges = map[spellbook.Spell]int{ball: 1}
	m.invokeSpellAt(&ProxySpellSystem{Model: m}, m.AttackingArmy, u, ball, b, func(bool) {})
	if len(m.Projectiles) != 1 || m.Projectiles[0].Target != b {
		t.Fatal("lost the target chosen during scoring")
	}
}

func TestHeroOrdersAfterTroops(t *testing.T) {
	for _, active := range []bool{false, true} {
		m, first := movementField(units.HighMenSwordsmen)
		a := m.AttackingArmy
		a.Player = makeTestCombatPlayer(false)
		first.Unit = hero.MakeHeroSimple(hero.HeroBrax)
		add := func(raw units.StackUnit, y int) *ArmyUnit {
			u := a.AddUnit(raw)
			u.Team, u.Model, u.X, u.Y = TeamAttacker, m, 6, y
			u.MovesLeft = fraction.FromInt(1)
			m.setTileUnit(u.X, y, u)
			return u
		}
		second := add(hero.MakeHeroSimple(hero.HeroBrax), 4)
		troop := add(units.MakeOverworldUnit(units.HighMenSpearmen, 0, 0, data.PlaneArcanus), 6)
		m.DefendingArmy.units = nil
		threat := fieldOpponent(m, units.Behemoth, 6, 5)
		m.Turn, m.CurrentTurn = TeamAttacker, 1
		m.NextUnit()
		for _, h := range []*ArmyUnit{first, second} {
			actions := &trackAction{}
			if m.SelectedUnit != h || !heroAtRisk(h, threat) {
				t.Fatal("expected an exposed hero")
			}
			doAI(m, nil, actions, h)
			if actions.hit != nil || !h.hasAction() {
				t.Fatal("hero committed before regular troops")
			}
			m.DoneTurn()
		}
		if m.SelectedUnit != troop {
			t.Fatal("troop should get the next decision")
		}
		if active {
			doAI(m, nil, &trackAction{}, troop)
		}
		m.DoneTurn()
		for _, h := range []*ArmyUnit{first, second} {
			actions := &trackAction{}
			if m.SelectedUnit != h {
				t.Fatal("expected one more decision per waiting hero")
			}
			doAI(m, nil, actions, h)
			if active && (actions.hit != nil || h.hasAction()) || !active && actions.hit != threat {
				t.Fatalf("troop acted %v, hero attacked %v", active, actions.hit != nil)
			}
			m.DoneTurn()
		}
		if m.SelectedUnit != threat {
			t.Fatal("hero retries failed to yield the turn")
		}
	}
}

func TestHeroAvoidsPowerfulGaze(t *testing.T) {
	m, attacker := movementField(units.HighMenSwordsmen)
	attacker.Unit = hero.MakeHeroSimple(hero.HeroBrax)
	raw := units.HighMenSpearmen
	raw.Abilities = []data.Ability{data.MakeAbilityValue(data.AbilityDoomGaze, 18)}
	if !heroAtRisk(attacker, fieldOpponent(m, raw, 6, 5)) {
		t.Error("overlooked lethal short-range attack")
	}
}

type meleeSequence struct {
	noopAIActions
	model       *CombatModel
	removeFirst bool
	hits        []*ArmyUnit
}

func (*meleeSequence) ExtraControl() bool { return false }
func (*meleeSequence) SingleAuto() bool   { return false }
func (a *meleeSequence) MeleeAttack(u, d *ArmyUnit) {
	a.hits = append(a.hits, d)
	a.model.spendMelee(u)
	if a.removeFirst && len(a.hits) == 1 {
		a.model.RemoveUnit(d)
	}
}

func TestAutoKeepsTargetThroughMeleeOrder(t *testing.T) {
	for _, remove := range []bool{false, true} {
		m, u := movementField(units.HighMenSwordsmen)
		m.CurrentTurn = 1
		m.SelectedUnit = u
		m.AttackingArmy.Auto = true
		m.AttackingArmy.Casted = true
		m.DefendingArmy.units = nil
		u.MovesLeft = fraction.FromInt(1)

		// The sleeping opponent scores highest at one move. Scoring
		// again with half a move would switch to the bowmen.
		first := fieldOpponent(m, units.HighMenSpearmen, 6, 5)
		first.AddCurse(data.UnitCurseConfusion)
		first.AddCurse(data.UnitCurseBlackSleep)
		bow := fieldOpponent(m, units.HighMenBowmen, 5, 6)
		a := &meleeSequence{model: m, removeFirst: remove}
		m.Update(nil, a, false, 0, 0)
		second := first
		if remove {
			second = bow
		}
		if len(a.hits) != 2 || a.hits[0] != first || a.hits[1] != second {
			t.Fatalf("removed first = %v, got %v (first %p, archers %p)", remove, a.hits, first, bow)
		}
	}
}

type stalledOrder struct {
	noopAIActions
	calls int
}

func (*stalledOrder) ExtraControl() bool { return false }
func (*stalledOrder) SingleAuto() bool   { return false }
func (a *stalledOrder) MeleeAttack(u, d *ArmyUnit) {
	a.calls++
	if a.calls > 1 {
		// Bound the test if the first attempt is incorrectly retried.
		u.MovesLeft = fraction.Zero()
	}
}

func TestAutoStopsOrderWithoutProgress(t *testing.T) {
	m, u := movementField(units.HighMenSwordsmen)
	m.CurrentTurn = 1
	m.SelectedUnit = u
	m.AttackingArmy.Auto, m.AttackingArmy.Casted = true, true
	m.DefendingArmy.units = nil
	fieldOpponent(m, units.HighMenSpearmen, 6, 5)
	a := &stalledOrder{}
	m.Update(nil, a, false, 0, 0)
	if a.calls != 1 || u.LastTurn != 1 {
		t.Fatalf("blocked order took %d attempts, turn %d", a.calls, u.LastTurn)
	}
}
