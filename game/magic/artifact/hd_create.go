package artifact

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
)

func drawWorkshop(dst *ebiten.Image) {
	uilib.DrawHDPanel(dst, image.Rect(0, 0, 320, 200), 1)
	skin.Line(dst, 9, 40, 302, 1)
	skin.Center(dst, "Attributes", image.Rect(10, 41, 177, 54), 9, skin.Gold, 1)
	skin.Center(dst, "Abilities", image.Rect(181, 41, 311, 54), 9, skin.Gold, 1)
	skin.Inset(dst, image.Rect(9, 54, 177, 171), false, 1)
	skin.Inset(dst, image.Rect(181, 54, 311, 171), false, 1)
}

func drawDesign(dst *ebiten.Image, item *Artifact, low, high int) {
	skin.Image(dst, Artwork(*item), image.Rect(20, 5, 51, 37), 1)
	skin.Text(dst, fmt.Sprintf("Design %d of %d", item.Image-low+1, high-low+1), image.Rect(68, 5, 155, 17), 7, skin.Gold, 1)
}
func drawItemName(dst *ebiten.Image, r image.Rectangle, name string, editing bool, tick uint64) {
	skin.Inset(dst, r, editing, 1)
	skin.Entry(dst, name, r.Inset(3), 8.5, editing && (tick/28)%2 == 0)
}
func drawCreationCost(dst *ebiten.Image, item *Artifact, cost int) {
	count := len(item.Powers)
	if item.HasSpellCharges() {
		count--
	}
	skin.Icon(dst, skin.Emblem(8), 12, 177, 12, 1)
	skin.Text(dst, fmt.Sprintf("Cost  %d MP", cost), image.Rect(28, 175, 100, 193), 8.3, skin.Cream, 1)
	summary := fmt.Sprintf("Powers  %d of 4", count)
	if spell, n := item.GetSpellCharge(); n > 0 {
		summary += fmt.Sprintf("   ·   %s × %d", spell.DisplayName(), n)
	}
	skin.Center(dst, summary, image.Rect(101, 175, 216, 193), 7, skin.Gold, 1)
}
func tabFor(t ArtifactType) image.Rectangle {
	i := int(t) - 1
	x, y := 160+i%5*30, 6+i/5*16
	return image.Rect(x, y, x+29, y+14)
}
func drawCategory(dst *ebiten.Image, r image.Rectangle, t ArtifactType, selected bool) {
	skin.Inset(dst, r, selected, 1)
	ink := skin.Cream
	if selected {
		ink = skin.Gold
	}
	name := t.Name()
	if t == ArtifactTypeMisc {
		name = "Misc."
	}
	skin.Icon(dst, ItemArt(t), r.Min.X+1, r.Min.Y+2, 10, 1)
	skin.Center(dst, name, image.Rect(r.Min.X+11, r.Min.Y, r.Max.X-1, r.Max.Y), 6.9, ink, 1)
}

// Split between entire mutually exclusive groups, never within a group.
// The available groups differ by item, spells and arcane knowledge.
func attributeLayout(groups [][]Power) [][]image.Rectangle {
	total := 0
	for _, g := range groups {
		total += len(g)
	}
	cut, maxRows := len(groups), total
	if total > 9 {
		prefix := 0
		for i, g := range groups {
			prefix += len(g)
			if n := max(prefix, total-prefix); n < maxRows {
				cut, maxRows = i+1, n
			}
		}
	}
	result := make([][]image.Rectangle, len(groups))
	step := min(12, (114-max(cut, len(groups)-cut)*2)/max(1, maxRows))
	width := 79
	if cut == len(groups) {
		width = 162
	}
	x, y := 12, 56
	for i, g := range groups {
		if i == cut {
			x, y = 95, 56
		}
		for range g {
			result[i] = append(result[i], image.Rect(x, y, x+width, y+step))
			y += step
		}
		y += 2
	}
	return result
}

func drawPowerChoice(dst *ebiten.Image, box image.Rectangle, power Power, selected bool) {
	if box.Empty() {
		return
	}
	y := (box.Min.Y + box.Max.Y) / 2
	ink := skin.Cream
	if selected {
		skin.Fill(dst, box, skin.Selected, 1)
		ink = skin.Gold
	}
	if image.Pt(inputmanager.MousePosition()).In(scale.ScaleRect(box)) {
		skin.Outline(dst, box, skin.Gold, .9)
	}
	check := image.Rect(box.Min.X+2, y-2, box.Min.X+6, y+2)
	skin.Outline(dst, check, skin.Brass, 1)
	if selected {
		skin.Fill(dst, check.Inset(1), skin.Gold, 1)
	}
	size := min(10, box.Dy()-1)
	skin.Icon(dst, powerImage(power), box.Min.X+8, y-size/2, size, 1)
	skin.Text(dst, powerLabel(power), image.Rect(box.Min.X+10+size, box.Min.Y, box.Max.X-2, box.Max.Y), min(7.8, float64(box.Dy())*.86), ink, 1)
}

