package setup

import (
	"fmt"
	"image"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

const (
	firstSpine = 195
	spineWidth = 7
)

func shelfTop(i int) int { return 96 + i*16 }

func shelfSlot(row, level int) image.Rectangle {
	x, y := firstSpine+(level-1)*spineWidth, shelfTop(row)
	return image.Rect(x, y, x+spineWidth, y+15)
}

// The strip immediately before the first spine is the original zero position.
func shelfLevel(row int, p image.Point) int {
	strip := shelfSlot(row, 0).Union(shelfSlot(row, MaxPicks))
	if !p.In(strip) {
		return -1
	}
	return (p.X - strip.Min.X) / spineWidth
}

func (s *NewWizardScreen) hdBookRow(row int, school data.MagicType, choose func(int), help uilib.UIClickElementFunc) *uilib.UIElement {
	w := &s.CustomWizard
	area := shelfSlot(row, 0).Union(shelfSlot(row, MaxPicks))
	preview := -1
	return &uilib.UIElement{
		Rect: area,
		Inside: func(_ *uilib.UIElement, x, y int) {
			preview = shelfLevel(row, area.Min.Add(image.Pt(x, y)))
		},
		NotInside: func(*uilib.UIElement) { preview = -1 },
		// The release position can differ from the last hover event. Dragging
		// across a lower count must not drop retorts until the user commits.
		LeftClickRelease: func(*uilib.UIElement) {
			p := image.Pt(scale.Unscale2(inputmanager.LeftReleasePosition()))
			if level := shelfLevel(row, p); level >= 0 {
				choose(level)
			}
		},
		RightClick: help,
		Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
			target := preview
			if s.UI != nil && s.UI.GetHighestLayerValue() > 0 {
				target = -1
			}
			drawBookRow(dst, w, school, row, target)
		},
	}
}

func (s *NewWizardScreen) hdShelf(dst *ebiten.Image) {
	if s.CustomWizard.TotalBooks() == 0 {
		if len(s.CustomWizard.Retorts) == 0 {
			drawCollection(dst, &s.CustomWizard)
		}
		skin.Center(dst, "Click or drag along a shelf", image.Rect(11, 122, 105, 142), 7.7, skin.Quiet, 1)
	}
	for i := range 5 {
		y := shelfTop(i)
		skin.ShelfBack(dst, image.Rect(166, y, 309, y+16))
		skin.LibraryShelf(dst, image.Rect(166, y-2, 309, y+11), 16, 1)
	}
	skin.ShelfBase(dst, image.Rect(166, 174, 309, 177))
}

func drawBookRow(dst *ebiten.Image, w *WizardCustom, school data.MagicType, row, hovered int) {
	y := shelfTop(row)
	selected := w.MagicLevel(school)
	count := selected
	ink := schoolColor(school)
	if hovered >= 0 {
		count, _ = w.bookChoice(school, hovered)
	}
	skin.Icon(dst, skin.School(school), 122, y+2, 11, 1)
	skin.Text(dst, school.String(), image.Rect(135, y, 165, y+15), 7.9, ink, 1)
	clearColor, clearAlpha := skin.Cream, float32(0)
	if selected > 0 {
		clearAlpha = .85
	}
	if hovered == 0 && selected > 0 {
		clearColor = skin.Gold
		clearAlpha = 1
	}
	skin.Center(dst, "×", shelfSlot(row, 0), 9, clearColor, clearAlpha)
	for level := 1; level <= MaxPicks; level++ {
		box := shelfSlot(row, level)
		box.Max.Y = y + 14
		if level > max(selected, count) {
			// Flush brass pins let the player count positions without
			// confusing an empty shelf with a row of preview books.
			cx, cy := scale.Scale2(float32(box.Min.X)+float32(spineWidth)*.5, float32(y+12))
			vector.FillCircle(dst, cx, cy+1, scale.Scale(float32(.74)), skin.Field, true)
			vector.FillCircle(dst, cx, cy, scale.Scale(float32(.62)), skin.Brass, true)
			vector.FillCircle(dst, cx-1, cy-1, scale.Scale(float32(.29)), skin.Gold, true)
			continue
		}
		alpha := float32(1)
		if level > selected {
			alpha = .6
		} else if level > count {
			alpha = .26
		}
		if hovered > 0 && level == count {
			alpha = min(1, alpha+.14)
		}
		skin.SpellbookSpine(dst, box, school, level-1, alpha)
	}
	if count != selected {
		ink = skin.Gold
	}
	skin.Center(dst, strconv.Itoa(count), image.Rect(276, y, 292, y+15), 8.5, ink, 1)
}

// The portrait shelf travels with the wizard through setup. Show the actual
// chosen volumes here even while previewing another arrangement on the right.
func drawCollection(dst *ebiten.Image, w *WizardCustom) {
	n := w.TotalBooks()
	x := 58 - n*4
	var counts []string
	for _, b := range w.Books {
		if b.Count <= 0 {
			continue
		}
		counts = append(counts, fmt.Sprintf("%s %d", b.Magic, b.Count))
		for i := range b.Count {
			skin.SpellbookSpine(dst, image.Rect(x, 122, x+8, 142), b.Magic, i, 1)
			x += 8
		}
	}
	skin.LibraryShelf(dst, image.Rect(9, 142, 107, 155), 20, 1)
	label := fmt.Sprintf("%d books", n)
	if n == 1 {
		label = "1 book"
	}
	skin.Center(dst, label, image.Rect(30, 145, 86, 155), 7.8, skin.Gold, 1)
	var lines []string
	if n > 0 {
		lines = append(lines, strings.Join(counts, "  ·  "))
	}
	if len(w.Retorts) > 0 {
		line := ""
		for _, ability := range w.Retorts {
			name := ability.String()
			if line != "" && skin.LabelWidth(line+"  ·  "+name, 6.8) > 96 {
				lines = append(lines, line)
				line = ""
			}
			if line != "" {
				line += "  ·  "
			}
			line += name
		}
		lines = append(lines, line)
	}
	if len(lines) == 0 {
		lines = append(lines, "Right-click a book for help")
	}
	h := min(10, 21/len(lines))
	for i, line := range lines {
		y := 155 + h*i
		skin.Center(dst, line, image.Rect(9, y, 107, y+h), min(7.5, float64(h)*.86), skin.Cream, 1)
	}
}
