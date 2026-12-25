package game

import (
	"encoding/json"
	"image"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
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

func issueFleetOrders(g *Game, p *player.Player) []player.AIDecision {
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
	return orders
}

func voyage(t *testing.T, g *Game, p *player.Player) []player.AIDecision {
	t.Helper()
	orders := issueFleetOrders(g, p)
	for _, s := range p.Stacks {
		if s.Size() > 9 || g.OnWaterTile(s) && len(s.Stranded()) > 0 {
			t.Fatal("invalid landing", s.X(), s.Y())
		}
	}
	return orders
}

func TestRivalLeavesPort(t *testing.T) {
	for _, z := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		g, _, p, _ := turnWorld()
		p.GetCities()[0].Plane = z
		p.AIBehavior = ai.MakeEnemy2AI()
		p.LiftFogAll(z)
		m := g.Model.GetMap(z)
		// Last in map order, skipping the lake and the tile across the seam.
		m.Map.Terrain[1][3], m.Map.Terrain[1][4] = 0, 0
		m.Map.Terrain[0][5], m.Map.Terrain[13][5] = 0, 0
		lake := terrain.TileLake.Index(data.PlaneArcanus)
		m.Data.Tiles[lake].Tile = terrain.TileLake
		m.Map.Terrain[1][5] = lake
		add := func(raw units.Unit) units.StackUnit {
			return p.AddUnit(units.MakeOverworldUnitFromUnit(raw, 0, 4, z, p.GetBanner(), p.MakeExperienceInfo(), p.MakeUnitEnchantmentProvider()))
		}
		guard, ship, escort := add(units.OrcSpearmen), add(units.Trireme), add(units.Warship)
		orders := voyage(t, g, p)
		o := orderFor(t, orders, ship)
		if o == nil || o.Target != image.Pt(0, 5) || orderFor(t, orders, escort) != o || orderFor(t, orders, guard) != nil {
			t.Fatalf("%v departure order %v", z, orders)
		}
		if ship.GetY() != 5 || escort.GetY() != 5 || guard.GetY() != 4 || p.FindStackByUnit(ship).Size() != 2 {
			t.Fatalf("%v fleet did not leave the garrison behind", z)
		}
	}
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

func TestEscortCannotStrandANewPassenger(t *testing.T) {
	for _, transport := range []units.Unit{units.Trireme, units.OrcShamans} {
		g, _, p := twoIslands()
		u := armyMember(p, units.OrcSpearmen, 3)
		v := armyMember(p, transport, 3)
		if !v.IsTransport() {
			v.AddEnchantment(data.UnitEnchantmentWindWalking)
		}
		s := p.FindStackByUnit(u)
		if s != p.FindStackByUnit(v) || len(s.Stranded()) != 0 {
			t.Fatal("need a protected passenger")
		}
		if g.fieldParty(p, s, []units.StackUnit{v}, false) != nil || s.Size() != 2 {
			t.Fatalf("%s left its passenger behind", v.GetName())
		}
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

func emptySea(t *testing.T, m *GameModel, z data.Plane) image.Point {
	t.Helper()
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
	return start
}

func checkFriendlyTransport(t *testing.T, m *GameModel, z data.Plane) {
	t.Helper()
	m.Plane = z
	start := emptySea(t, m, z)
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

func TestCampaignRivalLostAtSea(t *testing.T) {
	campaignMarches(t, func(t *testing.T, m *GameModel, z data.Plane) {
		pt := emptySea(t, m, z)
		i := slices.IndexFunc(m.Players, func(p *player.Player) bool { return p.IsAI() && !p.IsNeutral() && !p.Defeated })
		if i < 0 {
			i = len(m.Players)
			m.AddPlayer(setup.WizardCustom{Name: "Sailor", Race: data.RaceOrc, Banner: data.BannerGreen}, false)
		}
		p := m.Players[i]
		p.AddUnit(units.MakeOverworldUnit(units.WereWolf, pt.X, pt.Y, z))
		p.AddUnit(units.MakeOverworldUnit(units.Trireme, pt.X+1, pt.Y, z))
		m = roundTripFieldwork(t, m)
		p = m.Players[i]
		s := p.FindStack(pt.X, pt.Y, z)
		if s == nil || len(s.Stranded()) != 1 {
			t.Fatalf("lost stranded rival on %v during reload", z)
		}
		g := Game{Model: m}
		g.applyFieldOrder(p, &ai.FieldOrder{From: data.PlanePoint{X: pt.X, Y: pt.Y, Plane: z}, Action: ai.LostAtSea, Members: s.Units()})
		p = roundTripFieldwork(t, m).Players[i]
		if p.FindStack(pt.X, pt.Y, z) != nil || p.FindStack(pt.X+1, pt.Y, z) == nil {
			t.Fatalf("incorrect casualties after reloading %v", z)
		}
	})
}

func TestRivalStrandedAfterLycanthropy(t *testing.T) {
	for _, tc := range []string{"alone", "two orders", "escort", "waiting ship", "ordered", "no objective", "rescued after planning", "spell after planning", "route after planning"} {
		t.Run(tc, func(t *testing.T) {
			g, _, p := twoIslands()
			u := armyMember(p, units.LizardSwordsmen, 3)
			if u.IsLandWalker() {
				t.Fatal("expected a swimmer")
			}
			g.doCastSpell(p, spellbook.Spell{Name: "Lycanthropy"})
			if !units.WereWolf.Equals(u.GetRawUnit()) || !u.IsLandWalker() {
				t.Fatal("spell should replace natural swimming")
			}
			s := p.FindStackByUnit(u)
			var other units.StackUnit
			add := func(raw units.Unit) units.StackUnit {
				v := armyMember(p, raw, 3)
				if p.FindStackByUnit(v) == s {
					p.SplitStack(s, []units.StackUnit{v})
				}
				return v
			}
			switch tc {
			case "two orders":
				other = add(units.OrcSpearmen)
			case "escort":
				other = add(units.DraconianSpearmen)
			case "waiting ship":
				other = add(units.Trireme)
			case "ordered":
				s.CurrentPath = []image.Point{{2, 4}, {1, 4}}
			case "no objective":
				for _, col := range p.ArcanusFog {
					clear(col)
				}
			}
			orders := p.AIBehavior.Update(p, g.Model)
			d := orderFor(t, orders, u)
			wantOrder := tc == "alone" || tc == "two orders" || tc == "rescued after planning" || tc == "spell after planning" || tc == "route after planning"
			if (d != nil && d.Action == ai.LostAtSea) != wantOrder {
				t.Fatalf("expected casualty order %t, got %+v", wantOrder, d)
			}
			switch tc {
			case "rescued after planning":
				other = add(units.Trireme)
			case "route after planning":
				s.CurrentPath = []image.Point{{2, 4}}
			case "spell after planning":
				u.AddEnchantment(data.UnitEnchantmentWaterWalking)
			}
			for _, d := range orders {
				g.applyFieldOrder(p, d.(*ai.FieldOrder))
			}
			expectLoss := tc == "alone" || tc == "two orders"
			if (p.FindStackByUnit(u) == nil) != expectLoss || (u.GetHealth() == 0) != expectLoss {
				t.Fatalf("expected casualty %t for the converted swimmer", expectLoss)
			}
			if other != nil && (p.FindStackByUnit(other) == nil) != expectLoss {
				t.Fatalf("second party incorrectly handled: %v", other.GetName())
			}
		})
	}
}

func TestRivalMixedStrandedGroup(t *testing.T) {
	for _, raw := range []units.Unit{units.LizardSpearmen, units.DraconianSpearmen, units.Wraith, units.OrcSwordsmen} {
		t.Run(raw.Name, func(t *testing.T) {
			g, _, p := twoIslands()
			u := armyMember(p, units.WereWolf, 3)
			v := armyMember(p, raw, 3)
			if raw.Equals(units.OrcSwordsmen) {
				v.AddEnchantment(data.UnitEnchantmentWraithForm)
			}
			if p.FindStackByUnit(u) != p.FindStackByUnit(v) {
				t.Fatal("need a single mixed party")
			}
			orders := issueFleetOrders(g, p)
			d := orderFor(t, orders, v)
			if d == nil || d.Action != ai.March || len(d.Members) != 1 || v.GetX() == 3 && v.GetY() == 4 {
				t.Fatalf("mobile escort failed to leave on its own: %+v", d)
			}
			if p.FindStackByUnit(u) == nil || u.GetX() != 3 || u.GetY() != 4 {
				t.Fatal("stranded unit should survive the first review")
			}
			voyage(t, g, p)
			if p.FindStackByUnit(u) != nil {
				t.Fatal("unprotected unit remained at sea after the next review")
			}
		})
	}
}
