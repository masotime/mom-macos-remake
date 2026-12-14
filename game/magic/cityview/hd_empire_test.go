package cityview

import (
	"image"
	"math"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestLedgerPagination(t *testing.T) {
	if rateText(float32(math.Copysign(0, -1))) != "0" {
		t.Fatal("negative zero in empty expenses")
	}
	p := budgetPlayer()
	for i := range 35 {
		p.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, i/6, 9, data.PlaneArcanus))
	}
	var l ledger
	l.selectAccount(p, budgetWorld{}, EmpireGold)
	if !l.hasDetails || l.itemize {
		t.Fatal("expected a summary of a large army")
	}
	summary := l.account.net()
	l.toggle()
	if l.pages() < 4 || l.page != 0 || !l.itemize {
		t.Fatal(l.pages())
	}
	seen := 0
	for page := 0; page < l.pages(); page++ {
		if l.page != page {
			t.Fatal("failed to turn page")
		}
		seen += len(l.visible())
		l.turn(1)
	}
	if l.page != l.pages()-1 || seen != len(l.account.entries) {
		t.Fatal("missing or unreachable items")
	}
	l.toggle()
	if l.page != 0 || l.itemize || l.account.net() != summary {
		t.Fatal("itemization changed totals or failed to rewind")
	}
	l.turn(-1)
	if l.page != 0 {
		t.Fatal("negative page")
	}
	l.selectAccount(p, budgetWorld{short: true}, EmpirePower)
	if len(l.visible()) != 0 || l.pages() != 1 || l.hasDetails {
		t.Fatal("empty power report")
	}
}

func TestLedgerModalControls(t *testing.T) {
	p := budgetPlayer()
	for kind := EmpireGold; kind <= EmpirePower; kind++ {
		root := &ui.UI{}
		base := &ui.UIElement{Layer: 1}
		root.SetElementsFromArray([]*ui.UIElement{base})
		ShowEmpireReport(root, p, budgetWorld{}, kind)
		if root.GetHighestLayerValue() != 2 {
			t.Fatal("report behind another modal")
		}
		var sheet *ui.UIElement
		var controls []image.Rectangle
		for _, e := range root.GetHighestLayer() {
			if e.Escape != nil {
				sheet = e
				continue
			}
			if e.LeftClick == nil || !e.Rect.In(image.Rect(15, 4, 305, 196)) {
				t.Fatalf("invalid button %v", e.Rect)
			}
			for _, r := range controls {
				if e.Rect.Overlaps(r) {
					t.Fatal("overlapping controls")
				}
			}
			controls = append(controls, e.Rect)
			e.LeftClick(e)
		}
		if len(controls) != 8 || sheet == nil {
			t.Fatal("missing control")
		}
		sheet.Escape(sheet)
		if len(root.Delays) != 1 {
			t.Fatal("double close")
		}
		root.Delays[0].Func()
		if len(root.Groups) != 0 || root.GetHighestLayer()[0] != base {
			t.Fatal("did not return to parent")
		}
	}
}

func TestCityReportTargets(t *testing.T) {
	p := budgetPlayer()
	c := p.FindCity(4, 5, data.PlaneArcanus)
	s := CityScreen{City: c, Player: p, Economy: budgetWorld{}}
	check := func() {
		t.Helper()
		root := &ui.UI{}
		rows := s.hdResourceRows(root)
		root.SetElementsFromArray(rows)
		if len(rows) != 11 {
			t.Fatalf("expected 11 controls, got %d", len(rows))
		}
		for _, tc := range []struct{ row, col, value int }{
			{0, net, c.SurplusFood()}, {0, empire, p.FoodPerTurn()},
			{2, net, c.GoldSurplus()}, {2, empire, p.GoldPerTurn()},
		} {
			target := resourceCell(tc.row, tc.col)
			hit := productionControl(t, root, target.Min.X+1, target.Min.Y+1)
			label, _ := hit.Tooltip(hit)
			value, _ := balanceText(tc.value)
			if !strings.HasSuffix(label, "  "+value) {
				t.Fatalf("wrong balance for %v (%q), want %s", target, label, value)
			}
			hit.LeftClick(hit)
			if root.GetHighestLayerValue() != 1 || (tc.col == empire) != (len(root.Groups) == 1) {
				t.Fatalf("wrong report for %v", target)
			}
			for _, el := range root.GetHighestLayer() {
				if el.Escape != nil {
					el.Escape(el)
					break
				}
			}
			if len(root.Delays) != 1 {
				t.Fatal("report not dismissed")
			}
			root.Delays[0].Func()
			root.Delays = nil
		}
	}
	check()
	p.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 4, 5, c.Plane))
	c.Farmers, c.Workers = 1, 9
	check()
}
