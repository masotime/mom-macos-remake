package cityview

import (
	"cmp"
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	helplib "github.com/kazzmir/master-of-magic/game/magic/help"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/font"
)

func recruitArt(u units.Unit) *ebiten.Image {
	if pic := skin.PortraitFor(u.LbxFile, u.Index); pic != nil {
		return pic
	}
	// The recruitment emblem covers races without a dedicated portrait.
	return skin.Emblem(2)
}

// The lists and the review panel share a single staged choice. Only the
// calling city or city list can apply it, after BuildScreenOk.
type productionOption struct {
	name     string
	building building.Building
	unit     units.Unit
	art      *ebiten.Image
}

func (b *BuildScreen) options() ([]productionOption, []productionOption) {
	c := b.City
	var buildings, recruits []productionOption
	list := c.ComputePossibleBuildings(false).Values()
	slices.SortFunc(list, func(a, d building.Building) int {
		return cmp.Compare(c.BuildingInfo.GetBuildingIndex(a), c.BuildingInfo.GetBuildingIndex(d))
	})
	for _, v := range list {
		pic := skin.Emblem(3)
		if sprite := replacement(productionIndex(v, c.Race)); sprite != nil {
			pic = sprite.Art
		}
		buildings = append(buildings, productionOption{c.BuildingInfo.Name(v), v, units.UnitNone, pic})
	}
	choices := c.ComputePossibleUnits()
	slices.SortFunc(choices, func(a, d units.Unit) int { return cmp.Compare(a.Name, d.Name) })
	for _, u := range choices {
		recruits = append(recruits, productionOption{u.DisplayName(), building.BuildingNone, u, recruitArt(u)})
	}
	return buildings, recruits
}

func (b *BuildScreen) projectHelp(option productionOption, descriptions *building.BuildingDescriptions) helplib.HelpEntry {
	entry := helplib.HelpEntry{Headline: option.name}
	c := b.City
	if v := option.building; v != building.BuildingNone {
		entry.Text = descriptions.Get(v)
		if cost := c.BuildingInfo.ProductionCost(v); cost > 0 {
			entry.Text += fmt.Sprintf(" Costs %d production.", cost)
		}
		if upkeep := c.BuildingInfo.UpkeepCost(v); upkeep > 0 {
			entry.Text += fmt.Sprintf(" Upkeep is %d gold each turn.", upkeep)
		}
		return entry
	}
	u := option.unit
	entry.Text = fmt.Sprintf("Costs %d production in %s.", c.UnitProductionCost(&u), c.Name)
	if len(u.RequiredBuildings) > 0 {
		var buildings []string
		for _, v := range u.RequiredBuildings {
			buildings = append(buildings, c.BuildingInfo.Name(v))
		}
		entry.Text += " Requires " + combineStrings(buildings) + "."
	}
	var abilities []string
	for _, a := range u.GetAbilities() {
		if a.Ability == data.AbilityTransport {
			entry.Text += fmt.Sprintf(" Carries %d land units. Heroes use no berths. Sail first, then board from shore. Select passengers to go ashore.", int(a.Value))
		} else {
			abilities = append(abilities, a.Name())
		}
	}
	if len(abilities) > 0 {
		entry.Text += " Abilities include " + combineStrings(abilities) + "."
	}
	return entry
}

