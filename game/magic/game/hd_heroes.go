package game

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/artifact"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	herolib "github.com/kazzmir/master-of-magic/game/magic/hero"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

type hirePreview struct {
	location            string
	present, gold, cost int
	displaced           []string
}

func previewHire(p *playerlib.Player, at data.PlanePoint, recruit units.StackUnit, count, cost int) hirePreview {
	guards := p.GetUnits(at.X, at.Y, at.Plane)
	h := hirePreview{location: "Army", present: len(guards), gold: p.Gold, cost: cost}
	if town := p.FindCity(at.X, at.Y, at.Plane); town != nil {
		h.location = town.Name
	}
	// A mercenary offer contains identical units. Each arrives after all
	// existing guards and loses a tie. Earlier recruits can therefore
	// never be displaced by a later one in this offer.
	for range h.present + count - data.MaxUnitsInStack {
		weak := weakestGuard(p, guards)
		if garrisonValue(p, recruit) <= garrisonValue(p, weak) {
			h.displaced = append(h.displaced, units.DisplayName(recruit))
		} else {
			h.displaced = append(h.displaced, units.DisplayName(weak))
			i := slices.Index(guards, weak)
			guards = slices.Delete(guards, i, i+1)
		}
	}
	return h
}

func (h hirePreview) draw(dst *ebiten.Image, a float32) {
	if h.cost == 0 && len(h.displaced) == 0 {
		return
	}
	y := 143
	if h.cost > 0 {
		y -= 27
	}
	if len(h.displaced) > 0 {
		y -= 39 + 10*len(h.displaced)
	}
	y -= 27
	uilib.DrawHDPanel(dst, image.Rect(248, y, 315, 147), a)
	y += 5
	row := func(label string, heading bool) {
		tint := skin.Cream
		if heading {
			tint = skin.Gold
		}
		skin.Center(dst, label, image.Rect(252, y, 311, y+10), 7, tint, a)
		y += 10
	}
	line := func() {
		skin.Line(dst, 254, y+3, 55, a)
		y += 7
	}
	row(h.location, true)
	row(fmt.Sprintf("%d / %d units", h.present, data.MaxUnitsInStack), false)
	if len(h.displaced) > 0 {
		line()
		row("Must move", true)
		for _, name := range h.displaced {
			row(name, false)
		}
		y += 2
		row("Dismissed if", true)
		row("no tile is free", true)
	}
	if h.cost > 0 {
		line()
		row("Gold after hire", true)
		row(fmt.Sprint(h.gold-h.cost), false)
	}
}

func drawHireTitle(dst *ebiten.Image, title string, arrival recruitSource, a float32) {
	box := image.Rect(44, 1, 227, 19)
	skin.Inset(dst, box, true, a)
	icon := skin.Emblem(7)
	switch arrival {
	case summonOffer:
		icon = skin.Badge(skin.Ward)
	case rescueOffer:
		icon = skin.Badge(skin.Alliance)
	}
	skin.Icon(dst, icon, 49, 4, 12, a)
	skin.Center(dst, strings.ReplaceAll(title, ": ", "  ·  "), image.Rect(63, 1, 222, 19), 8, skin.Gold, a)
}

func dropLastLetter(s string) string {
	_, size := utf8.DecodeLastRuneInString(s)
	return s[:len(s)-size]
}

func nameInputRect(x, y int) image.Rectangle {
	return image.Rect(x+7, y+14, x+151, y+32)
}

func drawNamePanel(dst *ebiten.Image, title, name string, x, y int, tick uint64, selected bool) {
	box := image.Rect(x-3, y-5, x+161, y+51)
	uilib.DrawHDPanel(dst, box, 1)
	skin.Text(dst, title, image.Rect(x+7, y, x+155, y+13), 9, skin.Gold, 1)
	skin.Inset(dst, nameInputRect(x, y), false, 1)
	skin.NameEntry(dst, name, image.Rect(x+12, y+14, x+147, y+32), 9, tick/28%2 == 0, selected)
	skin.Text(dst, "Return or click outside to accept", image.Rect(x+8, y+34, x+152, y+45), 6, skin.Quiet, 1)
}

