package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

func TestHDFlare(t *testing.T) {
	_ = flareShader()
	_ = magicShader()
	for name, e := range effectBook {
		if e.Scope != Blessing && e.Scope != Affliction {
			continue
		}
		if skin.Charm(name, nil) == nil {
			t.Errorf("%q has no symbol", name)
		}
	}
}
