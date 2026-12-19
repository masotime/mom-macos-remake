package cityview

import (
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/cityview/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

type townEvent struct {
	productionValley
	plague, boom bool
}

func (e *townEvent) PlagueActive(*city.City) bool         { return e.plague }
func (e *townEvent) PopulationBoomActive(*city.City) bool { return e.boom }

func TestPopulationDuringTownEvents(t *testing.T) {
	events := &townEvent{plague: true}
	c := city.MakeCity("Test", 6, 6, data.RaceHighElf, nil, productionValley{}, events, recruitTown{})
	for _, tc := range []struct {
		pop, faces int
		note       string
	}{
		{18210, 10, "takes 1,000"},
		{11000, 10, "takes 1,000"},
		{10990, 9, "90%"},
		{3380, 2, "20%"},
		{2460, 0, "spares"},
		{1530, 0, "restores"},
	} {
		c.Population, c.Farmers = tc.pop, tc.pop/1000
		report := populationReport(c)
		if c.PlagueLossFaces() != tc.faces || !strings.Contains(report.note, tc.note) ||
			!strings.Contains(populationLabel(c), "Plague") || strings.Contains(report.summary, "Next month") {
			t.Fatalf("population %d, %s, %s", tc.pop, report.summary, report.note)
		}
	}
	events.plague, events.boom = false, true
	if !strings.Contains(populationLabel(c), "Boom") || !strings.Contains(populationReport(c).summary, "Next month") {
		t.Fatal("boom missing or forecast suppressed after plague")
	}
}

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
