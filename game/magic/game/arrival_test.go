package game

import (
	"image"
	"os"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/player"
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
	campaignMarches(t, checkCrowdedMarch)
}

func TestCampaignPatrolDetour(t *testing.T) {
	campaignMarches(t, checkPatrolDetour)
}

func campaignMarches(t *testing.T, check func(*testing.T, *GameModel, data.Plane)) {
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
		check(t, m, plane)
	}
}

func emptyLane(t *testing.T, m *GameModel, plane data.Plane) image.Point {
	t.Helper()
	m.Plane = plane
	w := m.GetMap(plane)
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
	return start
}

func checkCrowdedMarch(t *testing.T, m *GameModel, plane data.Plane) {
	t.Helper()
	start := emptyLane(t, m, plane)
	p := m.GetHumanPlayer()
	w := m.GetMap(plane)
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
	g.doMoveSelectedUnit(yield, &GameEventMoveUnit{Player: p})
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

func TestPatrolDetour(t *testing.T) {
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m, _, _ := raidWorld()
		checkPatrolDetour(t, m, plane)
	}
}

func checkPatrolDetour(t *testing.T, m *GameModel, z data.Plane) {
	t.Helper()
	start := emptyLane(t, m, z)
	p := m.GetHumanPlayer()
	if len(m.Players) == 1 {
		m.AddPlayer(setup.WizardCustom{Name: "Neighbor", Banner: data.BannerYellow, Race: data.RaceOrc}, false)
	}
	q := m.Players[1]
	p.AddUnit(units.MakeOverworldUnit(units.Sprites, start.X, start.Y, z))
	s := p.FindStack(start.X, start.Y, z)
	block, goal := start.Add(image.Pt(1, 0)), start.Add(image.Pt(2, 0))
	s.CurrentPath = pathfinding.Path{block, goal}
	q.AddUnit(units.MakeOverworldUnit(units.OrcEngineers, block.X, block.Y, z))
	if rel, ok := q.GetDiplomaticRelation(p); ok {
		rel.VisibleRelation = 0
	}
	p.LiftFogSquare(start.X, start.Y, 3, z)
	m = roundTripFieldwork(t, m)
	p = m.GetHumanPlayer()
	s = p.FindStack(start.X, start.Y, z)
	p.LiftFogSquare(start.X, start.Y, 3, z)
	if s == nil || !slices.Equal(s.CurrentPath, pathfinding.Path{block, goal}) {
		t.Fatalf("queued order missing after loading on %v", z)
	}
	if !m.checkMarch(p, s, 0, m.ComputeCityStackInfo()) || len(s.CurrentPath) == 0 ||
		slices.Contains(s.CurrentPath, block) || s.CurrentPath[len(s.CurrentPath)-1] != goal {
		t.Fatalf("march did not detour around the patrol: %v", s.CurrentPath)
	}
	t.Logf("%v %dx%d rerouted to %v via %v", z, m.GetMap(z).Width(), m.GetMap(z).Height(), goal, s.CurrentPath)
}

func TestRivalPatrolOnMarch(t *testing.T) {
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m, _, _ := raidWorld()
		human := m.GetHumanPlayer()
		rival := m.AddPlayer(setup.WizardCustom{Name: "Neighbor", Banner: data.BannerYellow, Race: data.RaceOrc}, false)
		rival.AwarePlayer(human)
		human.AwarePlayer(rival)
		outward, _ := rival.GetDiplomaticRelation(human)
		inward, _ := human.GetDiplomaticRelation(rival)
		outward.Hostility = player.HostilityAnnoyed
		rival.LiftFogSquare(2, 7, 3, plane)
		patrol := image.Pt(2, 7)
		human.AddUnit(units.MakeOverworldUnit(units.OrcEngineers, 2, 7, plane))
		rival.AddUnit(units.MakeOverworldUnit(units.OrcSpearmen, 1, 7, plane))
		canPass := func() bool {
			return !m.marchBlockers(rival, plane, rival.GetFog(plane), 1)[patrol]
		}
		inward.VisibleRelation = -40
		if canPass() {
			t.Fatal("relation at the boundary allowed a fight")
		}
		inward.VisibleRelation = -41
		if !canPass() {
			t.Fatal("rival could not fight an equally sized hostile patrol en route")
		}
		stack := rival.FindStack(1, 7, plane)
		stack.ResetMoves()
		stack.EnableMovers()
		// Narrow the lane to force the route through the patrol.
		m.GetMap(plane).Map.Terrain[2][6] = 0
		m.GetMap(plane).Map.Terrain[2][8] = 0
		path, found := m.FindPath(1, 7, 3, 7, rival, stack, rival.GetFog(plane))
		if !found || len(path) != 2 || path[0] != patrol {
			t.Fatalf("did not plan the intercept on %v: %v", plane, path)
		}
		stack.CurrentPath = path
		battle := &towerAttack{} // retreats after recording the defending force
		m.doAiMoveUnit(battle, rival, stack)
		if battle.guards != 1 || stack.X() != 1 {
			t.Fatalf("expected contact and withdrawal on %v", plane)
		}

		outward.PeaceCounter = 1
		if canPass() {
			t.Fatal("planned an attack during enforced peace")
		}
		outward.PeaceCounter = 0
		outward.Hostility = player.HostilityNone
		if canPass() {
			t.Fatal("planned a fight without permission to march")
		}
		outward.Hostility = player.HostilityAnnoyed
		human.AddUnit(units.MakeOverworldUnit(units.OrcSpearmen, 2, 7, plane))
		if canPass() {
			t.Fatal("rival walked into a larger patrol")
		}
	}
}

