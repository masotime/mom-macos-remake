package combat

import (
	"math/rand/v2"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func strategicFixture(human bool, a, b units.Unit) *CombatModel {
	player, other := makeTestCombatPlayer(human), makeTestCombatPlayer(false)
	player.Wizard.Banner, other.Wizard.Banner = data.BannerBlue, data.BannerBrown
	m := &CombatModel{AttackingArmy: &Army{Player: player}, DefendingArmy: &Army{Player: other}}
	for team, u := range []units.Unit{a, b} {
		army := m.AttackingArmy
		if Team(team) == TeamDefender {
			army = m.DefendingArmy
		}
		f := army.AddUnit(units.MakeOverworldUnit(u, 1, 1, data.PlaneArcanus))
		f.Team, f.Model = Team(team), m
		army.Range = fraction.FromInt(1)
	}
	return m
}

func TestStrategicStrength(t *testing.T) {
	for d, hp := range []int{15, 18, 21, 24, 60, 120, 240} {
		if effectiveHits(10, d) != hp {
			t.Errorf("defense %d", d)
		}
	}
	for power, v := range []int{0, 34, 80, 160, 240, 360} {
		if threat(power, 6, 20) != v {
			t.Errorf("power %d", power)
		}
	}
	for _, human := range []bool{true, false} {
		m := strategicFixture(human, units.HighMenSpearmen, units.HighMenSpearmen)
		a := strategicArmy(m.AttackingArmy, data.MagicNone, false, !human)
		d := strategicArmy(m.DefendingArmy, data.MagicNone, true, !human)
		if d.melee != 45 || d.hits != 16 || d.raw != 8 {
			t.Fatalf("spearmen %+v", d)
		}
		if human && (a.melee != 45 || a.hits != 16) || !human && (a.melee != 67 || a.hits != 24) {
			t.Errorf("human %t %+v", human, a)
		}
		m.AttackingArmy.units[0].TakeDamage(2, DamageNormal)
		injured := strategicArmy(m.AttackingArmy, data.MagicNone, false, false)
		if injured.melee != 34 || injured.hits != 12 || injured.raw != 6 {
			t.Errorf("injured %+v", injured)
		}
	}
}

func TestStrategicTownDefense(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSpearmen)
	m.Zone.City = &city.City{}
	defender := m.DefendingArmy.units[0]
	if defender.GetDefense() != 2 {
		t.Fatal("town bonus leaked into tactical stats", defender.GetDefense())
	}
	a := strategicArmy(m.AttackingArmy, data.MagicNone, false, false)
	d := strategicArmy(m.DefendingArmy, data.MagicNone, true, false)
	if a.hits != 16 || d.hits != 96 {
		t.Errorf("unwalled town, got %d attacking and %d defending effective hits", a.hits, d.hits)
	}
	d.hits-- // force one casualty roll on the winning side
	weight := 0
	d.losses(m, true, func(n int) int {
		weight = n
		return 0
	})
	if weight != 25 || defender.GetHealth() != 5 || defender.GetDefense() != 2 {
		t.Errorf("weight %d, health %d, armor %d", weight, defender.GetHealth(), defender.GetDefense())
	}
}

func TestStrategicCasualties(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSpearmen)
	a := m.AttackingArmy.units[0]
	// 4 damage vs 1, followed by 4 vs 0 three more times.
	rolls := []int{9, 2, 9, 0, 9, 0, 9, 0, 0}
	if m.resolveStrategic(func(n int) int {
		if len(rolls) == 0 {
			t.Fatal("unexpected extra exchange")
		}
		k := rolls[0]
		rolls = rolls[1:]
		return k
	}) != CombatStateAttackerWin || a.GetHealth() != 5 || m.DefeatedDefenders != 1 || len(m.DefendingArmy.KilledUnits) != 1 || len(m.DefendingArmy.units) != 0 {
		t.Errorf("casualty result %v %v %v", m.FinishState, a.GetHealth(), m.DefeatedDefenders)
	}
}

