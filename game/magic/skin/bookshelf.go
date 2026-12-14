package skin

import (
	"fmt"
	"image"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

// The atlas has three bindings per school. The cells hug their alpha bounds
// so adjacent spines can stand together without transparent gutters.
var bindings = sync.OnceValue(func() [5][3]*ebiten.Image {
	atlas := sheet("bindings")
	var books [5][3]*ebiten.Image
	for col, center := range []int{193, 415, 629, 845, 1062} {
		for row, r := range []image.Rectangle{
			image.Rect(-68, 8, 68, 400), image.Rect(-68, 419, 68, 797), image.Rect(-75, 819, 75, 1222),
		} {
			books[col][row] = atlas.SubImage(r.Add(image.Pt(center, 0))).(*ebiten.Image)
		}
	}
	return books
})

var shelves = sync.OnceValue(func() [5]*ebiten.Image {
	src := sheet("bookcase")
	var parts [5]*ebiten.Image
	// The two winged supports retain their size when the ledge is wider.
	for i, r := range []image.Rectangle{
		image.Rect(3, 47, 445, 331), image.Rect(445, 47, 1727, 331), image.Rect(1727, 47, 2169, 331),
		image.Rect(20, 367, 2152, 418), image.Rect(26, 469, 2146, 676),
	} {
		parts[i] = src.SubImage(r).(*ebiten.Image)
	}
	return parts
})

func bindingColumn(school data.MagicType) int {
	switch school {
	case data.LifeMagic:
		return 0
	case data.DeathMagic:
		return 1
	case data.ChaosMagic:
		return 2
	case data.NatureMagic:
		return 3
	case data.SorceryMagic:
		return 4
	}
	return -1
}

func shelfPiece(dst, src *ebiten.Image, r image.Rectangle, alpha float32) {
	if r.Empty() || alpha <= 0 {
		return
	}
	b := src.Bounds()
	d := scale.ScaleRect(r)
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(float64(d.Dx())/float64(b.Dx()), float64(d.Dy())/float64(b.Dy()))
	op.GeoM.Translate(float64(d.Min.X), float64(d.Min.Y))
	op.ColorScale.ScaleAlpha(alpha)
	dst.DrawImage(src, &op)
}

func SpellbookSpine(dst *ebiten.Image, r image.Rectangle, school data.MagicType, index int, alpha float32) {
	col := bindingColumn(school)
	if col < 0 {
		return
	}
	// Keep the visible variation stable when a user adds or removes books.
	pattern := [...]int{0, 1, 2, 0, 2, 1, 1, 0, 2, 1, 0}
	kind := pattern[(index+col*2)%len(pattern)]
	r.Min.Y += [...]int{0, 2, 1}[kind]
	shelfPiece(dst, bindings()[col][kind], r, alpha)
}

func LibraryShelf(dst *ebiten.Image, r image.Rectangle, end int, alpha float32) {
	s := shelves()
	shelfPiece(dst, s[0], image.Rect(r.Min.X, r.Min.Y, r.Min.X+end, r.Max.Y), alpha)
	shelfPiece(dst, s[1], image.Rect(r.Min.X+end, r.Min.Y, r.Max.X-end, r.Max.Y), alpha)
	shelfPiece(dst, s[2], image.Rect(r.Max.X-end, r.Min.Y, r.Max.X, r.Max.Y), alpha)
}

func BookCounts(books []data.WizardBook) string {
	var counts []string
	for _, b := range books {
		if b.Count > 0 {
			counts = append(counts, fmt.Sprintf("%s %d", b.Magic, b.Count))
		}
	}
	return strings.Join(counts, "  ·  ")
}

// WizardShelf keeps a book per pick, including extra books found in the
// campaign. Compress the spines together when the collection outgrows the shelf.
func WizardShelf(dst *ebiten.Image, r image.Rectangle, books []data.WizardBook, alpha float32) {
	count := 0
	for _, b := range books {
		count += max(0, b.Count)
	}
	height := r.Dy()*3/5 + 1
	width := min(r.Dx()-8, count*height*2/5)
	left := (r.Min.X + r.Max.X - width) / 2
	top := r.Min.Y + height
	n := 0
	for _, b := range books {
		for i := range b.Count {
			slot := image.Rect(left+n*width/count, r.Min.Y, left+(n+1)*width/count, top)
			SpellbookSpine(dst, slot, b.Magic, i, alpha)
			n++
		}
	}
	LibraryShelf(dst, image.Rect(r.Min.X, top, r.Max.X, r.Max.Y), min(20, r.Dx()/4), alpha)
}

func ShelfBase(dst *ebiten.Image, r image.Rectangle) { shelfPiece(dst, shelves()[3], r, 1) }
func ShelfBack(dst *ebiten.Image, r image.Rectangle) { shelfPiece(dst, shelves()[4], r, 1) }
