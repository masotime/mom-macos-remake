package artifact

import (
	"fmt"
	"image"
	"slices"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/util"
)

// The creation spells and the preset editor have identical category tabs.
// Selection always follows the live item's type, including after paging.
func addCategories(ui *uilib.UI, cache *util.ImageCache, current func() ArtifactType, change func(ArtifactType)) {
	for item := ArtifactTypeSword; item <= ArtifactTypePlate; item++ {
		unselected := 14 + int(item-ArtifactTypeSword)
		box := tabFor(item)
		if !scale.HD {
			pic, _ := cache.GetImage("spellscr.lbx", unselected, 0)
			i := int(item - ArtifactTypeSword)
			box = util.ImageRect(156+i%5*(pic.Bounds().Dx()+2), 3+i/5*(pic.Bounds().Dy()+2), pic)
		}
		pressed := false
		ui.AddElement(&uilib.UIElement{
			Rect: box, PlaySoundLeftClick: true,
			LeftClick:        func(*uilib.UIElement) { pressed = true },
			LeftClickRelease: func(*uilib.UIElement) { pressed = false; change(item) },
			Draw: func(e *uilib.UIElement, dst *ebiten.Image) {
				if scale.HD {
					drawCategory(dst, e.Rect, item, pressed || current() == item)
					return
				}
				i, j := unselected, 0
				if current() == item {
					i += 11
				}
				if pressed {
					j = 1
				}
				img, _ := cache.GetImage("spellscr.lbx", i, j)
				var op ebiten.DrawImageOptions
				op.GeoM.Translate(float64(box.Min.X), float64(box.Min.Y))
				scale.DrawScaled(dst, img, &op)
			},
		})
	}
}

func itemNameInput(value string) string {
	if utf8.RuneCountInString(value) > 25 {
		return string([]rune(value)[:25])
	}
	return value
}

// Changing the name or illustration alone must not change an existing
// item's price, book requirements or source ordering of its powers.
func sameDesign(item, loaded *Artifact) bool {
	return item.Type == loaded.Type && slices.Equal(item.Powers, loaded.Powers)
}

func prepareCatalogEdit(item, loaded, source *Artifact, name string, costs map[Power]int) bool {
	if sameDesign(item, loaded) {
		if item.Name == loaded.Name && item.Image == loaded.Image {
			return false
		}
		item.Cost = loaded.Cost
		if source != nil {
			item.Powers = slices.Clone(source.Powers)
		}
	} else {
		item.Cost = calculateCost(item, costs)
		item.Requirements = RequirementsFromPowers(item.Powers)
	}
	item.Name = getName(item, name)
	return true
}

// Keep illustration controls next to the illustration and catalog
// navigation together in the footer. Both counters stay visible.
func addCatalogBar(ui *uilib.UI, count int, current func() (*Artifact, int, int), move func(int)) {
	ui.AddElement(&uilib.UIElement{
		Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
			item, index, cost := current()
			skin.Icon(dst, skin.Emblem(8), 11, 178, 11, 1)
			skin.Text(dst, fmt.Sprintf("%d MP", cost), image.Rect(25, 175, 63, 193), 8.4, skin.Cream, 1)
			n := len(item.Powers)
			spell, charges := item.GetSpellCharge()
			if charges > 0 {
				n--
			}
			body := image.Rect(67, 175, 147, 193)
			if charges > 0 {
				body.Max.Y = 184
				skin.Center(dst, fmt.Sprintf("%s × %d", spell.DisplayName(), charges), image.Rect(67, 184, 147, 193), 6.7, skin.Cream, 1)
			}
			skin.Center(dst, fmt.Sprintf("Powers  %d of 4", n), body, 7.4, skin.Gold, 1)
			skin.Center(dst, fmt.Sprintf("Item %d / %d", index+1, count), image.Rect(172, 175, 242, 193), 7.4, skin.Cream, 1)
		},
	})
	ui.AddElement(workshopButton(image.Rect(151, 175, 171, 193), "<", 0, func() { move(-1) }))
	ui.AddElement(workshopButton(image.Rect(243, 175, 263, 193), ">", 0, func() { move(1) }))
	ui.AddElement(workshopButton(image.Rect(269, 175, 310, 193), "OK", 0, func() { move(0) }))
}
