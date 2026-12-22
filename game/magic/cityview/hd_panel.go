package cityview

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/cityview/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/font"
)

var brass = color.RGBA{153, 114, 54, 255}
var gold = color.RGBA{239, 197, 117, 255}
var cream = color.RGBA{255, 237, 197, 255}

func border(screen *ebiten.Image, r image.Rectangle, c color.Color, thickness float32) {
	vector.StrokeRect(screen, float32(r.Min.X)+thickness/2, float32(r.Min.Y)+thickness/2, float32(r.Dx())-thickness, float32(r.Dy())-thickness, thickness, c, false)
}

func cityLabel(screen *ebiten.Image, label string, box image.Rectangle, c color.Color) {
	cityHeading(screen, label, box, c, 7.2)
}
func cityHeading(screen *ebiten.Image, label string, box image.Rectangle, c color.Color, size float64) {
	face := &text.GoTextFace{Source: font.Alegreya(), Size: scale.Scale(size)}
	face.SetVariation(text.MustParseTag("wght"), 600)
	w, h := text.Measure(label, face, 0)
	r := scale.ScaleRect(box)
	f := min(1, float64(r.Dx()-8)/w)
	var op text.DrawOptions
	op.GeoM.Scale(f, 1)
	op.GeoM.Translate(math.Round(float64(r.Min.X)+(float64(r.Dx())-f*w)/2), math.Round(float64(r.Min.Y)+(float64(r.Dy())-h)/2))
	op.ColorScale.ScaleWithColor(color.Black)
	text.Draw(screen, label, face, &op)
	op.GeoM.Translate(0, -2)
	op.ColorScale.Reset()
	op.ColorScale.ScaleWithColor(c)
	text.Draw(screen, label, face, &op)
}

// The original static background incorporates pixel lettering. Keep the
// interactive areas in their existing positions and typeset the headers.
func drawCityPanel(screen *ebiten.Image) {
	drawArt(screen, skin.Leather(), ebiten.DrawImageOptions{}, -18, -12, 356, 224)
	for _, r := range []image.Rectangle{
		image.Rect(4, 26, 210, 41), image.Rect(4, 50, 134, 93), image.Rect(138, 50, 210, 93),
		image.Rect(4, 101, 210, 197), image.Rect(215, 4, 315, 92), image.Rect(215, 101, 315, 138),
		image.Rect(215, 147, 315, 185),
	} {
		area := scale.ScaleRect(r)
		screen.SubImage(area).(*ebiten.Image).Fill(color.RGBA{10, 29, 32, 255})
		border(screen, area.Inset(-6), brass, 2)
		border(screen, area.Inset(-2), gold, 1)
	}
	cityLabel(screen, "Resources", image.Rect(6, 41, 44, 50), gold)
	for i, title := range []string{"Made", "Used", "Net", "Empire"} {
		r := resourceValueRect(-1, i)
		skin.Center(screen, title, image.Rect(r.Min.X, 41, r.Max.X, 50), 6.6, skin.Gold, 1)
	}
	cityLabel(screen, "Enchantments", image.Rect(139, 41, 187, 50), gold)
	cityLabel(screen, "Buildings", image.Rect(5, 93, 35, 101), gold)
	cityLabel(screen, "Units", image.Rect(215, 93, 233, 101), gold)
	cityLabel(screen, "Producing", image.Rect(215, 138, 247, 147), gold)
}

func drawCityButton(screen *ebiten.Image, r image.Rectangle, label string, enabled, pressed bool) {
	area := scale.ScaleRect(r)
	edge, fg, bg := brass, cream, color.RGBA{19, 47, 51, 255}
	if !enabled {
		fg = color.RGBA{135, 144, 136, 255}
	} else if pressed {
		bg = color.RGBA{7, 20, 24, 255}
	} else if image.Pt(inputmanager.MousePosition()).In(area) {
		edge, bg = gold, color.RGBA{44, 102, 95, 255}
	}
	screen.SubImage(area).(*ebiten.Image).Fill(bg)
	border(screen, area, edge, 3)
	cityLabel(screen, label, r, fg)
}

func drawGarrison(screen *ebiten.Image, r image.Rectangle, u units.StackUnit) {
	drawTownUnit(screen, r, u, true)
}

// GarrisonLabel describes the two orders that dim a friendly portrait.
// Scouted towns only disclose the visible unit's name.
func GarrisonLabel(u units.StackUnit) string {
	name := units.DisplayName(u)
	switch u.GetBusy() {
	case units.BusyStatusPatrol:
		return name + "  ·  On patrol"
	case units.BusyStatusStasis:
		return name + "  ·  Stasis"
	}
	return name
}

func drawGarrisonHover(dst *ebiten.Image, cell image.Rectangle, u units.StackUnit) {
	// The space beside Units stays clear even with two full rows. A floating
	// tooltip over the second row would hide the portraits in the first.
	skin.Outline(dst, cell, skin.Gold, 1)
	skin.Center(dst, GarrisonLabel(u), image.Rect(235, 92, 315, 101), 6.8, skin.Cream, 1)
}

