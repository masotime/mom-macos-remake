package game

import (
	"image"
	"slices"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func orderFor(t *testing.T, orders []player.AIDecision, u units.StackUnit) *ai.FieldOrder {
	t.Helper()
	var found *ai.FieldOrder
	for _, o := range orders {
		if d, ok := o.(*ai.FieldOrder); ok && slices.Contains(d.Members, u) {
			if found != nil {
				t.Fatalf("conflicting orders %+v and %+v", found, d)
			}
			found = d
		}
	}
	return found
}

func TestConcurrentFieldOrders(t *testing.T) {
	g, _, p, _ := turnWorld()
	m := g.Model
	z := data.PlaneArcanus
	p.LiftFogAll(z)
	controller := ai.MakeEnemy2AI()
	p.AIBehavior = controller
	w := m.ArcanusMap
	w.SetRoad(0, 4, false)
	w.SetRoad(6, 4, false)
	w.SetCorruption(0, 4)
	node := &maplib.ExtraMagicNode{}
	w.ExtraMap[image.Pt(13, 4)] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindMagicNode: node}
	soldier := armyMember(p, units.OrcSpearmen, 0)
	spirit := armyMember(p, units.GuardianSpirit, 0)
	priest := armyMember(p, units.HighMenPriest, 0)
	engineer := armyMember(p, units.OrcEngineers, 0)
	settler := armyMember(p, units.OrcSettlers, 0)
	frozen := armyMember(p, units.OrcSwordsmen, 0)
	frozen.SetBusy(units.BusyStatusStasis)
	orders := controller.Update(p, m)
	for u, act := range map[units.StackUnit]ai.FieldAction{priest: ai.Cleanse, spirit: ai.March, engineer: ai.LayRoad, settler: ai.March} {
		o := orderFor(t, orders, u)
		if o == nil || o.Action != act || len(o.Members) != 1 {
			t.Fatalf("%s wanted %d, got %+v", u.GetRawUnit().Name, act, o)
		}
	}
	if orderFor(t, orders, frozen) != nil {
		t.Fatal("released stasis")
	}
	for _, raw := range orders {
		if o, ok := raw.(*ai.FieldOrder); ok {
			g.applyFieldOrder(p, o)
		}
	}
	if priest.GetBusy() != units.BusyStatusPurify || !priest.GetMovesLeft(true).IsZero() || soldier.GetBusy() != units.BusyStatusNone || frozen.GetBusy() != units.BusyStatusStasis {
		t.Fatal("mixed garrison assignments")
	}
	if s := p.FindStackByUnit(spirit); s.Size() != 1 || len(s.CurrentPath) != 1 || s.CurrentPath[0] != image.Pt(13, 4) {
		t.Fatal("spirit party", s.CurrentPath)
	}
	if path := engineer.GetBuildRoadPath(); len(path) == 0 || path[len(path)-1] == image.Pt(6, 4) {
		t.Fatal("engineer sent into foreign town", path)
	}
	if p.UnitCount() != 6 {
		t.Fatal("extra or missing units")
	}
	g.applyFieldOrder(p, &ai.FieldOrder{From: data.PlanePoint{X: 0, Y: 4, Plane: z}, Members: []units.StackUnit{spirit, engineer}, Action: ai.March, Route: []image.Point{image.Pt(1, 4)}})
	if p.FindStackByUnit(spirit).CurrentPath[0].X != 13 {
		t.Fatal("stale order accepted")
	}
	for i := 0; i < 5; i++ {
		m.DoPurify(p)
	}
	if w.HasCorruption(0, 4) || priest.GetBusy() != units.BusyStatusNone {
		t.Fatal("cleaning incomplete")
	}
}

