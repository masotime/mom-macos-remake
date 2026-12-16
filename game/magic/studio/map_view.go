package studio

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib"
	"github.com/kazzmir/master-of-magic/game/magic/maplib/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
)

type mapChoice struct {
	label string
	brush maplib.MapBrush
}

var palettes = func() [3][]mapChoice {
	var tabs [3][]mapChoice
	for _, g := range []terrain.TerrainType{terrain.Grass, terrain.Forest, terrain.Hill, terrain.Mountain, terrain.Volcano, terrain.Desert, terrain.Tundra, terrain.Swamp, terrain.River, terrain.Ocean} {
		s := g.String()
		if g == terrain.Ocean {
			s = "Water"
		}
		tabs[0] = append(tabs[0], mapChoice{s, maplib.MapBrush{Ground: g}})
	}
	for _, k := range []maplib.EncounterType{maplib.EncounterTypeNatureNode, maplib.EncounterTypeSorceryNode, maplib.EncounterTypeChaosNode,
		maplib.EncounterTypePlaneTower, maplib.EncounterTypeLair, maplib.EncounterTypeCave, maplib.EncounterTypeAncientTemple,
		maplib.EncounterTypeFallenTemple, maplib.EncounterTypeRuins, maplib.EncounterTypeAbandonedKeep, maplib.EncounterTypeDungeon} {
		tabs[1] = append(tabs[1], mapChoice{k.Name(), maplib.MapBrush{Layer: maplib.PaintSite, Site: k}})
	}
	for _, b := range []data.BonusType{data.BonusIronOre, data.BonusCoal, data.BonusSilverOre, data.BonusGoldOre, data.BonusMithrilOre,
		data.BonusAdamantiumOre, data.BonusGem, data.BonusQuorkCrystal, data.BonusCrysxCrystal, data.BonusWildGame, data.BonusNightshade} {
		tabs[2] = append(tabs[2], mapChoice{b.String(), maplib.MapBrush{Layer: maplib.PaintResource, Bonus: b}})
	}
	return tabs
}()

type mapButton struct {
	r                  image.Rectangle
	label              string
	click              func()
	selected, disabled bool
	icon               *ebiten.Image
	swatch             color.NRGBA
	illustrated        bool
}

func button(r image.Rectangle, label string, fn func()) mapButton {
	return mapButton{r: r, label: label, click: fn}
}

func (a *MapStudio) mapButtons() []mapButton {
	out := []mapButton{
		button(box(418, 23, 200, 70), "Arcanus", func() { a.plane = data.PlaneArcanus }),
		button(box(624, 23, 200, 70), "Myrror", func() { a.plane = data.PlaneMyrror }),
		button(box(874, 23, 196, 70), "New map", func() { a.request(mapNew) }),
		button(box(1080, 23, 154, 70), "Open", func() { a.request(mapOpen) }),
		button(box(1244, 23, 154, 70), "Save", func() { a.save(false) }),
		button(box(1408, 23, 184, 70), "Save as", func() { a.save(true) }),
		button(box(1642, 23, 150, 70), "Undo", func() { a.undo(-1) }),
		button(box(1802, 23, 150, 70), "Redo", func() { a.undo(1) }),
		button(box(32, 1294, 76, 68), "−", func() { a.zoom(-1) }),
		button(box(114, 1294, 178, 68), fmt.Sprintf("%g×   Fit", zoomSteps[a.view.zoom]), func() { a.view = mapView{} }),
		button(box(298, 1294, 76, 68), "+", func() { a.zoom(1) }),
		button(box(410, 1294, 146, 68), "Grid", func() { a.grid = !a.grid }),
		button(box(564, 1294, 182, 68), "Auras", func() { a.auras = !a.auras }),
	}
	out[a.plane].selected = true
	out[6].disabled, out[7].disabled = a.index == 0, a.index+1 == len(a.history)
	out[8].disabled, out[10].disabled = a.view.zoom == 0, a.view.zoom == len(zoomSteps)-1
	out[11].selected, out[12].selected = a.grid, a.auras
	if a.brush.Layer == maplib.PaintTerrain {
		for i, name := range []string{"1 × 1", "3 × 3", "5 × 5"} {
			c := button(box(906+126*i, 1294, 118, 68), name, func() { a.radius = i })
			c.selected = a.radius == i
			out = append(out, c)
		}
	} else if a.brush.Layer == maplib.PaintSite {
		out = append(out, a.nodeView.buttons()...)
	}
	for i, name := range []string{"Terrain", "Nodes & sites", "Resources"} {
		c := button(box(2008+178*i, 142, 170, 66), name, func() { a.tab, a.brush = i, palettes[i][0].brush })
		c.selected = a.tab == i
		out = append(out, c)
	}
	for i, choice := range palettes[a.tab] {
		c := button(box(2008+178*(i%3), 228+158*(i/3), 170, 148), choice.label, func() { a.brush = choice.brush })
		c.selected = a.brush == choice.brush
		c.illustrated = true
		switch a.tab {
		case 0:
			if len(a.swatches[a.plane]) > i {
				c.icon = a.swatches[a.plane][i]
			}
		case 1:
			c.icon = maplib.EncounterArtOn(a.plane, choice.brush.Site)
		case 2:
			c.icon = hdart.MapBonus(choice.brush.Bonus)
		}
		out = append(out, c)
	}
	for i, name := range []string{"Mark start", "Erase object"} {
		b := maplib.MapBrush{Layer: maplib.PaintStart}
		if i == 1 {
			b.Layer = maplib.EraseFeature
		}
		c := button(box(2008+i*268, 875, 258, 72), name, func() { a.brush = b })
		c.selected = a.brush == b
		if i == 0 {
			c.icon = skin.Emblem(0)
		}
		out = append(out, c)
	}
	return out
}

