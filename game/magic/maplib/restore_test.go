package maplib

import (
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"testing"
)

func TestReconstructMapRetainsPlane(t *testing.T) {
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m := ReconstructMap(SerializedMap{}, nil, nil, nil, plane)
		if m.Plane != plane {
			t.Fatalf("got %v want %v", m.Plane, plane)
		}
	}
}
