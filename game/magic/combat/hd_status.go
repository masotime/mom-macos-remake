package combat

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
)

// The impact animation ends before the victim breaks free. Keep the
// remaining strength tied to the model, including partial damage.
func statusText(u *ArmyUnit) string {
	return statusLine(u, 3)
}

// The full list and its help are on the unit card. A title can accommodate
// three labels there, or one next to the battlefield. Keep web health first.
func statusLine(u *ArmyUnit, limit int) string {
	var labels []string
	if u.IsWebbed() {
		labels = append(labels, fmt.Sprintf("Web strength %d", u.WebHealth))
	} else {
		switch groundingStatus(u) {
		case data.UnitEnchantmentFlight:
			labels = append(labels, "Flight dispelled")
		case data.UnitCurseWeb:
			labels = append(labels, "Grounded by Web")
		}
	}
	if u.Unit != nil && u.Model != nil && u.gaze() {
		if ability, strength := u.shortRange(); strength == 0 {
			label := "Gazes inactive"
			switch ability {
			case data.AbilityDeathGaze:
				label = "Death Gaze inactive"
			case data.AbilityStoningGaze:
				label = "Stoning Gaze inactive"
			}
			labels = append(labels, label)
		}
	}
	for _, effect := range u.GetCurses() {
		switch effect {
		case data.UnitCurseWeb:
			continue
		case data.UnitCurseConfusion:
			if u.Model != nil && u.controller() != u.Team {
				labels = append(labels, "Confusion · "+u.orderLabel())
				continue
			}
		}
		labels = append(labels, skin.EffectLabel(effect))
	}
	if len(labels) > limit {
		return fmt.Sprintf("%s  +%d", strings.Join(labels[:limit], "  ·  "), len(labels)-limit)
	}
	return strings.Join(labels, "  ·  ")
}

func inspectionStatusBox(x, y int) image.Rectangle {
	return image.Rect(x, y+26, x+155, y+37)
}

func groundingStatus(u *ArmyUnit) data.UnitEnchantment {
	if u.Unit == nil || u.flightFlag() {
		return data.UnitEnchantmentNone
	}
	if u.retained.groundedBy != data.UnitEnchantmentNone {
		return u.retained.groundedBy
	}
	if u.HasCurse(data.UnitCurseWeb) && u.Unit.IsFlying() {
		return data.UnitCurseWeb
	}
	return data.UnitEnchantmentNone
}

func inspectionCurses(u *ArmyUnit) []data.UnitEnchantment {
	var effects []data.UnitEnchantment
	if u.IsWebbed() || groundingStatus(u) == data.UnitCurseWeb {
		effects = append(effects, data.UnitCurseWeb)
	}
	for _, e := range u.GetCurses() {
		if e != data.UnitCurseWeb {
			effects = append(effects, e)
		}
	}
	return effects
}

func inspectionStatusButton(layer ui.UILayer, box image.Rectangle, show func()) *ui.UIElement {
	hover := false
	open := func(*ui.UIElement) { show() }
	return &ui.UIElement{
		Layer: layer, Rect: box, LeftClick: open, RightClick: open,
		Inside:    func(*ui.UIElement, int, int) { hover = true },
		NotInside: func(*ui.UIElement) { hover = false },
		Draw: func(e *ui.UIElement, dst *ebiten.Image) {
			if hover {
				skin.Fill(dst, image.Rect(box.Min.X, box.Max.Y-1, box.Max.X, box.Max.Y), skin.Gold, .65)
			}
		},
	}
}

func drawInspectionStatus(dst *ebiten.Image, u *ArmyUnit, x, y int, a float32) {
	label := statusText(u)
	if hint := u.orderHint(); hint != "" {
		if label != "" {
			hint += "  ·  "
		}
		label = hint + label
	}
	if label != "" {
		skin.Text(dst, label, inspectionStatusBox(x, y), 7.5, skin.Gold, a)
	}
}

// Keep the web below eye level. The outer strands fasten to the ground
// and the inner rings rise and fall slightly with the trapped formation.
func (g radiance) binding(tick uint64, strength int) {
	const spokes = 10
	alpha := .65 + .35*math.Min(1, float64(strength)/12)
	point := func(ray, band float64) (float64, float64) {
		a := ray*math.Pi*2/spokes + .11
		r := 15.6 * band
		bow := .35 * math.Sin(.07*float64(tick)+2*a) * band * (1 - band)
		return r * math.Cos(a), .497*r*math.Sin(a) - 8.6*(1-band*band) + bow
	}
	strand := func(x, y, xx, yy float64, width float64) {
		g.beam(x, y, xx, yy, width+.26, luminous(color.NRGBA{12, 30, 57, 255}, .45*alpha))
		g.beam(x, y, xx, yy, width, luminous(color.NRGBA{220, 244, 255, 255}, .91*alpha))
	}
	for k := range spokes {
		j := float64(k)
		for n := range 4 {
			r := float64(n+1) / 4
			x, y := point(j, r-.25)
			u, v := point(j, r)
			strand(x, y, u, v, .196)
			if n < 3 {
				p, q := point(j+.5, r*.81)
				a, b := point(j+1, r)
				strand(u, v, p, q, .153)
				strand(p, q, a, b, .153)
			}
		}
		x, y := point(j, .75)
		g.at(x, y).orb(.34, luminous(color.NRGBA{249, 254, 255, 255}, .86*alpha))
	}
}

