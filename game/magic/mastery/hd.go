package mastery

import (
	_ "embed"
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/setup"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

//go:embed spiral.kage
var spiralSource []byte

//go:embed globe.kage
var globeSource []byte

func shader(src []byte) func() *ebiten.Shader {
	return sync.OnceValue(func() *ebiten.Shader {
		effect, err := ebiten.NewShader(src)
		if err != nil {
			panic(err)
		}
		return effect
	})
}

var spiral = shader(spiralSource)
var globe = shader(globeSource)

func smooth(x float64) float64 {
	x = min(1, max(0, x))
	return x * x * (3 - 2*x)
}

func cover(dst, src *ebiten.Image) {
	box, b := dst.Bounds(), src.Bounds()
	s := max(float64(box.Dx())/float64(b.Dx()), float64(box.Dy())/float64(b.Dy()))
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-.5*float64(b.Dx()), -.5*float64(b.Dy()))
	op.GeoM.Scale(s, s)
	op.GeoM.Translate(float64(box.Dx())*.5, float64(box.Dy())*.5)
	dst.DrawImage(src, &op)
}

func current(dst *ebiten.Image, tick uint64, center, radii [2]float32, tint [3]float32, intensity, beacon float32) {
	if intensity <= 0 {
		return
	}
	op := ebiten.DrawRectShaderOptions{Blend: ebiten.BlendLighter, Uniforms: map[string]any{
		"Time": float32(tick) / 60, "Focus": center[:], "Radius": radii[:], "Glow": tint[:], "Intensity": intensity, "Beacon": beacon,
	}}
	dst.DrawRectShader(dst.Bounds().Dx(), dst.Bounds().Dy(), spiral(), &op)
}

func caption(dst *ebiten.Image, box image.Rectangle, label string, size float64, c color.NRGBA, a float32) {
	skin.Center(dst, label, box.Add(image.Pt(0, 1)), size, color.NRGBA{0, 3, 10, 245}, a)
	skin.Center(dst, label, box, size, c, a)
}

// Reuse one smooth ramp for the lower edge of both paintings.
var dusk = sync.OnceValue(func() *ebiten.Image {
	ramp := image.NewNRGBA(image.Rect(0, 0, 1, 256))
	for i := range 256 {
		ramp.SetNRGBA(0, i, color.NRGBA{0, 5, 17, uint8(math.Round(255 * smooth(float64(i)/255)))})
	}
	return ebiten.NewImageFromImage(ramp)
})

func nightfall(dst *ebiten.Image, from, to int, strength float32) {
	opts := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	opts.GeoM.Scale(float64(dst.Bounds().Dx()), float64(to-from)/256)
	opts.GeoM.Translate(0, float64(from))
	opts.ColorScale.ScaleAlpha(strength)
	dst.DrawImage(dusk(), &opts)
}

func drawWarning(dst *ebiten.Image, name string, ticks uint64) {
	cover(dst, skin.Spire())
	w, h := float32(dst.Bounds().Dx()), float32(dst.Bounds().Dy())
	t := float64(ticks)
	glow := float32(smooth(t / 90))
	progress := float32(smooth(t / 184))
	rx, ry := w*(.045+.26*progress), h*(.031+.117*progress)
	current(dst, ticks, [2]float32{w * .5, h * .203}, [2]float32{rx, ry},
		[3]float32{1.24, .58, .128}, glow*.99, (.476-.203)*h/ry)
	skin.Motes(dst, image.Pt(int(w*.5), int(h*.478)), int(w*.109), int(h*.285), t, skin.Gold, glow)
	nightfall(dst, int(h*.58), int(h), .97)
	a := float32(smooth(t / 36))
	caption(dst, image.Rect(27, 145, 339, 163), name+" has begun casting", 10.2, skin.Cream, a)
	caption(dst, image.Rect(12, 161, 354, 191), "Spell of Mastery", 21, skin.Gold, a)
}

// The orbit follows the existing opening, rival and closing animation
// boundaries. Individual frames interpolate at simulation tick frequency.
func drawVortex(dst *ebiten.Image, caster data.WizardBase, losers []data.WizardBase, index, mode int, tick uint64, progress float64) {
	cover(dst, skin.Chamber())
	w, h := float32(dst.Bounds().Dx()), float32(dst.Bounds().Dy())
	energy := float32(1)
	if mode == 0 {
		energy = float32(smooth(progress))
	}
	if mode == 2 {
		energy = float32(1 - smooth(progress))
	}
	current(dst, tick, [2]float32{.56 * w, .39 * h}, [2]float32{h * (.085 + .424*energy), h * (.054 + .325*energy)},
		[3]float32{.22, .69, 1.15}, 1.18*energy, 0)
	skin.Motes(dst, image.Pt(int(w*.56), int(h*.807)), int(w*.52), int(h*.619), float64(tick), color.NRGBA{60, 215, 255, 255}, energy)
	skin.Orb(dst, skin.Wizard(int(caster)), casterCenter, casterRadius, tick, 1)
	if mode != 1 || index < 0 || index >= len(losers) {
		return
	}
	center, size := orbit(index, progress)
	if size >= 3 {
		skin.Orb(dst, skin.Wizard(int(losers[index])), center, size, tick, 1)
	}
	skin.Motes(dst, image.Pt(scale.Scale(center.X), scale.Scale(center.Y+size)), scale.Scale(size*3+13), scale.Scale(size*2+32), float64(tick)*1.94, skin.Gold, float32(math.Sin(progress*math.Pi)))
}

