package game

import (
	"encoding/json"
	"image"

	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/ai"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/combat"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/pathfinding"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func towerAt(m *GameModel, x int) {
	m.ArcanusMap.SetPlaneTower(x, 4)
	m.MyrrorMap.SetPlaneTower(x, 4)
}

func TestTowerClaimSurvivesDeparture(t *testing.T) {
	g, p, q, _ := turnWorld()
	m := g.Model
	towerAt(m, 3)
	u := armyMember(p, units.OrcSpearmen, 3)
	m.visitTower(p, p.FindStackByUnit(u))
	p.UpdateUnitLocation(u, 4, 4, data.PlaneArcanus)
	for _, w := range []*maplib.Map{m.ArcanusMap, m.MyrrorMap} {
		if !p.IsVisible(3, 4, w.Plane) || g.mercenaryPlanes(p) != [2]bool{true, true} {
			t.Fatal("lost access after visit", w.Plane)
		}
		bytes, err := json.Marshal(maplib.SerializeMap(w))
		if err != nil {
			t.Fatal(err)
		}
		var saved maplib.SerializedMap
		if err := json.Unmarshal(bytes, &saved); err != nil {
			t.Fatal(err)
		}
		back := maplib.ReconstructMap(saved, w.Data, m, nil, w.Plane)
		if tower := back.OpenTower(3, 4); tower == nil || tower.Owner == nil || *tower.Owner != p.GetBanner() {
			t.Fatal("owner after loading", tower)
		}
	}
	v := armyMember(q, units.OrcSpearmen, 3)
	q.AddEnchantment(data.EnchantmentPlanarSeal)
	m.visitTower(q, q.FindStackByUnit(v))
	if g.mercenaryPlanes(q)[data.PlaneMyrror] {
		t.Fatal("sealed tower changed hands")
	}
	q.RemoveEnchantment(data.EnchantmentPlanarSeal)
	m.visitTower(q, q.FindStackByUnit(v))
	if g.mercenaryPlanes(p)[data.PlaneMyrror] || !g.mercenaryPlanes(q)[data.PlaneMyrror] {
		t.Fatal("failed to transfer claim")
	}
	towerAt(m, 8)
	if m.ArcanusMap.OpenTower(8, 4).Owner != nil || len(m.ArcanusMap.OpenTower(8, 4).Serialize()) != 0 {
		t.Fatal("empty claim assigned default banner")
	}
}

func TestTowerSightAndBlocks(t *testing.T) {
	g, p, q, _ := turnWorld()
	m := g.Model
	towerAt(m, 3)
	z := data.PlaneMyrror
	u := armyMember(q, units.OrcSpearmen, 3)
	s := q.FindStackByUnit(u)
	q.UpdateFogVisibility()
	if !q.IsVisible(4, 4, z) || q.FindStack(3, 4, z) != s || q.UnitCount() != 1 {
		t.Fatal("shared tower did not scout both planes")
	}
	p.LiftFogSquare(3, 4, 0, z)
	pt := image.Pt(3, 4)
	seen := func() bool { return len(m.appendMapStacks(nil, q, z)) == 1 && m.routeBlockers(p, z, p.GetFog(z))[pt] }
	if !seen() || p.ObserveEnemy(s) == nil || len(m.appendMapStacks(nil, q, z.Opposite())) != 0 {
		t.Fatal("visible on wrong plane")
	}
	u.AddEnchantment(data.UnitEnchantmentInvisibility)
	if seen() || !m.ComputeCityStackInfo().ContainsEnemy(3, 4, z, p) {
		t.Fatal("invisible guard discovery or collision")
	}
	u.RemoveEnchantment(data.UnitEnchantmentInvisibility)
	q.AddEnchantment(data.EnchantmentPlanarSeal)
	if seen() || q.IsVisible(4, 4, z) || !q.IsExplored(4, 4, z) || q.FindStack(3, 4, z) != nil {
		t.Fatal("seal left tower open")
	}
	p.AddEnchantment(data.EnchantmentPlanarSeal)
	q.RemoveEnchantment(data.EnchantmentPlanarSeal)
	if seen() {
		t.Fatal("second seal ignored")
	}
	p.ClearEnchantments()
	if !q.IsVisible(4, 4, z) || !seen() {
		t.Fatal("lost tower connection")
	}
	p.AddEnchantment(data.EnchantmentPlanarSeal)
	a := armyMember(p, units.OrcSpearmen, 4)
	p.UpdateUnitLocation(a, 3, 4, z)
	p.RemoveEnchantment(data.EnchantmentPlanarSeal)
	if m.SharedTower(3, 4) || q.FindStack(3, 4, z) != nil || p.FindStack(3, 4, z.Opposite()) != nil {
		t.Fatal("overlapping enemies")
	}
	p.UpdateUnitLocation(a, 4, 4, z)
	if q.FindStack(3, 4, z) != s {
		t.Fatal("tower did not become available again")
	}
}

