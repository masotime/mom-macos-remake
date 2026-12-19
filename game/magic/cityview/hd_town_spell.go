package cityview

import (
	"context"
	_ "embed"
	"image"
	"maps"
	"slices"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/fonts"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/util"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

// TownSpellCue is the first tick of the effect and its sound, after the
// window has opened on the undisturbed town.
const TownSpellCue = 22

// TownSpellSettled is the first tick entirely on the persistent cityscape.
const TownSpellSettled = TownSpellCue + 192

// TownSpell holds the two cityscapes of a completed cast. No game action
// depends on watching the animation or on the number of frames rendered.
type TownSpell struct {
	Before, After *city.City
	Name          string
	Building      building.Building
	Origin        image.Rectangle // visible map tile in logical coordinates, if on screen
	HideResidents bool            // do not disclose the population of an unscouted outpost
}

// TownSnapshot isolates the mutable sets used to lay out and paint a city.
func TownSnapshot(c *city.City) *city.City {
	view := *c
	view.Buildings = c.Buildings.Clone()
	view.Enchantments = c.Enchantments.Clone()
	return &view
}

func (s *TownSpell) MakeView(cache *lbx.LbxCache, caption string) (*ui.UI, context.Context, error) {
	return makeBuildingView(cache, s.After, nil, s.Building, s.After.String(), caption, s)
}

//go:embed town_spell.kage
var townSource []byte

var townShader = sync.OnceValue(func() *ebiten.Shader {
	shader, err := ebiten.NewShader(townSource)
	if err != nil {
		panic(err)
	}
	return shader
})

// Effect numbers are local to town_spell.kage. Ward colors follow the
// repelled realm, even though all five wards are cast with Sorcery.
type townEffect struct {
	mode  float32
	light uint32
}

var townEffects = map[string]townEffect{
	"Wall of Fire":     {1, 0xff4608},
	"Wall of Darkness": {2, 0x8f4cff},
	"Heavenly Light":   {3, 0xffd477},
	"Chaos Rift":       {4, 0xff3614},
	"Gaia's Blessing":  {5, 0x83ff50},
	"Stream of Life":   {6, 0x52e7ff},
	"Cloud of Shadow":  {7, 0xb47aff},
	"Nature's Eye":     {8, 0x82ffd4},
	"Consecration":     {9, 0xffec9a},
	"Life Ward":        {10, 0xfff1ae},
	"Sorcery Ward":     {10, 0x459aff},
	"Nature Ward":      {10, 0x54ec77},
	"Death Ward":       {10, 0xb374ff},
	"Chaos Ward":       {10, 0xff4222},
	"Cursed Lands":     {11, 0xbd64ff},
	"Famine":           {12, 0xf3ac46},
	"Pestilence":       {13, 0xaad349},
	"Evil Presence":    {14, 0xb771ff},
	"Prosperity":       {15, 0xffb524},
	"Inspirations":     {16, 0xff8535},
	"Flying Fortress":  {17, 0xacdfff},
	"Astral Gate":      {18, 0x88bfff},
	"Earth Gate":       {18, 0x6df7ac},
	"Summoning Circle": {19, 0x41d5ff},
	"Dark Rituals":     {20, 0xe848af},
	"Altar of Battle":  {21, 0xff9a36},
	"Move Fortress":    {22, 0x82ceff},
	"Wall of Stone":    {23, 0xffbe69},
	"Earthquake":       {24, 0xe69656},
}

// TownSpellNames supplies the studio's searchable list, including the five
// protected realms that share a single Spell Ward entry in the spell table.
func TownSpellNames() []string { return slices.Sorted(maps.Keys(townEffects)) }

type townRenderer struct {
	*TownSpell
	earlier, later []BuildingSlot
	focus          [2]float32
	old, current   *ebiten.Image
}

func (s *TownSpell) renderer() *townRenderer {
	r := &townRenderer{TownSpell: s, focus: [2]float32{.5, .62}}
	// Solve one layout. A second packing pass would move every roof at
	// once as the new building appeared or a block collapsed.
	if s.Name == "Earthquake" {
		r.earlier = scoutBuildings(s.Before, !s.HideResidents)
		r.later = slices.Clone(r.earlier)
		for i, slot := range r.later {
			if s.Before.Outpost || (s.Before.Buildings.Contains(slot.Building) && !s.After.Buildings.Contains(slot.Building)) {
				r.later[i].IsRubble = true
				r.later[i].RubbleIndex = i % 4
			}
		}
		return r
	}
	r.later = scoutBuildings(s.After, !s.HideResidents)
	for _, slot := range r.later {
		if slot.Building == s.Building {
			if sprite := replacement(GetBuildingIndex(slot.Building)); sprite != nil {
				r.focus[0] = (float32(slot.Point.X) + .5*float32(sprite.Size.X)) / 206
				r.focus[1] = (float32(slot.Point.Y+18) - .38*float32(sprite.Size.Y)) / 96
			}
			continue
		}
		// Moving a fortress also moves the summoning circle.
		if s.After.Buildings.Contains(slot.Building) && !s.Before.Buildings.Contains(slot.Building) {
			continue
		}
		r.earlier = append(r.earlier, slot)
	}
	return r
}

func (r *townRenderer) hover(area image.Rectangle) building.Building {
	point := image.Pt(inputmanager.MousePosition()).Sub(area.Min)
	for i := len(r.later) - 1; i >= 0; i-- {
		slot := r.later[i]
		name := getBuildingName(r.After.BuildingInfo, slot.Building)
		if name == "" || name == "?" {
			continue
		}
		index := GetBuildingIndex(slot.Building)
		if slot.IsRubble {
			index = 105 + slot.RubbleIndex
		}
		sprite := replacement(index)
		if sprite != nil && sprite.contains(point, image.Pt(scale.Scale(slot.Point.X), scale.Scale(slot.Point.Y+18))) {
			return slot.Building
		}
	}
	return building.BuildingNone
}

// Open from the town if it is on screen. A report from another plane
// opens in place rather than pointing at an unrelated square.
func (r *townRenderer) opening(screen *ebiten.Image, tick uint64, alpha float32) bool {
	const steps = 9
	if tick >= steps {
		return false
	}
	source := r.Origin
	if source.Empty() {
		source = image.Rect(150, 90, 170, 108)
	}
	dest := image.Rect(49, 24, 271, 174)
	step := steps*steps - int(steps-tick)*int(steps-tick)
	move := func(a, b image.Point) image.Point {
		return a.Add(b.Sub(a).Mul(step).Div(steps * steps))
	}
	box := image.Rectangle{Min: move(source.Min, dest.Min), Max: move(source.Max, dest.Max)}
	skin.Fill(screen, box, skin.Field, .66*alpha)
	skin.Outline(screen, box, skin.Gold, alpha)
	skin.Outline(screen, box.Inset(1), skin.Brass, alpha)
	return true
}

func (r *townRenderer) draw(screen *ebiten.Image, tick uint64, cache *util.ImageCache, f *fonts.CityViewFonts, p *player.Player, alpha float32) {
	area := scale.ScaleRect(image.Rect(57, 50, 263, 146))
	view := screen.SubImage(area).(*ebiten.Image)
	var base ebiten.GeoM
	base.Translate(57, 50)
	const none = building.BuildingNone
	frame := tick - min(tick, uint64(TownSpellCue))
	if tick < TownSpellCue {
		drawCityScape(view, r.Before, r.earlier, none, 0, none, tick, cache, f, p, base, alpha)
		return
	}
	if tick >= TownSpellSettled {
		// Leave the live water, ribbons, and plot captions running while
		// the player inspects the result. No more offscreen rendering.
		r.old, r.current = nil, nil
		drawCityScape(view, r.After, r.later, r.hover(area), 0, none, frame, cache, f, p, base, alpha)
		return
	}
	if r.old == nil || r.old.Bounds().Size() != area.Size() {
		r.old = ebiten.NewImage(area.Dx(), area.Dy())
		r.current = ebiten.NewImage(area.Dx(), area.Dy())
	}
	r.old.Clear()
	r.current.Clear()
	drawCityScape(r.old, r.Before, r.earlier, none, 0, none, tick, cache, f, p, ebiten.GeoM{}, 1)
	drawCityScape(r.current, r.After, r.later, none, 0, r.Building, frame, cache, f, p, ebiten.GeoM{}, 1)
	effect := townEffects[r.Name]
	rgb := effect.light
	var op ebiten.DrawRectShaderOptions
	op.Images[0], op.Images[1] = r.old, r.current
	op.GeoM.Translate(float64(area.Min.X), float64(area.Min.Y))
	op.ColorScale.ScaleAlpha(alpha)
	op.Uniforms = map[string]any{
		"Time":  float32(frame) / 60,
		"Mode":  effect.mode,
		"Focus": r.focus[:],
		"Hue":   []float32{float32(rgb>>16) / 255, float32(rgb>>8&255) / 255, float32(rgb&255) / 255},
	}
	view.DrawRectShader(area.Dx(), area.Dy(), townShader(), &op)
}
