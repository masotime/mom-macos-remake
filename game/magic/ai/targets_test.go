package ai

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestFieldRating(t *testing.T) {
	for n := 1; n <= 40; n++ {
		if enoughForce(n*3, n*4) || !enoughForce(n*3+1, n*4) {
			t.Fatal("strict cutoff", n)
		}
	}
	u := units.MakeOverworldUnit(units.HighMenSpearmen, 0, 0, data.PlaneArcanus)
	raw := combat.FieldStrength(u)
	if raw%10 == 0 || fieldRating([]units.StackUnit{u, u, u, u, u, u, u, u, u}) != 9*(raw/10) {
		t.Fatal("rating roundoff", raw)
	}
	e := &maplib.ExtraEncounter{Units: []units.Unit{u.GetRawUnit(), u.GetRawUnit()}}
	if defenderRating(e) != 2*(raw/10) {
		t.Fatal("duplicated guard count", defenderRating(e))
	}
	m := &maplib.Map{Map: terrain.MakeMap(40, 60)}
	target := fieldTarget{value: 50, point: image.Pt(0, 5)}
	if target.weight(m, image.Pt(59, 5)) != 12 || target.weight(m, image.Pt(30, 5)) != 1 {
		t.Fatal("wrap, floor or distance")
	}
}
