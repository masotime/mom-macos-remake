package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Exercise the same action boundary as the wizard and unit auto-casters.
// The movement loop is entitled to start as soon as DoProjectiles returns.
func TestAutoAwaitsSummon(t *testing.T) {
	useHD(t)
	m, _ := movementField(units.HighMenSpearmen)
	m.Events = make(chan CombatEvent, 8)
	s := &CombatScreen{Model: m, Events: m.Events}
	u := m.summonUnit(m.AttackingArmy, 6, 6, units.PhantomWarrior, units.FacingDown, true)
	m.AddProjectile(s.CreateSummoningCircle(6, 6).asSpell("Phantom Warriors"))
	frames := 0
	last := u.Height
	actions := AIUnitActions{combat: s, yield: func() error {
		frames++
		if u.Height < last || u.Height > last+1 {
			t.Fatalf("skipped rise step %d to %d", last, u.Height)
		}
		last = u.Height
		return nil
	}}
	actions.DoProjectiles()
	if u.Height != 0 || last != 0 || frames < 54 || len(m.Projectiles) != 0 || len(m.Events) > 0 {
		t.Fatalf("returned control after %d frames, height %d, %d pending events", frames, u.Height, len(m.Events))
	}
	after := frames
	actions.DoProjectiles()
	if frames != after {
		t.Fatal("the next order replayed the summoning")
	}
}

func TestCastAwaitsFollowupRise(t *testing.T) {
	useHD(t)
	m, u := movementField(units.HighMenSpearmen)
	m.Events = make(chan CombatEvent, 8)
	s := &CombatScreen{Model: m, Events: m.Events}
	s.observeEffects()
	s.Events <- &CombatDoSingleAuto{}
	m.AddProjectile(hdCast("Healing", u, func(target *ArmyUnit) { m.rise(target) }))
	updates := s.resolveCast(func() error { return nil })
	if !updates.SingleAuto || u.Height != 0 || len(s.Events) != 0 || s.Counter < 54 {
		t.Fatalf("follow-up cast lost single auto or returned before the rise at tick %d", s.Counter)
	}
}