func TestTowerOrdersAndCapacity(t *testing.T) {
	g, p, _, _ := turnWorld()
	m := g.Model
	towerAt(m, 3)
	z := data.PlaneMyrror
	a := armyMember(p, units.OrcSpearmen, 3)
	b := armyMember(p, units.OrcSpearmen, 3)
	s := p.FindStackByUnit(a)
	p.SelectedStack = s
	s.SetActive(b, false)
	s.CurrentPath = pathfinding.Path{{2, 4}}
	m.SwitchPlane()
	p.UpdateFogVisibility()
	g.orderMove(nil, p, image.Pt(4, 4), false)
	stay := p.FindStackByUnit(b)
	if a.GetPlane() != z || b.GetPlane() == z || len(stay.CurrentPath) != 1 || stay.CurrentPath[0].X != 2 || len(s.CurrentPath) != 1 || s.CurrentPath[0].X != 4 {
		t.Fatal("damaged independent orders")
	}
	for range 7 {
		armyMember(p, units.OrcSpearmen, 3)
	}
	for _, side := range []data.Plane{z, z.Opposite()} {
		if p.ArmyAt(3, 4, side).Size() != 9 || len(p.GetUnits(3, 4, side)) != 9 {
			t.Fatal("counted a guard twice or lost a group")
		}
	}
	if err := g.PlaneShift(s, p); err != nil {
		t.Fatal("tower counted itself against capacity", err)
	}
	if p.UnitCount() != 9 || a.GetPlane() == z || len(stay.CurrentPath) != 1 {
		t.Fatal("unexpected merge")
	}
	c := armyMember(p, units.OrcSpearmen, 5)
	p.UpdateUnitLocation(c, 4, 4, z)
	if _, ok := m.FindPath(4, 4, 3, 4, p, p.FindStackByUnit(c), p.GetFog(z)); ok {
		t.Fatal("tenth unit admitted")
	}
}

type towerAttack struct {
	quietFleet
	guards int
}

func (h *towerAttack) DoCombat(_ *player.Player, _ *player.UnitStack, defender *player.Player, s *player.UnitStack, _ combat.ZoneType) combat.CombatState {
	h.guards = player.CombinedArmy(defenseGroups(defender, s)).Size()
	return combat.CombatStateAttackerFlee
}

func TestAttackTowerFromFarPlane(t *testing.T) {
	g, h, p, _ := turnWorld()
	m := g.Model
	towerAt(m, 3)
	armyMember(h, units.OrcSpearmen, 3)
	b := armyMember(h, units.OrcSpearmen, 3)
	h.UpdateUnitLocation(b, 3, 4, data.PlaneMyrror)
	c := armyMember(p, units.OrcSpearmen, 2)
	p.AIBehavior = ai.MakeEnemy2AI()
	p.DeclareWar(h)
	s := p.FindStackByUnit(c)
	attack := &towerAttack{}
	for _, want := range []int{2, 1} {
		s.ResetMoves()
		s.EnableMovers()
		s.CurrentPath = pathfinding.Path{{3, 4}}
		m.doAiMoveUnit(attack, p, s)
		if attack.guards != want || c.GetX() != 2 {
			t.Fatalf("defense %d wanted %d, attacker x %d", attack.guards, want, c.GetX())
		}
		h.UpdateUnitLocation(h.FindStack(3, 4, data.PlaneArcanus).Units()[0], 5, 4, data.PlaneArcanus)
		attack.guards = 0
	}
}

