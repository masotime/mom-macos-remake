package citylistview

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	citylib "github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/cityview"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/font"
)

var gold = color.RGBA{239, 197, 117, 255}
var cream = color.RGBA{255, 237, 197, 255}
var brass = color.RGBA{153, 114, 54, 255}
var columns = [...]int{28, 83, 126, 152, 173, 194, 269, 296}

func listText(dst *ebiten.Image, s string, r image.Rectangle, px float64, tint color.Color, center bool) {
	face := &text.GoTextFace{Source: font.Alegreya(), Size: scale.Scale(px)}
	face.SetVariation(text.MustParseTag("wght"), 600)
	w, h := text.Measure(s, face, 0)
	box := scale.ScaleRect(r)
	f := min(1, (float64(box.Dx())-8)/max(1, w))
	x := float64(box.Min.X)
	if center {
		x += (float64(box.Dx()) - f*w) / 2
	}
	var op text.DrawOptions
	op.GeoM.Scale(f, 1)
	op.GeoM.Translate(math.Round(x), math.Round(float64(box.Min.Y+box.Max.Y)/2-h/2))
	op.ColorScale.ScaleWithColor(tint)
	text.Draw(dst, s, face, &op)
}
func listLine(dst *ebiten.Image, y int) {
	vector.FillRect(dst, scale.Scale(float32(27)), scale.Scale(float32(y)), scale.Scale(float32(270)), 2, brass, false)
}
func drawColumns(dst *ebiten.Image, values [7]string, top, bottom int, c color.Color, header *Position) {
	for i, value := range values {
		centered := i >= 2 && i != 5
		r := image.Rect(columns[i], top, columns[i+1], bottom)
		if !centered {
			r.Min.X += 2
		}
		if header != nil && header.column == i {
			x := scale.Scale(float32(r.Max.X) - 3)
			y := scale.Scale(float32(top+bottom) / 2)
			d := scale.Scale(float32(1))
			if header.descending {
				d = -d
			}
			for _, side := range []float32{-2, 2} {
				vector.StrokeLine(dst, x+scale.Scale(side), y+d, x, y-d, scale.Scale(float32(.7)), gold, true)
			}
			r.Max.X -= 5
		}
		listText(dst, value, r, 6.6, c, centered)
	}
}
func drawHDRow(dst *ebiten.Image, r image.Rectangle, city *citylib.City, selected bool, surplus int) {
	if selected {
		dst.SubImage(scale.ScaleRect(r)).(*ebiten.Image).Fill(color.RGBA{24, 65, 64, 255})
	}
	turns := fmt.Sprint(max(1, city.ProducingTurnsLeft()))
	if city.ProducingBuilding == building.BuildingHousing || city.ProducingBuilding == building.BuildingTradeGoods {
		turns = "–"
	} else if city.WorkRemaining() > 0 && city.WorkProductionRate() <= 0 {
		turns = "Stalled"
	}
	drawColumns(dst, [7]string{city.Name, city.Race.String(), cityview.PopulationText(city.Population), fmt.Sprint(surplus), fmt.Sprint(int(city.WorkProductionRate())), city.ProducingString(), turns}, r.Min.Y, r.Max.Y, cream, nil)
}
func (view *CityListScreen) drawHD(dst *ebiten.Image, c *citylib.City, tick uint64) {
	uilib.DrawHDPanel(dst, image.Rect(0, 0, 320, 200), 1)
	listText(dst, "Cities of "+view.Player.Wizard.Name, image.Rect(28, 1, 296, 15), 10.5, gold, true)
	drawColumns(dst, [7]string{"Name", "Race", "Pop.", "Gold", "Prod.", "Producing", "Turns"}, 15, 26, gold, view.Position)
	listLine(dst, 26)
	for i := range maxRows {
		y := 28 + 14*i
		shade := color.RGBA{9, 30, 32, 255}
		if i%2 == 0 {
			shade = color.RGBA{13, 38, 40, 255}
		}
		dst.SubImage(scale.ScaleRect(image.Rect(28, y, 296, y+14))).(*ebiten.Image).Fill(shade)
	}
	listLine(dst, 155)
	if c != nil {
		area := dst.SubImage(scale.ScaleRect(image.Rect(28, 160, 78, 194))).(*ebiten.Image)
		view.DrawMinimap(area, c.X, c.Y, c.Plane, tick)
		listText(dst, c.Name+"  ·  "+c.Plane.String(), image.Rect(84, 161, 222, 177), 8.5, gold, false)
		listText(dst, "Right-click a city to change production", image.Rect(84, 178, 222, 191), 6.3, cream, false)
	}
	for i, n := range []int{view.Player.Gold, view.Player.Mana} {
		x := 224 + i*37
		img := skin.Emblem(7 + i)
		var opts ebiten.DrawImageOptions
		opts.Filter = ebiten.FilterLinear
		opts.GeoM.Scale(11/float64(img.Bounds().Dx()), 11/float64(img.Bounds().Dy()))
		opts.GeoM.Translate(float64(x), 165)
		scale.DrawScaled(dst, img, &opts)
		listText(dst, fmt.Sprint(n), image.Rect(x+12, 164, x+36, 177), 7, cream, true)
	}
}
func drawHDArrow(dst *ebiten.Image, box image.Rectangle, up, pressed bool) {
	uilib.DrawHDButton(dst, box, "", pressed, 1)
	x, y := scale.Scale(float32(box.Min.X+box.Max.X)/2), scale.Scale(float32(box.Min.Y+box.Max.Y)/2)
	d := float32(9)
	if up {
		d = -d
	}
	for _, sign := range []float32{-1, 1} {
		vector.StrokeLine(dst, x+sign*14, y-d, x, y+d, 4, gold, true)
	}
}
