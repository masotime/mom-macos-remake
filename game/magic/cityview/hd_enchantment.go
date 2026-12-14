package cityview

import (
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	citylib "github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

func landPlate(name string) func() *ebiten.Image {
	return sync.OnceValue(func() *ebiten.Image {
		return ebiten.NewImageFromImage(readPainting(name))
	})
}

// Same priority and plot coordinates as the city model. Paths, shoreline,
// water, buildings, alternate skies and spell markers remain separate layers.
var enchantedGround = [...]func() *ebiten.Image{
	landPlate("blight"), landPlate("skyrealm"), landPlate("wither"), landPlate("flourish"),
}

func drawGround(dst *ebiten.Image, g ebiten.GeoM, variant int, myrror bool, alpha float32, tick uint64) {
	op := ebiten.DrawImageOptions{GeoM: g}
	op.ColorScale.ScaleAlpha(alpha)
	plate := cityArt().meadow
	if variant >= 0 && variant < len(enchantedGround) {
		plate = enchantedGround[variant]()
		if myrror {
			op.ColorScale.Scale(.68, .71, 1.17, 1)
		}
	} else if myrror {
		plate = moonlitLandscape()
	}
	drawArt(dst, plate, op, 0, 0, 206, 96)
	if variant == 1 {
		// Wisps travel at different speeds under the edges of the island.
		x, y := g.Apply(0, 0)
		for j := range 5 {
			f := float64(j)
			left := x - 32 + f*55 + 8*math.Sin(.008*float64(tick)+f)
			bottom := y + 14 + 1.8*math.Cos(.014*float64(tick)+f)
			skin.Atmosphere(dst, skin.CloudBank, left, bottom, left+51, bottom, 9, f, tick, .38*alpha)
		}
	}
}

func drawHorizon(dst *ebiten.Image, g ebiten.GeoM, key int, alpha float32, tick uint64) {
	switch key {
	case 93, 113:
		drawDaybreak(dst, g, alpha, tick)
	case 91, 111, 92, 112:
		x, y := g.Apply(0, 26)
		kind := skin.ShadowSky
		if key == 92 || key == 112 {
			kind = skin.Rift
		}
		moon := 0.
		if key > 100 {
			moon = 1
		}
		skin.Atmosphere(dst, kind, x, y, x+206, y, 26, moon, tick, alpha)
	}
}

func haunted(dst *ebiten.Image, g ebiten.GeoM, slots []BuildingSlot, tick uint64, alpha float32) {
	for _, slot := range slots {
		if !slot.Building.IsReligious() || slot.IsRubble {
			continue
		}
		building := replacement(GetBuildingIndex(slot.Building))
		if building == nil {
			continue
		}
		op := ebiten.DrawImageOptions{GeoM: g}
		x, y := float64(slot.Point.X)+.5*float64(building.Size.X), 18+float64(slot.Point.Y)-.73*float64(building.Size.Y)
		y += math.Sin(float64(tick)*.043+x) * 1.2
		op.ColorScale.Scale(.38, .08, .53, 1)
		op.ColorScale.ScaleAlpha(.95 * alpha)
		drawArt(dst, cityArt().glow, op, x-18, y-17, 36, 36)
		op.ColorScale.Reset()
		op.ColorScale.ScaleAlpha(alpha * .85)
		drawArt(dst, skin.Symbol(data.CityEnchantmentEvilPresence.Name()), op, x-9, y-9, 18, 18)
	}
}

func drawCityEffects(dst *ebiten.Image, g ebiten.GeoM, enchantments []citylib.Enchantment, tick uint64, alpha float32) {
	// Always paint both ribbons below the nine foreground charms, even
	// when their names interleave in the sorted list on the city panel.
	for _, e := range enchantments {
		kind, height := skin.Firewall, 16.
		switch e.Enchantment {
		case data.CityEnchantmentWallOfDarkness:
			kind, height = skin.ShadowWall, 22
		case data.CityEnchantmentWallOfFire:
		default:
			continue
		}
		x, y := g.Apply(0, 96)
		for j := range 10 {
			skin.Atmosphere(dst, kind, x+20.6*float64(j), y, x+20.6*float64(j+1), y, height, float64(j), tick, alpha*.89)
		}
	}
	for _, e := range enchantments {
		off := e.Enchantment.IconOffset()
		if off <= 0 {
			continue
		}
		op := ebiten.DrawImageOptions{GeoM: g}
		op.ColorScale.ScaleAlpha(alpha)
		drawArt(dst, skin.Symbol(e.Enchantment.Name()), op, float64(off), 81.5, 14, 14)
	}
}
