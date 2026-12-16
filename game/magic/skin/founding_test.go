package skin

import (
	"image/png"
	"math"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

func TestFoundingLandscapes(t *testing.T) {
	land := make(map[terrain.TerrainType]bool)
	for i := 0; i < terrain.MyrrorStart; i++ {
		tile := terrain.GetTile(i)
		if tile.IsLand() && !tile.IsMagic() {
			land[tile.TerrainType()] = true
		}
	}
	for kind, label := range FoundingTerrains {
		if label == "" || !land[kind] {
			t.Fatalf("unexpected or repeated site %v (%q)", kind, label)
		}
		delete(land, kind)
		for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
			want := "founding-" + strings.ToLower(plane.String()) + "-" + strings.ToLower(kind.String())
			if kind == terrain.Grass {
				want = "firstlight"
				if plane == data.PlaneMyrror {
					want = "strangedawn"
				}
				if foundingArt(plane, terrain.Unknown) != want {
					t.Fatal("wrong fallback on", plane)
				}
			}
			if got := foundingArt(plane, kind); got != want {
				t.Fatalf("%v %v: got %q, want %q", plane, kind, got, want)
			}
			f, err := files.Open(want + ".png")
			if err != nil {
				t.Fatal(err)
			}
			cfg, err := png.DecodeConfig(f)
			f.Close()
			if err != nil || cfg.Width < 1500 || math.Abs(float64(cfg.Width)/float64(cfg.Height)-1.6) > .01 {
				t.Errorf("invalid landscape %s (%d × %d): %v", want, cfg.Width, cfg.Height, err)
			}
		}
	}
	if len(land) != 0 {
		t.Fatal("missing landscapes", land)
	}
}
