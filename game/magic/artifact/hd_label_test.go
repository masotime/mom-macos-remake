package artifact

import (
	"image"
	"testing"

	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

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