func drawMapButton(dst *ebiten.Image, c mapButton, hover bool) {
	bg, edge, fg := sea, rule, skin.Cream
	switch {
	case c.disabled:
		bg, fg = ink, color.NRGBA{112, 143, 146, 255}
	case c.selected:
		bg, edge, fg = skin.Selected, skin.Gold, skin.Gold
	case hover:
		bg, edge = teal, accent
	}
	fill(dst, c.r, bg)
	if c.selected {
		frame(dst, c.r.Inset(4), skin.Brass)
	}
	r := c.r.Inset(10)
	if c.swatch.A != 0 {
		// Use the middle of a banner swatch for its actual hue, leaving the
		// normal selected and hover outlines around the outside.
		mid := c.r.Min.Add(c.r.Size().Div(2))
		vector.FillCircle(dst, float32(mid.X), float32(mid.Y), 18, c.swatch, true)
		vector.StrokeCircle(dst, float32(mid.X), float32(mid.Y), 18, 2, fg, true)
		frame(dst, c.r, edge)
		return
	}
	size := 36
	if c.illustrated {
		if c.icon != nil {
			w, h := c.icon.Bounds().Dx(), c.icon.Bounds().Dy()
			scale := math.Min(float64(r.Dx())/float64(w), 92/float64(h))
			w, h = int(float64(w)*scale), int(float64(h)*scale)
			paint(dst, c.icon, box(r.Min.X+(r.Dx()-w)/2, r.Min.Y+(92-h)/2, w, h))
		}
		r.Min.Y, r.Max.Y = r.Max.Y-35, r.Max.Y+1
		size = 29
	} else if c.icon != nil {
		paint(dst, c.icon, box(r.Min.X+5, r.Min.Y, r.Dy(), r.Dy()))
		r.Min.X += r.Dy() + 6
	}
	text(dst, r, c.label, size, fg, true)
	frame(dst, c.r, edge)
}

// Use the actual ground shader and the plane's relief sprites for swatches.
// No second set of terrain thumbnails to drift out of sync with gameplay.
func (a *MapStudio) makeSwatches() {
	if a.swatches[a.plane] != nil {
		return
	}
	d := maplib.BlankDraft(a.td, false)
	for i, c := range palettes[0] {
		x, y := 3+i*5, 10
		single := c.brush.Ground != terrain.Desert && c.brush.Ground != terrain.Tundra && c.brush.Ground != terrain.Ocean
		for dx := -1; dx <= 1; dx++ {
			for dy := -1; dy <= 1; dy++ {
				if !single || (dx == 0 && (dy == 0 || c.brush.Ground == terrain.River)) {
					d.Paint(a.plane, image.Pt(x+dx, y+dy), c.brush)
				}
			}
		}
		img := ebiten.NewImage(150, 92)
		d.Maps[a.plane].DrawHDRegion(img, float64(x)-.72, float64(y)-.38, 2.44, 1.66, 0)
		a.swatches[a.plane] = append(a.swatches[a.plane], img)
	}
}