// Offscreen choices have empty hit boxes. This also prevents a scrolled
// list from intercepting clicks on a tab or the final confirmation.
func scrollAbilities(elements []*uilib.UIElement) []*uilib.UIElement {
	const visible = 10
	offset := 0
	rows := elements
	move := func(d int) {
		offset = max(0, min(len(rows)-visible, offset+d))
		for i, e := range rows {
			j := i - offset
			e.Rect = image.Rectangle{}
			if j >= 0 && j < visible {
				y := 57 + j*11
				e.Rect = image.Rect(184, y, 308, y+11)
			}
			e.PlaySoundLeftClick = true
		}
	}
	move(0)
	if len(rows) == 0 {
		return []*uilib.UIElement{{Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
			skin.Center(dst, "No abilities available", image.Rect(185, 98, 307, 121), 8, skin.Quiet, 1)
		}}}
	}
	if len(rows) > visible {
		for i, d := range []int{-1, 1} {
			x := 182 + i*98
			elements = append(elements, &uilib.UIElement{
				Rect:      image.Rect(x, 42, x+30, 53),
				LeftClick: func(*uilib.UIElement) { move(d * visible) },
				Draw: func(e *uilib.UIElement, dst *ebiten.Image) {
					a := float32(1)
					if d < 0 && offset == 0 || d > 0 && offset+visible == len(rows) {
						a = .44
					}
					uilib.DrawHDButton(dst, e.Rect, []string{"Prev", "Next"}[i], false, a)
				},
			})
		}
		elements = append(elements, &uilib.UIElement{
			Rect: image.Rect(181, 54, 311, 171),
			Scroll: func(_ *uilib.UIElement, _, y float64) {
				if y < 0 {
					move(1)
				} else if y > 0 {
					move(-1)
				}
			},
		})
	}
	return elements
}

func workshopButton(box image.Rectangle, label string, layer uilib.UILayer, click func()) *uilib.UIElement {
	down := false
	return &uilib.UIElement{
		Rect: box, Layer: layer, PlaySoundLeftClick: true,
		LeftClick:        func(*uilib.UIElement) { down = true },
		LeftClickRelease: func(*uilib.UIElement) { down = false; click() },
		Draw:             func(e *uilib.UIElement, dst *ebiten.Image) { uilib.DrawHDButton(dst, e.Rect, label, down, 1) },
	}
}

func workshopBack(box image.Rectangle, label string, layer uilib.UILayer, back func()) *uilib.UIElement {
	button := workshopButton(box, label, layer, back)
	button.Escape = button.LeftClickRelease
	return button
}

// Keep both popup levels on their own UI layers. Backing out of the
// quantity prompt leaves the same list page open.
func spellInlay(ui *uilib.UI, available spellbook.Spells, selected *bool, chosen func(spellbook.Spell, int)) []*uilib.UIElement {
	const perPage = 20
	page, pages := 0, (len(available.Spells)+perPage-1)/perPage
	var rows []*uilib.UIElement
	closePage := func() { ui.RemoveElements(rows) }
	rows = append(rows, &uilib.UIElement{
		Layer: 1, Order: -2,
		Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
			skin.Fill(dst, image.Rect(0, 0, 320, 200), skin.Field, .6)
			uilib.DrawHDPanel(dst, image.Rect(20, 9, 300, 191), 1)
			skin.Center(dst, "Choose a spell to embed", image.Rect(48, 14, 272, 34), 12, skin.Gold, 1)
			skin.Line(dst, 32, 36, 256, 1)
			if pages > 1 {
				skin.Center(dst, fmt.Sprintf("%d / %d", page+1, pages), image.Rect(251, 14, 289, 34), 7, skin.Cream, 1)
			}
		},
	})
	quantity := func(spell spellbook.Spell) {
		var modal []*uilib.UIElement
		back := func() { ui.RemoveElements(modal) }
		modal = append(modal, &uilib.UIElement{
			Layer: 2, Order: -2,
			Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
				skin.Fill(dst, image.Rect(0, 0, 320, 200), skin.Field, .65)
				uilib.DrawHDPanel(dst, image.Rect(68, 52, 252, 147), 1)
				skin.Center(dst, spell.DisplayName(), image.Rect(80, 59, 240, 77), 12, skin.Gold, 1)
				skin.Center(dst, "Choose the number of charges", image.Rect(76, 79, 244, 93), 8, skin.Cream, 1)
			},
		})
		for i := range 4 {
			x := 82 + 40*i
			modal = append(modal, workshopButton(image.Rect(x, 97, x+36, 114), fmt.Sprintf("× %d", i+1), 2, func() {
				back()
				closePage()
				chosen(spell, i+1)
			}))
		}
		modal = append(modal, workshopBack(image.Rect(134, 121, 186, 137), "Back", 2, back))
		ui.AddElements(modal)
	}
	for i := range min(perPage, len(available.Spells)) {
		x, y := 32+i/10*131, 41+i%10*12
		rows = append(rows, &uilib.UIElement{
			Layer: 1, Rect: image.Rect(x, y, x+125, y+12),
			LeftClick: func(*uilib.UIElement) {
				j := page*perPage + i
				if j < len(available.Spells) {
					quantity(available.Spells[j])
				}
			},
			Draw: func(e *uilib.UIElement, dst *ebiten.Image) {
				j := page*perPage + i
				if j >= len(available.Spells) {
					return
				}
				sp := available.Spells[j]
				if image.Pt(inputmanager.MousePosition()).In(scale.ScaleRect(e.Rect)) {
					skin.Fill(dst, e.Rect, skin.Selected, 1)
				}
				skin.Icon(dst, skin.Symbol(sp.Name), x+1, y+1, 10, 1)
				skin.Text(dst, sp.DisplayName(), image.Rect(x+14, y, x+123, y+12), 8.3, skin.Cream, 1)
			},
		})
	}
	if pages > 1 {
		rows = append(rows, workshopButton(image.Rect(31, 166, 92, 182), "Previous", 1, func() { page = max(0, page-1) }),
			workshopButton(image.Rect(226, 166, 287, 182), "Next", 1, func() { page = min(pages-1, page+1) }))
	}
	rows = append(rows, workshopBack(image.Rect(130, 166, 190, 182), "Cancel", 1, func() { closePage(); *selected = false }))
	return rows
}
