package cityview

import (
	"image"
	"image/color"
	"math"
	"slices"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/cityview/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

type citySprite hdart.Plot

type cityPaintings struct {
	meadow *ebiten.Image
	glow   *ebiten.Image
	paths  *ebiten.Image
}

var readPainting = hdart.Read

var cityArt = sync.OnceValue(func() *cityPaintings {
	assets := &cityPaintings{}
	if meadow := readPainting("valley"); meadow != nil {
		assets.meadow = ebiten.NewImageFromImage(meadow)
		assets.paths = ebiten.NewImageFromImage(cityPaths())
	}

	// A feathered spot for contact shadows, chimney smoke and the forge light.
	glow := image.NewAlpha(image.Rect(0, 0, 64, 64))
	for y := range 64 {
		for x := range 64 {
			d := math.Hypot(float64(x)-31.5, float64(y)-31.5) / 32
			edge := max(0, 1-d*d)
			glow.SetAlpha(x, y, color.Alpha{A: uint8(255 * edge * edge)})
		}
	}
	assets.glow = ebiten.NewImageFromImage(glow)
	return assets
})

func replacement(index int) *citySprite {
	if !scale.HD {
		return nil
	}
	return (*citySprite)(hdart.Scene(index))
}

// The hit mask samples the same source rectangle and lower-left anchor as
// drawing. Exclude soft shadows and sparks from the clickable silhouette.
func (s *citySprite) contains(cursor, anchor image.Point) bool {
	size := s.Size.Mul(int(scale.ScaleAmount))
	offset := cursor.Sub(anchor).Add(image.Pt(0, size.Y))
	if !offset.In(image.Rectangle{Max: size}) {
		return false
	}
	src := s.Mask.Bounds().Size()
	return s.Mask.AlphaAt((offset.X*2+1)*src.X/(size.X*2), (offset.Y*2+1)*src.Y/(size.Y*2)).A >= 128
}

func drawArt(dst, src *ebiten.Image, opts ebiten.DrawImageOptions, x, y, w, h float64) {
	var transform ebiten.GeoM
	transform.Scale(w/float64(src.Bounds().Dx()), h/float64(src.Bounds().Dy()))
	transform.Translate(x, y)
	transform.Concat(opts.GeoM)
	opts.GeoM = transform
	opts.Filter = ebiten.FilterLinear
	scale.DrawScaled(dst, src, &opts)
}

// opts places the bottom left of the plot. The moving details inherit all
// fades (building completion, hover and window transitions) from the parent.
func (s *citySprite) draw(dst *ebiten.Image, opts ebiten.DrawImageOptions, tick uint64) {
	w, h := float64(s.Size.X), float64(s.Size.Y)
	spot := func(x, y, sx, sy float64, r, g, b, a float32) {
		light := opts
		light.ColorScale.Scale(r*a, g*a, b*a, a)
		drawArt(dst, cityArt().glow, light, x-sx/2, y-sy/2, sx, sy)
	}
	spot(w*.57, -h*.07, w*1.42, h*.35, .07, .055, .025, .58)
	drawArt(dst, s.Art, opts, 0, -h, w, h)
	if s.Ritual {
		t := float64(tick) * .09
		spot(.5*w, -5.8, 11, 10, 1, .32, .035, float32(.46+.13*math.Sin(t*2.1)+.12*math.Cos(t*4.2)))
		for i := range 10 {
			phase := float64(i) * 1.11
			life := math.Mod(t*.39+phase, 1)
			spot(.5*w+2.05*math.Cos(phase+t*.24), -6.3-8*life, .5, .8, 1, .82, .34, float32(math.Sin(life*math.Pi)))
		}
	}
	if !s.Forge {
		return
	}

	// Flame and chimney coordinates are relative to the painted Smithy.
	t := float64(tick) / 60
	flicker := math.Sin(17*t) + .67*math.Sin(29*t+.6) + .22*math.Sin(39*t)
	x, y := w*.479, -h*.258
	spot(x, y, 12, 10, 1, .34, .02, float32(.36+.14*flicker))
	for i := range 5 {
		phase := float64(i) * 1.74
		height := 2.4 + .65*math.Sin(11*t+phase) + .4*math.Cos(21*t+phase)
		spot(x+float64(i-2)*.83+.24*math.Sin(t*9+phase), y+.5-height*.4, 1.48, height, 1, .89, .24, .84)
		life := math.Mod(.86*t+phase, 1)
		spot(x+1.64*math.Cos(phase)+life*math.Sin(9*t+phase), y-3.7*life, .31, .52, 1, .83, .37, float32(1-life))
	}
	for i := range 7 {
		life := math.Mod(t*.51+float64(i)/7, 1)
		radius := 1.4 + life*5.6
		smokeX := w*.247 + life*6 + life*math.Sin(5*life+2.3*t)
		spot(smokeX, -h*.95-life*9, radius, radius*1.28, .84, .84, .8, float32(.29*(1-life)))
	}
}

// Draw a construction preview in the same box used by the original UI.
func drawPreview(dst *ebiten.Image, index int, x, y float64, tick uint64) bool {
	return drawProjectPreview(dst, index, x, y, 27, tick)
}

func drawProjectPreview(dst *ebiten.Image, index int, x, y, height float64, tick uint64) bool {
	s := replacement(index)
	if s == nil {
		return false
	}
	var opts ebiten.DrawImageOptions
	k := min(38/float64(s.Size.X), height/float64(s.Size.Y))
	opts.GeoM.Scale(k, k)
	opts.GeoM.Translate(x-float64(s.Size.X)*k/2, y+float64(s.Size.Y)*k/2)
	s.draw(dst, opts, tick)
	return true
}

// Prefer a legal city layout in which the tall replacements can be seen
// clearly. In crowded cities this still accepts the best available layout.
func occlusionCost(layout []*building.Rect) int {
	var plots []image.Rectangle
	cost := 0
	for _, r := range layout {
		point := makeRectComputePoint(r)
		for _, b := range r.Buildings {
			sprite := replacement(GetBuildingIndex(b.Building))
			if sprite == nil {
				continue
			}
			p := point(b.Area.Min.X, b.Area.Min.Y)
			box := image.Rect(p.X, p.Y-sprite.Size.Y, p.X+sprite.Size.X, p.Y)
			if box.Max.X > 206 || box.Min.Y < -18 {
				cost += 500
			}
			for _, q := range plots {
				overlap := box.Intersect(q)
				cost += overlap.Dx() * overlap.Dy()
			}
			plots = append(plots, box)
		}
	}
	return cost
}

// Trees and houses are purely decorative. Avoid covering entrances.
func clearDoorways(slots []BuildingSlot) []BuildingSlot {
	var fronts []image.Rectangle
	for _, s := range slots {
		if s.Building >= building.BuildingLast {
			continue
		}
		if sprite := replacement(GetBuildingIndex(s.Building)); sprite != nil {
			p := s.Point
			fronts = append(fronts, image.Rect(p.X+3, p.Y-9, p.X+sprite.Size.X-3, p.Y))
		}
	}
	return slices.DeleteFunc(slots, func(s BuildingSlot) bool {
		if s.Building < building.BuildingLast {
			return false
		}
		sprite := replacement(GetBuildingIndex(s.Building))
		if sprite == nil {
			return false
		}
		p := s.Point
		box := image.Rect(p.X, p.Y-sprite.Size.Y, p.X+sprite.Size.X, p.Y)
		if box.Max.X > 206 {
			return true
		}
		for _, f := range fronts {
			if p.Y >= f.Max.Y && box.Overlaps(f) {
				return true
			}
		}
		return false
	})
}

// BattleDwelling uses the same architecture as the city view. The combat
// model determines the house position and selects one of five variations.
func BattleDwelling(race data.Race, variant int) *ebiten.Image {
	key := 25 + variant
	switch race.HouseType() {
	case data.HouseTypeHut:
		key = 35 + variant
	case data.HouseTypeTree:
		key = [...]int{30, 31, -10, -11, -12}[variant]
	}
	if sprite := replacement(key); sprite != nil {
		return sprite.Art
	}
	return nil
}

// OutpostDwelling uses residential buildings throughout. The battle
// scenery also contains windmills, temples and groups of houses.
func OutpostDwelling(race data.Race, n int) *ebiten.Image {
	variant := 25 + n%5
	switch race.HouseType() {
	case data.HouseTypeTree:
		variant = 30 + n%5
	case data.HouseTypeHut:
		variant = [...]int{35, 37, 38, 39}[n%4]
	}
	if sprite := replacement(variant); sprite != nil {
		return sprite.Art
	}
	return nil
}

// BattleFortress keeps the silhouette shared by the city and siege views.
func BattleFortress() *ebiten.Image {
	return replacement(building.BuildingFortress.Index()).Art
}