func (combat *CombatScreen) drawHDStatus(dst *ebiten.Image, u *ArmyUnit, opts ebiten.DrawImageOptions) {
	if !u.IsWebbed() && len(u.GetCurses()) == 0 {
		return
	}
	camera := scale.ScaleGeom(opts.GeoM)
	x, y := camera.Apply(0, 0)
	g := radiance{dst: dst, x: x, y: y, scale: scale.ScaleAmount * combat.CameraScale}
	if u.IsWebbed() {
		g.binding(combat.Counter, u.WebHealth)
	}
	// Icons are centered over their own company. The web is already
	// drawn at ground level and does not need a second marker.
	var marks []data.UnitEnchantment
	for _, curse := range u.GetCurses() {
		switch curse {
		case data.UnitCurseWeakness, data.UnitCurseVertigo, data.UnitCurseConfusion,
			data.UnitCurseShatter, data.UnitCurseMindStorm, data.UnitCurseBlackSleep,
			data.UnitCurseWarpCreatureMelee, data.UnitCurseWarpCreatureDefense, data.UnitCurseWarpCreatureResistance,
			data.UnitCursePossession, data.UnitCurseCreatureBinding:
			marks = append(marks, curse)
		}
	}
	if len(marks) == 0 {
		return
	}
	pitch := min(8.5, 29./float64(min(4, len(marks))))
	for i, curse := range marks {
		dx, dy := statusPosition(i, len(marks), pitch)
		p := g.at(dx, dy+.47*math.Sin(float64(combat.Counter)/13+dx*.17))
		p.orb(pitch*.51, color.NRGBA{8, 14, 29, 217})
		pic := skin.UnitEffect(curse)
		size := pic.Bounds().Size()
		k := pitch * .94 * g.scale / float64(max(size.X, size.Y))
		op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
		op.GeoM.Translate(-float64(size.X)/2, -float64(size.Y)/2)
		op.GeoM.Scale(k, k)
		op.GeoM.Translate(p.x, p.y)
		dst.DrawImage(pic, &op)
	}
}

// Four columns keep even a completely cursed company within one tile.
func statusPosition(i, n int, pitch float64) (float64, float64) {
	const cols = 4
	row := i / cols
	width := min(cols, n-row*cols)
	return (float64(i%cols) - float64(width-1)*.5) * pitch, -21 - float64(row)*pitch
}

// Tab locates the selected unit. Keep the miniature visible between the
// two shafts, with a moving chevron over the unit and a rim at its feet.
func (combat *CombatScreen) locateCompany(dst *ebiten.Image, points []image.Point, marks int) {
	x, y := (points[0].X+points[2].X)/2, (points[0].Y+points[2].Y)/2
	g := radiance{dst: dst, x: float64(x), y: float64(y), scale: scale.ScaleAmount * combat.CameraScale}
	t := float64(combat.Counter) / 60.
	hue := color.NRGBA{255, 197, 72, 255}
	white := color.NRGBA{255, 248, 195, 255}
	dark := color.NRGBA{38, 19, 8, 223}
	for i, p := range points {
		q := points[(i+1)%4]
		a, b := float64(p.X-x)/g.scale, float64(p.Y-y)/g.scale
		c, d := float64(q.X-x)/g.scale, float64(q.Y-y)/g.scale
		g.beam(a, b, c, d, 1.38, dark)
		g.beam(a, b, c, d, .81, hue)
		g.at(a, b).star(1.8, hue, t, .9)
	}
	// Raise the pointer over the last visible status row except near
	// the top edge where the two lit sides still identify the tile.
	y0 := max(-23.-8.5*float64((marks+3)/4)+1.3*math.Sin(t*5), -g.y/g.scale+8)
	for _, dir := range []float64{-1, 1} {
		for i := range 10 {
			u := float64(i) / 10
			g.beam(dir*(14+u), -1-40*u, dir*(14+u+.1), -5-40*u, 4, luminous(hue, .13*(1-u)))
			g.beam(dir*(14+u), -1-40*u, dir*(14+u+.1), -5-40*u, .44, luminous(white, .87*(1-u)))
		}
		if y0 < -14 {
			for _, stroke := range []struct {
				w float64
				c color.NRGBA
			}{{4, dark}, {2.6, hue}, {.9, white}} {
				g.beam(dir*6, y0-5, 0, y0, stroke.w, stroke.c)
			}
		}
	}
}
