package game

import (
	"image"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
	"github.com/kazzmir/master-of-magic/lib/fraction"
)

func routeWorld(raw ...units.Unit) (*Game, *player.Player, *player.UnitStack) {
	g, w := navigationWorld()
	g.Events = make(chan GameEvent, 10)
	p := g.Model.Players[0]
	p.ArcanusFog = w.Fog
	for x, column := range p.ArcanusFog {
		for y := range column {
			column[y] = data.FogTypeVisible
			g.Model.CurrentMap().Map.Terrain[x][y] = 2
		}
	}
	s := p.AddStack(player.MakeUnitStack())
	for _, u := range raw {
		s.AddUnit(units.MakeOverworldUnit(u, 29, 5, g.Model.Plane))
	}
	p.SelectedStack = s
	return g, p, s
}

func TestPreviewDestination(t *testing.T) {
	g, p, s := routeWorld(units.Sprites)
	m := g.Model
	rival := &player.Player{}
	m.Players = append(m.Players, rival)
	pos := data.PlanePoint{X: 1, Y: 5, Plane: data.PlaneArcanus}
	path := pathfinding.Path{{0, 5}, {1, 5}}
	check := func(fog data.FogType, name string, attack bool) {
		t.Helper()
		p.ArcanusFog[1][5] = fog
		got := m.travelPlan(p, s, path, true)
		if got.destination != name || got.attack != attack {
			t.Fatalf("got %q, attack %v, want %q, attack %v", got.destination, got.attack, name, attack)
		}
	}
	rival.Cities = map[data.PlanePoint]*city.City{pos: {Name: "Coast"}}
	check(data.FogTypeUnexplored, "Destination", false)
	check(data.FogTypeExplored, "Coast", true)
	p.Cities, rival.Cities = rival.Cities, nil
	check(data.FogTypeVisible, "Coast", false)
	p.Cities = nil
	army := rival.AddStack(player.MakeUnitStack())
	army.AddUnit(units.MakeOverworldUnit(units.NightStalker, 1, 5, pos.Plane))
	check(data.FogTypeVisible, "Destination", false)
	army.AddUnit(units.MakeOverworldUnit(units.OrcHalberdiers, 1, 5, pos.Plane))
	check(data.FogTypeVisible, "Enemy army", true)
	check(data.FogTypeExplored, "Destination", false)
	rival.Stacks = nil
	m.CurrentMap().ExtraMap[path[1]] = map[maplib.ExtraKind]maplib.ExtraTile{
		maplib.ExtraKindEncounter: &maplib.ExtraEncounter{Type: maplib.EncounterTypeRuins},
	}
	check(data.FogTypeUnexplored, "Destination", false)
	check(data.FogTypeExplored, "Ruins", false)
}

func TestTravelPlan(t *testing.T) {
	g, p, s := routeWorld(units.HighMenCavalry, units.HighMenSwordsmen)
	m := g.Model.CurrentMap()
	path := pathfinding.Path{{0, 5}, {1, 5}, {2, 6}}
	check := func(wantToday, wantTurns int, uncertain bool) {
		t.Helper()
		party, now := movingParty(s, false)
		got := g.Model.travelPlan(p, party, path, now)
		if got.today != wantToday || got.turns != wantTurns || got.uncertain != uncertain {
			t.Fatalf("plan %+v, want %d today, %d turns, uncertain %v", got, wantToday, wantTurns, uncertain)
		}
	}
	check(1, 3, false)
	m.SetRoad(0, 5, false)
	check(2, 2, false)
	m.SetRoad(1, 5, true)
	check(3, 1, false)
	m.Map.Terrain[2][6] = 0 // Spend the last half point entering a forest.
	check(3, 1, false)
	p.ArcanusFog[0][5] = data.FogTypeUnexplored
	check(1, 3, true)
	p.ArcanusFog[0][5] = data.FogTypeVisible
	s.ExhaustMoves()
	check(0, 2, false)
}

