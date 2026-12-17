package game

import (
	"image"
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/serialize"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestCrowdedOrders(t *testing.T) {
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m, _, _ := raidWorld()
		checkCrowdedMarch(t, m, plane)
	}
}

// Optional read-only checks on an existing native map. All changes and
// save/reload cycles take place in memory. No player slots are opened for writing.
func TestCampaignCrowdedOrders(t *testing.T) {
	td := campaignMovementData(t)
	cache := lbx.CacheFromPath(os.Getenv("MOM_DATA"))
	info, err := building.ReadBuildingInfo(cache)
	if err != nil {
		t.Fatal(err)
	}
	spells, err := spellbook.ReadSpellsFromCache(cache)
	if err != nil {
		t.Fatal(err)
	}
	names := hero.ReadNamesPerWizard(cache)
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		var m *GameModel
		if path := os.Getenv("MOM_MOVEMENT_SAVE"); path != "" {
			f, err := os.Open(path)
			if err != nil {
				t.Fatal(err)
			}
			var saved SerializedGame
			err = serialize.Decode(f, &saved)
			f.Close()
			if err != nil {
				t.Fatal(err)
			}
			m = MakeModelFromSerialized(&saved, nil, names, spells, createArtifactPool(cache), info, td)
		} else {
			m = MakeGameModel(td, setup.NewGameSettings{Difficulty: data.DifficultyAverage, LandSize: 1, Magic: data.MagicSettingNormal}, plane, nil, names, spells, createArtifactPool(cache), info)
			m.AddPlayer(setup.WizardCustom{Name: "March", Race: data.RaceOrc, Banner: data.BannerBlue}, true)
		}
		checkCrowdedMarch(t, m, plane)
	}
}

func checkCrowdedMarch(t *testing.T, m *GameModel, plane data.Plane) {
	t.Helper()
	m.Plane = plane
	w := m.GetMap(plane)
	p := m.GetHumanPlayer()
	// Use an empty patch of existing terrain, without replacing a single
	// tile or interfering with an existing army. Flyers cost one per step.
	start := image.Point{}
search:
	for x := 1; x+4 < w.Width(); x++ {
		for y := 2; y+2 < w.Height(); y++ {
			ok := true
			for a := x; a <= x+3 && ok; a++ {
				for b := y - 2; b <= y+2 && ok; b++ {
					ok = !w.ContainsRoad(a, b) && !m.ContainsCity(a, b, plane) && w.GetEncounter(a, b) == nil
					for _, owner := range m.Players {
						if owner.ArmyAt(a, b, plane) != nil {
							ok = false
						}
					}
				}
			}
			if ok {
				start = image.Pt(x, y)
				break search
			}
		}
	}
	if start == (image.Point{}) {
		t.Fatal("no free lane")
	}
	target := start.Add(image.Pt(3, 0))
	p.LiftFogSquare(start.X, start.Y, 4, plane)
	for range 2 {
		p.AddUnit(units.MakeOverworldUnit(units.Sprites, start.X, start.Y, plane))
	}
	for range 8 {
		p.AddUnit(units.MakeOverworldUnit(units.Sprites, target.X, target.Y, plane))
	}
	s := p.FindStack(start.X, start.Y, plane)
	p.SelectedStack = s
	g := &Game{Model: m, Events: make(chan GameEvent, 16)}
	flashes := 0
	yield := func() error { flashes++; return nil }
	g.orderMove(yield, p, target, false)
	if flashes != 0 || len(s.CurrentPath) != 3 {
		t.Fatalf("%v distant crowded route rejected: %v", plane, s.CurrentPath)
	}
	plan := m.travelPlan(p, s, s.CurrentPath, true)
	if !plan.crowded || plan.today != 2 || plan.turns != 2 || plan.uncertain {
		t.Fatalf("wrong preview: %+v", plan)
	}
	for range plan.today {
		next := s.CurrentPath[0]
		cost, ok := m.ComputeTerrainCost(s, s.X(), s.Y(), next.X, next.Y, w, nil)
		if !ok {
			t.Fatal("ordinary approach blocked")
		}
		s.Move(next.X-s.X(), next.Y-s.Y(), cost, m.GetNormalizeCoordinateFunc())
		s.CurrentPath = s.CurrentPath[1:]
	}
	at := image.Pt(s.X(), s.Y())
	m = roundTripFieldwork(t, m)
	p = m.GetHumanPlayer()
	s = p.FindStack(at.X, at.Y, plane)
	if s == nil || len(s.CurrentPath) != 1 || s.CurrentPath[0] != target || !s.OutOfMoves() {
		t.Fatalf("lost queued order on %v", plane)
	}
	s.ResetMoves()
	s.EnableMovers()
	p.SelectedStack = s
	g.Model = m
	g.doMoveSelectedUnit(yield, p)
	if flashes == 0 || len(s.CurrentPath) != 0 || s.X() != at.X || s.Y() != at.Y || p.ArmyAt(target.X, target.Y, plane).Size() != 8 {
		t.Fatal("failed to stop and flash on the arrival turn")
	}
	flashes = 0
	g.orderMove(yield, p, target, false)
	if flashes == 0 || len(s.CurrentPath) != 0 {
		t.Fatal("immediate overflow accepted")
	}
	p.RemoveUnit(p.FindStack(target.X, target.Y, plane).Units()[0])
	flashes = 0
	g.orderMove(yield, p, target, false)
	if flashes != 0 || len(s.CurrentPath) != 1 || s.CurrentPath[0] != target {
		t.Fatal("vacated destination still blocked")
	}
	t.Logf("%v %dx%d preserved the march and rechecked 2+8 then 2+7", plane, w.Width(), w.Height())
}
