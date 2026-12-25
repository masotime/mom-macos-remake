package game

import (
	"encoding/json"
	"image"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

// This crossing never enters a battle. Drive the actual terrain, movement,
// fog and merge code, without drawing an onscreen movement animation.
type quietFleet struct{ MovementHandler }

func (quietFleet) DiscoverWizards()                               {}
func (quietFleet) ShowMovement(int, int, *player.UnitStack, bool) {}

func twoIslands() (*Game, *player.Player, *player.Player) {
	g, h, p, _ := turnWorld()
	for x, col := range g.Model.ArcanusMap.Map.Terrain {
		if x >= 2 && x <= 4 || x >= 8 && x <= 11 {
			clear(col)
		}
	}
	p.DeclareWar(h)
	p.AIBehavior = ai.MakeEnemy2AI()
	p.LiftFogAll(data.PlaneArcanus)
	return g, h, p
}

func voyage(t *testing.T, g *Game, p *player.Player) []player.AIDecision {
	t.Helper()
	for _, s := range p.Stacks {
		s.ResetMoves()
		s.EnableMovers()
		s.CurrentPath = nil
	}
	orders := p.AIBehavior.Update(p, g.Model)
	for _, d := range orders {
		g.applyFieldOrder(p, d.(*ai.FieldOrder))
	}
	for _, s := range slices.Clone(p.Stacks) {
		for len(s.CurrentPath) > 0 && !s.AnyOutOfMoves() {
			s.CurrentPath = g.Model.doAiMoveUnit(quietFleet{}, p, s)
		}
	}
	p.AIBehavior.PostUpdate(p, g.Model)
	for _, s := range p.Stacks {
		if s.Size() > 9 || g.OnWaterTile(s) && len(s.Stranded()) > 0 {
			t.Fatal("invalid landing", s.X(), s.Y())
		}
	}
	return orders
}

func TestFerryCrossing(t *testing.T) {
	g, h, p := twoIslands()
	z := data.PlaneArcanus
	ship := armyMember(p, units.Trireme, 2)
	a := armyMember(p, units.OrcSwordsmen, 1)
	armyMember(p, units.OrcSwordsmen, 1)
	b := armyMember(p, units.OrcSpearmen, 1)
	orders := voyage(t, g, p)
	if o := orderFor(t, orders, a); o == nil || o.Target != image.Pt(2, 4) || len(o.Members) != 2 || orderFor(t, orders, ship) != nil || orderFor(t, orders, b) != nil {
		t.Fatal("boarding", o)
	}
	if p.FindStackByUnit(ship).Size() != 3 || p.WarCoast[z] == nil {
		t.Fatal("unloaded or no target")
	}
	// Exercise JSON persistence with the boat already loaded.
	beach := image.Pt(3, 6)
	p.Colonies.Beaches[data.PlaneMyrror] = &beach
	raw, err := json.Marshal(player.SerializePlayer(p))
	if err != nil {
		t.Fatal(err)
	}
	var saved player.SerializedPlayer
	if err = json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	restored, restoreCities, link := player.ReconstructPlayer(&saved, g.Model, g.Model.allSpells, g.Model.BuildingInfo, g.Model)
	g.Model.Players[1] = restored
	restoreCities(g.Model.ArcanusMap, g.Model.MyrrorMap)
	link(g.Model.Players)
	if restored.WarCoast[z] == nil || *restored.WarCoast[z] != *p.WarCoast[z] {
		t.Fatal("lost war destination")
	}
	if pt := restored.Colonies.Beaches[data.PlaneMyrror]; pt == nil || *pt != beach || restored.Colonies.Review != p.Colonies.Review || p.Colonies.Review < 27 || p.Colonies.Review > 45 {
		t.Fatal("lost colony plan", restored.Colonies)
	}
	if len(p.IslandReports[z]) == 0 || !slices.Equal(restored.IslandReports[z], p.IslandReports[z]) {
		t.Fatal("lost the previous land assessment")
	}
	p = restored
	p.AIBehavior = ai.MakeEnemy2AI()
	loaded := p.FindStack(2, 4, z)
	if loaded == nil || loaded.Size() != 3 {
		t.Fatal("lost boat")
	}
	for _, u := range loaded.Units() {
		if u.IsTransport() {
			ship = u
		} else {
			a = u
		}
	}
	voyage(t, g, p)
	if ship.GetX() != 4 || p.FindStackByUnit(ship).Size() != 3 {
		t.Fatal("crossing", ship.GetX(), ship.GetY())
	}
	dst := p.WarCoast[z]
	// An enemy shows up at the selected beach. Never unload on top of it.
	armyMember(h, units.OrcSpearmen, 5)
	orders = voyage(t, g, p)
	o := orderFor(t, orders, a)
	if o == nil || o.Action != ai.Disembark || o.Target.X != 5 || o.Target.Y == 4 || ship.GetX() != 4 || a.GetX() != 5 || p.UnitCount() != 4 || p.WarCoast[z] == nil || *dst != *p.WarCoast[z] {
		t.Fatal("landing", o, a.GetX(), a.GetY())
	}
}

func TestInvalidDisembarkation(t *testing.T) {
	g, h, p := twoIslands()
	z := data.PlaneArcanus
	ship := armyMember(p, units.Trireme, 4)
	a := armyMember(p, units.OrcSwordsmen, 4)
	armyMember(h, units.OrcSpearmen, 5)
	for _, pt := range []image.Point{image.Pt(4, 5), image.Pt(5, 4), image.Pt(6, 2)} {
		g.applyFieldOrder(p, &ai.FieldOrder{Action: ai.Disembark, From: data.PlanePoint{X: 4, Y: 4, Plane: z}, Members: []units.StackUnit{a}, Target: pt, Route: []image.Point{pt}})
		if p.FindStackByUnit(ship).Size() != 2 || len(p.FindStackByUnit(a).CurrentPath) > 0 {
			t.Fatal("split on a stale order", pt)
		}
	}
}

func TestWaterTravelWithoutBoat(t *testing.T) {
	for _, kind := range []units.Unit{units.LizardSpearmen, units.DraconianSwordsmen} {
		g, _, p := twoIslands()
		a := armyMember(p, kind, 1)
		for round := 0; round < 6 && a.GetX() < 5; round++ {
			if o := orderFor(t, voyage(t, g, p), a); o == nil || o.Action != ai.March {
				t.Fatalf("%v stopped at (%d,%d) with %+v", kind.Name, a.GetX(), a.GetY(), o)
			}
		}
		if a.GetX() != 5 {
			t.Fatal("stranded at", a.GetX(), a.GetY())
		}
	}
}

func TestSettlerPickup(t *testing.T) {
	g, h, p := twoIslands()
	h.RemoveCity(h.GetCities()[0])
	for x, col := range g.Model.ArcanusMap.Map.Terrain {
		if x > 1 && x < 12 {
			continue
		}
		for y := range col {
			if y < 2 || y > 6 {
				col[y] = 0
			}
		}
	}
	armyMember(p, units.OrcSpearmen, 0)
	b := armyMember(p, units.OrcSettlers, 1)
	ship := armyMember(p, units.Trireme, 4)
	for i := 0; i < 6 && b.GetX() != 5; i++ {
		voyage(t, g, p)
	}
	if b.GetX() != 5 || ship.GetX() != 4 || !g.Model.IsSettlableLocation(b.GetX(), b.GetY(), b.GetPlane()) {
		t.Fatal("missed settlement", b.GetX(), ship.GetX())
	}
}

func TestIndependentIslandCrossers(t *testing.T) {
	for _, withShip := range []bool{false, true} {
		g, _, p := twoIslands()
		var ship units.StackUnit
		if withShip {
			ship = armyMember(p, units.Trireme, 2)
		}
		walker := armyMember(p, units.OrcSwordsmen, 1)
		flyer := armyMember(p, units.DraconianSwordsmen, 1)
		swimmer := armyMember(p, units.LizardSpearmen, 1)
		blessed := armyMember(p, units.OrcSpearmen, 1)
		blessed.AddEnchantment(data.UnitEnchantmentWaterWalking)
		orders := voyage(t, g, p)
		for _, u := range []units.StackUnit{flyer, swimmer, blessed} {
			o := orderFor(t, orders, u)
			if o == nil || o.Target.X != 5 || len(o.Members) != 3 || u.GetX() < 2 {
				t.Fatalf("ship %t, %s stayed with the foot troops, order %+v", withShip, u.GetName(), o)
			}
		}
		o := orderFor(t, orders, walker)
		if withShip {
			if o == nil || o.Target != image.Pt(2, 4) || len(o.Members) != 1 || p.FindStackByUnit(ship) != p.FindStackByUnit(walker) {
				t.Fatalf("expected a separate boarding order, got %+v", o)
			}
		} else if o != nil && o.Target.X == 5 || g.OnWaterTile(p.FindStackByUnit(walker)) {
			t.Fatal("sent a walker to sea without transport")
		}
	}
}

func TestStopAtFriendlyTransport(t *testing.T) {
	for _, tc := range []struct {
		moving, waiting units.Unit
		halt            bool
	}{
		{units.Trireme, units.Galley, true},
		{units.Trireme, units.Sprites, true},
		{units.Sprites, units.Trireme, true},
		{units.Sprites, units.Sprites, false},
	} {
		g, _, p := twoIslands()
		u := armyMember(p, tc.moving, 2)
		armyMember(p, tc.waiting, 3)
		party := p.FindStackByUnit(u)
		party.CurrentPath = append(party.CurrentPath, image.Pt(3, 4), image.Pt(4, 4))
		next := g.Model.doAiMoveUnit(quietFleet{}, p, party)
		if party.X() != 3 || (len(next) == 0) != tc.halt || party.OutOfMoves() {
			t.Errorf("%s meets %s at %d: path=%v, expected halt=%v", tc.moving.Name, tc.waiting.Name, party.X(), next, tc.halt)
		}
	}
}

func TestCampaignFriendlyTransport(t *testing.T) {
	campaignMarches(t, checkFriendlyTransport)
}

func TestJoinMovingFleet(t *testing.T) {
	for _, z := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		m, _, _ := raidWorld()
		for x := range m.GetMap(z).Map.Terrain {
			clear(m.GetMap(z).Map.Terrain[x])
		}
		checkFriendlyTransport(t, m, z)
	}
}

