package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestRehearsalScrub(t *testing.T) {
	r := NewRehearsal(units.Longbowmen, units.GuardianSpirit, data.BannerBlue, data.BannerGreen)
	defer r.Close()
	for _, step := range []struct {
		motion     Motion
		tick, pose int
	}{
		{Rest, 0, 0}, {Walk, 23, 6}, {Strike, 30, 9}, {Guard, 44, 11}, {Guard, 45, 0},
		{Shoot, 25, 10}, {Shoot, 29, 0}, {Shoot, 10, 7}, {Shoot, 9, 0},
		{Strike, 43, 0}, {Strike, 15, 7}, {Walk, 0, 1}, {Emerge, 0, 0}, {Rest, 18, 0},
	} {
		pose, facing := r.Pose(RehearsalView{Motion: step.motion, Facing: units.FacingRight, Figures: 2}, step.tick)
		if pose != step.pose || facing != units.FacingRight || r.actor.VisibleFigures() != 2 {
			t.Fatalf("%v at %d got pose %d facing %d with %d survivors", step.motion, step.tick, pose, facing, r.actor.VisibleFigures())
		}
		if step.motion != Emerge && r.actor.Height != 0 {
			t.Fatal("stale emergence state")
		}
	}
}

func TestRehearsalRoster(t *testing.T) {
	for _, u := range units.AllUnits {
		r := NewRehearsal(u, u, data.BannerGreen, data.BannerBrown)
		for i := range 8 {
			_, f := r.Pose(RehearsalView{Motion: Rotate, Facing: units.FacingUpLeft, Figures: 1}, 24*i)
			if f != units.Facing((i+7)%8) || r.target.Facing != (f+4)%8 || r.actor.VisibleFigures() != 1 {
				t.Fatalf("%s at %d has facing %d and %d figures", u.Name, i, f, r.actor.VisibleFigures())
			}
		}
		for _, m := range []Motion{Rest, Walk, Strike, Shoot, Guard, Emerge, Rotate} {
			v := RehearsalView{Motion: m, Facing: units.FacingRight, Figures: u.GetVisibleCount()}
			for _, tick := range []int{m.Ticks() - 1, 30, 0} {
				pose, _ := r.Pose(v, tick)
				if pose < 0 || pose >= 12 || r.actor.VisibleFigures() != u.GetVisibleCount() {
					t.Fatalf("%s %s frame %d has pose %d and %d figures", u.Name, m, tick, pose, r.actor.VisibleFigures())
				}
			}
		}
		r.Close()
	}
}