func (a *MapStudio) tileRect(p image.Point, radius int) image.Rectangle {
	d := image.Pt(radius, radius)
	return image.Rectangle{Min: a.view.pixel(p.Sub(d)), Max: a.view.pixel(p.Add(d).Add(image.Pt(1, 1)))}
}

type capitalPreview struct {
	area    map[image.Point]maplib.FullTile
	site    maplib.Site
	island  bool
	nearest int
	blocked error
}

// Use the game surveyor's 21 squares and pre-building estimates. The
// editor has no fog or settled towns, even where two markers are close.
func (a *MapStudio) previewCapital() *capitalPreview {
	if a.brush.Layer != maplib.PaintStart || !a.cursor.In(mapCanvas) || a.dialog != nil || a.drag != nil && a.drag.pan {
		return nil
	}
	p := a.inspect
	if err := a.draft.CheckStart(a.plane, p); err != nil {
		return &capitalPreview{blocked: err}
	}
	m := a.draft.Maps[a.plane]
	c := &capitalPreview{area: m.GetCatchmentArea(p.X, p.Y), site: m.Survey(p.X, p.Y, nil), island: true}
	for q, t := range c.area {
		if m.WrapDistance(p, q) == 1 && t.Tile.IsLand() {
			c.island = false
			break
		}
	}
	for _, other := range a.draft.Starts[a.plane] {
		if dist := m.WrapDistance(p, other); dist > 0 && (c.nearest == 0 || dist < c.nearest) {
			c.nearest = dist
		}
	}
	return c
}

func (a *MapStudio) drawCatchment(dst *ebiten.Image, c *capitalPreview) {
	for p := range c.area {
		r := a.tileRect(p, 0)
		fill(dst, r, color.NRGBA{255, 211, 102, 32})
		// Trace only the outside edge so the terrain stays legible.
		for _, edge := range []struct {
			offset image.Point
			line   image.Rectangle
		}{
			{image.Pt(0, -1), box(r.Min.X, r.Min.Y, r.Dx(), 3)},
			{image.Pt(0, 1), box(r.Min.X, r.Max.Y-3, r.Dx(), 3)},
			{image.Pt(-1, 0), box(r.Min.X, r.Min.Y, 3, r.Dy())},
			{image.Pt(1, 0), box(r.Max.X-3, r.Min.Y, 3, r.Dy())},
		} {
			if _, inside := c.area[p.Add(edge.offset)]; !inside {
				fill(dst, edge.line, skin.Gold)
			}
		}
	}
}

func (a *MapStudio) drawRegion(dst *ebiten.Image, left, top, columns, rows float64) {
	m := a.draft.Maps[a.plane]
	m.DrawHDRegion(dst, left, top, columns, rows, a.tick)
	if a.showMelds() {
		a.nodeView.draw(dst, m, left, top, columns, rows, a.tick)
	}
}

