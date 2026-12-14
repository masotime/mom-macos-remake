package armyview

import (
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestArmiesFilteredPageBounds(t *testing.T) {
	p := &playerlib.Player{}
	v := &ArmyScreen{Player: p, ShowArcanus: true, ShowMyrror: true, FirstRow: 8}
	if title, _ := v.emptyMessage(); title != "No armies" {
		t.Fatal(title)
	}
	for i := range 14 {
		plane := data.PlaneArcanus
		if i%3 == 0 {
			plane = data.PlaneMyrror
		}
		u := units.MakeOverworldUnitFromUnit(units.Longbowmen, i, 3, plane, data.BannerBlue, &units.NoExperienceInfo{}, &units.NoEnchantments{})
		p.Stacks = append(p.Stacks, playerlib.MakeUnitStackFromUnits([]units.StackUnit{u}))
	}
	p.Stacks = append(p.Stacks, playerlib.MakeUnitStack())
	if a := v.hdStacks(); len(a) != 14 || v.FirstRow != 8 {
		t.Fatal(len(a), v.FirstRow)
	}
	v.ShowMyrror = false
	if a := v.hdStacks(); len(a) != 9 || v.FirstRow != 3 || a[3] != p.Stacks[5] {
		t.Fatal(len(a), v.FirstRow)
	}
	v.ShowArcanus, v.ShowMyrror = false, true
	if a := v.hdStacks(); len(a) != 5 || v.FirstRow != 0 || a[4] != p.Stacks[12] {
		t.Fatal(len(a), v.FirstRow)
	}
	v.ShowMyrror = false
	if a := v.hdStacks(); len(a) != 0 || v.FirstRow != 0 {
		t.Fatal(len(a), v.FirstRow)
	}
	if title, _ := v.emptyMessage(); title != "Both planes are hidden" {
		t.Fatal(title)
	}
	if len(p.Stacks) != 15 {
		t.Fatal("the view changed the player's stacks")
	}
}