func TestRivalPortalOrder(t *testing.T) {
	g, h, p, _ := turnWorld()
	m := g.Model
	towerAt(m, 3)
	c := p.GetCities()[0]
	c.AddBuilding(building.BuildingFortress)
	c.AddEnchantment(data.CityEnchantmentAstralGate, p.GetBanner())
	v := armyMember(p, units.OrcSpearmen, 0)
	u := armyMember(p, units.OrcSettlers, 3)
	speed := u.GetMovesLeft(true)
	for range 8 {
		armyMember(p, units.OrcSwordsmen, 3)
	}
	z := data.PlaneArcanus
	h.AddEnchantment(data.EnchantmentPlanarSeal)
	g.shiftRivalArmies(p)
	if v.GetPlane() != z || u.GetPlane() != z {
		t.Fatal("seal ignored")
	}
	h.RemoveEnchantment(data.EnchantmentPlanarSeal)
	g.shiftRivalArmies(p)
	if v.GetPlane() == z || u.GetPlane() != z {
		t.Fatal("expected gate and nine-unit limit")
	}
	s := p.FindStackByUnit(u)
	p.UpdateUnitLocation(s.Units()[1], 3, 4, z.Opposite())
	p.SplitStack(s, []units.StackUnit{u})
	g.shiftRivalArmies(p)
	if u.GetPlane() == z || p.FindStackByUnit(u).Size() != 9 || !u.GetMovesLeft(true).Equals(speed) || !p.IsVisible(3, 4, z.Opposite()) {
		t.Fatal("specialist or merge lost")
	}
	g.shiftRivalArmies(p)
	if u.GetPlane() == z || v.GetPlane() == z {
		t.Fatal("shifted back home")
	}
}

func TestRivalGateLanding(t *testing.T) {
	g, h, p, _ := turnWorld()
	c := p.GetCities()[0]
	c.AddBuilding(building.BuildingFortress)
	c.AddEnchantment(data.CityEnchantmentAstralGate, p.GetBanner())
	v := armyMember(p, units.OrcSpearmen, 0)
	z := data.PlaneMyrror
	w := g.Model.MyrrorMap
	other := armyMember(h, units.OrcSpearmen, 4)
	h.UpdateUnitLocation(other, 0, 4, z)
	g.shiftRivalArmies(p)
	if v.GetPlane() == z || other.GetPlane() != z {
		t.Fatal("invaded or relocated foreign defenders")
	}
	h.UpdateUnitLocation(other, 4, 4, z)
	w.Map.Terrain[0][4] = 0
	g.shiftRivalArmies(p)
	if v.GetPlane() == z {
		t.Fatal("shifted onto water")
	}
	v.AddEnchantment(data.UnitEnchantmentWaterWalking)
	v.SetBusy(units.BusyStatusStasis)
	g.shiftRivalArmies(p)
	if v.GetPlane() == z {
		t.Fatal("escaped Stasis")
	}
	v.SetBusy(units.BusyStatusNone)
	g.shiftRivalArmies(p)
	if v.GetPlane() != z {
		t.Fatal("water walking did not permit landing")
	}
}

func TestRivalReusesEmptyTower(t *testing.T) {
	g, h, p, n := turnWorld()
	m := g.Model
	towerAt(m, 3)
	p.GetCities()[0].AddBuilding(building.BuildingFortress)
	p.LiftFogAll(data.PlaneArcanus)
	army := armyMember(p, units.OrcSwordsmen, 3)
	m.visitTower(p, p.FindStackByUnit(army))
	p.UpdateUnitLocation(army, 2, 4, data.PlaneArcanus)
	armyMember(p, units.OrcSwordsmen, 2)
	plan := ai.MakeEnemy2AI()
	p.AIBehavior = plan
	attacks := func() bool {
		o := orderFor(t, plan.Update(p, m), army)
		return o != nil && o.Target == image.Pt(3, 4) && o.Action == ai.March
	}
	if attacks() {
		t.Fatal("no city target through the tower")
	}
	town := city.MakeCity("Outpost", 7, 4, data.RaceOrc, m.BuildingInfo, m.MyrrorMap, m, n)
	town.Plane = data.PlaneMyrror
	town.Population = 3000
	n.AddCity(town)
	if !attacks() {
		t.Fatal("no return to an unstaffed passage with a neutral town beyond it")
	}
	h.AddEnchantment(data.EnchantmentPlanarSeal)
	if attacks() {
		t.Fatal("marched to a sealed passage")
	}
}

