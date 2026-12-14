package artifact

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
)

func TestEscapeFromSpellInlay(t *testing.T) {
	root := &ui.UI{}
	root.SetElementsFromArray(nil)
	active := true
	spells := spellbook.Spells{Spells: []spellbook.Spell{{Name: "Web"}}}
	root.AddElements(spellInlay(root, spells, &active, func(spellbook.Spell, int) {
		t.Fatal("Escape embedded a spell")
	}))
	find := func(layer ui.UILayer, back bool) *ui.UIElement {
		t.Helper()
		for _, e := range root.GetHighestLayer() {
			if e.Layer == layer && (back && e.Escape != nil || !back && e.LeftClick != nil && e.Escape == nil) {
				return e
			}
		}
		t.Fatalf("missing control at layer %d", layer)
		return nil
	}
	sp := find(1, false)
	sp.LeftClick(sp)
	cancel := find(2, true)
	cancel.Escape(cancel)
	if !active || find(1, false) != sp {
		t.Fatal("leaving the quantity prompt lost the open spell list")
	}
	cancel = find(1, true)
	cancel.Escape(cancel)
	if active || len(root.GetHighestLayer()) != 0 {
		t.Fatal("spell list still active")
	}
}

func TestHDChargeLabel(t *testing.T) {
	p := Power{Name: "Spell Charges", Type: PowerTypeSpellCharges}
	if powerLabel(p) != p.Name {
		t.Fatal("no charges selected")
	}
	p.Spell = spellbook.Spell{Name: "Invisiblity"}
	p.Name = "3 Charges of Invisiblity"
	p.SpellCharges = 3
	if powerLabel(p) != "3 charges of Invisibility" {
		t.Fatal(powerLabel(p))
	}
	p.SpellCharges = 1
	if powerLabel(p) != "1 charge of Invisibility" {
		t.Fatal(powerLabel(p))
	}
	if p.Spell.Name != "Invisiblity" || p.Name != "3 Charges of Invisiblity" {
		t.Fatal("mutated original key")
	}
}

func TestHDItemDetailBounds(t *testing.T) {
	for n := range 32 {
		b, rows, cols := detailBounds(n)
		if !b.In(image.Rect(0, 0, 320, 200)) || b.Min.Add(b.Max) != image.Pt(320, 200) || rows*cols < n || 32+rows*14 > b.Dy()-14 || (b.Dx()-90)/cols < 40 {
			t.Errorf("%d powers in %v, %d rows × %d cols", n, b, rows, cols)
		}
	}
}