func TestPatrolAppearsMidMarch(t *testing.T) {
	m, _, _ := raidWorld()
	p := m.GetHumanPlayer()
	q := m.AddPlayer(setup.WizardCustom{Name: "Neighbor", Banner: data.BannerYellow, Race: data.RaceOrc}, false)
	z := data.PlaneArcanus
	x := image.Pt(1, 7)
	block, goal := image.Pt(2, 7), image.Pt(3, 7)
	p.AddUnit(units.MakeOverworldUnit(units.Sprites, x.X, x.Y, z))
	q.AddUnit(units.MakeOverworldUnit(units.OrcEngineers, block.X, block.Y, z))
	s := p.FindStack(x.X, x.Y, z)
	recheck := func() bool {
		s.CurrentPath = pathfinding.Path{x, block, goal}
		if !m.checkMarch(p, s, 1, m.ComputeCityStackInfo()) || len(s.CurrentPath) < 3 ||
			s.CurrentPath[0] != x || s.CurrentPath[len(s.CurrentPath)-1] != goal {
			t.Fatalf("lost route or origin: %v", s.CurrentPath)
		}
		return slices.Contains(s.CurrentPath, block)
	}
	if !recheck() {
		t.Fatal("unseen patrol revealed")
	}
	p.LiftFogSquare(x.X, x.Y, 3, z)
	q.AwarePlayer(p)
	rel, _ := q.GetDiplomaticRelation(p)
	rel.VisibleRelation = -40
	if recheck() {
		t.Fatal("walked into the newly visible engineers")
	}
	rel.VisibleRelation = -41
	if m.marchBlockers(p, z, p.GetFog(z), s.Size())[block] {
		t.Fatal("classic hostility exception missing")
	}
	q.AddUnit(units.MakeOverworldUnit(units.OrcSpearmen, block.X, block.Y, z))
	if recheck() {
		t.Fatal("hostility exception applied against larger army")
	}
	s.CurrentPath = pathfinding.Path{x, block}
	if !m.checkMarch(p, s, 1, m.ComputeCityStackInfo()) || s.CurrentPath[1] != block {
		t.Fatal("explicit attack blocked")
	}
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			if dx != 0 || dy != 0 {
				q.AddUnit(units.MakeOverworldUnit(units.OrcSpearmen, x.X+dx, x.Y+dy, z))
			}
		}
	}
	rel.VisibleRelation = 0
	s.CurrentPath = pathfinding.Path{block, goal}
	if m.checkMarch(p, s, 0, m.ComputeCityStackInfo()) || s.X() != x.X || s.Y() != x.Y {
		t.Fatal("surrounded army marched through a patrol")
	}
}

