package cityview

import (
	_ "embed"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/building"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

//go:embed raising.kage
var raisingSource []byte

var raisingShader = sync.OnceValue(func() *ebiten.Shader {
	s, err := ebiten.NewShader(raisingSource)
	if err != nil {
		panic(err)
	}
	return s
})

const settledTick = 104

func isRising(slot BuildingSlot, b building.Building, tick uint64) bool {
	return b != building.BuildingNone && b == slot.Building && !slot.IsRubble && tick < settledTick
}

type raisingSite struct {
	x, y, w, h float64
	circle     bool
	tick       uint64
}

func (s *raisingSite) uniforms(pass float32) map[string]any {
	circle := float32(0)
	if s.circle {
		circle = 1
	}
	return map[string]any{
		"Pass": pass, "Frame": float32(s.tick), "Arcane": circle,
		"Site": []float32{float32(s.x), float32(s.y), float32(s.w), float32(s.h)},
	}
}

// Build inside the original plot's alpha mask, at its usual depth. Returning
// to the normal drawing path brings back moving details like forge sparks.
func (s *citySprite) raise(dst *ebiten.Image, opts ebiten.DrawImageOptions, tick uint64, b building.Building, x, y float64) *raisingSite {
	w, h := float64(s.Size.X), float64(s.Size.Y)
	site := &raisingSite{x, y, w, h, b == building.BuildingSummoningCircle || b == building.BuildingFortress, tick}
	if tick >= 78 {
		s.draw(dst, opts, tick)
		return site
	}
	// The ground shadow appears before the first course of stone.
	shadow := opts
	a := float32(min(1, float64(tick)/12) * .58)
	shadow.ColorScale.Scale(.07*a, .055*a, .025*a, a)
	drawArt(dst, cityArt().glow, shadow, -w*.14, -h*.245, w*1.42, h*.35)
	src := s.Art.Bounds()
	var op ebiten.DrawRectShaderOptions
	op.Images[0] = s.Art
	op.GeoM.Scale(w/float64(src.Dx()), h/float64(src.Dy()))
	op.GeoM.Translate(0, -h)
	op.GeoM.Concat(opts.GeoM)
	op.GeoM = scale.ScaleGeom(op.GeoM)
	op.ColorScale = opts.ColorScale
	op.Uniforms = site.uniforms(0)
	dst.DrawRectShader(src.Dx(), src.Dy(), raisingShader(), &op)
	return site
}

// Cast light over nearby roofs, even when the new plot is behind a tower.
// Both town views already clip the destination to their street scene.
func (s *raisingSite) light(dst *ebiten.Image, base ebiten.GeoM, a float32) {
	var op ebiten.DrawRectShaderOptions
	op.GeoM = scale.ScaleGeom(base)
	op.Uniforms = s.uniforms(1)
	op.ColorScale.ScaleAlpha(a)
	dst.DrawRectShader(206, 96, raisingShader(), &op)
}

// The same tower for every unseen return, with no town layout or map data.
func drawDistantFortress(dst *ebiten.Image, base ebiten.GeoM, tick uint64, alpha float32) {
	var field ebiten.DrawImageOptions
	field.GeoM = base
	field.ColorScale.Scale(.16*alpha, .29*alpha, .5*alpha, alpha)
	drawArt(dst, cityArt().meadow, field, 0, 0, 206, 96)
	tower := *replacement(building.BuildingFortress.Index())
	tower.Size = tower.Size.Mul(2)
	x, y := float64(103-tower.Size.X/2), 93.
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(x, y)
	op.GeoM.Concat(base)
	op.ColorScale.ScaleAlpha(alpha)
	if tick < settledTick {
		site := tower.raise(dst, op, tick, building.BuildingFortress, x, y)
		site.light(dst, base, alpha)
	} else {
		tower.draw(dst, op, tick)
	}
}
