package ui

import (
	"slices"
	"testing"
)

func TestPanelPrecedesControls(t *testing.T) {
	// A recruitment panel, five stats on top and the first four traits,
	// then paging buttons, command panel, action buttons and title.
	for _, group := range []bool{false, true} {
		ui := &UI{Elements: make(map[UILayer][]*UIElement)}
		add := ui.AddElement
		if group {
			g := MakeGroup()
			ui.AddGroup(g)
			add = g.AddElement
		}
		var base, stats []*UIElement
		for i := range 16 {
			element := &UIElement{Layer: 1}
			if i >= 1 && i <= 5 {
				element.Order = 1
				stats = append(stats, element)
			} else {
				base = append(base, element)
			}
			add(element)
		}
		var got []*UIElement
		ui.IterateElementsByLayer(func(e *UIElement) { got = append(got, e) })
		if !slices.Equal(got, append(base, stats...)) {
			t.Errorf("group %v reordered controls, panel at position %d", group, slices.Index(got, base[0]))
		}
	}
}
