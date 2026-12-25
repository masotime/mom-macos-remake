package ai

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

func TestWarWeights(t *testing.T) {
	for _, c := range []struct {
		value, dist   int
		war, priority bool
		want          int
	}{
		{1, 4, false, false, 250}, {10, 4, true, false, 475}, {20, 4, true, true, 1450}, {0, 1, true, false, 0}, {2, 0, false, false, 2000}, {200, 40, true, false, 10},
	} {
		if got := warWeight(c.value, c.dist, c.war, c.priority); got != c.want {
			t.Fatalf("%+v = %d", c, got)
		}
	}
}

type coastWorld struct {
	CampaignWorld
	enemies []*player.Player
}

func (w coastWorld) GetEnemies(*player.Player) []*player.Player { return w.enemies }

func TestKeepCoastBeforeDrawingNewWeights(t *testing.T) {
	p, enemy := testPlayer(), testPlayer()
	p.Wizard.Banner, enemy.Wizard.Banner = data.BannerBlue, data.BannerRed
	p.DeclareWar(enemy)
	m := &maplib.Map{Map: terrain.MakeMap(20, 20)}
	for _, z := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		p.LiftFogAll(z)
		alt := enemy.AddCity(testCity("Enemy", 8, 1))
		alt.Plane = z
		f := &fieldPlan{
			p: p, w: coastWorld{enemies: []*player.Player{enemy}}, land: continents{},
			roll: func(int) int {
				t.Fatal("unexpected draw")
				return 0
			},
		}
		n := &crossingPlan{fieldPlan: f, m: m, z: z, byLand: map[*landBalance]*coastPlan{}}
		for _, x := range []int{1, 8} {
			l := &landBalance{hasTargets: true}
			pt := image.Pt(x, 1)
			c := &coastPlan{land: l, shores: []shore{{beach: pt}}}
			n.islands = append(n.islands, c)
			n.byLand[l] = c
			f.land[square(pt, z)] = l
		}
		pt := image.Pt(1, 1)
		p.WarCoast[z] = &pt
		n.chooseTheater()
		if n.target != n.islands[0] {
			t.Fatal("lost prior destination")
		}
		n.islands[0].land.hasTargets = false
		n.recordIslands()
		f.roll = func(int) int { return 0 }
		fresh := &crossingPlan{fieldPlan: f, m: m, z: z, byLand: map[*landBalance]*coastPlan{}}
		for _, b := range n.islands {
			c := &coastPlan{land: b.land, shores: b.shores}
			fresh.islands = append(fresh.islands, c)
			fresh.byLand[c.land] = c
		}
		fresh.chooseTheater()
		if fresh.target != fresh.islands[1] {
			t.Fatal("retained an exhausted destination")
		}
	}
}

func TestCoastReview(t *testing.T) {
	for _, tc := range []struct {
		prior              player.IslandStatus
		keep, keepWithCity bool
	}{
		{player.IslandUnrated, true, true},
		{player.IslandHeld, false, true},
		{player.IslandContested, true, true},
		{player.IslandUnsettled, true, true},
		{player.IslandAvoid, false, true},
		{player.IslandStaging, false, true},
		{player.IslandNoTargets, false, false},
	} {
		b := &coastPlan{prior: tc.prior, shores: []shore{{}}}
		if b.retain() != tc.keep {
			t.Errorf("empty island %v", tc.prior)
		}
		b.objective = true
		if b.retain() != tc.keepWithCity {
			t.Errorf("objective on island %v", tc.prior)
		}
		b.shores = nil
		if b.retain() {
			t.Errorf("lost the last landing on island %v", tc.prior)
		}
	}
}

