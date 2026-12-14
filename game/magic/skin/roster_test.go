package skin_test

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestRosterPortraits(t *testing.T) {
	for _, u := range units.AllUnits {
		face := skin.PortraitFor(u.LbxFile, u.Index)
		if face == nil {
			t.Errorf("%s %d %s %s", u.LbxFile, u.Index, u.Race.String(), u.Name)
		} else if face.Bounds().Dx() < 200 || face.Bounds().Dy() < 200 {
			t.Errorf("%s %d undersized %s %v", u.LbxFile, u.Index, u.Name, face.Bounds())
		}
	}
	for _, id := range []int{-1, 120, 256} {
		if skin.PortraitFor("units1.lbx", id) != nil || skin.PortraitFor("units2.lbx", id) != nil {
			t.Errorf("unrecognized id %d was matched", id)
		}
	}
}