func drawHeroLevel(dst *ebiten.Image, h *herolib.Hero, abilities []data.Ability, a float32) {
	stats := h.GetBaseProgression()
	rows := (len(stats) + 1) / 2
	hgt := 34 + max(2, rows)*11 + (len(abilities)+1)/2*18
	y := 99 - hgt/2
	box := image.Rect(38, y, 282, y+hgt)
	uilib.DrawHDPanel(dst, box, a)
	r := image.Rect(48, y+9, 84, y+45)
	skin.Image(dst, skin.UnitPortrait(h), r, a)
	skin.Outline(dst, r, skin.Brass, a)
	rank := h.GetHeroExperienceLevel()
	band := scale.ScaleRect(r)
	skin.DrawRank(dst, band.Min.X+8, band.Max.Y-38, 31, int(rank), a)
	skin.Text(dst, fmt.Sprintf("%s  ·  %s  ·  Rank %d", h.GetName(), rank.Name(), rank), image.Rect(92, y+6, 256, y+21), 11, skin.Gold, a)
	skin.Icon(dst, skin.Heirloom(11), 257, y+7, 13, a)
	for i, s := range stats {
		px, py := 92+i%2*90, y+23+i/2*11
		skin.Text(dst, s, image.Rect(px, py, px+87, py+10), 7.8, skin.Cream, a)
	}
	y += 25 + 11*max(2, rows)
	if len(abilities) > 0 {
		skin.Line(dst, 48, y, 224, a)
	}
	for i, ability := range abilities {
		x, y := 48+114*(i%2), y+4+(i/2)*18
		name := ability.Name()
		skin.Icon(dst, skin.Symbol(strings.Split(name, " +")[0]), x, y, 14, a)
		skin.Text(dst, name, image.Rect(x+17, y, x+111, y+14), 7.5, skin.Cream, a)
	}
}

func drawCarriedItem(dst *ebiten.Image, item *artifact.Artifact) {
	skin.Pointer(dst, artifact.Artwork(*item), image.Pt(inputmanager.MousePosition()), image.Rect(0, 0, 320, 200), 13, skin.Gold)
}

func drawVault(dst *ebiten.Image, p *playerlib.Player, held *artifact.Artifact, waiting int) {
	skin.Fill(dst, image.Rect(0, 0, 320, 200), skin.Ink, .67)
	uilib.DrawHDPanel(dst, image.Rect(18, 1, 303, 199), 1)
	title := "Hero equipment"
	if held != nil {
		skin.Icon(dst, artifact.Artwork(*held), 29, 3, 11, 1)
		title = "Holding " + held.Name + "  ·  Click here for details"
	}
	skin.Center(dst, title, image.Rect(43, 3, 289, 15), 8.4, skin.Gold, 1)
	for i := range 6 {
		x, y := 34+135*(i%2), 16+46*(i/2)
		skin.Inset(dst, image.Rect(x-4, y-1, x+124, y+39), false, 1)
		if h := p.Heroes[i]; h == nil || h.Status != herolib.StatusEmployed {
			skin.Icon(dst, skin.Emblem(0), x+50, y+8, 21, .16)
		}
	}
	skin.Line(dst, 26, 155, 266, 1)
	skin.Inset(dst, image.Rect(26, 158, 65, 190), held != nil, 1)
	skin.Icon(dst, skin.Heirloom(10), 34, 159, 22, 1)
	skin.Center(dst, "Dissolve", image.Rect(27, 180, 64, 189), 6, skin.Cream, 1)
	vault := "Vault"
	if waiting > 0 {
		vault += fmt.Sprintf("  ·  %d waiting", waiting)
	}
	skin.Text(dst, vault, image.Rect(72, 158, 151, 172), 8, skin.Gold, 1)
	skin.Icon(dst, skin.Emblem(7), 161, 161, 12, 1)
	skin.Text(dst, fmt.Sprint(p.Gold), image.Rect(177, 161, 233, 173), 7.5, skin.Cream, 1)
	skin.Icon(dst, skin.Emblem(8), 161, 177, 12, 1)
	skin.Text(dst, fmt.Sprint(p.Mana), image.Rect(177, 177, 233, 189), 7.5, skin.Cream, 1)
}

func drawVaultHero(dst *ebiten.Image, r image.Rectangle, h *herolib.Hero, held *artifact.Artifact, local bool) {
	skin.Image(dst, skin.UnitPortrait(h), r, 1)
	skin.Outline(dst, r, skin.Brass, 1)
	x, y := r.Max.X+6, r.Min.Y
	skin.Text(dst, h.GetName(), image.Rect(x, y, x+84, y+12), 7.7, skin.Gold, 1)
	if held != nil {
		label := fmt.Sprintf("Teleport · %d mana", itemTransferCost)
		tint := skin.Negative
		if local {
			label = "Same location"
			tint = skin.Positive
		}
		skin.Text(dst, label, image.Rect(x, y+30, x+84, y+38), 5.6, tint, 1)
	}
}

func drawVaultSlot(dst *ebiten.Image, r image.Rectangle, item *artifact.Artifact, slot *artifact.ArtifactSlot, held *artifact.Artifact) {
	allowed := held != nil && (slot == nil || slot.CompatibleWith(held.Type))
	skin.Inset(dst, r.Inset(-1), allowed, 1)
	if item != nil {
		skin.Image(dst, artifact.Artwork(*item), r, 1)
	} else if slot != nil {
		_, pic := artifact.SlotArt(*slot)
		skin.Image(dst, pic, r.Inset(1), .46)
	}
}