func TestRouteCancellationPreservesOrders(t *testing.T) {
	g, p, s := routeWorld(units.HighMenSwordsmen, units.HighMenSpearmen)
	first, second := s.Units()[0], s.Units()[1]
	s.SetActive(second, false)
	route := pathfinding.Path{{28, 5}}
	s.CurrentPath = slices.Clone(route)
	s.SetBuildRoadPath(slices.Clone(route))
	calls := 0
	g.orderMove(func() error {
		calls++
		if g.hd.pending == nil || g.hd.pending.today != 1 || len(p.Stacks) != 1 || s.Size() != 2 {
			t.Fatal("stack mutated during preview")
		}
		return coroutine.CoroutineCancelled
	}, p, image.Pt(4, 5), true)
	if calls != 1 || g.hd.pending != nil || len(p.Stacks) != 1 || s.Size() != 2 || p.SelectedStack != s || !s.IsActive(first) || s.IsActive(second) || len(g.Events) != 0 {
		t.Fatal("cancel changed stack, selection or event queue")
	}
	if !slices.Equal(s.CurrentPath, route) || !slices.Equal(first.GetBuildRoadPath(), route) || !first.GetMovesLeft(true).Equals(fraction.FromInt(1)) {
		t.Fatal("cancel changed orders or points")
	}
	// One step across the seam should split only the selected unit, immediately.
	g.orderMove(func() error { t.Fatal("unexpected interaction"); return nil }, p, image.Pt(0, 5), true)
	if len(p.Stacks) != 2 || s.Size() != 1 || s.Leader() != first || !slices.Equal(s.CurrentPath, pathfinding.Path{{0, 5}}) || len(first.GetBuildRoadPath()) != 0 || !slices.Equal(second.GetBuildRoadPath(), route) {
		t.Fatal("split incorrectly applied")
	}
	if !slices.Equal(p.Stacks[1].CurrentPath, route) {
		t.Fatal("left behind units lost their order")
	}
}

func TestTransportPreview(t *testing.T) {
	g, p, s := routeWorld(units.Trireme, units.HighMenSpearmen)
	boat, walker := s.Units()[0], s.Units()[1]
	walker.SetMovesLeft(true, fraction.Zero())
	for _, x := range []int{29, 0, 1} {
		g.Model.CurrentMap().Map.Terrain[x][5] = 1
	}
	party, now := movingParty(s, false)
	if !now || !party.IsActive(boat) || party.IsActive(walker) || !s.IsActive(walker) {
		t.Fatal("preview changed passenger selection")
	}
	plan := g.Model.travelPlan(p, party, pathfinding.Path{{0, 5}, {1, 5}}, now)
	if plan.today != 2 || plan.turns != 1 || plan.uncertain {
		t.Fatalf("passenger held up ship %+v", plan)
	}
}

func TestMultiStepSameTurn(t *testing.T) {
	for _, tc := range []struct {
		unit units.Unit
		road bool
	}{
		{units.HighMenCavalry, false},
		{units.HighMenSwordsmen, true},
	} {
		g, p, s := routeWorld(tc.unit)
		if tc.road {
			g.Model.CurrentMap().SetRoad(0, 5, false)
			g.Model.CurrentMap().SetRoad(1, 5, false)
		}
		g.orderMove(func() error { t.Fatal("same-turn order asked for confirmation"); return nil }, p, image.Pt(1, 5), true)
		if len(s.CurrentPath) != 2 || len(g.Events) != 1 {
			t.Fatalf("%s did not queue the entire move", tc.unit.Name)
		}
	}
}

func TestNextTurnStepConfirms(t *testing.T) {
	g, p, s := routeWorld(units.HighMenSwordsmen)
	s.ExhaustMoves()
	asked := false
	g.orderMove(func() error {
		asked = g.hd.pending != nil && g.hd.pending.today == 0
		return coroutine.CoroutineCancelled
	}, p, image.Pt(0, 5), true)
	if !asked || len(g.Events) != 0 || len(s.CurrentPath) != 0 {
		t.Fatal("deferred step must ask before changing orders")
	}
}

