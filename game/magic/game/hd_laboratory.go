package game

import (
	_ "embed"
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/cinema"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/spellbook"
)

//go:embed hd_column.kage
var columnSource []byte
var columnShader = sync.OnceValue(func() *ebiten.Shader {
	p, err := ebiten.NewShader(columnSource)
	if err != nil {
		panic(err)
	}
	return p
})

func sceneEase(start, end, tick float64) float64 {
	t := min(1, max(0, (tick-start)/(end-start)))
	return t * t * (3 - 2*t)
}

func labStar(dst *ebiten.Image, x, y, r float64, tint color.NRGBA, strength float64) {
	skin.Spark(dst, x, y, r, tint, strength)
	skin.Glow(dst, x, y, r*4.8, r*.34, skin.Cream, strength)
	skin.Glow(dst, x, y, r*.34, r*5.1, skin.Cream, strength)
}

func watcher(realm data.MagicType) *ebiten.Image {
	if realm == data.LifeMagic {
		return skin.Watcher()
	}
	return skin.Familiar(realm)
}

// Laboratory owns the selected take. Its lifetime ends at the book reveal
// or when the studio changes scenes. Warm the textures before starting cue 40.
type Laboratory struct {
	actor    *cinema.Actor
	familiar data.MagicType
}

func PrepareDiscovery(base data.WizardBase, realm data.MagicType) (*Laboratory, error) {
	skin.Laboratory()
	skin.Lectern()
	watcher(realm)
	columnShader()
	actor, err := cinema.Open(cinema.Study, base)
	if err != nil {
		return nil, err
	}
	return &Laboratory{actor: actor, familiar: realm}, nil
}

func (lab *Laboratory) Close() {
	if lab != nil {
		lab.actor.Close()
	}
}

type invocation struct {
	dst                   *ebiten.Image
	realm                 data.MagicType
	t, power, rise, flare float64
	color                 color.NRGBA
}

// The chords are about 26.6 frames apart. Follow the gentle pulses of
// the strings, open up with the rising harp, then bloom over the brass.
func discoveryLight(tick int, power float64) float64 {
	frame := float64(tick)
	beat := .5 + .5*math.Cos(2*math.Pi*frame/26.6)
	build := sceneEase(159, DiscoveryPeak, frame)
	rush := sceneEase(DiscoveryClimb, DiscoveryTicks-10, frame)
	accent := math.Exp(-math.Pow((frame-DiscoveryPeak)/10, 2))
	return .08 + .28*build + (.33+.16*build)*beat + .46*rush + (.35+.29*power)*accent
}

// The floor line, figure scale and source of the column are registered
// in the original 320 by 200 coordinate space. Every effect is a function
// of the requested frame, including the particles and weather.
func (lab *Laboratory) Draw(dst *ebiten.Image, s DiscoverySkip, sp spellbook.Spell, tick int) {
	pose := s.pose(tick)
	t := float64(pose - DiscoveryFade)
	stage := image.Rect(0, 0, 320, 200)
	skin.Image(dst, skin.Laboratory(), stage, 1)
	if pose < DiscoveryFade || s.fromMap {
		DiscoveryBlackout(dst, pose)
		return
	}
	rise := sceneEase(-10, 37, t)
	power := float64(sp.Rarity) / float64(spellbook.SpellRarityVeryRare)
	flare := discoveryLight(pose, power)
	c := invocation{dst, sp.Magic, t, power, rise, flare, skin.SpellLight(sp.Magic)}
	skin.Fill(dst, stage, color.NRGBA{3, 5, 24, 255}, float32(.32-.08*flare))
	c.lightRoom()
	skin.Mist(dst, 109, 175, 49, 7, groundShadow, .78)
	skin.Mist(dst, 171, 185, 33, 6, groundShadow, 1)
	skin.Mist(dst, 210, 182, 15, 3, groundShadow, .82)
	c.armillary(false)
	c.cast(lab.actor.At(pose))
	skin.Image(dst, skin.Lectern(), image.Rect(147, 126, 195, 187), 1)
	c.charm()
	c.armillary(true)
	skin.Glow(dst, 171, 137, 58, 32, c.color, rise*(.59+.21*flare))
	skin.Glow(dst, 171, 136, 19, 5, skin.Cream, rise*(.63+.26*flare))
	skin.Glow(dst, 171, 163, 6, 6, c.color, .48+.23*flare)
	c.stars()
	c.weather()
	c.companion(lab.familiar)
	// The blackout stays on the beat even when a click shortened the shot.
	fade := sceneEase(0, 13, t) * (1 - sceneEase(DiscoveryTicks-10, DiscoveryTicks-1, float64(tick)))
	skin.Fill(dst, stage, color.NRGBA{A: 255}, float32(1-fade))
}