func TestRivalSurveyChoosesBonusAndDistance(t *testing.T) {
	g, _, p, _ := turnWorld()
	m := g.Model
	world := m.ArcanusMap
	p.LiftFogAll(data.PlaneArcanus)
	controller := ai.MakeEnemy2AI()
	settler := armyMember(p, units.OrcSettlers, 0)
	armyMember(p, units.OrcSpearmen, 0)
	world.SetBonus(0, 0, data.BonusAdamantiumOre)
	world.SetBonus(0, 1, data.BonusGem)
	// Northern sites lose a row to the pole, and at x=0 share one
	// more grassland with the capital than at x=1.
	world.SetBonus(1, 0, data.BonusCrysxCrystal)
	world.SetBonus(0, 8, data.BonusNightshade)
	o := orderFor(t, controller.Update(p, m), settler)
	if o == nil || o.Target != image.Pt(1, 0) {
		t.Fatalf("better deposits were ignored %+v", o)
	}
	p.ArcanusFog[0][0] = data.FogTypeUnexplored
	o = orderFor(t, controller.Update(p, m), settler)
	if o == nil || o.Target != image.Pt(1, 8) {
		t.Fatalf("hidden deposits affected selection %+v", o)
	}
}

func TestRoadPartyKeepsIntermediateLegs(t *testing.T) {
	g, _, p, _ := turnWorld()
	controller := ai.MakeEnemy2AI()
	p.AIBehavior = controller
	guard := armyMember(p, units.OrcSpearmen, 0)
	worker := armyMember(p, units.OrcEngineers, 0)
	crew := p.SplitStack(p.FindStackByUnit(guard), []units.StackUnit{worker})
	worker.SetBuildRoadPath([]image.Point{image.Pt(3, 4)})
	crew.CurrentPath = []image.Point{image.Pt(1, 4), image.Pt(2, 4), image.Pt(3, 4)}
	controller.PostUpdate(p, g.Model)
	if p.FindStackByUnit(guard) == crew || p.FindStackByUnit(worker) != crew || len(crew.CurrentPath) != 3 {
		t.Fatal("lost engineer path")
	}
	crew.CurrentPath = crew.CurrentPath[2:]
	if next := g.Model.doAiMoveUnit(nil, p, crew); len(next) != 0 || crew.X() != 0 || len(worker.GetBuildRoadPath()) != 0 {
		t.Fatal("jumped to work site")
	}
}

func TestSettlersWithoutGarrison(t *testing.T) {
	g, _, p, _ := turnWorld()
	p.LiftFogAll(data.PlaneArcanus)
	home := p.GetCities()[0]
	if s := p.FindStack(home.X, home.Y, home.Plane); s != nil {
		t.Fatal("expected an unguarded town")
	}
	settler := armyMember(p, units.OrcSettlers, 9)
	orders := ai.MakeEnemy2AI().Update(p, g.Model)
	o := orderFor(t, orders, settler)
	if o == nil || o.Action != ai.March || len(o.Route) == 0 || !g.Model.IsSettlableLocation(o.Target.X, o.Target.Y, home.Plane) {
		t.Fatalf("empty town stalled settlers or sent them away from a legal site: %+v", o)
	}
	g.applyFieldOrder(p, o)
	path := p.FindStackByUnit(settler).CurrentPath
	if len(path) == 0 || path[len(path)-1] != o.Target {
		t.Errorf("order did not reach the stack: %v", path)
	}
}

func TestFieldPurifiers(t *testing.T) {
	for _, tt := range []struct {
		name string
		kind string
		want image.Point
	}{
		{"unguarded node", "node", image.Pt(10, 3)},
		{"cleared site", "site", image.Pt(10, 3)},
		{"guarded node", "guards", image.Pt(2, 4)},
		{"unseen node", "fog", image.Pt(2, 4)},
		{"enemy town", "enemy", image.Pt(2, 4)},
		{"enemy army at node", "escort", image.Pt(2, 4)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g, h, p, _ := turnWorld()
			z := data.PlaneArcanus
			p.LiftFogAll(z)
			w := g.Model.ArcanusMap
			priest := armyMember(p, units.HighMenPriest, 12)
			site := image.Pt(10, 4)
			extra := map[maplib.ExtraKind]maplib.ExtraTile{}
			if tt.kind != "enemy" && tt.kind != "site" {
				extra[maplib.ExtraKindMagicNode] = &maplib.ExtraMagicNode{}
			}
			if tt.kind == "guards" || tt.kind == "site" {
				e := &maplib.ExtraEncounter{Type: maplib.EncounterTypeCave}
				if tt.kind == "guards" {
					e.Units = []units.Unit{units.OrcSpearmen}
				}
				extra[maplib.ExtraKindEncounter] = e
			}
			w.ExtraMap[site] = extra
			if tt.kind == "fog" {
				p.GetFog(z)[10][4] = data.FogTypeUnexplored
			}
			if tt.kind == "escort" {
				armyMember(h, units.OrcSpearmen, 10)
			}
			if tt.kind == "enemy" {
				w.SetCorruption(6, 3)
			}
			w.SetCorruption(2, 4)
			w.SetCorruption(10, 3)
			o := orderFor(t, ai.MakeEnemy2AI().Update(p, g.Model), priest)
			if o == nil || o.Action != ai.March || o.Target != tt.want {
				t.Errorf("wanted %v, got %+v", tt.want, o)
			}
		})
	}
}