func TestArriveOrWaitForInfantry(t *testing.T) {
	for _, march := range []bool{true, false} {
		g, p, s := routeWorld(units.HighMenCavalry, units.HighMenSwordsmen)
		horse, foot := s.Units()[0], s.Units()[1]
		s.UseMovement(fraction.FromInt(1))
		if march {
			s.CurrentPath = pathfinding.Path{{0, 5}}
		}
		g.finishMarch(p, s)
		if !horse.GetMovesLeft(true).Equals(fraction.FromInt(1)) || !foot.GetMovesLeft(true).IsZero() {
			t.Fatal("individual movement overwritten")
		}
		if march {
			if p.SelectedStack != nil || !s.OutOfMoves() || len(s.CurrentPath) != 1 {
				t.Fatal("unfinished group automatically split or reactivated")
			}
			stopMarch(p, s)
		}
		if !s.HasMoves() || !s.IsActive(horse) || s.IsActive(foot) || !s.GetRemainingMoves().Equals(fraction.FromInt(1)) {
			t.Fatal("horse cannot continue after arrival")
		}
	}
}

func TestSharedTileKeepsSeparateOrders(t *testing.T) {
	g, p, s := routeWorld(units.HighMenCavalry)
	path := pathfinding.Path{{1, 5}}
	other := p.AddStack(player.MakeUnitStackFromUnits([]units.StackUnit{units.MakeOverworldUnit(units.HighMenSwordsmen, 0, 5, s.Plane())}))
	other.CurrentPath = path
	s.SetX(0)
	g.finishMarch(p, s)
	reinforcement := units.MakeOverworldUnit(units.HighMenSpearmen, 0, 5, s.Plane())
	p.AddUnit(reinforcement)
	if p.SelectedStack != s || !s.ContainsUnit(reinforcement) || other.Size() != 1 || len(s.CurrentPath) != 0 || len(p.Stacks) != 2 {
		t.Fatal("inherited passing orders")
	}
	g.clickPortrait(other, other.Units()[0])
	if p.SelectedStack != other || len(other.ActiveUnits()) != 1 || !slices.Equal(other.CurrentPath, path) {
		t.Fatal("HUD did not select the passing company")
	}
	for _, first := range []*player.UnitStack{s, other} {
		defenders := player.CombinedArmy(defenseGroups(p, first))
		if defenders.Size() != 3 || !defenders.ContainsUnit(reinforcement) {
			t.Fatal("human and rival attacks should both meet the full garrison")
		}
	}
	guards := player.MakeUnitStackFromUnits([]units.StackUnit{units.MakeOverworldUnit(units.OrcSpearmen, 0, 5, s.Plane())})
	if player.CombinedArmy(defenseGroups(p, guards)) != guards {
		t.Fatal("encounter included field army")
	}
}

func TestSplitGarrisonLimit(t *testing.T) {
	g, p, s := routeWorld(units.HighMenCavalry, units.HighMenSpearmen)
	for range 2 {
		other := player.MakeUnitStack()
		for range 4 {
			other.AddUnit(units.MakeOverworldUnit(units.OrcSpearmen, 0, 5, s.Plane()))
		}
		p.AddStack(other)
	}
	canMove := func() bool {
		_, ok := g.Model.FindPath(29, 5, 0, 5, p, s, p.ArcanusFog)
		return ok
	}
	if canMove() {
		t.Fatal("tenth troop could enter split garrison")
	}
	s.RemoveUnit(s.Units()[0])
	if !canMove() {
		t.Fatal("ninth troop blocked")
	}
}

