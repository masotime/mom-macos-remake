package cityview

import (
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/cityview/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

func TestPopulationSheets(t *testing.T) {
	old := scale.HD
	scale.HD = true
	defer func() { scale.HD = old }()
	seen := map[*ebiten.Image]bool{}
	for _, race := range append(data.ArcanianRaces(), data.MyrranRaces()...) {
		for j := range 3 {
			p := citizenArt(race, j)
			if p == nil || seen[p] || p.Bounds().Dy() < 400 {
				t.Errorf("missing, shared or small figure %v %d", race, j)
			}
			seen[p] = true
			idx := [...]int{getRaceFarmerIndex(race), getRaceWorkerIndex(race), getRaceRebelIndex(race)}[j]
			if hdart.Picture("backgrnd.lbx", idx) != p {
				t.Fatalf("help painting differs from city for %v / %d", race, j)
			}
		}
	}
	for _, name := range []string{"skyrealm", "wither", "blight", "flourish", "myrror", "valley"} {
		if b := readPainting(name).Bounds(); b.Dx() < 206*7 || b.Dy() < 96*7 {
			t.Errorf("small city plate %s %v", name, b)
		}
	}
}

func TestDwellingVariants(t *testing.T) {
	seen := map[*ebiten.Image]int{}
	for _, i := range []int{25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 41, 105, 106, 107, 108} {
		im := hdart.Picture("cityscap.lbx", i)
		if im == nil || seen[im] != 0 {
			t.Fatalf("plot %d missing or same as %d", i, seen[im])
		}
		seen[im] = i
	}
	for _, i := range []int{12, 40, 76, 81, 83, 84, 85, 114} {
		if hdart.Scene(i) == nil {
			t.Errorf("missing special plot %d", i)
		}
	}
}
