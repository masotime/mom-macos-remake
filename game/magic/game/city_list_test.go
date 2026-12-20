package game

import (
	"fmt"
	"image"
	"os"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/citylistview"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestCityListReturn(t *testing.T) {
	root := os.Getenv("MOM_DATA")
	if root == "" {
		t.Skip("set MOM_DATA for city list controls")
	}
	g, p, _ := supplyFixture()
	g.Cache = lbx.MakeLbxCache(os.DirFS(root))
	var towns []*city.City
	for i := range 15 {
		c := suppliedTown(g, p, i+2, 3, 2)
		c.Name = fmt.Sprintf("Town %02d", i)
		c.Population += 10 * i
		towns = append(towns, c)
	}
	var selected *city.City
	open := func() *citylistview.CityListScreen {
		return g.cityList.Open(g.Cache, p, nil, func(c *city.City) { selected = c })
	}
	list := open()
	find := func(x, y int) *ui.UIElement {
		t.Helper()
		for _, e := range list.UI.GetHighestLayer() {
			if image.Pt(x, y).In(e.Rect) && (e.LeftClick != nil || e.LeftClickRelease != nil) {
				return e
			}
		}
		t.Fatalf("missing control at %d,%d", x, y)
		return nil
	}
	pop := find(129, 23)
	pop.LeftClick(pop)
	pop.LeftClick(pop)
	down := find(300, 140)
	for range 3 {
		down.LeftClickRelease(down)
	}
	for _, e := range list.UI.GetHighestLayer() {
		if e.Scroll != nil && image.Pt(110, 48).In(e.Rect) {
			e.Scroll(e, 0, -1)
		}
	}
	for range 3 {
		if list.FirstRow != 4 {
			t.Fatalf("offset %d, want 4", list.FirstRow)
		}
		row := find(110, 48)
		row.LeftClickRelease(row)
		if selected != towns[9] || list.State != citylistview.CityListScreenStateDone {
			t.Fatal("expected sixth most populous town")
		}
		selected = nil
		list = open()
	}
	for _, c := range towns[:5] {
		delete(p.Cities, c.GetPlanePoint())
	}
	list = open()
	if list.FirstRow != 1 {
		t.Fatalf("offset %d after loss of towns", list.FirstRow)
	}
	// Opening a different campaign must not share the same view state.
	fresh := citylistview.MakeCityListScreen(g.Cache, p, nil, nil)
	if fresh.FirstRow != 0 {
		t.Fatal("inherited the previous campaign's scroll position")
	}
}
