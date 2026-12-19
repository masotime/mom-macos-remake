package combat

import (
	"math"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestMissileArc(t *testing.T) {
	for _, u := range units.AllUnits {
		if u.RangedAttackPower == 0 {
			continue
		}
		v := volley{kind: u.Missile, span: 80}
		lo, a := v.curve(0, 1, 0)
		mid, b := v.curve(0, 1, .5)
		hi, d := v.curve(0, 1, 1)
		if lo != 0 || hi != 0 || b != 0 {
			t.Fatal("endpoints or tangent", u.Name)
		}
		if u.RangedAttackDamageType == units.DamageRangedMagical {
			if mid != 0 || a != 0 || d != 0 {
				t.Fatal("curved magic", u.Name)
			}
		} else if mid >= 0 || a >= 0 || d <= 0 || math.Abs(a+d) > 1e-9 {
			t.Fatal("missing physical arc", u.Name)
		}
	}
}
