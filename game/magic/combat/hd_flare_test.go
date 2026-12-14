package combat

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

func TestHDFlare(t *testing.T) {
	_ = flareShader()
	for id, name := range impactSigils {
		if skin.Charm(name, nil) == nil {
			t.Errorf("CMBTFX %d %q has no symbol", id, name)
		}
	}
}
