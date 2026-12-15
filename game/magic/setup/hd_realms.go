package setup

import (
	_ "embed"
	"image"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/units"
)

func raceRect(i int, myrror bool) image.Rectangle {
	x := 122
	if myrror {
		x += 95
	}
	y := 40 + i*17
	return image.Rect(x, y, x+91, y+16)
}

func (s *NewWizardScreen) hdRaces(ui *uilib.UI, elements []*uilib.UIElement, first, second []data.Race) {
	unlocked := s.CustomWizard.RetortEnabled(data.RetortMyrran)
	// The order of the two lists also determines the input handlers.
	for i, el := range elements {
		myrror := i >= len(first)
		var race data.Race
		row := i
		if myrror {
			row -= len(first)
			race = second[row]
		} else {
			race = first[i]
		}
		el.Rect = raceRect(row, myrror)
		settlers := units.GetSettlerUnit(race)
		pic := skin.PortraitFor(settlers.LbxFile, settlers.Index)
		el.Draw = func(e *uilib.UIElement, dst *ebiten.Image) {
			area := e.Rect
			skin.Inset(dst, area, hover(area), .94)
			alpha := float32(1)
			if myrror && !unlocked {
				alpha = .61
			}
			x, y := area.Min.X, area.Min.Y
			skin.Icon(dst, pic, x+1, y+1, 14, alpha)
			skin.Text(dst, race.String(), image.Rect(x+19, y, area.Max.X-3, area.Max.Y), 8.5, skin.Cream, alpha)
		}
	}
	s.hdWizard(ui, "Select Race", func(dst *ebiten.Image) {
		skin.Center(dst, "Arcanus", image.Rect(122, 25, 213, 39), 9.5, skin.Gold, 1)
		skin.Center(dst, "Myrror", image.Rect(217, 25, 308, 39), 9.5, skin.Gold, 1)
		if !unlocked {
			skin.Center(dst, "Requires the Myrran ability", image.Rect(217, 128, 308, 142), 7, skin.Quiet, 1)
		}
	})
}

//go:embed banner.kage
var bannerSource []byte

var bannerShader = sync.OnceValue(func() *ebiten.Shader {
	shader, err := ebiten.NewShader(bannerSource)
	if err != nil {
		panic(err)
	}
	return shader
})

func bannerRect(i int) image.Rectangle {
	y := 29 + i*33
	return image.Rect(124, y, 307, y+30)
}

func drawBanner(dst *ebiten.Image, r image.Rectangle, b data.BannerType, tick uint64) {
	skin.Inset(dst, r, hover(r), .9)
	x, y := r.Min.X, r.Min.Y
	box := scale.ScaleRect(image.Rect(x+14, y+2, x+94, y+28))
	pole := float32(box.Min.X)
	vector.StrokeLine(dst, pole, float32(box.Min.Y+6), pole, float32(box.Max.Y), 5, skin.Brass, true)
	vector.FillCircle(dst, pole, float32(box.Min.Y+6), 8, skin.Gold, true)
	DrawBannerCloth(dst, box, b, tick)
	name := b.String()
	skin.Center(dst, strings.ToUpper(name[:1])+name[1:], image.Rect(x+100, y, x+179, r.Max.Y), 10.5, skin.Cream, 1)
}

// DrawBannerCloth paints the selected standard in output pixels. The
// founding scene raises this same cloth on the settlement's flagpole.
func DrawBannerCloth(dst *ebiten.Image, box image.Rectangle, b data.BannerType, tick uint64) {
	col := b.Color()
	op := ebiten.DrawRectShaderOptions{Uniforms: map[string]any{
		"Origin": []float32{float32(box.Min.X), float32(box.Min.Y)}, "Size": []float32{float32(box.Dx()), float32(box.Dy())},
		"Time": float32(tick%7200)/60 + float32(b)*1.1,
		"Dye":  []float32{float32(col.R) / 160, float32(col.G) / 160, float32(col.B) / 160},
	}}
	op.GeoM.Translate(float64(box.Min.X), float64(box.Min.Y))
	dst.DrawRectShader(box.Dx(), box.Dy(), bannerShader(), &op)
}
