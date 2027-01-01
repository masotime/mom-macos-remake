// Package skin supplies the artwork shared by the widescreen map and city panel.
package skin

import (
	"image"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/internal/hdresources"
)

func painting(name string) image.Image {
	im, err := hdresources.Image(files, name+".png")
	if err != nil {
		panic(err)
	}
	return im
}

func sheet(name string) *ebiten.Image {
	return ebiten.NewImageFromImage(painting(name))
}

var leather = sync.OnceValue(func() *ebiten.Image { return sheet("leather") })

func Leather() *ebiten.Image { return leather() }

var portraits = sync.OnceValue(func() [6]*ebiten.Image { return portraitSheet("company") })
var recruits = sync.OnceValue(func() [6]*ebiten.Image { return portraitSheet("recruits") })

func portraitSheet(name string) [6]*ebiten.Image {
	src := sheet(name)
	var result [6]*ebiten.Image
	for i := range result {
		x, y := i%3*512, i/3*512
		result[i] = src.SubImage(image.Rect(x+5, y+5, x+507, y+507)).(*ebiten.Image)
	}
	return result
}

var emblems = sync.OnceValue(func() [12]*ebiten.Image {
	src := sheet("regalia")
	var result [12]*ebiten.Image
	y := []int{0, 357, 716, 1086}
	for i := range result {
		x := (i % 4) * 362
		result[i] = src.SubImage(image.Rect(x, y[i/4], x+362, y[i/4+1])).(*ebiten.Image)
	}
	return result
})

func Portrait(i int) *ebiten.Image { return portraits()[i] }
func Emblem(i int) *ebiten.Image   { return emblems()[i] }

var codex = sync.OnceValue(func() *ebiten.Image { return sheet("codex") })
var denizens = sync.OnceValue(func() [6]*ebiten.Image { return portraitSheet("denizens") })

func Codex() *ebiten.Image { return codex() }

// Keep the uncontacted wizard hidden. Only the last cell of the old
// sheet is used, so revealing a known wizard never loads that atlas.
var unknownWizard = sync.OnceValue(func() *ebiten.Image {
	src := sheet("sages")
	x, y := src.Bounds().Dx()*9/10, src.Bounds().Dy()*5/6
	return src.SubImage(image.Rect(x-150, y-150, x+150, y+150)).(*ebiten.Image)
})

// Preserve the full painting for the mirror and setup. The canvas can
// extend slightly beyond the square card on its longer axis.
func wizardPainting(name string) func() *ebiten.Image {
	return sync.OnceValue(func() *ebiten.Image {
		src := sheet(name)
		w, h := src.Bounds().Dx(), src.Bounds().Dy()
		dim := min(w, h)
		if w == h {
			return src
		}
		x, y := (w-dim)/2, (h-dim)/2
		return src.SubImage(image.Rect(x, y, x+dim, y+dim)).(*ebiten.Image)
	})
}

var wizardPaintings = map[data.WizardBase]func() *ebiten.Image{
	data.WizardMerlin: wizardPainting("wizard-merlin"),
	data.WizardRaven:  wizardPainting("wizard-raven"),
	data.WizardSharee: wizardPainting("wizard-sharee"),
	data.WizardLoPan:  wizardPainting("wizard-lo-pan"),
	data.WizardJafar:  wizardPainting("wizard-jafar"),
	data.WizardOberic: wizardPainting("wizard-oberic"),
	data.WizardRjak:   wizardPainting("wizard-rjak"),
	data.WizardSssra:  wizardPainting("wizard-sssra"),
	data.WizardTauron: wizardPainting("wizard-tauron"),
	data.WizardFreya:  wizardPainting("wizard-freya"),
	data.WizardHorus:  wizardPainting("wizard-horus"),
	data.WizardAriel:  wizardPainting("wizard-ariel"),
	data.WizardTlaloc: wizardPainting("wizard-tlaloc"),
	data.WizardKali:   wizardPainting("wizard-kali"),
}

func Wizard(base int) *ebiten.Image {
	if portrait := wizardPaintings[data.WizardBase(base)]; portrait != nil {
		return portrait()
	}
	return unknownWizard()
}

// Atlas cells are resolved only when first displayed. A large campaign
// may never meet most of the possible adventurers.
func atlas(name string, columns, rows, trim int) func() []*ebiten.Image {
	return sync.OnceValue(func() []*ebiten.Image {
		art := sheet(name)
		w, h := art.Bounds().Dx(), art.Bounds().Dy()
		cells := make([]*ebiten.Image, columns*rows)
		for i := range cells {
			x, y := i%columns, i/columns
			r := image.Rect(x*w/columns, y*h/rows, (x+1)*w/columns, (y+1)*h/rows)
			cells[i] = art.SubImage(r.Inset(trim)).(*ebiten.Image)
		}
		return cells
	})
}

var companions = [...]func() []*ebiten.Image{
	atlas("companions1", 4, 3, 5), atlas("companions2", 4, 3, 5), atlas("companions3", 4, 3, 5),
}
var elves = atlas("glade", 3, 2, 5)
var heirlooms = atlas("heirlooms", 4, 3, 3)

func Heirloom(index int) *ebiten.Image {
	if index < 0 || index >= 12 {
		return nil
	}
	return heirlooms()[index]
}
