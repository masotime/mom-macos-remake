package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func TestAttackMovementOnce(t *testing.T) {
	for _, speed := range []int{1, 2, 3, 4} {
		troop := units.HighMenSpearmen
		troop.Count, troop.HitPoints, troop.MovementSpeed = 1, 90, speed
		m := strategicFixture(true, troop, troop)
		a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
		a.MovesLeft = a.GetMovementSpeed()
		m.meleeAttack(a, d)
		if !a.MovesLeft.Equals(fraction.Make(speed, 2)) {
			t.Fatal("first attack", speed, a.MovesLeft)
		}
		m.meleeAttack(a, d)
		if !a.MovesLeft.Equals(fraction.Zero()) || d.Attacked != 2 {
			t.Fatal("second attack", speed)
		}
	}
}

func TestFearUsesAttackerTwice(t *testing.T) {
	scary, ordinary := units.HighMenSpearmen, units.HighMenSpearmen
	scary.Abilities = []data.Ability{data.MakeAbility(data.AbilityCauseFear), data.MakeAbilityValue(data.AbilityToHit, 100)}
	ordinary.Resistance = -1
	scary.MeleeAttackPower = 5
	ordinary.Defense = 0
	ordinary.HitPoints = 30
	for _, attacking := range []bool{true, false} {
		m := strategicFixture(true, scary, ordinary)
		a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
		if attacking {
			m.meleeAttack(a, d)
			if a.GetDamage() != 0 || d.GetDamage() != 0 {
				t.Fatal("all figures should lose their blows")
			}
		} else {
			m.meleeAttack(d, a)
			if d.GetDamage() == 0 {
				t.Fatal("fear should not cancel defender's counter")
			}
		}
	}
}

func TestPoisonAndVampiric(t *testing.T) {
	troop := units.HighMenSpearmen
	troop.Abilities = []data.Ability{data.MakeAbilityValue(data.AbilityPoisonTouch, 2), data.MakeAbility(data.AbilityCreateUndead)}
	victim := units.HighMenSpearmen
	victim.Resistance = 4
	m := strategicFixture(true, troop, victim)
	a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	var hits wounds
	high := func(int) int { return 9 }
	hits.touches(a, d, artifact.Melee, 3, high)
	if hits[DamageUndead] != 6 {
		t.Fatal("poison rolls per figure", hits)
	}
	d.AddEnchantment(data.UnitEnchantmentMagicImmunity)
	hits.touches(a, d, artifact.Thrown, 2, high)
	if hits[DamageNormal] != 4 {
		t.Fatal("poison bypasses magical immunity but doesn't drain", hits)
	}
	d.RemoveEnchantment(data.UnitEnchantmentMagicImmunity)
	h := hero.MakeHeroSimple(hero.HeroBrax)
	h.Equipment[0] = &artifact.Artifact{Type: artifact.ArtifactTypeSword, Powers: []artifact.Power{
		{Type: artifact.PowerTypeAbility1, Ability: data.ItemAbilityVampiric},
		{Type: artifact.PowerTypeAbility2, Ability: data.ItemAbilityDeath},
	}}
	b := m.AttackingArmy.AddUnit(h)
	b.Model, b.Team = m, TeamAttacker
	start := b.GetHealth()
	hits = wounds{}
	hits.touches(b, d, artifact.Missile, 1, high)
	if hits.total() != 0 {
		t.Fatal("sword powers leaked to missile")
	}
	hits.touches(b, d, artifact.Melee, 1, high)
	if hits[DamageUndead] != 6 || hits[DamageNormal] != 1 || b.GetHealth() != start+6 {
		t.Fatal("Vampiric and Death", hits, b.GetHealth(), start)
	}
}

func TestVolleyOneTouchPerFigure(t *testing.T) {
	troop := units.HighMenBowmen
	troop.Abilities = []data.Ability{data.MakeAbilityValue(data.AbilityPoisonTouch, 2)}
	troop.RangedAttackPower = 1
	victim := units.HighMenSpearmen
	victim.Resistance = -1
	victim.HitPoints = 80
	m := strategicFixture(true, troop, victim)
	a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	effect := m.CreateRangeAttackEffect(a, &FakeDamageIndicators{}, true)
	effect(d)
	n := d.GetDamage()
	for i := 1; i < a.Figures(); i++ {
		effect(d)
	}
	if n != d.GetDamage() || n < 2*a.Figures() || n > 3*a.Figures() {
		t.Fatal("volley", n, d.GetDamage())
	}
}

type volleyCounter int

func (v *volleyCounter) CreateRangeAttack(a *ArmyUnit, d RangeTarget, firstVolley bool) { *v++ }

func TestHasteAmmunition(t *testing.T) {
	m := strategicFixture(true, units.Warlocks, units.HighMenSpearmen)
	a, d := m.AttackingArmy.units[0], m.DefendingArmy.units[0]
	a.AddEnchantment(data.UnitEnchantmentHaste)
	a.RangedAttacks = 4
	var count volleyCounter
	m.rangeAttack(a, d, &count)
	if count != 2 || a.RangedAttacks != 2 || d.Attacked != 1 {
		t.Fatal("double shot", count, a.RangedAttacks, d.Attacked)
	}
	m.fourthSlot = a
	m.rangeAttack(a, d, &count)
	if count != 3 || a.RangedAttacks != 1 {
		t.Fatal("fourth slot", count, a.RangedAttacks)
	}
}
