package game

import (
	_ "embed"
	"encoding/binary"
	"image"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

// The 5 schools share a timing track within each school. The spell's own
// illustration identifies the actual enchantment. Other tracks depict a
// particular physical event. The safety durations are the retail frame
// counts, in case an optional picture is missing from a data pack.
type ritualStyle struct {
	frames int
	tint   uint32
	sign   bool
}

var mapRituals = map[int]ritualStyle{
	0:  {12, 0x61ed68, true},  // Nature
	1:  {6, 0x35baff, true},   // Sorcery
	2:  {18, 0xff6217, true},  // Chaos
	3:  {12, 0xffdb72, true},  // Life
	4:  {12, 0xba6afd, true},  // Death
	6:  {35, 0xff5209, false}, // Fire Storm
	7:  {21, 0x9f54e9, false}, // Corruption
	8:  {20, 0x8cc564, true},  // Change Terrain
	9:  {12, 0xffc373, true},  // Disenchant Area / True
	10: {30, 0x6feaff, false}, // Ice Storm
	11: {24, 0xff600f, false}, // Raise Volcano
	12: {20, 0xac49ff, false}, // Call the Void
	13: {17, 0xd640ba, false}, // Warp Node
	14: {37, 0x9286ba, false}, // Black Wind
	44: {48, 0xffb937, true},  // Spell of Return
	45: {22, 0x8cffc1, true},  // Earth Lore
	46: {22, 0x80c6ff, true},  // Enchant Road
	53: {18, 0x68d0ff, true},  // Stasis
}

func mapCastFrames(cache *lbx.LbxCache, index int) int {
	// Use just the bitmap count in the header. Do not decode or upload
	// original effect frames while playing in HD.
	if cache != nil {
		if f, err := cache.GetLbxFile("specfx.lbx"); err == nil && index >= 0 && index < len(f.Data) {
			h := f.Data[index]
			if len(h) >= 8 {
				if count := int(binary.LittleEndian.Uint16(h[6:8])); count > 0 && count <= len(h)/4 {
					return count
				}
			}
		}
	}
	return max(1, mapRituals[index].frames)
}

//go:embed hd_ritual.kage
var ritualSource []byte

var ritualShader = sync.OnceValue(func() *ebiten.Shader {
	shader, err := ebiten.NewShader(ritualSource)
	if err != nil {
		panic(err)
	}
	return shader
})

func (game *Game) drawRitual(dst *ebiten.Image, tileX, tileY, index int, name string, tick, duration int, report *GameEventUnitSpell) {
	m := game.Model.CurrentMap()
	cam := game.hd.project(game.Camera, m.Height())
	x := cam.X + m.XDistance(cam.X, tileX)
	tile := game.hd.tileRect(cam, x, tileY)
	var world Overworld
	if report != nil {
		// The reported unit may be inside a named town. Highlight the ground
		// before drawing its occupants. Let the ring pass over the pointer.
		world = game.currentOverworld()
		center := tile.Min.Add(tile.Max).Div(2).Sub(game.hd.mapRect().Min)
		size := tile.Dy() - 4
		world.castMarker = bounds(center.X-size/2, center.Y-size/2, size, size)
		game.drawMapLayer(dst, &world, nil, game.HudUI)
	}
	// A modal may have taken over input while the spell was in flight.
	// Its backing map still owns the effect and the same camera transform.
	if game.hd.backdrop != nil {
		dst = game.hd.backdrop
	}
	field := dst.SubImage(game.hd.mapRect()).(*ebiten.Image)
	if report != nil {
		world.drawDetectedUnit(field, report, tile)
	}
	drawCastAura(field, tile, tick, duration, index, name)
}

func drawCastAura(dst *ebiten.Image, tile image.Rectangle, tick, duration, index int, name string) {
	if tick <= 0 || tick >= duration || tile.Empty() {
		return
	}
	style, ok := mapRituals[index]
	if !ok {
		return
	}
	p := float64(tick) / float64(duration)
	fade := min(1, p*7, (1-p)*6)
	unit := float64(tile.Dx())
	center := tile.Min.Add(tile.Max).Div(2)
	x, y := float64(center.X), float64(center.Y)
	rgb := style.tint
	// The local space spans six tile widths, including the headroom for
	// incoming hail. Work at the actual projected tile size at every zoom.
	var op ebiten.DrawRectShaderOptions
	op.GeoM.Scale(6*unit/256, 6*unit/256)
	op.GeoM.Translate(x-3*unit, y-3*unit)
	op.Uniforms = map[string]any{
		"Hue":  []float32{float32(rgb>>16) / 255, float32((rgb>>8)&255) / 255, float32(rgb&255) / 255},
		"Mode": float32(index), "Clock": float32(tick) / 60, "Life": float32(p), "Fade": float32(fade),
	}
	dst.DrawRectShader(256, 256, ritualShader(), &op)

	if style.sign {
		art := castingSign(name)
		if art == nil {
			return
		}
		rect := art.Bounds()
		var sign ebiten.DrawImageOptions
		sign.Filter = ebiten.FilterLinear
		sign.GeoM.Translate(-float64(rect.Dx())*.5, -float64(rect.Dy())*.5)
		k := unit * (.82 + .18*fade) / float64(max(rect.Dx(), rect.Dy()))
		sign.GeoM.Scale(k, k)
		sign.GeoM.Translate(x, y-unit*(.42+.24*p))
		sign.ColorScale.ScaleAlpha(float32(fade))
		dst.DrawImage(art, &sign)
	}
}

// Only transparent art belongs in the air above a tile. In the book these
// two transformations use their opaque roster portraits.
func castingSign(name string) *ebiten.Image {
	switch name {
	case "Floating Island":
		return skin.Arrival(units.FloatingIsland.Index)
	case "Lycanthropy":
		return skin.Arrival(units.WereWolf.Index)
	}
	return skin.Charm(name, nil)
}