func (c invocation) lightRoom() {
	dst, t, hue := c.dst, c.t, c.color
	warm := color.NRGBA{255, 153, 50, 255}
	for i, p := range []image.Point{{43, 90}, {286, 77}, {300, 72}, {312, 71}} {
		skin.Glow(dst, float64(p.X), float64(p.Y), 22, 26, warm, .21+.045*math.Cos(t*.27+float64(i)*13))
	}
	lit := c.rise * (.78 + .08*math.Cos(t*.16) + .23*c.flare)
	if c.realm == data.DeathMagic {
		skin.Mist(dst, 172, 98, 268, 194, color.NRGBA{6, 1, 15, 255}, .91)
		lit *= .7
	}
	// Narrow highlights drift over the lancets and the stone beneath the book.
	skin.Glow(dst, 171, 62, 138, 202, hue, .55*lit)
	skin.Glow(dst, 160, 167, 114, 39, hue, .72*lit)
	skin.Glow(dst, 173, 172, 79, 22, skin.Cream, .29*lit)
	skin.Glow(dst, 80, 60, 42, 92, hue, .23*lit)
	skin.Glow(dst, 243, 59, 46, 105, hue, .25*lit)
	for i := range 9 {
		a := t*.015 + float64(i)*2*math.Pi/9
		skin.Glow(dst, 169+69*math.Sin(a), 167+17*math.Cos(a), 21, 6, hue, .14*lit)
	}
}

// Trace a second caster on the far side of the book. The reflections
// phase in from the windows, facing inwards. Only the caster casts a shadow.
func (c invocation) cast(figure *ebiten.Image, handX, handY float64) {
	dst, t := c.dst, c.t
	if c.realm == data.SorceryMagic {
		for i := range 1 + int(math.Round(3*c.power)) {
			// Three waves, with the last reflections converging on the crest.
			u := math.Mod(t-float64(i)*13, 150) / 142
			if u <= 0 || u >= 1 {
				continue
			}
			h := math.Sin(math.Pi * u)
			dir := 1. - 2*float64(i%2)
			x := 171 + dir*(82-21*h+34*float64(i%2)+27*float64(i/2))
			size := 82 - 9*float64(i) + 4*h
			y := 169 - 7*h - 5*float64(i)
			alpha := (1.1 - float64(i)*.17) * h * h * (.82 + .18*math.Sin(u*14))
			skin.Glow(dst, x, y-.49*size, 42, 70, c.color, alpha*.31)
			op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear, Blend: ebiten.BlendLighter}
			op.GeoM.Translate(-float64(figure.Bounds().Dx())/2, -float64(figure.Bounds().Dy()))
			k := size / float64(figure.Bounds().Dy())
			op.GeoM.Scale(-dir*k, k)
			op.GeoM.Translate(x, y)
			op.GeoM = scale.ScaleGeom(op.GeoM)
			op.ColorScale.Scale(.36, .86, 1.46, 1)
			op.ColorScale.ScaleAlpha(float32(alpha))
			dst.DrawImage(figure, &op)
		}
	}
	// The 96-unit aperture includes margin for the train and blowing hair.
	// Follow the projected palm all the way from the open book to the crest.
	const x, y, side = 65, 82, 96
	cinema.Contact(dst, figure, x, y, side, side, .67)
	skin.Image(dst, figure, image.Rect(x, y, x+side, y+side), 1)
	hx, hy := x+side*handX, y+side*handY
	skin.Glow(dst, hx, (hy+156)*.5, 21, 61, c.color, c.rise*(.37+.18*c.flare))
	// Suspend the light just clear of the fingertips. An opaque core at
	// the projection itself would erase the moving fingers on the accent.
	labStar(dst, hx+.18, hy-1.64, .83+.39*c.flare, c.color, .46+c.flare*.31)
}

