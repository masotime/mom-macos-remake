package magicview

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/lib/set"
)

func TestResearchFinished(t *testing.T) {
	if got := researchRate(&playerlib.Player{}, 70); got != "No spell" {
		t.Fatalf("unassigned research displayed %q", got)
	}
}

func TestPactOrderAndVisibility(t *testing.T) {
	self, rival, friend, foe, missing, dead, unknown := &playerlib.Player{}, &playerlib.Player{}, &playerlib.Player{}, &playerlib.Player{}, &playerlib.Player{}, &playerlib.Player{Defeated: true}, &playerlib.Player{}
	rival.PlayerRelations = map[*playerlib.Player]*playerlib.Relationship{
		foe:     {Treaty: data.TreatyWar},
		self:    {Treaty: data.TreatyPact},
		friend:  {Treaty: data.TreatyAlliance},
		unknown: {Treaty: data.TreatyWar},
		dead:    {Treaty: data.TreatyAlliance},
		missing: {Treaty: data.TreatyNone},
	}
	known := []*playerlib.Player{rival, friend, foe, dead, missing}
	for range 6 {
		p := rivalPacts(self, rival, known)
		if len(p) != 3 || p[0].other != self || p[1].other != friend || p[2].other != foe || p[2].kind != data.TreatyWar {
			t.Fatalf("incorrect pact order or visibility: %+v", p)
		}
	}
	rival.Defeated = true
	if len(rivalPacts(self, rival, known)) != 0 {
		t.Fatal("defeated wizard has treaties")
	}
}

func TestPactTargets(t *testing.T) {
	var placed []image.Rectangle
	add := func(r image.Rectangle) {
		if !r.In(image.Rect(0, 0, 320, 60)) || r.Empty() {
			t.Errorf("target outside ribbon %v", r)
		}
		for _, other := range placed {
			if r.Overlaps(other) {
				t.Errorf("%v overlaps %v", r, other)
			}
		}
		placed = append(placed, r)
	}
	for i := range 4 {
		r := rivalRect(i)
		add(r)
		for j := range 4 {
			add(pactRect(r, j))
		}
	}
}

