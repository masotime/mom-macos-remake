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
	"github.com/kazzmir/master-of-magic/game/magic/music"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/terrain"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/game/magic/unitview"
	"github.com/kazzmir/master-of-magic/game/magic/util"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

const FoundingTicks = 252

// Use the site itself, even if the player is looking at the other plane
// when the queued event runs. A new road leaves the underlying tile intact.
func (g *Game) foundingTerrain(town *city.City) terrain.TerrainType {
	world := g.GetMap(town.Plane)
	if world == nil {
		return terrain.Grass
	}
	if world.HasVolcano(town.X, town.Y) {
		return terrain.Volcano
	}
	return world.GetTile(town.X, town.Y).Tile.TerrainType()
}

// PrepareFounding loads the house and the crew before the music starts.
// Otherwise their first appearances at ticks 51 and 122 block the draw loop.
func PrepareFounding(cache *util.ImageCache, town *city.City) {
	if town.GetOutpostHouses() > 0 {
		cityview.OutpostDwelling(town.Race, 0)
	}
	unitview.FounderFrame(cache, town.Race, town.GetBanner(), 0)
}

func (g *Game) foundSettlement(yield coroutine.YieldFunc, town *city.City) {
	tick := 0
	naming := false
	start := g.Counter
	// Keep the landscape, wagon and crew local to this ceremony.
	images := util.MakeImageCache(g.Cache)
	ground := g.foundingTerrain(town)
	PrepareFounding(&images, town)
	g.Music.PushSong(music.SongNewOutpost)
	defer g.Music.PopSong()
	g.PushDrawer(func(dst *ebiten.Image) {
		t := tick
		if naming {
			t = FoundingTicks + int(g.Counter-start)
		}
		DrawFounding(dst, &images, town, ground, t)
	})
	defer g.PopDrawer()
	for ; tick < FoundingTicks; tick++ {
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

func DrawFounding(dst *ebiten.Image, cache *util.ImageCache, town *city.City, ground terrain.TerrainType, tick int) {
	t := float64(tick)
	land := skin.FoundingLandscape(cache, town.Plane, ground)
	sun := color.NRGBA{255, 182, 92, 255}
	if town.Plane == data.PlaneMyrror {
		sun = color.NRGBA{255, 141, 171, 255}
	}
	skin.Cover(dst, land, image.Rect(0, 0, 320, 200), 1)
	foundingWeather(dst, town.Plane, ground, t)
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
	// The traveler emerges through the rear of the covered wagon.
	if tick < 144 {
		// Contents of the cart stay behind the canvas until they emerge
		// at its open rear, even through small gaps beside the driver.
		rear := image.Rect(scale.Scale(133), 0, dst.Bounds().Max.X, dst.Bounds().Max.Y)
		plantStandard(dst.SubImage(rear).(*ebiten.Image), cache, town, tick)
	}
	drawCaravan(dst, cache, town, tick)
	if tick >= 144 {
		plantStandard(dst, cache, town, tick)
	}
	if n >= 3 {
		buildDwelling(dst, town, 2, 77, 145, 76, t-111)
	}
	for j := range 41 {
		seed := float64(j) * 45.7
		life := math.Mod(t*.0035+seed*.08, 1)
		x := 152 + 145*math.Cos(seed) + life*14
		y := 144 + 18*math.Cos(seed*5) - life*36
		skin.Spark(dst, x, y, .48+.32*math.Sin(seed*4), sun, sceneEase(40, 180, t)*math.Sin(math.Pi*life))
	}
	b := sceneEase(178, 207, t)
	skin.CaptionShade(dst, 136, float32(b))
	text := float32(b * (1 - sceneEase(228, 252, t)))
	skin.Center(dst, "A new outpost", image.Rect(44, 154, 276, 179), 16, skin.Gold, text)
	skin.Center(dst, fmt.Sprintf("%v  ·  %d settlers  ·  %v", town.Race, town.Population, town.Plane), image.Rect(21, 178, 299, 194), 8.8, skin.Cream, text)
	skin.Fill(dst, image.Rect(0, 0, 320, 200), color.NRGBA{2, 6, 17, 255}, float32(1-sceneEase(0, 15, t)))
}

// The waterline and craters follow the two paintings. Derive all motion
// from the frame number so that the studio can scrub in either direction.
func foundingWeather(dst *ebiten.Image, plane data.Plane, ground terrain.TerrainType, t float64) {
	switch ground {
	case terrain.Volcano:
		x, y := 219., 28.
		if plane == data.PlaneMyrror {
			x, y = 257, 34
		}
		fire := color.NRGBA{255, 98, 26, 255}
		skin.Glow(dst, x, y, 32, 17, fire, .29+.13*math.Sin(.12*t)+.09*math.Sin(.23*t))
		for i := range 21 {
			a := float64(i) * 2.4
			u := math.Mod(t/60+a, 1)
			px := x + u*(8+7*math.Cos(a))
			py := y - u*(1.48-u)*(14+8*math.Sin(a))
			skin.Glow(dst, px, py, .55, .8, fire, 1.3*math.Sin(math.Pi*u))
		}
	case terrain.River:
		for i := range 42 {
			a := float64(i) * 2.4
			u := math.Mod(t/69+a, 1)
			// The bright band in the foreground curves around the island.
			x := 52 + float64(i)*4.35 - u*3
			y := 86 + 2.2*math.Sin(a*9) - .00036*(x-146)*(x-146)
			skin.Glow(dst, x, y, 2.5, .42, skin.Cream, .85*math.Pow(math.Sin(math.Pi*u), 4))
		}
	case terrain.Tundra:
		for i := range 105 {
			a := float64(i) * 2.4
			u := math.Mod(t/(206+50*math.Cos(a))+a, 1)
			x := math.Mod(137*float64(i), 356) - 37 + 38*u + 2.7*math.Cos(11*u+a)
			y := 160 * u
			r := .51 + .26*math.Sin(a*3)
			skin.Mist(dst, x, y, r, r*1.4, skin.Cream, math.Sin(math.Pi*u))
		}
	case terrain.Swamp, terrain.Desert:
		y, tint := 76., color.NRGBA{205, 233, 236, 255}
		if ground == terrain.Desert {
			y, tint = 86, color.NRGBA{255, 213, 152, 255}
			if plane == data.PlaneMyrror {
				tint = color.NRGBA{227, 173, 241, 255}
			}
		}
		for i := range 11 {
			a := float64(i) * 2.4
			u := math.Mod(t/275+a, 1)
			x := float64(i)*30 + 44*(u-.5)
			skin.Mist(dst, x, y+7*math.Sin(a), 52, 3.6+2*math.Cos(a), tint, .37*math.Sin(math.Pi*u))
		}
	}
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
func caravanPosition(tick int) (x, y, path, turn float64) {
	t := float64(tick)
	path = min(1, t/78)
	turn = sceneEase(70, 122, t)
	return 139 + 25*path - turn*32, 220 - 83*path - turn*9, path, turn
}

// FoundingDetail follows the real wagon in the preview's inspection window,
// then shifts toward the settler without changing the main composition.
func FoundingDetail(tick int) image.Rectangle {
	x, y, _, turn := caravanPosition(tick)
	walk := sceneEase(125, 170, float64(tick))
	cx := int(math.Round(x + 4*turn + 17*walk))
	cy := min(184, int(math.Round(y-11+4*turn+5*walk)))
	return image.Rect(cx-31, cy-16, cx+31, cy+16)
}

func drawCaravan(dst *ebiten.Image, cache *util.ImageCache, town *city.City, tick int) {
	settler := &units.OverworldUnit{Unit: units.GetSettlerUnit(town.Race), Banner: town.GetBanner()}
	t := float64(tick)
	x, y, path, turn := caravanPosition(tick)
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

const (
	crewAppears   = 122
	beginPlant    = 170
	standardLands = 182
)

type arrival struct {
	x, foot, tipX, tipY, poleX, base float64
	frame                            int
}

func arrivalAt(tick int) arrival {
	t := float64(tick)
	walk := min(1, max(0, (t-crewAppears)/(beginPlant-crewAppears)))
	step := sceneEase(125, 139, t)
	x := 135 + 25*walk
	y := 125 + 3*step + 6*walk - 1.2*math.Sin(math.Pi*step)
	frame := (max(0, tick-crewAppears) / 3) % 8
	if tick >= beginPlant {
		frame = min(15, 8+(tick-beginPlant)/3)
	}
	// The hand is 0.59 m ahead of the feet at 5.2 logical units per m.
	// A short lift precedes the downstroke. Once planted the post never
	// moves, even as the traveler relaxes and the name editor opens.
	lift := 1.1 + 1.34*sceneEase(beginPlant, 176, t) - 2.44*sceneEase(176, standardLands, t)
	// Pivot about the palm to clear the low wagon canopy.
	dx, dy := math.Sincos(1.49 * (1 - sceneEase(126, 151, t)))
	handX, handY := x+3.07, y-4.7-lift
	return arrival{
		x: x - 1.4*sceneEase(186, 197, t), foot: y, frame: frame,
		tipX: handX - 12.3*dx, tipY: handY - 12.3*dy,
		poleX: handX + 4.7*dx, base: handY + 4.7*dy,
	}
}

func plantStandard(dst *ebiten.Image, cache *util.ImageCache, town *city.City, tick int) {
	if tick < crewAppears {
		return
	}
	p := arrivalAt(tick)
	frame := unitview.FounderFrame(cache, town.Race, town.GetBanner(), p.frame)
	if frame == nil {
		return
	}
	t := float64(tick)
	step := sceneEase(126, 139, t)
	skin.Mist(dst, p.x, p.foot, 6.6, 1.69, groundShadow, .87*step)
	skin.Mist(dst, p.poleX+1.9, p.foot, 4, 1.21, groundShadow, .56*step)
	// The reference point in the orthographic atlas is (88,144).
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-88, -144)
	op.GeoM.Scale(.114, .114)
	op.GeoM.Translate(p.x, p.foot)
	op.GeoM = scale.ScaleGeom(op.GeoM)
	if town.Plane == data.PlaneMyrror {
		op.ColorScale.Scale(.92, .83, 1, 1)
	}
	dst.DrawImage(frame, &op)

	x0, y0 := scale.Scale2(float32(p.poleX), float32(p.base))
	x1, y1 := scale.Scale2(float32(p.tipX), float32(p.tipY))
	pole := scale.Scale(float32(.41))
	vector.StrokeLine(dst, x0, y0, x1, y1, pole*1.6, color.NRGBA{56, 29, 12, 255}, true)
	vector.StrokeLine(dst, x0-pole*.2, y0, x1-pole*.2, y1, pole*.52, skin.Gold, true)
	vector.FillCircle(dst, x1, y1, pole*1.44, skin.Brass, true)
	vector.FillCircle(dst, x1-.34*pole, y1-.52*pole, pole*.69, skin.Cream, true)
	// Carry the flag furled along the shaft until it is planted.
	open := sceneEase(standardLands, 201, t)
	if open < 1 {
		dx, dy := x0-x1, y0-y1
		vector.StrokeLine(dst, x1+.06*dx, y1+.06*dy, x1+.31*dx, y1+.31*dy, pole*float32(3.6-2.6*open), unitview.BannerCloth(town.GetBanner()), true)
	}
	if width := int(scale.Scale(8.4 * open)); width > 0 {
		left, up := int(x1+.36*pole), int(y1+pole)
		setup.DrawBannerCloth(dst, image.Rect(left, up, left+width, up+scale.Scale(6)), town.GetBanner(), uint64(tick))
	}

	age := (t - standardLands) / 16
	if age >= 0 && age < 1 {
		for j := range 15 {
			a := float64(j) * 2.39996
			x := p.poleX + math.Cos(a)*age*5
			y := p.base - age*(1-age)*(4+6*math.Sin(a*3))
			skin.Mist(dst, x, y, .72+1.5*age, .61+age, skin.Cream, .46*(1-age))
		}
	}
}
