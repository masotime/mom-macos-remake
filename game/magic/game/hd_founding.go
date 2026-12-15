package game

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/cityview"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/game/magic/unitview"
	"github.com/kazzmir/master-of-magic/game/magic/util"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

const foundingTicks = 252

func (g *Game) foundSettlement(yield coroutine.YieldFunc, town *city.City) {
	tick := 0
	naming := false
	start := g.Counter
	// Keep the seven caravan poses local to this ceremony.
	images := util.MakeImageCache(g.Cache)
	g.PushDrawer(func(dst *ebiten.Image) {
		t := tick
		if naming {
			t = foundingTicks + int(g.Counter-start)
		}
		drawFounding(dst, &images, town, t)
	})
	defer g.PopDrawer()
	for ; tick < foundingTicks; tick++ {
		if yield() != nil {
			return
		}
		if inputmanager.DismissNotice() {
			break
		}
	}
	// The naming panel sits on top of the finished scene. Consume a skip
	// before giving the name field focus so it cannot accept the default.
	naming, start = true, g.Counter
	if yield() != nil {
		return
	}
	town.Name = g.doInput(yield, "Name your outpost", town.Name, 80, 146)
}

var groundShadow = color.NRGBA{24, 14, 28, 255}

func drawFounding(dst *ebiten.Image, cache *util.ImageCache, town *city.City, tick int) {
	t := float64(tick)
	land := skin.FirstLight
	sun := color.NRGBA{255, 182, 92, 255}
	if town.Plane == data.PlaneMyrror {
		land = skin.StrangeDawn
		sun = color.NRGBA{255, 141, 171, 255}
	}
	skin.Image(dst, land(), image.Rect(0, 0, 320, 200), 1)
	dawn := sceneEase(0, 141, t)
	skin.Fill(dst, image.Rect(0, 0, 320, 200), color.NRGBA{7, 13, 46, 255}, float32(.6*(1-dawn)))
	skin.Glow(dst, 83, 50, 117, 76, sun, .15+.5*math.Sin(dawn*math.Pi))
	// The rear house stands beyond the fork. Two more rise beside the
	// tracks as the wagon reaches the clearing (one per hundred settlers).
	n := town.GetOutpostHouses()
	if n >= 1 {
		buildDwelling(dst, town, 0, 132, 105, 47, t-50)
	}
	if n >= 2 {
		buildDwelling(dst, town, 1, 219, 132, 65, t-82)
	}
	drawCaravan(dst, cache, town, tick)
	if n >= 3 {
		buildDwelling(dst, town, 2, 77, 145, 76, t-111)
	}
	raiseStandard(dst, town.GetBanner(), tick)
	for j := range 41 {
		seed := float64(j) * 45.7
		life := math.Mod(t*.0035+seed*.08, 1)
		x := 152 + 145*math.Cos(seed) + life*14
		y := 144 + 18*math.Cos(seed*5) - life*36
		skin.Spark(dst, x, y, .48+.32*math.Sin(seed*4), sun, sceneEase(40, 180, t)*math.Sin(math.Pi*life))
	}
	b := sceneEase(134, 172, t)
	skin.CaptionShade(dst, 136, float32(b))
	text := float32(b * (1 - sceneEase(228, 252, t)))
	skin.Center(dst, "A new outpost", image.Rect(44, 154, 276, 179), 16, skin.Gold, text)
	skin.Center(dst, fmt.Sprintf("%v  ·  %d settlers  ·  %v", town.Race, town.Population, town.Plane), image.Rect(21, 178, 299, 194), 8.8, skin.Cream, text)
	skin.Fill(dst, image.Rect(0, 0, 320, 200), color.NRGBA{2, 6, 17, 255}, float32(1-sceneEase(0, 15, t)))
}