func TestCrowdedArrivalUsesRoadsAndSelectedUnits(t *testing.T) {
	g, p, s := routeWorld(units.HighMenSpearmen, units.HighMenSwordsmen)
	for range 8 {
		p.AddUnit(units.MakeOverworldUnit(units.OrcSpearmen, 1, 5, s.Plane()))
	}
	target := image.Pt(1, 5)
	// The same two squares across the seam take two turns on foot and
	// one by road. Cancelling the distant preview cannot split the party.
	asked := false
	g.orderMove(func() error {
		asked = g.hd.pending != nil && g.hd.pending.crowded
		return coroutine.CoroutineCancelled
	}, p, target, true)
	if !asked || len(s.CurrentPath) != 0 || s.Size() != 2 {
		t.Fatal("missing full-destination preview")
	}
	g.Model.CurrentMap().SetRoad(0, 5, false)
	g.Model.CurrentMap().SetRoad(1, 5, false)
	flashes := 0
	g.orderMove(func() error { flashes++; return nil }, p, target, false)
	if flashes == 0 || len(s.CurrentPath) != 0 {
		t.Fatal("same-turn overflow via roads")
	}
	s.SetActive(s.Units()[1], false)
	g.orderMove(func() error { t.Fatal("legal split refused or delayed"); return nil }, p, target, true)
	if len(s.CurrentPath) != 2 || s.Size() != 1 {
		t.Fatal("did not price just the selected unit")
	}
}

func TestDepartPort(t *testing.T) {
	for _, now := range []bool{true, false} {
		g, p, s := routeWorld(units.HighMenSpearmen, units.Galley, units.Trireme)
		pos := data.PlanePoint{X: 29, Y: 5, Plane: data.PlaneArcanus}
		p.Cities = map[data.PlanePoint]*city.City{pos: {Name: "Harbor"}}
		guard, galley, trireme := s.Units()[0], s.Units()[1], s.Units()[2]
		for _, x := range []int{0, 1} {
			g.Model.CurrentMap().Map.Terrain[x][5] = 1
		}
		// Keep this a multi-turn sailing order even for a fresh crew.
		galley.SetMovesLeft(true, fraction.FromInt(1))
		s.SetActive(trireme, false)
		guard.SetBusy(units.BusyStatusPatrol)
		s.SetActive(guard, false)
		if !now {
			s.ExhaustMoves()
			s.EnableMovers()
		}
		want := 1
		if !now {
			want = 2
		}
		called := false
		g.orderMove(func() error {
			called = true
			party := g.hd.pending.party
			if party.Size() != want || party.Leader() != galley || party.ContainsUnit(guard) {
				t.Fatal("preview included the garrison or a spare ship")
			}
			return coroutine.CoroutineCancelled
		}, p, image.Pt(1, 5), true)
		if !called || len(p.Stacks) != 1 || s.Size() != 3 {
			t.Fatal("cancel split the group")
		}
		g.orderMove(func() error { t.Fatal("unexpected input"); return nil }, p, image.Pt(0, 5), false)
		if len(p.Stacks) != 2 || s.Size() != want || !s.ContainsUnit(galley) || !p.Stacks[1].ContainsUnit(guard) || guard.GetBusy() != units.BusyStatusPatrol || p.Stacks[1].IsActive(guard) || len(s.CurrentPath) != 1 {
			t.Fatal("leaving port took the garrison or changed its orders")
		}
		if p.Stacks[1].ContainsUnit(trireme) != now {
			t.Fatal("vessel selection lost")
		}
	}
}

func TestSailSeparately(t *testing.T) {
	_, _, s := routeWorld(units.HighMenSpearmen, units.Galley, units.Trireme)
	passenger, spare := s.Units()[0], s.Units()[2]
	s.SetActive(spare, false)
	s.DisableNonTransport()
	party, now := movingParty(s, false)
	if !now || party.Size() != 2 || !party.ContainsUnit(passenger) || party.ContainsUnit(spare) || len(leftBehind(s, party).Stranded()) > 0 {
		t.Fatal("passenger should travel with the selected ship")
	}
}