// Leave the caster and the room's upper arches clear even when a rival
// approaches from the reverse side of the ellipse.
var casterCenter = image.Pt(52, 140)

const casterRadius = 32

func orbit(index int, progress float64) (image.Point, int) {
	t := smooth(progress)
	angle := t*math.Pi*2.12 - 1.15 + float64(index)*math.Pi
	center := image.Pt(205+int(99*(1-t)*math.Cos(angle)), 81+int(43*(1-t)*math.Sin(angle)))
	radius := int(math.Round(29 * (1 - smooth((progress-.36)/.64))))
	return center, radius
}

// Reign is populated only for a campaign ending. The textures hold this
// game's terrain on both planes, with no fog, city labels or army markers.
type Reign struct {
	Worlds [2]*ebiten.Image
	Name   string
	Human  bool
	Title  string
}

// The public film preview has no campaign or plane textures. Use the
// winning wizard's default name and the same animated sky as a live game.
func previewReign(base data.WizardBase) *Reign {
	s := &Reign{Human: true}
	for _, slot := range setup.DefaultWizardSlots() {
		if slot.Base == base {
			s.Name = slot.Name
			break
		}
	}
	return s
}

func (s *Reign) draw(dst *ebiten.Image, wizard data.WizardBase, tick uint64, opacity float32) {
	cover(dst, skin.Firmament())
	w, h := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	time := float64(tick)
	skin.Motes(dst, image.Pt(int(w*.5), int(h*.786)), int(.77*w), int(.655*h), time*.55, skin.Gold, .85)
	for i, terrain := range s.Worlds {
		k := float32(smooth((time - 10 - 22*float64(i)) / 95))
		if k <= 0 || terrain == nil {
			continue
		}
		side := float64(i*2 - 1)
		radius := h * (.139 + .044*float64(k))
		x := w * (.5 + side*(.266+.024*(1-float64(k))))
		y := h * (.426 + .01*math.Sin(time*.025+side))
		rim := []float32{.21, .72, 1}
		if i == 1 {
			rim = []float32{.91, .43, 1}
		}
		op := ebiten.DrawRectShaderOptions{
			Images: [4]*ebiten.Image{terrain},
			Uniforms: map[string]any{
				"Center": []float32{float32(x), float32(y)}, "Radius": float32(radius),
				"Phase": float32(.00069*time + .235*float64(i)),
				"Rim":   rim, "Light": []float32{float32(-.76 * side), -.46, .79}, "Opacity": k,
			},
		}
		size := terrain.Bounds().Size()
		op.GeoM.Scale(radius*2.65/float64(size.X), radius*2.65/float64(size.Y))
		op.GeoM.Translate(x-radius*1.325, y-radius*1.325)
		dst.DrawRectShader(size.X, size.Y, globe(), &op)
		lx := int(x / scale.ScaleAmount)
		caption(dst, image.Rect(lx-42, 132, lx+42, 146), []string{"Arcanus", "Myrror"}[i], 9, skin.Cream, k)
	}
	skin.Orb(dst, skin.Wizard(int(wizard)), image.Pt(183, 82), 40, tick, 1)
	caption(dst, image.Rect(127, 128, 239, 146), s.Name, 12, skin.Gold, 1)
	result := "Defeat"
	if s.Human {
		result = "Victory"
	}
	nightfall(dst, int(h*.694), int(h), .94)
	a := float32(smooth((time - 42) / 55))
	caption(dst, image.Rect(97, 7, 269, 32), result, 15, skin.Cream, a)
	title := s.Title
	if title == "" {
		title = "Master of Magic"
	}
	caption(dst, image.Rect(16, 155, 350, 190), title, 21, skin.Gold, a)
	if opacity < 1 {
		dstFill := color.NRGBA{0, 0, 0, uint8((1 - max(0, opacity)) * 255)}
		vector.FillRect(dst, 0, 0, float32(w), float32(h), dstFill, false)
	}
}