func TestRivalCaptions(t *testing.T) {
	self := &playerlib.Player{GlobalEnchantments: set.MakeSet[data.Enchantment]()}
	self.Wizard.Name = "Yvette"
	rival := &playerlib.Player{}
	rival.PlayerRelations = map[*playerlib.Player]*playerlib.Relationship{self: {VisibleRelation: -37}}
	rival.CastingSpell.Name = "Invisiblity"
	check := func(hover *pact, want string) {
		t.Helper()
		if got := rivalCaption(self, rival, hover); got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	check(nil, "Restless")
	self.AddEnchantment(data.EnchantmentDetectMagic)
	check(nil, "Invisibility")
	check(&pact{self, data.TreatyAlliance}, "Alliance · Yvette")
	rival.CastingSpell.Name = ""
	check(nil, "None")
	rival.Defeated = true
	check(nil, "")
}
func TestStaffHint(t *testing.T) {
	for _, tc := range []struct {
		own, first, second, dragging bool
		want                         string
	}{
		{true, false, false, false, "Unlock this share first"},
		{false, true, true, false, "Unlock another share first"},
		{false, true, false, true, ""},
		{false, false, true, false, "Click or drag to adjust"},
	} {
		if got := staffHint(tc.own, tc.first, tc.second, tc.dragging); got != tc.want {
			t.Errorf("%+v: got %q", tc, got)
		}
	}
}

func TestAlchemyTransactions(t *testing.T) {
	for _, tc := range []struct {
		source, dest    int
		fraction, rate  float64
		spent, received int
	}{
		{1, 0, 1, 1, 1, 1}, {2, 0, .5, 1, 1, 1}, {999, 0, 1, .5, 998, 499}, {1000, 0, 1, 1, 999, 999},
		{1001, 0, .5, 1, 500, 500}, {30000, 0, 1, .5, 998, 499}, {30000, 0, .019, 1, 19, 19},
		{10, 29998, 1, .5, 10, 2}, {200, 30000, 1, 1, 200, 0}, {227, 0, .3, .5, 68, 34},
	} {
		g, m := exchange(false, tc.source, tc.dest, tc.fraction, tc.rate)
		reverseG, reverseM := exchange(true, tc.dest, tc.source, tc.fraction, tc.rate)
		if g != -tc.spent || m != tc.received || reverseG != m || reverseM != g {
			t.Errorf("%+v: gold %d, mana %d, reversed %d %d", tc, g, m, reverseG, reverseM)
		}
	}
}

func TestAlchemyOnlyChargesForCompleteTrades(t *testing.T) {
	for _, rate := range []float64{.5, 1} {
		cost := int(1 / rate)
		for _, balance := range []int{0, 1, 2, 3, 17, 470, 535, 998, 999, 1000, 1048, 5389, 30000} {
			last := 0
			for tick := range 51 {
				part := float64(tick) / 50
				dg, dm := exchange(false, balance, 0, part, rate)
				reverseG, reverseM := exchange(true, 0, balance, part, rate)
				if dg != -dm*cost || -dg > balance || -dg < last || dm != reverseG || dg != reverseM {
					t.Fatalf("rate %g, balance %d, tick %d, gold %d, mana %d, reverse %d/%d", rate, balance, tick, dg, dm, reverseG, reverseM)
				}
				last = -dg
			}
			if last != min(balance, 999)/cost*cost {
				t.Fatalf("rate %g, balance %d, maximum %d", rate, balance, last)
			}
		}
	}
}

func TestDisplayedShares(t *testing.T) {
	for mana := 0; mana <= 52; mana++ {
		for research := 0; research <= 52-mana; research++ {
			d := playerlib.PowerDistribution{Mana: float64(mana) / 52, Research: float64(research) / 52, Skill: float64(52-mana-research) / 52}
			got := shares(d)
			if got[0]+got[1]+got[2] != 100 {
				t.Fatal(d, got)
			}
			for i, v := range []float64{d.Mana, d.Research, d.Skill} {
				if diff := float64(got[i]) - 100*v; diff <= -1 || diff >= 1 {
					t.Fatal(d, got)
				}
			}
		}
	}
	// Actual staff click on Freya's first turn.
	if got := shares(playerlib.PowerDistribution{Mana: 47.0 / 52, Research: .05307692307692308, Skill: .04307692307692307}); got != [3]int{91, 5, 4} {
		t.Fatal(got)
	}
}

func TestRivalCount(t *testing.T) {
	a, b, c, neutral := new(playerlib.Player), new(playerlib.Player), new(playerlib.Player), new(playerlib.Player)
	neutral.Wizard.Banner = data.BannerBrown
	if n := rivalCount(nil, []*playerlib.Player{a, b, c, neutral}); n != 3 {
		t.Fatal(n)
	}
	a.Defeated = true
	if n := rivalCount([]*playerlib.Player{a, c}, []*playerlib.Player{b, c, neutral}); n != 3 {
		t.Fatal(n)
	}
	if n := rivalCount(nil, []*playerlib.Player{neutral}); n != 0 {
		t.Fatal(n)
	}
}

func TestAlchemyDisplay(t *testing.T) {
	for _, tc := range []struct {
		toGold              bool
		g, m                int
		part, rate          float64
		price, amount, warn string
	}{
		{false, 1048, 28, .5, .5, "2 gold for 1 mana", "502 / 998", ""},
		{true, 1310, 470, .5, .5, "2 mana for 1 gold", "234 / 470", ""},
		{true, 5389, 535, 1, .5, "2 mana for 1 gold", "534 / 534", ""},
		{false, 12, 29998, 1, .5, "2 gold for 1 mana", "12 / 12", "Reserve limit would discard 4 mana."},
		{true, 30000, 14, 1, 1, "1 mana for 1 gold", "14 / 14", "Reserve limit would discard 14 gold."},
		{true, 12, 1, 1, .5, "2 mana for 1 gold", "—", "You need at least 2 mana to convert."},
		{true, 12, 1, 1, 1, "1 mana for 1 gold", "1 / 1", ""},
		{false, 1000, 35, 1, 1, "1 gold for 1 mana", "999 / 999", ""},
	} {
		dg, dm := exchange(tc.toGold, tc.g, tc.m, tc.part, tc.rate)
		price, amount, warning := alchemyLabels(tc.toGold, tc.g, tc.m, dg, dm, tc.rate)
		if price != tc.price || amount != tc.amount || warning != tc.warn {
			t.Errorf("%+v: got %q/%q/%q", tc, price, amount, warning)
		}
	}
}
