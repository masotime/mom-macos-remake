package armyview

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/colorm"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/kazzmir/master-of-magic/game/magic/data"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/game/magic/util"
	"github.com/kazzmir/master-of-magic/lib/font"
)

var (
	brass = color.RGBA{153, 114, 54, 255}
	gold  = color.RGBA{239, 197, 117, 255}
	cream = color.RGBA{255, 237, 197, 255}
	mint  = color.RGBA{164, 213, 195, 255}
)

// Original logical coordinates keep the list, the two filters and the
// scroll controls aligned with the existing mouse and keyboard handlers.
var armyMap = image.Rect(85, 163, 135, 197)

func frame(dst *ebiten.Image, box image.Rectangle, tint color.Color, width float32) {
	r := scale.ScaleRect(box)
	vector.StrokeRect(dst, float32(r.Min.X)+width/2, float32(r.Min.Y)+width/2, float32(r.Dx())-width, float32(r.Dy())-width, width, tint, false)
}

func well(dst *ebiten.Image, box image.Rectangle, edge color.Color) {
	r := scale.ScaleRect(box)
	vector.FillRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), color.NRGBA{4, 14, 18, 170}, false)
	frame(dst, box, edge, 2)
}

func label(dst *ebiten.Image, box image.Rectangle, name string, size float64, tint color.Color) {
	if name == "" {
		return
	}
	face := &text.GoTextFace{Source: font.Alegreya(), Size: scale.Scale(size)}
	face.SetVariation(text.MustParseTag("wght"), 600)
	w, h := text.Measure(name, face, 0)
	r := scale.ScaleRect(box)
	k := min(1, float64(r.Dx())/math.Max(1, w))
	var op text.DrawOptions
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(math.Round((float64(r.Min.X+r.Max.X)-w*k)/2), math.Round((float64(r.Min.Y+r.Max.Y)-h*k)/2))
	op.ColorScale.ScaleWithColor(tint)
	text.Draw(dst, name, face, &op)
}

func icon(dst, src *ebiten.Image, box image.Rectangle, alpha float32) {
	r := scale.ScaleRect(box)
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(float64(r.Dx())/float64(src.Bounds().Dx()), float64(r.Dy())/float64(src.Bounds().Dy()))
	op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	op.ColorScale.ScaleAlpha(alpha)
	dst.DrawImage(src, &op)
}

// A row is captured by the same loop that builds the selectable units.
// No separate scroll offset or second plane filter is needed for the labels.
type armyRow struct {
	stack  *playerlib.UnitStack
	y, end int
}

const armyRows = 6

// Count and page the same list that supplies the click targets. Otherwise
// changing planes on a late page can leave an empty or truncated roster.
func (view *ArmyScreen) hdStacks() []*playerlib.UnitStack {
	stacks := make([]*playerlib.UnitStack, 0, len(view.Player.Stacks))
	for _, s := range view.Player.Stacks {
		if s == nil || s.IsEmpty() {
			continue
		}
		if s.Plane() == data.PlaneArcanus && view.ShowArcanus || s.Plane() == data.PlaneMyrror && view.ShowMyrror {
			stacks = append(stacks, s)
		}
	}
	view.FirstRow = min(max(0, view.FirstRow), max(0, len(stacks)-armyRows))
	return stacks
}

func (view *ArmyScreen) emptyMessage() (string, string) {
	switch {
	case len(view.Player.Stacks) == 0:
		return "No armies", "Choose a unit to train in one of your cities."
	case !view.ShowArcanus && !view.ShowMyrror:
		return "Both planes are hidden", "Select Arcanus or Myrror above."
	case view.ShowMyrror:
		return "No armies on Myrror", "Select Arcanus to show your other armies."
	default:
		return "No armies on Arcanus", "Select Myrror to show your other armies."
	}
}