func (b *BuildScreen) makeProductionUI(descriptions *building.BuildingDescriptions) *uilib.UI {
	ui := &uilib.UI{Cache: b.LbxCache}
	ui.SetElementsFromArray(nil)
	controls := uilib.MakeGroup()
	ui.AddGroup(controls)
	var detail *uilib.UIElementGroup
	var selected *uilib.UIElement
	var interactive bool
	var duration string
	buildings, recruits := b.options()
	choose := func(row *uilib.UIElement, option productionOption) {
		if detail != nil {
			ui.RemoveGroup(detail)
		}
		detail = uilib.MakeGroup()
		ui.AddGroup(detail)
		selected = row
		b.ProducingBuilding, b.ProducingUnit = option.building, option.unit
		if option.building != building.BuildingNone {
			b.addBuildProjectHD(detail, option, descriptions.Get(option.building))
		} else {
			addBuildUnitHD(detail, b, option.unit)
		}
		// Use the real city's work rate and accumulated production without
		// changing its current project when the player browses the list.
		preview := *b.City
		preview.ProducingBuilding, preview.ProducingUnit = option.building, option.unit
		switch option.building {
		case building.BuildingHousing, building.BuildingTradeGoods:
			duration = "Continuous"
		default:
			if preview.ProjectCost() > 0 {
				box := buildingCostBox
				if option.building == building.BuildingNone {
					box = recruitCostBox
				}
				detail.AddElement(projectButton(ui, &preview, box))
				detail.AddElement(projectButton(ui, &preview, durationBox(len(recruits))))
			}
			duration = "No production"
			if preview.WorkRemaining() == 0 || preview.WorkProductionRate() > 0 {
				n := max(1, preview.ProducingTurnsLeft())
				duration = fmt.Sprintf("%d turns", n)
				if n == 1 {
					duration = "1 turn"
				}
			}
		}
	}
	showHelp := func(entries []helplib.HelpEntry) {
		if len(entries) > 0 {
			controls.AddElement(uilib.MakeHelpElement(controls, b.LbxCache, b.ImageCache, entries[0]))
		}
	}
	for i, list := range [][]productionOption{buildings, recruits} {
		left := []int{7, 240}[i]
		topic := []string{"Building Options", "Unit Options"}[i]
		// Keep the general instructions on the headings. The row itself
		// previews that particular option without committing a selection.
		controls.AddElement(&uilib.UIElement{
			Rect:       image.Rect(left, 4, left+73, 24),
			RightClick: func(*uilib.UIElement) { showHelp(b.help.GetEntriesByName(topic)) },
		})
		for j, option := range list {
			row := &uilib.UIElement{
				PlaySoundLeftClick: true,
				Rect:               productionRow(left, j, len(list)),
				LeftClick:          func(row *uilib.UIElement) { choose(row, option) },
				DoubleLeftClick:    func(*uilib.UIElement) { b.Ok() },
				RightClick: func(*uilib.UIElement) {
					entry := b.projectHelp(option, descriptions)
					if popup := uilib.MakeHelpWithArt(controls, b.LbxCache, b.ImageCache, 1, option.art, entry); popup != nil {
						controls.AddElement(popup)
					}
				},
				Draw: func(row *uilib.UIElement, dst *ebiten.Image) {
					drawProductionRow(dst, row.Rect, option, row == selected, interactive)
				},
			}
			controls.AddElement(row)
			if option.building == b.ProducingBuilding && option.unit.Equals(b.ProducingUnit) {
				choose(row, option)
			}
		}
	}
	if selected == nil && len(buildings) > 0 {
		// A save may have an unavailable project. Avoid silently selecting a
		// different project as a side effect of opening the chooser.
		duration = "Choose a project"
	}
	for i, label := range []string{"Cancel", "OK"} {
		x := []int{95, 165}[i]
		controls.AddElement(&uilib.UIElement{
			Rect: image.Rect(x, 173, x+60, 189),
			LeftClick: func(*uilib.UIElement) {
				if i == 0 {
					b.Cancel()
				} else if selected != nil {
					b.Ok()
				}
			},
			RightClick: func(*uilib.UIElement) { showHelp(b.help.GetEntries(376 + i)) },
			Draw: func(e *uilib.UIElement, dst *ebiten.Image) {
				drawCityButton(dst, e.Rect, label, i == 0 || selected != nil, false)
			},
		})
	}
	ui.HandleKeys = func(keys []ebiten.Key) {
		if ui.GetHighestLayerValue() != 0 {
			return
		}
		if slices.Contains(keys, ebiten.KeyEscape) {
			b.Cancel()
		} else if selected != nil && (slices.Contains(keys, ebiten.KeyEnter) || slices.Contains(keys, ebiten.KeyNumpadEnter)) {
			b.Ok()
		}
	}
	ui.Draw = func(ui *uilib.UI, dst *ebiten.Image) {
		interactive = ui.GetHighestLayerValue() == 0
		b.drawProductionPanel(dst, duration, len(recruits))
		ui.StandardDraw(dst)
	}
	return ui
}