// Replay the entire exchange, including computer-only bonuses and the
// reserve check at a distance. Both sides have spells, only one can spend.
func TestStrategicDuelAtRange(t *testing.T) {
	m := strategicFixture(false, units.BeastmenMagician, units.OrcCavalry)
	a, d := m.AttackingArmy, m.DefendingArmy
	attacker, defender := a.Player.(*playerlib.Player), d.Player.(*playerlib.Player)
	defender.Wizard.Banner = data.BannerRed
	attacker.Mana, defender.Mana = 31, 7
	a.ManaPool, d.ManaPool = 25, 9
	a.Range, d.Range = fraction.Make(3, 2), fraction.FromInt(2)
	attacker.Wizard.SetMagicLevel(data.ChaosMagic, 1)
	attacker.Wizard.SetMagicLevel(data.LifeMagic, 4)
	defender.Wizard.SetMagicLevel(data.ChaosMagic, 3)
	seed := dice.Seed(519)
	if state := m.resolveStrategic(seed.IntN); state != CombatStateAttackerWin || len(a.units) != 1 || len(d.units) != 0 {
		t.Fatalf("winner %v, surviving units %d and %d", state, len(a.units), len(d.units))
	}
	if a.units[0].GetHealth() != 8 || a.Player.GetMana() != 7 || d.Player.GetMana() != 7 || seed != 2505538095 {
		t.Fatalf("survivor health %d, mana %d and %d, seed %d", a.units[0].GetHealth(), a.Player.GetMana(), d.Player.GetMana(), seed)
	}
}

func TestStrategicBooks(t *testing.T) {
	p := makeTestCombatPlayer(true)
	p.Mana = 40
	p.Wizard.SetMagicLevel(data.ChaosMagic, 4)
	p.Wizard.SetMagicLevel(data.LifeMagic, 3)
	base := &Army{Player: p, Range: fraction.Make(3, 2), ManaPool: 30}
	side := strategicArmy(base, data.NatureMagic, false, false)
	if side.skill != 26 || side.cast != 10 || side.attack+side.boost+side.heal != 0 {
		t.Fatalf("hostile node %+v", side)
	}
	side = strategicArmy(base, data.ChaosMagic, false, false)
	if side.attack != 40 || side.boost != 12 || side.heal != 0 {
		t.Fatalf("matching node %+v", side)
	}
	side = strategicArmy(base, data.NatureMagic, true, false)
	side.ranged = 100
	high := func(int) int { return 9 }
	if side.attack != 40 || side.boost != 4 || side.heal != 6 || side.strike(true, high) != 10 || side.hits != 12 || side.heal != 3 || side.skill != 16 || p.Mana != 25 {
		t.Fatalf("defending %+v", side)
	}
	side.strike(false, high)
	if side.hits != 20 || side.skill != 11 || side.cast != 5 || p.Mana != 10 {
		t.Fatalf("melee %+v", side)
	}
}

func TestStrategicDeployment(t *testing.T) {
	random := rand.New(rand.NewPCG(4, 2))
	for i := range 200 {
		m := strategicFixture(i%2 == 0, units.HighMenBowmen, units.GreatDrake)
		if m.resolveStrategic(random.IntN) != CombatStateDefenderWin || m.DefeatedAttackers != 1 || m.DefeatedDefenders != 0 {
			t.Fatalf("trial %d %v", i, m.FinishState)
		}
	}
}

func TestStrategicMutualLoss(t *testing.T) {
	m := strategicFixture(true, units.HighMenSpearmen, units.HighMenSpearmen)
	if m.resolveStrategic(func(n int) int { return n - 1 }) != CombatStateMutualLoss || m.DefeatedAttackers != 1 || m.DefeatedDefenders != 1 {
		t.Fatalf("simultaneous defeat %v", m.FinishState)
	}
}

func TestStrategicEldritchWeapon(t *testing.T) {
	for _, tc := range []struct {
		raw     units.Unit
		missile bool
	}{
		{units.HighMenBowmen, true},
		{units.Catapult, false},
		{units.Warship, false},
		{units.HighMenMagician, false},
	} {
		m := strategicFixture(true, tc.raw, units.HighMenSpearmen)
		u := m.AttackingArmy.units[0]
		melee, ranged := u.strategicStrength(false), u.strategicStrength(true)
		if ranged == 0 {
			t.Fatalf("%s has no ranged attack", tc.raw.Name)
		}
		u.Unit.AddEnchantment(data.UnitEnchantmentEldritchWeapon)
		if tc.missile {
			ranged = ranged * 5 / 4
		}
		if got := u.strategicStrength(true); got != ranged {
			t.Errorf("%s ranged rating %d, want %d", tc.raw.Name, got, ranged)
		}
		if got := u.strategicStrength(false); got != melee*5/4 {
			t.Errorf("%s melee rating %d, want %d", tc.raw.Name, got, melee*5/4)
		}
	}
}