func TestPurifierDispatch(t *testing.T) {
	for _, tt := range []struct {
		name                   string
		escort, near, standing bool
		want                   ai.FieldAction
	}{
		{"corner", false, true, false, ai.March},
		{"idle off site", false, false, true, 0},
		{"stay with escort", true, true, false, 0},
		{"start here first", false, true, true, ai.Cleanse},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g, _, p, _ := turnWorld()
			p.LiftFogAll(data.PlaneArcanus)
			priest := armyMember(p, units.HighMenPriest, 10)
			if tt.escort {
				armyMember(p, units.OrcSpearmen, 10)
			}
			if tt.near {
				g.Model.ArcanusMap.SetCorruption(2, 2)
			}
			if tt.standing {
				g.Model.ArcanusMap.SetCorruption(10, 4)
			}
			o := orderFor(t, ai.MakeEnemy2AI().Update(p, g.Model), priest)
			if !tt.near || tt.escort {
				if o != nil && (o.Action == ai.Cleanse || o.Target == image.Pt(2, 2)) {
					t.Errorf("unexpected purification: %+v", o)
				}
			} else if o == nil || o.Action != tt.want || (o.Action == ai.March && o.Target != image.Pt(2, 2)) {
				t.Errorf("purification order: %+v", o)
			}
		})
	}
}

func TestSpiritControl(t *testing.T) {
	for _, tc := range []struct {
		name                               string
		enemy, escort, here, upgrade, want bool
	}{
		{"secure", false, false, false, false, true},
		{"contested", true, false, false, false, false},
		{"guarded", true, true, false, false, true},
		{"standing", true, false, true, false, true},
		{"reinforce", true, false, false, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, h, p, _ := turnWorld()
			p.LiftFogAll(data.PlaneArcanus)
			at := image.Pt(13, 4)
			n := &maplib.ExtraMagicNode{}
			g.Model.ArcanusMap.ExtraMap[at] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindMagicNode: n}
			x, what, action := 1, units.MagicSpirit, ai.March
			if tc.enemy {
				armyMember(h, units.OrcSwordsmen, 6)
			}
			if tc.escort {
				armyMember(p, units.OrcSpearmen, at.X)
			}
			if tc.here {
				x, action = at.X, ai.ClaimNode
			}
			if tc.upgrade {
				n.MeldingWizard = p
				what = units.GuardianSpirit
			}
			spirit := armyMember(p, what, x)
			o := orderFor(t, ai.MakeEnemy2AI().Update(p, g.Model), spirit)
			if (o != nil) != tc.want || o != nil && (o.Target != at || o.Action != action) {
				t.Fatalf("spirit wanted order %v, got %+v", tc.want, o)
			}
		})
	}
}

func TestSpiritIslandOrder(t *testing.T) {
	for _, tc := range []struct {
		from, to int
		want     bool
	}{{1, 8, false}, {8, 1, true}, {8, 9, false}, {3, 8, true}} {
		g, _, p, _ := turnWorld()
		p.LiftFogAll(data.PlaneArcanus)
		m := g.Model.ArcanusMap
		for _, x := range []int{3, 11} {
			clear(m.Map.Terrain[x])
		}
		pt := image.Pt(tc.to, 4)
		m.ExtraMap[pt] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindMagicNode: &maplib.ExtraMagicNode{}}
		spirit := armyMember(p, units.MagicSpirit, tc.from)
		o := orderFor(t, ai.MakeEnemy2AI().Update(p, g.Model), spirit)
		if (o != nil) != tc.want || o != nil && (o.Target != pt || o.Action != ai.March) {
			t.Errorf("from %d to %d wanted order %v, got %+v", tc.from, tc.to, tc.want, o)
		}
	}
}