func TestRivalTrimsSettlersAfterCrossing(t *testing.T) {
	for _, together := range []bool{false, true} {
		g, _, p, _ := turnWorld()
		towerAt(g.Model, 3)
		p.AIBehavior = ai.MakeEnemy2AI()
		c := p.GetCities()[0]
		c.Population = 14000
		c.Farmers = 10
		c.AddBuilding(building.BuildingFortress)
		c.AddBuilding(building.BuildingGranary)
		c.AddBuilding(building.BuildingMarketplace)
		c.ResetCitizens()
		home := armyMember(p, units.OrcSettlers, 1)
		if together {
			p.UpdateUnitLocation(home, 1, 4, data.PlaneMyrror)
		}
		traveler := armyMember(p, units.OrcSettlers, 3)
		g.prepareRivals(nil)
		if p.FindStackByUnit(home) == nil || (p.FindStackByUnit(traveler) == nil) != together {
			t.Fatalf("together=%v, expected only duplicate at destination to go", together)
		}
		if !together && traveler.GetPlane() != data.PlaneMyrror {
			t.Fatal("second settler never reached Myrror")
		}
	}
}

func TestRivalSettlerChoosesTowerBeforeCheckingFarSide(t *testing.T) {
	for _, tc := range []struct {
		name   string
		myrran bool
		want   int // tower x, or -1 for local orders
	}{
		{"unsettled", false, 12},
		{"unsettled", true, 12},
		{"foreign town", false, 12},
		{"ally", false, -1},
		{"contested", false, -1},
		{"earlier island without targets", true, 12},
		{"friendly", false, 12},
		{"nearby tower lost", false, 4},
		{"already on tower", false, -1},
		{"sealed", false, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, h, p, _ := turnWorld()
			m := g.Model
			z := data.PlaneArcanus
			if tc.myrran {
				z = data.PlaneMyrror
			}
			home := p.GetCities()[0]
			p.RemoveCity(home)
			home.Plane = z
			home.CatchmentProvider = m.GetMap(z)
			p.AddCity(home)
			home.AddBuilding(building.BuildingFortress)
			p.LiftFogAll(z)
			p.LiftFogAll(z.Opposite())
			// The closest tower is across the map seam. The other tower
			// would be usable even when the nearer island is unsuitable.
			for _, x := range []int{12, 4} {
				towerAt(m, x)
				banner := p.GetBanner()
				if x == 12 && tc.name == "nearby tower lost" {
					banner = h.GetBanner()
				}
				for _, world := range []*maplib.Map{m.ArcanusMap, m.MyrrorMap} {
					world.OpenTower(x, 4).Owner = &banner
				}
			}
			other := m.GetMap(z.Opposite())
			for _, x := range []int{1, 9} {
				clear(other.Map.Terrain[x])
			}
			switch tc.name {
			case "foreign town", "ally":
				c := h.GetCities()[0]
				h.RemoveCity(c)
				c.X, c.Y, c.Plane = 11, 2, z.Opposite()
				c.CatchmentProvider = other
				h.AddCity(c)
				if tc.name == "ally" {
					p.AllianceWithPlayer(h)
				}
			case "contested", "friendly", "earlier island without targets":
				c := city.MakeCity("Bridgehead", 11, 2, data.RaceOrc, m.BuildingInfo, other, m, p)
				c.Plane = z.Opposite()
				c.Population = 3000
				p.AddCity(c)
				if tc.name == "friendly" {
					p.AddUnit(units.MakeOverworldUnit(units.OrcSpearmen, 11, 2, z.Opposite()))
				}
			case "already on tower":
				towerAt(m, 0)
			case "sealed":
				p.AddEnchantment(data.EnchantmentPlanarSeal)
			}
			u := p.AddUnit(units.MakeOverworldUnit(units.OrcSettlers, 0, 4, z))
			o := orderFor(t, ai.MakeEnemy2AI().Update(p, m), u)
			got := -1
			if o != nil && m.GetMap(z).HasOpenTower(o.Target.X, o.Target.Y) {
				got = o.Target.X
			}
			if got != tc.want {
				t.Fatalf("on %v want tower %d, got %d (%+v)", z, tc.want, got, o)
			}
		})
	}
}