func TestPathfindingImmediatelyOnStopping(t *testing.T) {
	g, p, s := routeWorld(units.Longbowmen)
	climber := units.MakeOverworldUnit(units.HeroBrax, 29, 5, s.Plane())
	stationary := p.AddStack(player.MakeUnitStackFromUnits([]units.StackUnit{climber}))
	passing := p.AddStack(player.MakeUnitStackFromUnits([]units.StackUnit{units.MakeOverworldUnit(units.HighMenCavalry, 29, 5, s.Plane())}))
	passing.CurrentPath = pathfinding.Path{{28, 5}}
	s.CurrentPath = pathfinding.Path{{0, 5}}
	stopMarch(p, s)
	if p.SelectedStack != stationary || stationary.Size() != 2 || len(p.Stacks) != 2 || len(passing.CurrentPath) != 1 {
		t.Fatal("stopped party did not join the stationary garrison or interfered with a passing march")
	}
	check := func(want string) {
		t.Helper()
		party, now := movingParty(stationary, false)
		label, _, _ := travelBadge(party.Travel())
		if !now || label != want || stationary.HasPathfinding() != (want == "Pathfinding") {
			t.Fatalf("got %q for %+v, want %q", label, party.Travel(), want)
		}
	}
	check("Pathfinding")
	stationary.SetActive(climber, false)
	check("Forester")
	stationary.ToggleActive(climber)
	check("Pathfinding")
	// Unknown terrain must neither reveal its real price nor lose the
	// discount. Two adjacent steps in one turn need no confirmation.
	p.ArcanusFog[0][5] = data.FogTypeUnexplored
	p.ArcanusFog[1][5] = data.FogTypeUnexplored
	plan := g.Model.travelPlan(p, stationary, pathfinding.Path{{0, 5}, {1, 5}}, true)
	if !plan.uncertain || plan.today != 2 || plan.turns != 1 {
		t.Fatalf("immediate estimate %+v", plan)
	}
	climber.SetMovesLeft(true, fraction.Zero())
	stationary.EnableMovers()
	check("Forester")
}

func TestTravelBadge(t *testing.T) {
	for _, tc := range []struct {
		m    player.TravelMode
		want string
	}{
		{player.TravelMode{Mountaineer: true}, "Mountaineer"},
		{player.TravelMode{Pathfinding: true}, "Pathfinding"},
		{player.TravelMode{Flying: true, Pathfinding: true}, ""},
		{player.TravelMode{Sailing: true, Forester: true}, ""},
	} {
		if got, _, _ := travelBadge(tc.m); got != tc.want {
			t.Errorf("%+v got %q", tc.m, got)
		}
	}
}

func TestDoneOnlySpendsSelectedMoves(t *testing.T) {
	for _, leader := range []units.Unit{units.HighMenSwordsmen, units.Trireme} {
		g, p, s := routeWorld(leader, units.HighMenSpearmen)
		first, second := s.Units()[0], s.Units()[1]
		if first.IsTransport() {
			s.DisableNonTransport()
		} else {
			s.ToggleActive(first)
		}
		before := second.GetMovesLeft(true)
		g.doneSelection(p)
		if !first.GetMovesLeft(true).IsZero() || s.IsActive(first) || !second.GetMovesLeft(true).Equals(before) ||
			!s.IsActive(second) || p.SelectedStack != s {
			t.Fatalf("Done spent the other unit's turn with %s", leader.Name)
		}
	}
}

func TestDonePreservesSeparateOrders(t *testing.T) {
	for _, task := range []string{"purify", "patrol", "go to"} {
		g, p, s := routeWorld(units.HighMenPriest)
		u := s.Units()[0]
		switch task {
		case "purify":
			u.SetBusy(units.BusyStatusPurify)
		case "patrol":
			u.SetBusy(units.BusyStatusPatrol)
			s.SetActive(u, false)
		case "go to":
			s.CurrentPath = pathfinding.Path{{0, 5}, {1, 5}}
		}
		before, busy, path := u.GetMovesLeft(true), u.GetBusy(), slices.Clone(s.CurrentPath)
		g.doneSelection(p)
		if !u.GetMovesLeft(true).Equals(before) || u.GetBusy() != busy || !slices.Equal(s.CurrentPath, path) {
			t.Errorf("Done interrupted %s", task)
		}
	}
}