// Use the same rectangles for painting and input, including unusually long
// lists from later cities. Distribute any fractional line height over the list.
func productionRow(x, index, count int) image.Rectangle {
	height, n := 162, max(10, count)
	// Reserve the space under the recruits for the completion estimate.
	if x == 240 && count > 7 {
		height, n = 132, count
	}
	return image.Rect(x, 27+index*height/n, x+73, 27+(index+1)*height/n)
}
func buildFill(dst *ebiten.Image, r image.Rectangle, c color.Color) {
	dst.SubImage(scale.ScaleRect(r)).(*ebiten.Image).Fill(c)
}
func buildRule(dst *ebiten.Image, x1, x2, y int) {
	vector.FillRect(dst, scale.Scale(float32(x1)), scale.Scale(float32(y)), scale.Scale(float32(x2-x1)), 2, brass, false)
}
func drawProductionRow(dst *ebiten.Image, r image.Rectangle, opt productionOption, selected, active bool) {
	area := scale.ScaleRect(r)
	area.Min.Y += 3
	area.Max.Y -= 3
	fg := cream
	bg := color.RGBA{12, 36, 39, 255}
	if active && image.Pt(inputmanager.MousePosition()).In(area) {
		bg = color.RGBA{28, 67, 67, 255}
	}
	if selected {
		bg = color.RGBA{34, 83, 78, 255}
		fg = gold
	}
	dst.SubImage(area).(*ebiten.Image).Fill(bg)
	if selected {
		border(dst, area, gold, 3)
	}
	size := min(13, r.Dy()-2)
	x, y := float64(r.Min.X+9), float64(r.Min.Y+r.Max.Y)/2
	drawProductionIcon(dst, opt.art, x, y, float64(size), float64(size))
	if opt.building == building.BuildingNone {
		side := scale.Scale(size)
		origin := image.Pt(int(scale.Scale(x))-side/2, int(scale.Scale(y))-side/2)
		border(dst, image.Rectangle{Min: origin, Max: origin.Add(image.Pt(side, side))}, brass, 2)
	}
	// Align names inside both columns independently of the artwork's width.
	face := &text.GoTextFace{Source: font.Alegreya(), Size: scale.Scale(min(6.9, float64(r.Dy())*.78))}
	face.SetVariation(text.MustParseTag("wght"), 600)
	w, h := text.Measure(opt.name, face, 0)
	var op text.DrawOptions
	op.GeoM.Scale(min(1, scale.Scale(52.)/w), 1)
	op.GeoM.Translate(scale.Scale(float64(r.Min.X+18)), math.Round(scale.Scale(y)-h/2))
	op.ColorScale.ScaleWithColor(fg)
	text.Draw(dst, opt.name, face, &op)
}
func drawProductionIcon(dst, pic *ebiten.Image, x, y, w, h float64) {
	size := pic.Bounds().Size()
	k := min(w/float64(size.X), h/float64(size.Y))
	width, height := k*float64(size.X), k*float64(size.Y)
	drawArt(dst, pic, ebiten.DrawImageOptions{}, x-width/2, y-height/2, width, height)
}
func (b *BuildScreen) drawProductionPanel(dst *ebiten.Image, duration string, recruitCount int) {
	drawArt(dst, skin.Leather(), ebiten.DrawImageOptions{}, -18, -12, 356, 224)
	for _, r := range []image.Rectangle{image.Rect(6, 26, 81, 190), image.Rect(86, 26, 234, 166), image.Rect(239, 26, 314, 190)} {
		buildFill(dst, r, color.RGBA{6, 23, 26, 255})
		border(dst, scale.ScaleRect(r).Inset(-4), brass, 3)
	}
	cityHeading(dst, "Buildings", image.Rect(7, 4, 80, 24), gold, 9)
	cityHeading(dst, b.City.Name+"  ·  Production", image.Rect(86, 4, 234, 24), gold, 10.5)
	cityHeading(dst, "Units", image.Rect(240, 4, 313, 24), gold, 9)
	if recruitCount <= 5 {
		// Keep the committed order visible while comparing alternatives.
		buildRule(dst, 245, 308, 117)
		cityHeading(dst, "Current project", image.Rect(243, 120, 310, 131), gold, 6.7)
		cityHeading(dst, b.City.ProducingString(), image.Rect(243, 131, 310, 145), cream, 7.4)
	}
	box := durationBox(recruitCount)
	y := box.Min.Y
	buildRule(dst, 245, 308, y-13)
	cityHeading(dst, "Build time", image.Rect(244, y-11, 309, y), gold, 6.7)
	cityHeading(dst, duration, box, cream, 8.1)
}

