package ui

import (
	"github.com/hajimehoshi/ebiten/v2"
	"testing"
)

func TestEscapeClosesOnlyTopLayer(t *testing.T) {
	root := &UI{}
	closed := 0
	root.SetElementsFromArray([]*UIElement{{Layer: 0, Escape: func(*UIElement) { closed++ }}})
	group := MakeGroup()
	root.AddGroup(group)
	key := func(k ebiten.Key) bool { return root.routeModalKeys([]ebiten.Key{k}) }
	group.AddElement(&UIElement{Layer: 2})
	if key(ebiten.KeyEscape) || closed != 0 {
		t.Fatal("a required choice let Escape reach the parent")
	}
	group.AddElement(&UIElement{Layer: 2, Escape: func(*UIElement) { root.RemoveGroup(group) }})
	if key(ebiten.KeyEnter) || !key(ebiten.KeyEscape) || closed != 0 || root.GetHighestLayerValue() != 0 {
		t.Fatal("nested dialog failed to isolate the keyboard")
	}
	if !key(ebiten.KeyEscape) || closed != 1 {
		t.Fatal("parent did not regain keyboard control")
	}
}

func TestEscapeDecision(t *testing.T) {
	for _, cancel := range []int{-1, 0, 1} {
		root := &UI{}
		root.SetElementsFromArray(nil)
		result := -1
		menu := MakeHDDecision(root, 2, "Choose", true, nil,
			Selection{Name: "Left", Action: func() { result = 0 }, Cancel: cancel == 0},
			Selection{Name: "Right", Action: func() { result = 1 }, Cancel: cancel == 1})
		root.AddElements(menu)
		for range 2 {
			root.routeModalKeys([]ebiten.Key{ebiten.KeyEscape})
		}
		if cancel < 0 {
			if len(root.Delays) != 0 {
				t.Fatal("Escape made a required decision")
			}
			continue
		}
		if len(root.Delays) != 1 || result != -1 {
			t.Fatal("duplicate dismissal or callback fired before fade")
		}
		root.Delays[0].Func()
		if result != cancel || len(root.GetHighestLayer()) != 0 {
			t.Fatal("wrong decision", result)
		}
	}
}