func (view *ArmyScreen) drawHDList(dst *ebiten.Image, selected units.StackUnit, rows []armyRow, upkeep [3]int) {
	uilib.DrawHDPanel(dst, image.Rect(0, 0, 320, 200), 1)
	label(dst, image.Rect(60, 3, 260, 16), "The Armies of "+view.Player.Wizard.Name, 11, gold)

	// Hero portraits occupy the two side columns. Keep vacant positions
	// subdued even in the opening army, which has no heroes yet.
	for _, x := range []int{12, 277} {
		for i := range 3 {
			y := 5 + i*51
			box := image.Rect(x, y, x+32, y+32)
			well(dst, box.Inset(-1), brass)
			icon(dst, skin.Emblem(0), box.Inset(8), .12)
		}
	}

	if len(rows) == 0 {
		well(dst, image.Rect(76, 31, 242, 148), brass)
		icon(dst, skin.Emblem(2), image.Rect(138, 45, 180, 87), 1)
		title, explanation := view.emptyMessage()
		label(dst, image.Rect(80, 91, 238, 106), title, 11, gold)
		label(dst, image.Rect(82, 108, 236, 123), explanation, 7, cream)
	} else {
		for i := range armyRows {
			y := 25 + i*22
			edge := color.NRGBA{112, 95, 62, 117}
			if i < len(rows) {
				edge = color.NRGBA{166, 127, 68, 255}
			}
			well(dst, image.Rect(76, y-1, 242, y+17), edge)
		}
	}
	for _, row := range rows {
		// Show the garrison's location in spare room to the right. Full
		// stacks of nine retain the entire row for portraits.
		if row.end+42 > 240 {
			continue
		}
		stack := row.stack
		place := stack.Plane().String()
		if city := view.Player.FindCity(stack.X(), stack.Y(), stack.Plane()); city != nil {
			place = city.Name
		}
		label(dst, image.Rect(197, row.y, 239, row.y+8), place, 6.7, cream)
		label(dst, image.Rect(197, row.y+8, 239, row.y+16), fmt.Sprintf("Moves  %.3g", stack.GetRemainingMoves().ToFloat()), 5.8, mint)
	}

	vector.FillRect(dst, float32(scale.Scale(7)), float32(scale.Scale(158)), float32(scale.Scale(306)), 2, brass, false)
	caption := "Upkeep"
	if !view.ShowArcanus || !view.ShowMyrror {
		caption = "Total upkeep"
	}
	label(dst, image.Rect(6, 159, 74, 168), caption, 7.5, gold)
	for i, n := range upkeep {
		y := 168 + i*10
		icon(dst, skin.Emblem(7+i), image.Rect(11, y, 20, y+9), 1)
		label(dst, image.Rect(22, y, 46, y+9), []string{"Gold", "Mana", "Food"}[i], 6.5, cream)
		label(dst, image.Rect(48, y, 71, y+9), fmt.Sprint(n), 7, mint)
	}
	if selected != nil {
		frame(dst, armyMap.Inset(-1), brass, 3)
		label(dst, image.Rect(140, 164, 267, 177), selected.GetRace().String()+" "+selected.GetName(), 9, gold)
		label(dst, image.Rect(141, 180, 266, 193), fmt.Sprintf("%s   ·   %d / %d HP", selected.GetPlane(), selected.GetHealth(), selected.GetMaxHealth()), 7, cream)
	}
}

func drawPlaneFilter(dst *ebiten.Image, box image.Rectangle, name string, enabled bool, hover float32) {
	ink := color.RGBA{119, 136, 130, 255}
	if enabled {
		ink = mint
	}
	if hover > 0 {
		ink = cream
	}
	label(dst, box, name, 6.5, ink)
	r := scale.ScaleRect(box)
	if enabled {
		vector.FillRect(dst, float32(r.Min.X), float32(r.Max.Y-1), float32(r.Dx()), 2, gold, false)
	}
}

func drawArmyButton(dst *ebiten.Image, box image.Rectangle, name string, pressed bool) {
	if name == "Items" || name == "OK" {
		uilib.DrawHDButton(dst, box, name, pressed, 1)
		return
	}
	uilib.DrawHDButton(dst, box, "", pressed, 1)
	r := scale.ScaleRect(box)
	x, y := float32(r.Min.X+r.Max.X)/2, float32(r.Min.Y+r.Max.Y)/2
	dy := float32(r.Dy()) * .1
	if name == "Down" {
		dy = -dy
	}
	var path vector.Path
	path.MoveTo(x-float32(r.Dx())*.22, y+dy)
	path.LineTo(x, y-dy)
	path.LineTo(x+float32(r.Dx())*.22, y+dy)
	options := vector.DrawPathOptions{AntiAlias: true}
	options.ColorScale.ScaleWithColor(gold)
	vector.StrokePath(dst, &path, &vector.StrokeOptions{Width: 5}, &options)
}

func (view *ArmyScreen) drawHDUnit(dst *ebiten.Image, box image.Rectangle, unit units.StackUnit, selected bool, counter uint64) {
	src := skin.UnitPortrait(unit)
	var op colorm.DrawImageOptions
	// Keep a square image inside the original 18×16 hit rectangle.
	box.Min.X++
	box.Max.X--
	op.Filter = ebiten.FilterLinear
	r := scale.ScaleRect(box)
	op.GeoM.Scale(float64(r.Dx())/float64(src.Bounds().Dx()), float64(r.Dy())/float64(src.Bounds().Dy()))
	op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	var matrix colorm.ColorM
	if unit.GetBusy() == units.BusyStatusPatrol || unit.GetBusy() == units.BusyStatusStasis {
		matrix.ChangeHSV(0, 0, 1)
	}
	colorm.DrawImage(dst, src, matrix, &op)
	frame(dst, box, unit.GetBanner().Color(), 5)
	if selected {
		frame(dst, box.Inset(-1), gold, 4)
	}
	if spell := util.First(unit.GetEnchantments(), data.UnitEnchantmentNone); spell != data.UnitEnchantmentNone {
		util.DrawOutline(dst, &view.ImageCache, src, op.GeoM, ebiten.ColorScale{}, counter/10, spell.Color())
	}
	skin.DrawRank(dst, r.Min.X+8, r.Max.Y-26, 18, unit.GetExperienceData().ToInt(), 1)
}