func TestSpiritStaging(t *testing.T) {
	// An outmatched army of eight can stage for the other coast. Seven
	// cannot. The spirit is on the second island so sees the decision.
	for _, size := range []int{7, 8} {
		g, h, p, _ := turnWorld()
		p.LiftFogAll(data.PlaneArcanus)
		p.DeclareWar(h)
		m := g.Model.ArcanusMap
		for _, x := range []int{3, 11} {
			clear(m.Map.Terrain[x])
		}
		pt := image.Pt(1, 4)
		m.ExtraMap[pt] = map[maplib.ExtraKind]maplib.ExtraTile{maplib.ExtraKindMagicNode: &maplib.ExtraMagicNode{}}
		for range size {
			armyMember(p, units.OrcSpearmen, 2)
		}
		for range 9 {
			armyMember(h, units.Paladin, 13)
		}
		spirit := armyMember(p, units.MagicSpirit, 8)
		o := orderFor(t, ai.MakeEnemy2AI().Update(p, g.Model), spirit)
		if (o != nil) != (size == 8) || o != nil && (o.Target != pt || o.Action != ai.March) {
			t.Errorf("staging with %d troops, got %+v", size, o)
		}
	}
}

func TestEngineerRoadOrigin(t *testing.T) {
	z := data.PlaneArcanus
	for _, tc := range []struct {
		name              string
		x                 int
		only, build, move bool
	}{
		{"only town", 3, true, false, true},
		{"at only town", 0, true, false, false},
		{"beside only town", 1, true, false, false},
		{"start here", 1, false, true, false},
		{"beside across seam", 13, false, true, false},
		{"near foreign city", 5, false, true, false},
		{"avoid accidental attack", 4, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, h, p, _ := turnWorld()
			if tc.only {
				h.RemoveCity(h.GetCities()[0])
			}
			p.LiftFogAll(z)
			g.Model.ArcanusMap.SetRoad(0, 4, false)
			g.Model.ArcanusMap.SetRoad(6, 4, false)
			u := armyMember(p, units.OrcEngineers, tc.x)
			o := orderFor(t, ai.MakeEnemy2AI().Update(p, g.Model), u)
			if tc.build {
				dest := image.Pt(6, 4)
				if tc.x == 5 {
					dest = image.Pt(0, 4)
				}
				if o == nil || o.Action != ai.LayRoad || o.Target != dest {
					t.Fatalf("expected construction to %v, got %+v", dest, o)
				}
				g.applyFieldOrder(p, o)
				if u.GetBusy() != units.BusyStatusBuildRoad || u.WorkTurns() != 3 {
					t.Fatalf("missing first segment at %d, work %d", tc.x, u.WorkTurns())
				}
			} else if tc.move {
				if o == nil || o.Action != ai.March || o.Target != image.Pt(0, 4) {
					t.Fatalf("expected return to only town, got %+v", o)
				}
			} else if o != nil {
				t.Fatalf("unexpected order %+v", o)
			}
		})
	}
}

func TestRivalMarchUntilNextReview(t *testing.T) {
	g, _, p, _ := turnWorld()
	z := data.PlaneArcanus
	controller := ai.MakeEnemy2AI()
	p.AIBehavior = controller
	p.LiftFogAll(z)
	p.Colonies.Review = 2
	soldier := armyMember(p, units.OrcSpearmen, 0)
	walker := p.FindStackByUnit(soldier)
	walker.CurrentPath = []image.Point{{1, 4}, {2, 4}}
	guard := armyMember(p, units.OrcSpearmen, 0)
	orders := controller.Update(p, g.Model)
	controller.PostUpdate(p, g.Model)
	if walker.Size() != 1 || p.FindStackByUnit(guard) == walker {
		t.Fatal("march absorbed a stationary guard on the way through")
	}
	o := orderFor(t, orders, soldier)
	if p.Colonies.Review != 1 || o == nil || o.Action != ai.March || o.Target != image.Pt(2, 4) || orderFor(t, orders, guard) != nil {
		t.Fatalf("the march and the guard should keep separate assignments: %+v", o)
	}
	// The next plan expires on this turn. Both are now needed in the garrison.
	if o := orderFor(t, controller.Update(p, g.Model), soldier); o != nil || p.Colonies.Review < 27 || p.Colonies.Review > 45 {
		t.Fatalf("expired review did not release orders: %+v (%d)", o, p.Colonies.Review)
	}
}

