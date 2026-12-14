package ui

import (
	"image"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

func TestSelectionSlots(t *testing.T) {
	panel := image.Rect(0, 0, 320, 200)
	for _, count := range []int{1, 2, 5, 7, 9, 10, 17, 18, 19, 41} {
		for _, origin := range []image.Point{{60, 25}, {40, 10}, {100, 50}, {310, 183}, {-10, -10}} {
			l := selectionBounds(origin.X, origin.Y, count)
			if !l.panel.In(panel) || l.pages != (count+17)/18 {
				t.Fatal(count, l)
			}
			for i := range min(count, selectionPage) {
				slot := l.slot(i)
				if !slot.In(l.panel) || slot.Dy() < 14 || slot.Dx() < 125 {
					t.Fatal(count, slot)
				}
				for j := range i {
					if slot.Overlaps(l.slot(j)) {
						t.Fatal(i, j)
					}
				}
			}
		}
	}
}

func TestHDSelectionDispatch(t *testing.T) {
	keep := scale.HD
	scale.HD = true
	defer func() { scale.HD = keep }()
	for _, mode := range []string{"key", "cancel", "required", "page", "last", "pointer", "covered"} {
		t.Run(mode, func(t *testing.T) {
			root := &UI{}
			root.SetElementsFromArray(nil)
			var rows []Selection
			chosen := -1
			for i := range 20 {
				rows = append(rows, Selection{Name: "Test", Action: func() { chosen = i }})
			}
			rows[1].Hotkey = "F11"
			menu := MakeSelectionUI(root, nil, nil, 100, 50, "Test", rows, mode != "required")
			root.AddElements(menu)
			key := func(k ebiten.Key) {
				if !root.routeModalKeys([]ebiten.Key{k}) {
					t.Fatal("ignored modal")
				}
			}
			click := func(i int) { e := menu[i]; e.LeftClick(e) }
			want := 1
			switch mode {
			case "covered":
				root.AddElement(&UIElement{Layer: 2})
				if root.routeModalKeys([]ebiten.Key{ebiten.KeyF11}) || len(root.Delays) > 0 {
					t.Fatal("obscured modal handled input")
				}
				return
			case "key":
				key(ebiten.KeyF1)
				key(ebiten.KeyF11)
			case "cancel":
				key(ebiten.KeyEscape)
				want = -1
			case "required":
				key(ebiten.KeyEscape)
				click(0)
				if len(root.Delays) > 0 {
					t.Fatal("required dialog closed")
				}
				click(2)
			case "pointer":
				click(18)
				want = 17
			case "page", "last":
				if mode == "page" {
					key(ebiten.KeyPageDown)
				} else {
					click(len(menu) - 1)
				}
				click(3)
				click(2)
				want = 19
			}
			click(1)
			key(ebiten.KeyF11)
			if len(root.Delays) != 1 || chosen != -1 {
				t.Fatal(root.Delays, chosen)
			}
			root.Delays[0].Func()
			if chosen != want || len(root.GetHighestLayer()) != 0 {
				t.Fatal("wrong action or menu survived", chosen, want)
			}
		})
	}
}