func (c invocation) companion(familiar data.MagicType) {
	dst, t := c.dst, c.t
	skin.Glow(dst, 210, 173, 23, 17, c.color, .32)
	src := watcher(familiar)
	wid, h := float64(src.Bounds().Dx()), float64(src.Bounds().Dy())
	y := 183.
	if familiar == data.SorceryMagic {
		y -= 4 + 2*math.Sin(t*.107)
	}
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-wid/2, -h)
	if familiar != data.LifeMagic && familiar != data.SorceryMagic {
		op.GeoM.Scale(-1, 1)
	}
	k := 19 / max(wid, h)
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(211, y)
	op.GeoM = scale.ScaleGeom(op.GeoM)
	dst.DrawImage(src, &op)
	skin.Glow(dst, 204, y-10, 14, 12, c.color, .23+.22*c.flare)
}

func (c invocation) charm() {
	op := ebiten.DrawRectShaderOptions{Uniforms: map[string]any{
		"PixelScale": float32(scale.ScaleAmount), "Clock": float32(c.t / 60), "School": float32(c.realm), "Power": float32(c.power),
		"Rise": float32(c.rise), "Resonance": float32(c.flare),
	}}
	op.GeoM.Translate(scale.Scale(81.), 0)
	c.dst.DrawRectShader(scale.Scale(180), scale.Scale(146), columnShader(), &op)
}

// Two helical streams at different depths. More valuable spells have
// additional fast outer satellites and larger, longer starbursts.
func (c invocation) stars() {
	// Accelerate the trails during the harp glissando. Integrating the
	// extra speed keeps each particle on its original path.
	rush := max(0, c.t+DiscoveryFade-DiscoveryClimb)
	flight := c.t + .0057*rush*rush
	for i := 0; i < 76+int(54*c.power); i++ {
		s := float64(i) * 2.399963
		z := math.Mod(.010*flight+.0012*flight*math.Sin(s*3.17)+float64(i)*.618034, 1)
		if z > c.rise {
			continue
		}
		phi := 6.1*z + 1.719*s + flight*.044
		r := (9 + 23*z + 6*c.power) * (.83 + .19*math.Sin(s*4.15))
		if i%6 == 0 {
			r += 2 + 6*c.power
		}
		x := 171 + r*math.Cos(phi)
		y := 136 - 139*z + math.Sin(phi)*r*.22
		amp := (.77 + .31*math.Sin(phi)) * (.66 + .34*math.Sin(s*3+c.t*.18)) * (1 + .27*c.flare)
		if i%5 == 0 {
			labStar(c.dst, x, y, 1.37+.63*math.Cos(s*11)+.37*c.power, skin.Gold, amp*1.37)
		} else {
			skin.Spark(c.dst, x, y, .86+.43*math.Cos(s*2), c.color, amp*1.27)
		}
	}
}

func (c invocation) ray(x, y, tx, ty, w float64, col color.NRGBA, alpha float64) {
	col.A = uint8(max(0, min(255, alpha*255)))
	vector.StrokeLine(c.dst, scale.Scale(float32(x)), scale.Scale(float32(y)), scale.Scale(float32(tx)), scale.Scale(float32(ty)), scale.Scale(float32(w)), col, true)
}

func (c invocation) weather() {
	switch c.realm {
	case data.NatureMagic:
		c.squall()
	case data.ChaosMagic:
		c.cinders()
	case data.DeathMagic:
		c.miasma()
	case data.LifeMagic:
		c.sunrise()
	case data.SorceryMagic:
		c.prism()
	}
}