func checkFriendlyTransport(t *testing.T, m *GameModel, z data.Plane) {
	t.Helper()
	m.Plane = z
	w := m.GetMap(z)
	var start image.Point
search:
	for x := 1; x+2 < w.Width(); x++ {
		for y := 1; y+1 < w.Height(); y++ {
			clear := true
			for dx := 0; dx <= 2; dx++ {
				for dy := -1; dy <= 1; dy++ {
					a, b := x+dx, y+dy
					s, _ := m.FindStack(a, b, z)
					if !w.IsWater(a, b) || w.GetEncounter(a, b) != nil || m.ContainsCity(a, b, z) || s != nil {
						clear = false
					}
				}
			}
			if clear {
				start = image.Pt(x, y)
				break search
			}
		}
	}
	if start == (image.Point{}) {
		t.Fatal("need an empty patch of ocean")
	}
	p := m.GetHumanPlayer()
	add := func(pt image.Point) {
		p.AddUnit(units.MakeOverworldUnitFromUnit(units.Trireme, pt.X, pt.Y, z, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
	}
	add(start)
	s := p.FindStack(start.X, start.Y, z)
	p.LiftFogSquare(start.X, start.Y, 2, z)
	path, ok := m.FindPath(start.X, start.Y, start.X+2, start.Y, p, s, p.GetFog(z))
	if !ok || len(path) != 2 {
		t.Fatal("need a two-step sail", path)
	}
	meet := path[0]
	add(meet)
	s.CurrentPath = path
	m = roundTripFieldwork(t, m)
	p = m.GetHumanPlayer()
	p.SelectedStack = p.FindStack(start.X, start.Y, z)
	g := &Game{Model: m, Events: make(chan GameEvent, 16)}
	g.doMoveSelectedUnit(func() error { return nil }, &GameEventMoveUnit{Player: p})
	m = roundTripFieldwork(t, m)
	fleet := m.GetHumanPlayer().FindStack(meet.X, meet.Y, z)
	if fleet == nil || fleet.Size() != 2 || fleet.OutOfMoves() || len(fleet.CurrentPath) > 0 {
		t.Fatalf("%v: expected two ships stopped together at %v after reload", z, meet)
	}
}