func (a *MapStudio) drawWorld(dst *ebiten.Image, capital *capitalPreview) {
	m := a.draft.Maps[a.plane]
	w, h := a.view.span()
	a.drawRegion(dst, a.view.x, a.view.y, w, h)
	if a.grid {
		c := color.NRGBA{8, 17, 20, 113}
		for x := 1; x < 60; x++ {
			fill(dst, box(a.view.pixel(image.Pt(x, 0)).X, mapCanvas.Min.Y, 2, mapCanvas.Dy()), c)
		}
		for y := 1; y < 40; y++ {
			fill(dst, box(mapCanvas.Min.X, a.view.pixel(image.Pt(0, y)).Y, mapCanvas.Dx(), 2), c)
		}
	}
	if a.auras || !a.showMelds() && a.cursor.In(mapCanvas) && m.GetMagicNode(a.inspect.X, a.inspect.Y) != nil {
		for _, p := range m.GetMagicNodeLocations() {
			if !a.auras && p != a.inspect {
				continue
			}
			n := m.GetMagicNode(p.X, p.Y)
			tint := [...]color.NRGBA{{103, 248, 119, 230}, {115, 212, 255, 230}, {255, 122, 77, 230}}[n.Kind]
			for _, delta := range n.Zone {
				r := a.tileRect(p.Add(delta), 0)
				if !r.Overlaps(mapCanvas) {
					continue
				}
				light := tint
				light.A = 56
				fill(dst, r, light)
				frame(dst, r.Inset(1), tint)
			}
			frame(dst, a.tileRect(p, 0).Inset(-2), skin.Cream)
		}
	}
	if capital != nil {
		a.drawCatchment(dst, capital)
	}
	for i, p := range a.draft.Starts[a.plane] {
		r := a.tileRect(p, 0)
		if !r.Overlaps(mapCanvas) {
			continue
		}
		mid := r.Min.Add(r.Size().Div(2))
		radius := min(33, max(16, r.Dy()/3))
		vector.FillCircle(dst, float32(mid.X), float32(mid.Y), float32(radius+3), ink, true)
		vector.FillCircle(dst, float32(mid.X), float32(mid.Y), float32(radius+1), skin.Gold, true)
		vector.FillCircle(dst, float32(mid.X), float32(mid.Y), float32(radius-2), ink, true)
		text(dst, box(mid.X-radius+3, mid.Y-radius, 2*radius-6, 2*radius), fmt.Sprint(i+1), radius*3/2, skin.Cream, true)
	}
	if a.cursor.In(mapCanvas) && a.dialog == nil && (a.drag == nil || !a.drag.pan) {
		r := a.tileRect(a.inspect, a.brushRadius())
		frame(dst, r.Inset(-2), ink)
		outline := skin.Cream
		if capital != nil && capital.blocked != nil {
			outline = skin.Negative
		}
		frame(dst, r, outline)
		frame(dst, r.Inset(2), ink)
	}
}

func (a *MapStudio) drawInspect(dst *ebiten.Image) {
	m := a.draft.Maps[a.plane]
	p := a.inspect
	r := box(2008, 1076, 240, 216)
	left, top := float64(p.X)-.36, max(0, min(40-1.72, float64(p.Y)-.36))
	a.drawRegion(dst.SubImage(r).(*ebiten.Image), left, top, 1.72, 1.72)
	frame(dst, r.Inset(-2), skin.Brass)
	text(dst, box(2008, 981, 526, 70), fmt.Sprintf("%s    ·    %d, %d", a.plane, p.X, p.Y), 40, skin.Gold, false)
	ground := m.GetTile(p.X, p.Y).Tile.TerrainType().String()
	detail, extra := "Open terrain", ""
	if b := m.GetBonusTile(p.X, p.Y); b != data.BonusNone {
		detail = b.String()
	}
	if e := m.GetEncounter(p.X, p.Y); e != nil {
		detail = e.Type.Name()
		if n := m.GetMagicNode(p.X, p.Y); n != nil {
			ground, detail = e.Type.Name(), fmt.Sprintf("%d aura tiles", len(n.Zone))
			extra = "Guarded"
			if a.showMelds() {
				extra = nodeModes[a.nodeView.mode] + " preview"
			}
		} else if e.Type == maplib.EncounterTypePlaneTower {
			extra = "Both planes"
		}
	}
	if i := slices.Index(a.draft.Starts[a.plane], p); i >= 0 {
		detail = fmt.Sprintf("Start %d", i+1)
	}
	text(dst, box(2274, 1090, 260, 62), ground, 39, skin.Cream, false)
	text(dst, box(2274, 1154, 260, 54), detail, 34, accent, false)
	text(dst, box(2274, 1214, 260, 54), extra, 31, skin.Quiet, false)
	text(dst, box(2008, 1317, 526, 42), fmt.Sprintf("Starts     ·     Arcanus  %d     ·     Myrror  %d", len(a.draft.Starts[0]), len(a.draft.Starts[1])), 32, skin.Cream, true)
	text(dst, box(2008, 1362, 526, 55), "The game fills any remaining starts", 29, skin.Quiet, true)
}

