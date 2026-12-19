package unitview

import (
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestSpellTargetStatus(t *testing.T) {
	spell := spellbook.Spell{Name: "Heroism"}
	archer := units.MakeOverworldUnit(units.Longbowmen, 0, 0, data.PlaneArcanus)
	archer.AddExperience(13)
	archer.AddEnchantment(data.UnitEnchantmentStoneSkin)
	d := describeTarget(archer, spell)
	if d.blocked || d.warning || !strings.Contains(d.status, "13 XP") || !strings.Contains(d.status, "Stone Skin") {
		t.Fatalf("missing distinguishing details %+v", d)
	}
	archer.AddEnchantment(data.UnitEnchantmentHeroism)
	if d := describeTarget(archer, spell); !d.blocked || d.status != "Already active" {
		t.Errorf("duplicate cast %+v", d)
	}
	archer.AddExperience(120)
	if d := describeTarget(archer, spell); !d.warning || d.blocked {
		t.Errorf("earned Elite should remove Heroism and allow a wasteful recast %+v", d)
	}
	bear := units.MakeOverworldUnit(units.WarBear, 0, 0, data.PlaneMyrror)
	if d := describeTarget(bear, spell); !d.blocked || d.status != "Ineligible" {
		t.Errorf("fantastic unit %+v", d)
	}
}

func TestFullStackSpellTargetClicks(t *testing.T) {
	rows := make([]UnitView, 9)
	details := make([]targetDetail, len(rows))
	for i := range rows {
		rows[i] = units.MakeOverworldUnit(units.Longbowmen, 0, 0, data.PlaneArcanus)
	}
	details[1].blocked = true
	for _, cancel := range []bool{false, true} {
		ui := &uilib.UI{}
		var picks []UnitView
		elems := hdUnitChoices(ui, rows, "Cast Heroism", details, func(v UnitView) {
			picks = append(picks, v)
		})
		ui.SetElementsFromArray(elems)
		last := elems[len(elems)-1]
		if !last.Rect.In(elems[0].Rect) || last.Rect.Max.Y > elems[0].Rect.Max.Y-17 {
			t.Fatal("last row overlaps cancel")
		}
		elems[2].LeftClick(elems[2])
		if len(ui.Delays) != 0 {
			t.Fatal("ineligible click closed picker")
		}
		want := rows[8]
		if cancel {
			elems[0].Escape(elems[0])
			want = nil
		}
		last.LeftClick(last)
		elems[1].LeftClick(elems[1])
		for _, delay := range ui.Delays {
			delay.Func()
		}
		if len(picks) != 1 || picks[0] != want {
			t.Fatalf("cancel=%v got %v, want only %v", cancel, picks, want)
		}
	}
}
