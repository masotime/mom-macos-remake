package setup

import (
	"fmt"
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/help"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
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
	skin.WizardShelf(dst, image.Rect(9, 122, 107, 155), w.Books, 1)
	label := fmt.Sprintf("%d books", n)
	if n == 1 {
		label = "1 book"
	}
	skin.Center(dst, label, image.Rect(30, 145, 86, 155), 7.8, skin.Gold, 1)
	if n > 0 {
		end := 175
		if len(w.Retorts) > 0 {
			end = 164
		}
		skin.Center(dst, skin.BookCounts(w.Books), image.Rect(9, 155, 107, end), 7.5, skin.Cream, 1)
	} else if len(w.Retorts) == 0 {
		skin.Center(dst, "Right-click a book for help", image.Rect(9, 155, 107, 165), 7.5, skin.Cream, 1)
	}
}

// Keep the preview's hover targets in sync with the currently displayed
// wizard, including selection changes and scrolling through saved presets.
func portraitRetorts(u *uilib.UI, current func() *WizardCustom) {
	field := &uilib.UIElement{Rect: image.Rect(9, 155, 107, 177)}
	labels := u.BindRetorts(field)
	field.Draw = func(e *uilib.UIElement, dst *ebiten.Image) {
		w := current()
		if w == nil || len(w.Retorts) == 0 {
			labels.Clear()
			return
		}
		r := e.Rect
		if w.TotalBooks() > 0 {
			r.Min.Y = 164
		}
		labels.Draw(dst, w.Retorts, r, true, 1)
	}
	u.AddElement(field)
}

// Report the committed count. A hover preview must not change the library,
// reroll a spell, or select an extra book when a player opens help.
func (s *NewWizardScreen) shelfHelp(school data.MagicType) help.HelpEntry {
	w := &s.CustomWizard
	n := w.MagicLevel(school)
	if n == 0 {
		return help.HelpEntry{Headline: "No " + school.String() + " books selected", Text: "One book opens research. With two, choose a starting spell. Each book above seven adds 10% to research and cuts casting costs by 10% in this realm. Ten books unlock all 40 spells."}
	}
	title := fmt.Sprintf("%d %s book", n, school)
	if n > 1 {
		title += "s"
	}
	choice := MakeChooseSpellInfo(s.Spells, school, n)
	var body string
	switch {
	case choice.UncommonMax > 0:
		body = fmt.Sprintf("Start with all common spells. Choose %d uncommon spells and %d rare spell.", choice.UncommonMax, choice.RareMax)
	case choice.CommonMax == 0:
		body = "No starting spells in this realm."
	case choice.CommonMax == 1:
		body = "Choose 1 common starting spell."
	default:
		body = fmt.Sprintf("Choose %d common starting spells.", choice.CommonMax)
	}
	limits := spellbook.ResearchLimits(n)
	total := limits[0] + limits[1] + limits[2] + limits[3]
	if total == 40 {
		body += "\x14All 40 spells are available through starting choices and research."
	} else {
		body += fmt.Sprintf("\x14Library of %d spells including starting picks · %d common, %d uncommon, %d rare, %d very rare.", total, limits[0], limits[1], limits[2], limits[3])
	}
	ordinary := spellbook.Spell{Magic: school, Section: spellbook.SectionUnitSpell}
	cast := spellbook.SpellBonus(w, ordinary)
	research := spellbook.ResearchIncome(w, ordinary, 100) - 100
	if cast > 0 || research > 0 {
		body += fmt.Sprintf("\x14Casting discount %d%%  ·  Research bonus %d%%", cast, research)
	}
	if w.RetortEnabled(data.RetortConjurer) {
		summon := spellbook.Spell{Magic: school, Section: spellbook.SectionSummoning}
		body += fmt.Sprintf("\x14With Conjurer, creature summons cost %d%% less and gain %d%% more research.", spellbook.SpellBonus(w, summon), spellbook.ResearchIncome(w, summon, 100)-100)
	}
	return help.HelpEntry{Headline: title, Text: body}
}