func buildDwelling(dst *ebiten.Image, town *city.City, index int, x, y, size, elapsed float64) {
	if elapsed <= 0 {
		return
	}
	house := cityview.OutpostDwelling(town.Race, index)
	if house == nil {
		return
	}
	progress := sceneEase(0, 52, elapsed)
	k := size / float64(max(house.Bounds().Dx(), house.Bounds().Dy()))
	w, h := float64(house.Bounds().Dx())*k, float64(house.Bounds().Dy())*k
	skin.Mist(dst, x+w*.16, y-h*.09, w*.83, h*.23, groundShadow, .81*progress)
	skin.Mist(dst, x, y-h*.064, w*.56, h*.125, groundShadow, .71*progress)
	// Build from the ground up without stretching the roof or foundations.
	// A short soft leading edge hides the unfinished courses behind dust.
	top := max(0, (progress*1.2-.2)*h)
	drawn := progress * 1.2 * h
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(x-w/2, y-h)
	op.GeoM = scale.ScaleGeom(op.GeoM)
	if town.Plane == data.PlaneMyrror {
		op.ColorScale.Scale(.87, .79, 1, 1)
	}
	if progress >= 1 {
		dst.DrawImage(house, &op)
		return
	}
	width := dst.Bounds().Dx()
	for i := range 13 {
		low := 0.
		if i > 0 {
			low = top + float64(i-1)*(drawn-top)/12
		}
		high := top + float64(i)*(drawn-top)/12
		rect := image.Rect(0, int(scale.Scale(y-high)), width, int(scale.Scale(y-low)))
		if !rect.Empty() {
			part := op
			part.ColorScale.ScaleAlpha(float32(13-i) / 13)
			dst.SubImage(rect).(*ebiten.Image).DrawImage(house, &part)
		}
	}
	haze := math.Sin(progress * math.Pi)
	for j := range 17 {
		u := float64(j) / 16
		px := x + (u-.5)*w*.96
		py := y - progress*h + math.Sin(elapsed*.18+u*9)*3
		skin.Mist(dst, px, py, 11, 10, skin.Cream, haze*.4)
		skin.Spark(dst, px, py+math.Cos(float64(j)*9+elapsed*.2)*7, .8, skin.Gold, haze)
	}
}

// Follow the ruts up to the fork and turn off the road. Use the same
// directional renders and gait as the founding race's tactical model.
func drawCaravan(dst *ebiten.Image, cache *util.ImageCache, town *city.City, tick int) {
	settler := &units.OverworldUnit{Unit: units.GetSettlerUnit(town.Race), Banner: town.GetBanner()}
	t := float64(tick)
	path := min(1, t/78)
	turn := sceneEase(70, 122, t)
	x := 139 + 25*path - turn*32
	y := 220 - 83*path - turn*9
	facing := units.FacingUp
	if turn > 0 {
		facing = units.FacingUpLeft
	}
	if turn > .62 {
		facing = units.FacingLeft
	}
	pose := 0
	if t < 122 || settler.Unit.Flying {
		pose = 1 + tick/4%6
	}
	wagon := unitview.FormationImage(cache, settler, facing, pose)
	if wagon == nil {
		return
	}
	w := 76 - 29*path - 4*turn
	k := w / float64(wagon.Bounds().Dx())
	skin.Mist(dst, x, y, w*.41, w*.125, groundShadow, .78)
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(x-w/2, y-.85*k*float64(wagon.Bounds().Dy()))
	op.GeoM = scale.ScaleGeom(op.GeoM)
	dst.DrawImage(wagon, &op)
}

func raiseStandard(dst *ebiten.Image, banner data.BannerType, tick int) {
	t := float64(tick)
	if t < 119 {
		return
	}
	rise := sceneEase(119, 159, t)
	x, y := scale.Scale(float32(166)), scale.Scale(float32(122))
	top := y - scale.Scale(float32(91*rise))
	pole := scale.Scale(float32(1))
	skin.Mist(dst, 166, 122, 16, 4, groundShadow, rise*.87)
	vector.StrokeLine(dst, x, y, x, top, pole*2.1, color.NRGBA{62, 26, 11, 255}, true)
	vector.StrokeLine(dst, x-pole*.4, y, x-pole*.4, top, pole*.8, skin.Gold, true)
	vector.FillCircle(dst, x, top, pole*1.82, skin.Brass, true)
	vector.FillCircle(dst, x-pole*.41, top-pole*.45, pole*.93, skin.Cream, true)
	lift := sceneEase(151, 205, t)
	if lift <= 0 {
		return
	}
	left := int(x + .7*pole)
	base := int(y - float32(33+57*lift)*pole)
	width := int(scale.Scale(65. * sceneEase(151, 168, t)))
	if width > 0 {
		setup.DrawBannerCloth(dst, image.Rect(left, base, left+width, base+int(pole*31)), banner, uint64(tick))
	}
	labStar(dst, 166, 31, 2.4, skin.Gold, math.Exp(-math.Pow((t-205)/14, 2)))
}