func TestCampaignRivalMarch(t *testing.T) {
	campaignMarches(t, func(t *testing.T, m *GameModel, z data.Plane) {
		pt := emptyLane(t, m, z)
		i := slices.IndexFunc(m.Players, func(p *player.Player) bool { return p.IsAI() && !p.IsNeutral() && !p.Defeated })
		if i < 0 {
			i = len(m.Players)
			m.AddPlayer(setup.WizardCustom{Name: "Marcher", Race: data.RaceOrc, Banner: data.BannerGreen}, false)
		}
		p := m.Players[i]
		p.Colonies = player.ColonyPlan{Review: 12}
		p.LiftFogSquare(pt.X, pt.Y, 4, z)
		u := p.AddUnit(units.MakeOverworldUnit(units.Sprites, pt.X, pt.Y, z))
		dest := pt.Add(image.Pt(3, 0))
		p.FindStackByUnit(u).CurrentPath = []image.Point{pt.Add(image.Pt(1, 0)), pt.Add(image.Pt(2, 0)), dest}
		m = roundTripFieldwork(t, m)
		p = m.Players[i]
		p.AIBehavior = ai.MakeEnemy2AI()
		s := p.FindStack(pt.X, pt.Y, z)
		if s == nil || len(s.CurrentPath) == 0 || p.Colonies.Review != 12 {
			t.Fatalf("missing saved orders on %v", z)
		}
		o := orderFor(t, p.AIBehavior.Update(p, m), s.Units()[0])
		if o == nil || o.Action != ai.March || o.Target != dest || len(o.Route) < 2 {
			t.Fatalf("reassigned a marching rival on %v: %+v", z, o)
		}
		g := Game{Model: m}
		s.CurrentPath = nil
		g.applyFieldOrder(p, o)
		s.CurrentPath = m.doAiMoveUnit(quietFleet{}, p, s)
		if len(s.CurrentPath) == 0 || s.CurrentPath[len(s.CurrentPath)-1] != dest || image.Pt(s.X(), s.Y()) != o.Route[0] {
			t.Fatalf("lost destination on %v", z)
		}
		m = roundTripFieldwork(t, m)
		s = m.Players[i].FindStack(s.X(), s.Y(), z)
		if s == nil || len(s.CurrentPath) == 0 || s.CurrentPath[len(s.CurrentPath)-1] != dest || m.Players[i].Colonies.Review != 11 {
			t.Fatalf("lost remaining orders on reload on %v", z)
		}
	})
}

func TestOnlySettlerOrdersReserveTownSites(t *testing.T) {
	for _, settling := range []bool{false, true} {
		g, _, p, _ := turnWorld()
		p.LiftFogAll(data.PlaneArcanus)
		p.Colonies.Review = 9
		candidate := armyMember(p, units.OrcSettlers, 0)
		world := g.Model.ArcanusMap
		world.SetBonus(1, 8, data.BonusAdamantiumOre)
		dest := image.Pt(2, 8)
		controller := ai.MakeEnemy2AI()
		baseline := orderFor(t, controller.Update(p, g.Model), candidate)
		if baseline == nil || world.WrapDistance(baseline.Target, dest) > 3 {
			t.Fatalf("expected a preferred site near %v, got %+v", dest, baseline)
		}
		raw := units.OrcSpearmen
		if settling {
			raw = units.OrcSettlers
		}
		u := armyMember(p, raw, 2)
		p.FindStackByUnit(u).CurrentPath = []image.Point{{2, 5}, {2, 6}, {2, 7}, dest}
		orders := controller.Update(p, g.Model)
		if o := orderFor(t, orders, u); o == nil || o.Target != dest {
			t.Fatalf("approaching unit has no route to %v: %+v", dest, o)
		}
		o := orderFor(t, orders, candidate)
		if o == nil || (world.WrapDistance(o.Target, dest) <= 3) == settling {
			t.Fatalf("another settler approaching: %v, order %+v", settling, o)
		}
	}
}