// Fit the actual GOG descriptions and unlock lists into the available space.
// Wrap in display pixels to match the same face used to draw the text.
func buildLines(s string, box image.Rectangle) func(*ebiten.Image) {
	if s == "" {
		return func(*ebiten.Image) {}
	}
	r := scale.ScaleRect(box)
	face := &text.GoTextFace{Source: font.Alegreya()}
	var lines []string
	var step float64
	for size := scale.Scale(6.8); size > 0; size-- {
		face.Size = size
		lines = lines[:0]
		step = math.Ceil(size * 1.24)
		line := ""
		for _, word := range strings.Fields(s) {
			next := strings.TrimSpace(line + " " + word)
			if w, _ := text.Measure(next, face, 0); line != "" && w > float64(r.Dx()) {
				lines = append(lines, line)
				line = word
			} else {
				line = next
			}
		}
		lines = append(lines, line)
		if step*float64(len(lines)) <= float64(r.Dy()) {
			break
		}
	}
	return func(dst *ebiten.Image) {
		y := float64(r.Min.Y) + (float64(r.Dy())-float64(len(lines))*step)/2
		for _, line := range lines {
			w, h := text.Measure(line, face, 0)
			var op text.DrawOptions
			op.GeoM.Translate(math.Round(float64(r.Min.X+r.Max.X)/2-w/2), math.Round(y+(step-h)/2))
			op.ColorScale.ScaleWithColor(cream)
			text.Draw(dst, line, face, &op)
			y += step
		}
	}
}
func (b *BuildScreen) addBuildProjectHD(group *uilib.UIElementGroup, opt productionOption, description string) {
	c := b.City
	v := opt.building
	var allows []string
	for _, id := range c.AllowedBuildings(v) {
		allows = append(allows, c.BuildingInfo.Name(id))
	}
	for _, u := range c.AllowedUnits(v) {
		allows = append(allows, u.DisplayName())
	}
	cost := c.BuildingInfo.ProductionCost(v)
	upkeep := c.BuildingInfo.UpkeepCost(v)
	bottom := 161
	if len(allows) > 0 {
		bottom = 138
	}
	body := buildLines(description, image.Rect(94, 113, 226, bottom))
	unlocks := buildLines(combineStrings(allows), image.Rect(93, 147, 227, 163))
	group.AddElement(&uilib.UIElement{Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
		landscape := image.Rect(87, 27, 233, 82)
		if meadow := cityArt().meadow; meadow != nil {
			drawArt(dst, meadow, ebiten.DrawImageOptions{}, 87, 27, 146, 55)
		}
		// Keep the miniature anchored to the grass, including a soft contact shadow.
		shadow := ebiten.DrawImageOptions{}
		shadow.ColorScale.Scale(.05, .04, .02, .64)
		drawArt(dst, cityArt().glow, shadow, 121, 69, 78, 15)
		drawProductionIcon(dst, opt.art, 160, 53, 82, 50)
		border(dst, scale.ScaleRect(landscape), brass, 2)
		cityHeading(dst, opt.name, image.Rect(91, 83, 229, 98), gold, 10.6)
		drawProductionIcon(dst, townsfolk()[3], 111, 104, 8, 9)
		if cost > 0 {
			uilib.DrawHDButton(dst, buildingCostBox, fmt.Sprintf("Cost  %d", cost), false, 1)
		} else {
			cityHeading(dst, "Cost  0", buildingCostBox, cream, 6.7)
		}
		drawProductionIcon(dst, skin.Emblem(7), 166, 104, 9, 9)
		cityHeading(dst, fmt.Sprintf("Upkeep  %d", upkeep), image.Rect(173, 99, 218, 109), cream, 6.7)
		buildRule(dst, 94, 226, 111)
		body(dst)
		if len(allows) > 0 {
			cityHeading(dst, "Unlocks", image.Rect(94, 138, 226, 147), gold, 6.5)
			unlocks(dst)
		}
	}})
}

// Use the same city artwork for choosing a project and seeing it completed.
func DrawBuildingNotice(dst *ebiten.Image, city string, race data.Race, id building.Building, name string, a float32) {
	uilib.DrawHDPanel(dst, image.Rect(35, 55, 285, 136), a)
	site := image.Rect(45, 65, 131, 126)
	var op ebiten.DrawImageOptions
	op.ColorScale.ScaleAlpha(a)
	drawArt(dst, cityArt().meadow, op, 45, 65, 86, 61)
	pic := skin.Emblem(3)
	if sprite := replacement(productionIndex(id, race)); sprite != nil {
		pic = sprite.Art
	}
	skin.Image(dst, pic, site.Inset(4), a)
	skin.Outline(dst, site, skin.Brass, a)
	skin.Center(dst, city, image.Rect(139, 65, 274, 82), 9, skin.Gold, a)
	skin.Line(dst, 145, 83, 122, a)
	skin.Center(dst, name, image.Rect(137, 85, 276, 104), 11.5, skin.Cream, a)
	skin.Center(dst, "Construction complete", image.Rect(139, 105, 274, 117), 7, skin.Quiet, a)
}

func rushQuote(project, city string, price, gold int) string {
	if gold < price {
		return fmt.Sprintf("Finishing %s in %s costs %d gold.\nTreasury now  %d gold\nStill needed  %d gold", project, city, price, gold, price-gold)
	}
	return fmt.Sprintf("Finish %s in %s for %d gold?\nTreasury now  %d gold\nAfter purchase  %d gold", project, city, price, gold, gold-price)
}
