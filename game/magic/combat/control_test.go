package combat

import (
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func borrowBowmen(t *testing.T) (*CombatModel, *ArmyUnit, *ArmyUnit, *ArmyUnit) {
	t.Helper()
	m, human := movementField(units.HighMenBowmen)
	human.RangedAttacks = 3
	foe := m.DefendingArmy.units[0]
	foe.X, foe.Y, foe.MovesLeft = 7, 5, fraction.FromInt(1)
	m.setTileUnit(foe.X, foe.Y, foe)
	borrowed := fieldOpponent(m, units.OrcBowmen, 6, 5)
	m.CurrentTurn, m.Turn = 1, TeamAttacker
	borrowed.AddCurse(data.UnitCurseConfusion)
	borrowed.rollConfusion(m, func(int) int { return 2 })
	m.NextUnit()
	if m.SelectedUnit != human {
		t.Fatal("attacker lost first order")
	}
	m.DoneTurn()
	if m.SelectedUnit != borrowed {
		t.Fatal("never got control of the bowmen")
	}
	return m, human, foe, borrowed
}

func TestConfusionOrders(t *testing.T) {
	m, human, foe, u := borrowBowmen(t)
	s := CombatScreen{Model: m}
	if u.Team != TeamDefender || m.GetArmy(u) != m.DefendingArmy || u.controller() != TeamAttacker || u.orderLabel() != "Your orders" || !s.IsAttackerTurn() || !s.canIssueCommand(m.AttackingArmy.Player, false) || m.InControl(m.DefendingArmy.Player) || m.IsAIControlled(u) {
		t.Fatal("the map and the bar must accept human orders without changing deployment")
	}
	if !m.canRangeAttack(u, foe) || !m.canMeleeAttack(u, foe, true) || m.canRangeAttack(u, human) || m.canMeleeAttack(u, human, true) || m.canRangeAttack(human, u) || !m.canMeleeAttack(foe, u, true) {
		t.Fatal("friend and enemy attacks should follow control")
	}
	if m.IsAdjacentToEnemy(human) || !m.IsAdjacentToEnemy(foe) || !m.IsAdjacentToEnemy(u) {
		t.Fatal("adjacency")
	}
	foe.Unit.AddEnchantment(data.UnitEnchantmentInvisibility)
	if !m.AttackingArmy.sees(foe) {
		t.Fatal("borrowed scout should see invisible former ally")
	}
	human.Unit.AddEnchantment(data.UnitEnchantmentInvisibility)
	if m.DefendingArmy.sees(human) {
		t.Fatal("former side still uses borrowed scout")
	}
	for kind, want := range map[Targeting][]*ArmyUnit{TargetFriend: {human, u}, TargetEnemy: {foe}} {
		var got []*ArmyUnit
		m.DoAllUnitsSpell(m.AttackingArmy, spellbook.Spell{}, kind, func(v *ArmyUnit) { got = append(got, v) }, func(*ArmyUnit) bool { return true })
		if !slices.Equal(got, want) {
			t.Fatalf("area spell %v hit the wrong units", kind)
		}
	}
	m.DoneTurn()
	if m.SelectedUnit != foe || s.IsAttackerTurn() || m.ChooseNextUnit(TeamAttacker) != nil || u.LastTurn != 1 || m.Turn != TeamDefender {
		t.Fatal("early Done blocked or duplicated a turn")
	}
	u.rollConfusion(m, func(int) int { return 3 })
	if u.controller() != TeamAttacker || u.fieldTeam() != TeamAttacker {
		t.Fatal("early Done did not carry to the next round")
	}
	u.rollConfusion(m, func(int) int { return 2 })
	if u.controller() != TeamDefender || u.fieldTeam() != TeamAttacker {
		t.Fatal("a repeat roll should switch the current controller")
	}
}

func TestConfusionLastMoveAndWinner(t *testing.T) {
	for _, auto := range []bool{false, true} {
		m, _, foe, u := borrowBowmen(t)
		m.AttackingArmy.Auto = auto
		if auto {
			actions := &trackAction{}
			doAI(m, nil, actions, u)
			if actions.shot != foe && actions.hit != foe {
				t.Fatal("auto targeted the wrong side")
			}
		}
		u.MovesLeft = fraction.Zero()
		m.DoneTurn()
		if m.SelectedUnit != foe || (u.controller() == TeamAttacker) != auto || (u.fieldTeam() == TeamDefender) != auto {
			t.Fatalf("spent last move, auto=%t", auto)
		}
		u.rollConfusion(m, func(int) int { return 3 })
		if (u.fieldTeam() == TeamAttacker) != auto || u.fieldTeam() != u.controller() {
			t.Fatal("normal roll reset controller")
		}
	}
	for _, spent := range []bool{false, true} {
		m := strategicFixture(true, units.HighMenBowmen, units.OrcBowmen)
		u := m.DefendingArmy.units[0]
		m.CurrentTurn, m.SelectedUnit = MAX_TURNS, u
		u.AddCurse(data.UnitCurseConfusion)
		u.rollConfusion(m, func(int) int { return 2 })
		if m.FinalState() != CombatStateRunning {
			t.Fatal("borrowing the last enemy ended the fight")
		}
		want := CombatStateStalemate
		if spent {
			u.MovesLeft = fraction.Zero()
			m.DoneTurn()
			want = CombatStateAttackerWin
		} else {
			m.CurrentTurn++
		}
		if got := m.FinalState(); got != want {
			t.Fatalf("spent=%t state=%v want=%v", spent, got, want)
		}
	}
}

func TestDispelConfusionController(t *testing.T) {
	m, u, d := dispelFixture()
	d.spells.Spells = append(d.spells.Spells, spellbook.Spell{Name: "Confusion", CastCost: 20, Magic: data.SorceryMagic})
	u.AddCurse(data.UnitCurseConfusion)
	u.rollConfusion(m, func(int) int { return 2 })
	m.clearCurses(u)
	d.roll = func(int) int { return 125 }
	m.dispelBenefits(u, m.AttackingArmy.Player, d)
	if !u.HasCurse(data.UnitCurseConfusion) || u.controller() != TeamAttacker {
		t.Fatal("friendly dispel or failed hostile roll returned control")
	}
	d.roll = func(int) int { return 124 }
	m.dispelBenefits(u, m.AttackingArmy.Player, d)
	if u.HasCurse(data.UnitCurseConfusion) || u.controller() != TeamDefender || u.fieldTeam() != TeamAttacker {
		t.Fatal("hostile dispel or remaining winner check")
	}
	u.rollConfusion(m, func(int) int { t.Fatal("cleared curse rolled again"); return 0 })
	if u.controller() != TeamDefender || u.fieldTeam() != TeamDefender {
		t.Fatal("lasting effect after successful dispel")
	}
}

func TestControlLossCredit(t *testing.T) {
	for _, curse := range []data.UnitEnchantment{data.UnitCurseConfusion, data.UnitCursePossession, data.UnitCurseCreatureBinding} {
		m := strategicFixture(true, units.HighMenBowmen, units.GreatDrake)
		u := m.DefendingArmy.units[0]
		u.AddCurse(curse)
		if curse == data.UnitCurseConfusion {
			u.rollConfusion(m, func(int) int { return 2 })
		} else {
			m.SwitchTeams(u)
		}
		m.FinishCombat(CombatStateAttackerWin)
		if u.GetHealth() > 0 || m.DefeatedDefenders != 1 || !m.DefendingArmy.Uncredited[u.Unit] || len(m.AttackingArmy.Uncredited) != 0 {
			t.Errorf("%v should cause one loss and no kill credit", curse)
		}
	}
}

func TestConfusionRandomDestination(t *testing.T) {
	for _, tc := range []struct {
		name                 string
		try, distance, steps int
		teleport             bool
	}{
		{"short", 1, 1, 3, false},
		{"road", 600, 4, 2, false},
		{"blocked", 601, 0, 3, false},
		{"instant", 2, 5, 1, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			kind := units.HighMenSpearmen
			if tc.teleport {
				kind.Abilities = []data.Ability{data.MakeAbility(data.AbilityTeleporting)}
			}
			m, u := movementField(kind)
			m.setTileUnit(u.X, u.Y, nil)
			m.Zone.Site = &BattleSite{}
			u.X, u.Y, u.MovesLeft = 10, 11, fraction.FromInt(tc.steps)
			m.setTileUnit(u.X, u.Y, u)
			for x := 11; x <= 14; x++ {
				m.GetTile(x, 11).Road = true
			}
			foe := m.DefendingArmy.units[0]
			foe.X, foe.Y, foe.MovesLeft = 10, 10, fraction.FromInt(2)
			m.setTileUnit(10, 10, foe)
			u.AddCurse(data.UnitCurseConfusion)
			u.rollConfusion(m, func(int) int { return 1 })
			m.SelectedUnit, m.Turn, m.CurrentTurn = u, TeamAttacker, 1
			rolls := 0
			m.moveConfused(&ProxyActions{Model: m}, func(n int) int {
				rolls++
				if rolls > 1200 || n != 22-rolls%2 {
					t.Fatalf("draw %d of %d", rolls, n)
				}
				if rolls%2 == 1 {
					return 8
				}
				if rolls/2 < tc.try {
					if rolls%4 == 0 {
						return 0
					} // outside the diamond
					return 12 // occupied
				}
				return 12 - tc.distance
			})
			if rolls != min(tc.try, 600)*2 || u.X != 10+tc.distance || u.Y != 11 || !u.MovesLeft.IsZero() || u.LastTurn != 1 || m.SelectedUnit != foe {
				t.Fatalf("%d draws, at %d,%d with %v moves, last turn %d", rolls, u.X, u.Y, u.MovesLeft, u.LastTurn)
			}
		})
	}
}

func TestConfusionAIRandomOrders(t *testing.T) {
	m, _, foe, u := borrowBowmen(t)
	m.AttackingArmy.Auto = true
	u.rollConfusion(m, func(int) int { return 1 })
	actions := &ProxyActions{Model: m}
	m.Update(&ProxySpellSystem{Model: m}, actions, false, 0, 0)
	if u.previousTarget != foe || u.LastTurn != 1 {
		t.Fatal("the AI's input loop should take a normal turn on random movement")
	}
}
