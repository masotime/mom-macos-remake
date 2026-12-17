package cityview

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func TestLedgerSummaryShowsUpkeepOnFirstPage(t *testing.T) {
	var a account
	a.earn("Taxes", "Town", 50)
	a.add("Marketplace", "Town", 15, false, tradeGroup)
	a.add("Bank", "Town", 15, false, tradeGroup)
	a.upkeep(buildingGroup, "Building · Temple", "Town", 2)
	a.upkeep(buildingGroup, "Building · Library", "Town", 1)
	a.upkeep(wagesGroup, "Army · Guard 0", "Town", 1)
	if rows := a.rows(false, ledgerCapacity); len(rows) != 6 || rows[0].source != "Bank" {
		t.Fatalf("small empires should see named sources: %v", rows)
	}
	for i := 1; i < 14; i++ {
		a.upkeep(wagesGroup, fmt.Sprintf("Army · Guard %d", i), "Town", 1)
	}
	a.adjust("Fame discount", "3 fame", 3, true)
	original := slices.Clone(a.entries)
	summary := a.rows(false, ledgerCapacity)
	want := map[string]float64{"Taxes": 50, tradeGroup: 30, buildingGroup: -3, wagesGroup: -14}
	if len(summary) != len(want) || len(summary) > ledgerCapacity {
		t.Fatalf("expected all categories on one page: %v", summary)
	}
	for _, e := range summary {
		if want[e.source] != e.change || e.source == wagesGroup && e.origin != "14 units" {
			t.Fatalf("wrong category total or count: %v", e)
		}
		delete(want, e.source)
	}
	details := a.rows(true, ledgerCapacity)
	if len(details) != len(original) || !slices.Equal(a.entries, original) || !slices.Equal(a.rows(false, ledgerCapacity), summary) {
		t.Fatal("itemization lost entries or changed the original account")
	}
	if details[0].source != "Bank" || a.net() != 66 {
		t.Fatalf("incorrect itemized report %v / %d", details, a.net())
	}
}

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
	for kind := EmpireGold; kind < empireResourceCount; kind++ {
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
		if len(controls) != int(empireResourceCount)+4 || sheet == nil {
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

func TestFameInGoldSummary(t *testing.T) {
	a := account{}
	for i := 0; i < 8; i++ {
		a.earn(fmt.Sprint(i), "", 30)
	}
	for i := 0; i < 13; i++ {
		a.upkeep(wagesGroup, fmt.Sprintf("Army · %d", i), "Town", 2)
	}
	a.upkeep(buildingGroup, "Building · Guild", "Town", 150)
	a.upkeep(buildingGroup, "Building · Shrine", "Town", 1)
	a.adjust("Fame discount", "4 fame", 4, true)
	l := ledger{kind: EmpireGold, account: a, rows: a.rows(false, ledgerCapacity), hasDetails: true}
	if l.pages() != 1 || len(l.visible()) != 10 || len(a.adjustments) != 1 || a.adjustments[0].source != "Fame discount" || a.net() != 67 {
		t.Fatal(l.rows)
	}
	l.toggle()
	if l.pages() != 3 || len(l.visible()) != 10 {
		t.Fatal("changed detail spacing")
	}
	l.turn(2)
	if len(l.visible()) != 3 {
		t.Fatal("missing itemized costs")
	}
	l.toggle()
	if l.page != 0 || len(l.visible()) != 10 {
		t.Fatal("did not return to complete summary")
	}
}

func TestGlobalAdjustmentsStayBelowEveryPage(t *testing.T) {
	p := budgetPlayer()
	p.Wizard.Retorts = []data.Retort{data.RetortChanneler}
	// Ten spirits, Just Cause and three Endurances, as in the field report.
	for i := range 10 {
		p.AddUnit(units.MakeOverworldUnit(units.MagicSpirit, i, 9, data.PlaneArcanus))
	}
	p.AddEnchantment(data.EnchantmentJustCause)
	for i := range 3 {
		u := units.MakeOverworldUnit(units.HighMenSwordsmen, i, 10, data.PlaneArcanus)
		u.AddEnchantment(data.UnitEnchantmentEndurance)
		p.AddUnit(u)
	}
	var l ledger
	l.selectAccount(p, budgetWorld{short: true}, EmpireMana)
	if !l.hasDetails || len(l.rows) != 3 || l.account.net() != -8 {
		t.Fatalf("missing sources or wrong payment: %+v", l)
	}
	for range 2 {
		seen := 0
		for page := range l.pages() {
			if l.page != page {
				t.Fatal(l.page)
			}
			adj := l.account.adjustments
			if _, expense := l.account.subtotals(); expense != 16 || len(adj) != 1 ||
				adj[0].source != "Channeler discount" || adj[0].change != 8 ||
				adj[0].origin != "Pay 8 of 16 MP upkeep" {
				t.Fatalf("changed adjustment on page %d: %v", page, adj)
			}
			for _, row := range l.visible() {
				if row.change >= 0 {
					t.Fatal("rebate in ordinary costs", row)
				}
				seen++
			}
			l.turn(1)
		}
		if seen != len(l.rows) || l.itemize && seen != 14 {
			t.Fatal("missing costs", seen, l.rows)
		}
		l.toggle()
	}
	// A different account cannot carry the discount across tabs.
	l.selectAccount(p, budgetWorld{short: true}, EmpirePower)
	if len(l.account.adjustments) != 0 {
		t.Fatal(l.account)
	}
}

func TestLedgerLayoutReservesAdjustmentRows(t *testing.T) {
	for n := range 7 {
		l := ledger{kind: EmpireResearch, rows: make([]accountEntry, 23)}
		l.account.adjustments = make([]accountEntry, n)
		top, step, total := l.footer()
		if top+step*(n+1) != total || top < 60+6*l.capacity() || l.capacity() <= 0 {
			t.Fatalf("overlapping rows with %d adjustments", n)
		}
	}
}

func TestFameInGoldFooter(t *testing.T) {
	p := budgetPlayer()
	p.AddUnit(units.MakeOverworldUnit(units.HighMenSwordsmen, 4, 5, data.PlaneArcanus))
	for _, fame := range []int{0, 1, 50} {
		p.Fame = fame
		a := assertAccount(t, p, budgetWorld{}, EmpireGold, p.GoldPerTurn())
		wages, net := p.ArmyWages(), p.TotalUnitUpkeepGold()
		want := fmt.Sprintf("Army pay %d − %d from Fame = %d GP", wages, wages-net, net)
		if !strings.HasPrefix(a.note, want) {
			t.Fatalf("got %q, need %q", a.note, want)
		}
	}
}