func drawTownUnit(screen *ebiten.Image, r image.Rectangle, u units.StackUnit, showStatus bool) {
	pic := skin.UnitPortrait(u)
	area := scale.ScaleRect(r).Inset(5)
	var op ebiten.DrawImageOptions
	if showStatus && (u.GetBusy() == units.BusyStatusPatrol || u.GetBusy() == units.BusyStatusStasis) {
		op.ColorScale.ScaleAlpha(.5)
	}
	drawArt(screen, pic, op, scale.Unscale(float64(area.Min.X)), scale.Unscale(float64(area.Min.Y)), scale.Unscale(float64(area.Dx())), scale.Unscale(float64(area.Dy())))
	border(screen, area, u.GetBanner().Color(), 5)
	edge := color.Color(brass)
	if enchantments := u.GetEnchantments(); len(enchantments) > 0 {
		edge = enchantments[0].Color()
	} else if image.Pt(inputmanager.MousePosition()).In(area) {
		edge = cream
	}
	border(screen, area.Inset(-2), edge, 3)
	skin.DrawRank(screen, area.Min.X+7, area.Max.Y-25, 18, u.GetExperienceData().ToInt(), 1)
}

var townsfolk = hdart.Townsfolk

func citizenArt(race data.Race, person int) *ebiten.Image {
	if !scale.HD {
		return nil
	}
	return hdart.Citizen(race, person)
}

func (cityScreen *CityScreen) drawCitizen(screen, original *ebiten.Image, opts ebiten.DrawImageOptions, person int) {
	if !scale.HD {
		scale.DrawScaled(screen, original, &opts)
		return
	}
	pic := citizenArt(cityScreen.City.Race, person)
	if pic == nil {
		pic = townsfolk()[person]
	}
	if person == 2 {
		opts.GeoM.Translate(0, float64(original.Bounds().Dy()-14))
	}
	// Wider folk such as Dwarves keep their proper silhouette. Align feet
	// with taller neighbours when the click target is narrower than the art.
	k := min(float64(original.Bounds().Dx())/float64(pic.Bounds().Dx()), 13/float64(pic.Bounds().Dy()))
	w, h := k*float64(pic.Bounds().Dx()), k*float64(pic.Bounds().Dy())
	drawArt(screen, pic, opts, (float64(original.Bounds().Dx())-w)/2, 13-h, w, h)
}

// colorm applies grayscale and other treatments through a shader, which
// skips the normal minification pyramid. Filter these five static icons at
// the slot size before applying the per-draw color matrix. The draw thread
// owns this cache. No city- or player-specific data is retained.
type resourceSize struct {
	source *ebiten.Image
	pixels int
}

var resourceSizes = make(map[resourceSize]*ebiten.Image)

func resourceAtSize(src *ebiten.Image, pixels int) *ebiten.Image {
	if pixels <= 0 {
		return src
	}
	key := resourceSize{src, pixels}
	if ready := resourceSizes[key]; ready != nil {
		return ready
	}
	ready := ebiten.NewImage(pixels, pixels)
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(float64(pixels)/float64(src.Bounds().Dx()), float64(pixels)/float64(src.Bounds().Dy()))
	ready.DrawImage(src, &op)
	resourceSizes[key] = ready
	return ready
}

func drawProgress(screen *ebiten.Image, production float64, required int) {
	if required <= 0 {
		return
	}
	done := max(0, min(float64(required), production))
	if hammer := townsfolk()[3]; hammer != nil {
		drawArt(screen, hammer, ebiten.DrawImageOptions{}, 262, 151, 8, 9)
	}
	cityLabel(screen, fmt.Sprintf("%d / %d", int(done), required), image.Rect(272, 151, 311, 160), cream)
	r := scale.ScaleRect(image.Rect(262, 162, 310, 165))
	uilib.DrawHDButton(screen, image.Rect(262, 169, 310, 181), fmt.Sprintf("%d left", required-int(done)), false, 1)
	border(screen, r, brass, 2)
	r = r.Inset(4)
	r.Max.X = r.Min.X + int(float64(r.Dx())*done/float64(required))
	if !r.Empty() {
		screen.SubImage(r).(*ebiten.Image).Fill(gold)
	}
}

func cityCastingFrame(dst *ebiten.Image, title, caption string, a float32) {
	skin.Fill(dst, image.Rect(-23, -3, 343, 203), skin.Field, .45*a)
	uilib.DrawHDPanel(dst, image.Rect(49, 24, 271, 174), a)
	skin.Center(dst, title, image.Rect(57, 27, 263, 47), 12.8, skin.Gold, a)
	skin.Outline(dst, image.Rect(56, 49, 264, 147), skin.Brass, a)
	skin.Center(dst, caption, image.Rect(57, 149, 263, 170), 10.8, skin.Cream, a)
}

// Use the actual scissor bounds, including the offset of a rival city's
// smaller window. A caption below the city walls must still fit inside it.
func plotCaptionBox(area image.Rectangle, foot image.Point, width int) image.Rectangle {
	inner := area.Inset(1)
	width = min(width+8, inner.Dx())
	height := min(12, inner.Dy())
	x := max(inner.Min.X, min(foot.X-width/2, inner.Max.X-width))
	y := max(inner.Min.Y, min(foot.Y, inner.Max.Y-height))
	return image.Rect(x, y, x+width, y+height)
}

func drawPlotCaption(dst *ebiten.Image, name string, x, y float64, rubble bool, a float32) {
	const size = 7.2
	foot := image.Pt(int(math.Round(x)), int(math.Round(y)))
	box := plotCaptionBox(scale.UnscaleRect(dst.Bounds()), foot, skin.LabelWidth(name, size))
	ink := skin.Cream
	if rubble {
		ink = skin.Negative
	}
	skin.Fill(dst, box, skin.Field, a)
	skin.Outline(dst, box, skin.Brass, a)
	skin.Center(dst, name, box.Inset(2), size, ink, a)
}