func TestRetainHeldCoastByOwnership(t *testing.T) {
	p, foe, neutral := testPlayer(), testPlayer(), testPlayer()
	p.Wizard.Banner, foe.Wizard.Banner, neutral.Wizard.Banner = data.BannerBlue, data.BannerRed, data.BannerBrown
	z := data.PlaneArcanus
	p.LiftFogAll(z)
	p.DeclareWar(foe)
	pt := image.Pt(1, 1)
	c := neutral.AddCity(testCity("Neutral", 1, 1))
	d := foe.AddCity(testCity("Rival", 1, 1))
	c.Plane = data.PlaneMyrror
	d.Plane = data.PlaneMyrror
	l := &landBalance{}
	f := &fieldPlan{p: p, w: coastWorld{enemies: []*player.Player{foe, neutral}}, land: continents{square(pt, z): l}}
	p.IslandReports[z] = []player.IslandReport{{Point: pt, Status: player.IslandHeld}}
	check := func(keep bool) {
		t.Helper()
		p.WarCoast[z] = &pt
		b := &coastPlan{land: l, shores: []shore{{beach: pt}}}
		n := &crossingPlan{fieldPlan: f, z: z, m: &maplib.Map{Map: terrain.MakeMap(20, 20)}, byLand: map[*landBalance]*coastPlan{l: b}, islands: []*coastPlan{b}}
		drew := false
		f.roll = func(int) int { drew = true; return 0 }
		n.chooseTheater()
		if got := !drew && n.target == b; got != keep {
			t.Errorf("retained %v, wanted %v", got, keep)
		}
	}
	check(false)
	c.Plane = z
	check(false)
	p.PlayerRelations[foe].Treaty = data.TreatyNone
	check(true)
	c.Plane = data.PlaneMyrror
	d.Plane = z
	p.PlayerRelations[foe].Hostility = player.HostilityNone
	check(false)
	p.PlayerRelations[foe].Hostility = player.HostilityAnnoyed
	check(true)
	p.PlayerRelations[foe].Treaty = data.TreatyWar
	check(true)
}

type colonyWorld struct{ coastWorld }

func (colonyWorld) IsSettlableLocation(int, int, data.Plane) bool { return true }

func TestColonyOrdersStayOnOneIsland(t *testing.T) {
	p := testPlayer()
	for _, z := range []data.Plane{data.PlaneArcanus, data.PlaneMyrror} {
		f := &fieldPlan{p: p, w: colonyWorld{}, land: continents{}, roll: func(int) int { return 0 }}
		n := &crossingPlan{fieldPlan: f, m: &maplib.Map{Map: terrain.MakeMap(20, 20)}, z: z, byLand: map[*landBalance]*coastPlan{}}
		for _, pt := range []image.Point{image.Pt(2, 3), image.Pt(8, 3)} {
			b := &coastPlan{land: &landBalance{}, shores: []shore{{beach: pt}}}
			n.islands = append(n.islands, b)
			n.byLand[b.land] = b
			f.land[square(pt, z)] = b.land
		}
		want := n.islands[int(z)]
		start, next := image.Pt(1, 3), image.Pt(9, 3)
		if z == data.PlaneMyrror {
			start, next = next, start
		}
		if n.colony(start) != want || n.colony(next) != want {
			t.Errorf("%v ferry redirected without a new plan", z)
		}
		p.Colonies.Review = 24
		var navy [2]*crossingPlan
		navy[z] = n
		f.reviewColonies(navy)
		if p.Colonies.Review != 23 || n.colony(next) != want {
			t.Fatal("forgot a safe island")
		}
		want.shores = nil
		f.reviewColonies(navy)
		if p.Colonies.Review != 27 || n.colony(next) != n.islands[1-int(z)] {
			t.Fatal("unusable beach prevented resettlement")
		}
	}
}

func TestSharedColonyReview(t *testing.T) {
	p := testPlayer()
	a, b := image.Pt(2, 3), image.Pt(9, 4)
	f := &fieldPlan{p: p, blocked: map[data.PlanePoint]bool{}}
	var navy [2]*crossingPlan
	for i := range navy {
		for _, delay := range []int{0, 1, 2, 45} {
			for _, threat := range []bool{false, true} {
				p.Colonies = player.ColonyPlan{Beaches: [2]*image.Point{&a, &b}, Review: delay}
				pt := p.Colonies.Beaches[i]
				f.blocked[square(*pt, data.Plane(i))] = threat
				draws := 0
				f.roll = func(n int) int {
					if n != 10 {
						t.Fatalf("die size %d", n)
					}
					draws++
					return 9 * i
				}
				f.reviewColonies(navy)
				clear(f.blocked)
				if threat || delay <= 1 {
					if draws != 2 || p.Colonies != (player.ColonyPlan{Review: 27 + 18*i}) {
						t.Fatalf("missed review on plane %d, delay %d threat %v", i, delay, threat)
					}
				} else if draws != 0 || p.Colonies.Review != delay-1 || p.Colonies.Beaches != [2]*image.Point{&a, &b} {
					t.Fatal("unnecessary redraw", p.Colonies)
				}
			}
		}
	}
}
