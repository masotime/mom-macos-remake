package main

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// Check the native units separately. Hit, release and all six movement
// poses are included, with 8 bearings on the turntable for each entry.
func (a *audit) units() error {
	if a.at == len(units.AllUnits) {
		fmt.Printf("Checked %d units, %d ranged attacks and %d pose frames\n", a.at, a.ranged, a.frames)
		return ebiten.Termination
	}
	s := a.app.Stage()
	t := s.Take()
	t.Actor = units.AllUnits[a.at]
	t.View.Figures = t.Actor.GetVisibleCount()
	t.View.Zoom = *zoom
	if *layout >= 0 {
		t.View.Framing = combat.Framing(*layout)
	}
	for _, entry := range []struct {
		motion combat.Motion
		ticks  []int
	}{
		{combat.Rest, []int{0}},
		{combat.Walk, []int{0, 4, 8, 12, 16, 20}},
		{combat.Strike, []int{15, 22, 29, 36}},
		{combat.Guard, []int{21}},
		{combat.Emerge, []int{0, 24, 60}},
		{combat.Rotate, []int{0, 24, 48, 72, 96, 120, 144, 168}},
		{combat.Shoot, []int{10, 15, 20, 25, 32, 44}},
	} {
		if entry.motion == combat.Shoot {
			if t.Actor.RangedAttackPower <= 0 {
				continue
			}
			a.ranged++
		}
		t.View.Motion = entry.motion
		if err := s.SetTake(t); err != nil {
			return err
		}
		for _, tick := range entry.ticks {
			if err := s.DrawFrame(a.panel, tick); err != nil {
				return fmt.Errorf("%s %s at %d: %w", t.Actor.Name, t.View.Motion, tick, err)
			}
			a.frames++
		}
	}
	sample(a.panel, a.thumb)
	if a.at%20 == 0 {
		fmt.Printf("Unit %d / %d   %s\n", a.at+1, len(units.AllUnits), t.Actor.Name)
	}
	a.at++
	return nil
}