func TestCampaignTreatyOrders(t *testing.T) {
	campaignMarches(t, func(t *testing.T, m *GameModel, plane data.Plane) {
		at := emptyLane(t, m, plane)
		i := slices.IndexFunc(m.Players, func(p *player.Player) bool { return p.IsAI() && !p.IsNeutral() && !p.Defeated })
		if i < 0 {
			i = len(m.Players)
			m.AddPlayer(setup.WizardCustom{Name: "Neighbor", Race: data.RaceOrc, Banner: data.BannerGreen}, false)
		}
		rival := m.Players[i]
		rival.AddUnit(units.MakeOverworldUnit(units.Sprites, at.X, at.Y, plane))
		rival.FindStack(at.X, at.Y, plane).CurrentPath = pathfinding.Path{{at.X + 1, at.Y}}
		m.GetHumanPlayer().SignTreaty(rival, data.TreatyPact)
		m = roundTripFieldwork(t, m)
		s := m.Players[i].FindStack(at.X, at.Y, plane)
		if s == nil || len(s.CurrentPath) != 0 || !m.GetHumanPlayer().ProtectedFrom(m.Players[i]) {
			t.Fatalf("treaty or canceled order lost on %v", plane)
		}
	})
}

func TestCampaignResumeBeforeCombat(t *testing.T) {
	campaignMarches(t, func(t *testing.T, m *GameModel, plane data.Plane) {
		checkLastStep(t, m, plane, "army")
	})
}

func TestGoToStopsBeforeCombat(t *testing.T) {
	for _, plane := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		for _, kind := range []string{"army", "town", "lair"} {
			m, _, _ := raidWorld()
			checkLastStep(t, m, plane, kind)
		}
	}
}

func checkLastStep(t *testing.T, m *GameModel, z data.Plane, kind string) {
	t.Helper()
	start := emptyLane(t, m, z)
	goal := start.Add(image.Pt(1, 0))
	p := m.GetHumanPlayer()
	if len(m.Players) == 1 {
		m.AddPlayer(setup.WizardCustom{Name: "Neighbor", Race: data.RaceOrc, Banner: data.BannerYellow}, false)
	}
	q := m.Players[1]
	add := func(owner *player.Player, pt image.Point) {
		owner.AddUnit(units.MakeOverworldUnitFromUnit(units.Sprites, pt.X, pt.Y, z, owner.GetBanner(), owner.MakeExperienceInfo(), owner.MakeUnitEnchantmentProvider()))
	}
	add(p, start)
	switch kind {
	case "army":
		add(q, goal)
	case "town":
		c := city.MakeCity("Port", goal.X, goal.Y, q.Wizard.Race, m.BuildingInfo, m.GetMap(z), m, q)
		c.Plane, c.Population = z, 2000
		q.AddCity(c)
	case "lair":
		m.GetMap(z).ExtraMap[goal] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindEncounter: &maplib.ExtraEncounter{Type: maplib.EncounterTypeCave}}
	}
	s := p.FindStack(start.X, start.Y, z)
	s.CurrentPath = pathfinding.Path{goal}
	m = roundTripFieldwork(t, m)
	p = m.GetHumanPlayer()
	s = p.FindStack(start.X, start.Y, z)
	p.SelectedStack = s
	p.LiftFogSquare(start.X, start.Y, 2, z)
	g := &Game{Model: m, Events: make(chan GameEvent, 16)}
	yield := func() error { return nil }
	before := s.GetRemainingMoves()
	if len(s.CurrentPath) != 1 || s.OutOfMoves() || len(s.ActiveUnits()) == 0 {
		t.Fatal("test needs an active march")
	}
	g.doMoveSelectedUnit(yield, &GameEventMoveUnit{Player: p})
	if len(s.CurrentPath) != 0 || s.X() != start.X || s.Y() != start.Y || !s.GetRemainingMoves().Equals(before) || p.SelectedStack != s {
		t.Fatalf("%v on %v: resumed order moved or spent the last step", kind, z)
	}
	m = roundTripFieldwork(t, m)
	p = m.GetHumanPlayer()
	s = p.FindStack(start.X, start.Y, z)
	if s == nil || len(s.CurrentPath) != 0 || !s.GetRemainingMoves().Equals(before) {
		t.Fatalf("%v on %v: reload lost the halted party or resumed its order", kind, z)
	}
	p.SelectedStack = s
	g = &Game{Model: m, Events: make(chan GameEvent, 16)}
	g.orderMove(yield, p, goal, false)
	for len(g.Events) > 0 {
		if e, ok := (<-g.Events).(*GameEventMoveUnit); ok && e.Direct && e.Player == p {
			return
		}
	}
	t.Fatalf("%v on %v: no fresh order to engage", kind, z)
}
