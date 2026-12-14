package maplib

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"testing"
)

type nodeOwner data.BannerType

func (n nodeOwner) GetBanner() data.BannerType { return data.BannerType(n) }

func TestGuardianChallenge(t *testing.T) {
	a, b := nodeOwner(data.BannerRed), nodeOwner(data.BannerGreen)
	bad := func(int) int { t.Fatal("unexpected roll"); return 0 }
	n := &ExtraMagicNode{}
	if !n.meld(a, units.MagicSpirit, bad) || n.CanMeld(a, units.MagicSpirit) || n.CanMeld(b, units.GreatDrake) {
		t.Fatal("initial binding")
	}
	if !n.meld(a, units.GuardianSpirit, bad) || !n.GuardianSpiritMeld || n.CanMeld(a, units.GuardianSpirit) {
		t.Fatal("reinforcement")
	}
	n.Warped = true
	if n.meld(b, units.GuardianSpirit, bad) {
		t.Fatal("warped")
	}
	n.Warped = false
	for _, spirit := range []units.Unit{units.GuardianSpirit, units.MagicSpirit} {
		for i := range 100 {
			test := *n
			ok := test.meld(b, spirit, func(n int) int {
				if n != 100 {
					t.Fatal("wrong die")
				}
				return i
			})
			if ok != (i < 25) || (test.MeldingWizard == b) != ok || test.GuardianSpiritMeld != (!ok || spirit.Equals(units.GuardianSpirit)) {
				t.Fatalf("face %d: %+v", i+1, test)
			}
		}
	}
}
