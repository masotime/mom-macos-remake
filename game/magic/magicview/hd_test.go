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