func (a *MapStudio) Draw(dst *ebiten.Image) {
	dst.Fill(ink)
	a.makeSwatches()
	capital := a.previewCapital()
	a.drawWorld(dst.SubImage(mapCanvas).(*ebiten.Image), capital)
	frame(dst, mapCanvas.Inset(-3), skin.Brass)
	paint(dst, skin.Advisor(1), box(26, 12, 96, 92))
	text(dst, box(126, 8, 266, 94), "Map Studio", 55, skin.Cream, false)
	rail := box(1984, 0, 576, 1440)
	paint(dst, skin.Leather(), rail)
	fill(dst, rail, color.NRGBA{2, 21, 26, 180})
	fill(dst, box(1984, 0, 2, 1440), skin.Brass)
	title := a.name
	if title == "" {
		title = "Untitled map"
	}
	if a.dirty() {
		title += "  *"
	}
	text(dst, box(2008, 8, 526, 70), title, 47, skin.Gold, false)
	l := a.history[a.index].Plane(a.plane)
	nodes := 0
	for _, s := range l.Sites {
		if len(s.Zone) > 0 {
			nodes++
		}
	}
	text(dst, box(2008, 76, 526, 48), fmt.Sprintf("%d nodes    ·    %d sites    ·    %d resources", nodes, len(l.Sites)-nodes, len(l.Deposits)), 30, skin.Quiet, false)
	fill(dst, box(2008, 966, 526, 2), skin.Brass)
	a.drawInspect(dst)
	for _, c := range a.mapButtons() {
		drawMapButton(dst, c, a.dialog == nil && a.cursor.In(c.r))
	}
	if a.brush.Layer == maplib.PaintTerrain {
		text(dst, box(792, 1294, 102, 68), "Brush", 35, skin.Quiet, false)
	}
	tool := "Erase object"
	if a.brush.Layer == maplib.PaintStart {
		tool = "Mark a starting city"
	}
	for _, c := range palettes[a.tab] {
		if c.brush == a.brush {
			tool = c.label
		}
	}
	if capital != nil && capital.blocked == nil {
		s := capital.site
		pop := fmt.Sprint(s.Population)
		if s.Population > 0 {
			pop += ",000"
		}
		label := fmt.Sprintf("Base capacity  %s     ·     Production  %+d%%     ·     Gold  %+d%%", pop, s.Production, s.Trade)
		text(dst, box(790, 1294, 1162, 68), label, 36, skin.Gold, true)
	} else if a.brush.Layer == maplib.PaintSite {
		text(dst, box(775, 1294, 137, 68), "Preview", 35, skin.Quiet, true)
	} else {
		text(dst, box(1300, 1294, 652, 68), "Tool    ·    "+tool, 36, skin.Gold, true)
	}
	hint, tint := "Drag to paint     ·     Right-click to erase objects     ·     Option-click to sample     ·     Scroll to zoom     ·     Space-drag to pan     ·     Tab to switch planes", skin.Quiet
	switch {
	case a.tick < a.until && a.info != "":
		hint, tint = a.info, accent
		if a.warn {
			tint = skin.Negative
		}
	case capital != nil && capital.blocked != nil:
		hint, tint = "To mark a capital, "+capital.blocked.Error()+".", skin.Negative
	case capital != nil:
		hint = "Click to mark a capital."
		if slices.Contains(a.draft.Starts[a.plane], a.inspect) {
			hint = "Right-click to remove this start."
		}
		if capital.nearest > 0 {
			unit := "tiles"
			if capital.nearest == 1 {
				unit = "tile"
			}
			hint = fmt.Sprintf("Nearest other start    %d %s     ·     %s", capital.nearest, unit, hint)
		}
		if capital.island {
			hint, tint = "One-tile island.    "+hint, skin.Gold
		} else if capital.site.Population < 4 {
			hint, tint = "Below the starting population of 4,000.    "+hint, skin.Gold
		}
	case a.brush.Layer == maplib.PaintStart:
		hint = "Mark empty land for a capital. Wizards draw from starts on their own plane. Right-click to remove a marker."
	case a.showMelds():
		hint = fmt.Sprintf("Painting %s     ·     %s nodes with the %s banner     ·     Preview only. New games start with unclaimed nodes.", tool, nodeModes[a.nodeView.mode], a.nodeView.banner)
	case a.brush.Layer == maplib.PaintSite && a.brush.Site == maplib.EncounterTypePlaneTower:
		hint = "A tower connects the same square on both planes. Erasing either entrance removes both."
	case a.brush.Layer == maplib.PaintSite:
		hint = "Painting " + tool + "     ·     Choose a banner to preview magical influence. Toggle Auras to see each node's boundaries."
	case a.brush.Ground == terrain.Ocean:
		hint = "Water clears objects. Shores and lakes form automatically around land."
	}
	text(dst, box(32, 1375, 1920, 54), hint, 31, tint, false)
	if a.dialog != nil {
		a.drawMapDialog(dst)
	}
}
