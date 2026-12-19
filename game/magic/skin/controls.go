package skin

import (
	"image"
	"image/color"
	"math"
	"strconv"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/lib/font"
)

// Shared ink and controls for the centered, 320 by 200 logical canvas. All
// glyphs and strokes are rasterized at the final size, including thin rules.
var (
	Gold     = color.NRGBA{248, 199, 114, 255}
	Cream    = color.NRGBA{255, 241, 209, 255}
	Quiet    = color.NRGBA{177, 202, 193, 255}
	Ink      = color.NRGBA{64, 36, 24, 255}
	Brass    = color.NRGBA{185, 141, 75, 224}
	Field    = color.NRGBA{5, 24, 27, 237}
	Selected = color.NRGBA{31, 82, 80, 250}
	Positive = color.NRGBA{140, 224, 164, 255}
	Negative = color.NRGBA{255, 148, 116, 255}
)

// HealthColor runs red through amber and yellow to green. The same
// scale is used at every zoom, with length as a second cue.
func HealthColor(hp, capacity int) color.NRGBA {
	capacity = max(1, capacity)
	hp = max(0, min(capacity, hp))
	red := 255 - 203*max(0, 2*hp-capacity)/capacity
	green := 48 + 194*min(capacity, 2*hp)/capacity
	return color.NRGBA{uint8(red), uint8(green), 42, 255}
}

// HealthWidth keeps even one hit point visible in a narrow slot.
func HealthWidth(width, hp, capacity int) int {
	if hp <= 0 || width <= 0 || capacity <= 0 {
		return 0
	}
	return min(width, max(2, width*min(hp, capacity)/capacity))
}

func fade(c color.NRGBA, alpha float32) color.NRGBA {
	c.A = uint8(float32(c.A) * max(0, min(alpha, 1)))
	return c
}

func Fill(dst *ebiten.Image, box image.Rectangle, c color.NRGBA, alpha float32) {
	if box.Empty() || alpha <= 0 {
		return
	}
	r := scale.ScaleRect(box)
	vector.FillRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), fade(c, alpha), false)
}

func Line(dst *ebiten.Image, x, y, width int, alpha float32) {
	if width <= 0 || alpha <= 0 {
		return
	}
	vector.FillRect(dst, scale.Scale(float32(x)), scale.Scale(float32(y)), scale.Scale(float32(width)), 2, fade(Brass, alpha), false)
}

func Outline(dst *ebiten.Image, box image.Rectangle, c color.NRGBA, alpha float32) {
	if box.Empty() || alpha <= 0 {
		return
	}
	r := scale.ScaleRect(box)
	vector.StrokeRect(dst, float32(r.Min.X)+1, float32(r.Min.Y)+1, float32(r.Dx()-2), float32(r.Dy()-2), 2, fade(c, alpha), false)
}

func Inset(dst *ebiten.Image, box image.Rectangle, selected bool, alpha float32) {
	bg, edge := Field, Brass
	if selected {
		bg, edge = Selected, Gold
	}
	Fill(dst, box, bg, alpha)
	Outline(dst, box, edge, alpha)
}

func Image(dst, src *ebiten.Image, box image.Rectangle, alpha float32) {
	if src == nil || box.Empty() || alpha <= 0 {
		return
	}
	r := scale.ScaleRect(box)
	w, h := float64(src.Bounds().Dx()), float64(src.Bounds().Dy())
	k := min(float64(r.Dx())/w, float64(r.Dy())/h)
	op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(math.Round((float64(r.Min.X+r.Max.X)-w*k)/2), math.Round((float64(r.Min.Y+r.Max.Y)-h*k)/2))
	op.ColorScale.ScaleAlpha(alpha)
	dst.DrawImage(src, &op)
}

func Icon(dst, src *ebiten.Image, x, y, size int, alpha float32) {
	Image(dst, src, image.Rect(x, y, x+size, y+size), alpha)
}

func faceAt(size float64) *text.GoTextFace {
	f := &text.GoTextFace{Source: font.Alegreya(), Size: math.Round(scale.Scale(size))}
	f.SetVariation(text.MustParseTag("wght"), 600)
	return f
}

// A selected suggestion is replaced by the next typed character. Match
// the fitted label width, including names wider than the available box.
func NameEntry(dst *ebiten.Image, s string, box image.Rectangle, size float64, caret, selected bool) {
	if !selected || s == "" {
		Entry(dst, s, box, size, caret)
		return
	}
	r := scale.ScaleRect(box)
	w, _ := text.Measure(s, faceAt(size), 0)
	h := min(float32(r.Dy()), float32(scale.Scale(size)*1.35))
	y := (float32(r.Min.Y+r.Max.Y) - h) / 2
	vector.FillRect(dst, float32(r.Min.X)-4, y, min(float32(r.Dx()), float32(w))+8, h, Gold, false)
	Text(dst, s, box, size, Ink, 1)
}

// Text is left-aligned and Center uses the same box for centered labels.
// Fit long translated names uniformly instead of compressing their width.
// Draw an independent caret. Several fonts lack box-drawing glyphs.
func Entry(dst *ebiten.Image, s string, box image.Rectangle, size float64, caret bool) {
	Text(dst, s, box, size, Cream, 1)
	if !caret {
		return
	}
	r := scale.ScaleRect(box)
	w, _ := text.Measure(s, faceAt(size), 0)
	x := min(float32(r.Max.X-3), float32(r.Min.X)+float32(w)+3)
	h := float32(scale.Scale(size))
	center := float32(r.Min.Y+r.Max.Y) / 2
	vector.StrokeLine(dst, x, center-.45*h, x, center+.5*h, 2.5, Gold, true)
}

func Text(dst *ebiten.Image, s string, box image.Rectangle, size float64, c color.NRGBA, alpha float32) {
	label(dst, s, box, size, c, alpha, false)
}
func Center(dst *ebiten.Image, s string, box image.Rectangle, size float64, c color.NRGBA, alpha float32) {
	label(dst, s, box, size, c, alpha, true)
}
func label(dst *ebiten.Image, s string, box image.Rectangle, size float64, c color.NRGBA, alpha float32, center bool) {
	PixelLabel(dst, s, scale.ScaleRect(box), size, c, alpha, center)
}

// PixelLabel keeps the standard typography while allowing a scrolling
// view to move the label by a single output pixel. Size is in logical units.
func PixelLabel(dst *ebiten.Image, s string, r image.Rectangle, size float64, c color.NRGBA, alpha float32, center bool) {
	paintLabel(dst, s, r, size, c, color.NRGBA{}, alpha, center)
}

// OutlinedText uses a sub-logical-pixel rim for dark type on a dark panel.
func OutlinedText(dst *ebiten.Image, s string, box image.Rectangle, size float64, c, rim color.NRGBA, alpha float32) {
	paintLabel(dst, s, scale.ScaleRect(box), size, c, rim, alpha, false)
}

func paintLabel(dst *ebiten.Image, s string, r image.Rectangle, size float64, c, rim color.NRGBA, alpha float32, center bool) {
	if s == "" || r.Empty() || alpha <= 0 {
		return
	}
	face := faceAt(size)
	w, h := text.Measure(s, face, 0)
	k := min(1, float64(r.Dx())/max(w, 1))
	x := float64(r.Min.X)
	if center {
		x += (float64(r.Dx()) - w*k) / 2
	}
	var op text.DrawOptions
	op.Filter = ebiten.FilterLinear
	op.GeoM.Scale(k, k)
	op.GeoM.Translate(math.Round(x), math.Round((float64(r.Min.Y+r.Max.Y)-h*k)/2))
	if rim.A != 0 {
		radius := max(1, scale.Scale(.29))
		for i := range 8 {
			sin, cos := math.Sincos(float64(i) * math.Pi / 4)
			stroke := op
			stroke.ColorScale.ScaleWithColor(fade(rim, alpha))
			stroke.GeoM.Translate(radius*cos, radius*sin)
			text.Draw(dst, s, face, &stroke)
		}
	} else if c.R > 120 {
		shadow := op
		shadow.ColorScale.ScaleWithColor(fade(color.NRGBA{0, 0, 0, 185}, alpha))
		shadow.GeoM.Translate(1, 2)
		text.Draw(dst, s, face, &shadow)
	}
	op.ColorScale.ScaleWithColor(fade(c, alpha))
	text.Draw(dst, s, face, &op)
}

// LabelWidth returns a logical width for the same face and weight as Text.
func LabelWidth(value string, size float64) int {
	width, _ := text.Measure(value, faceAt(size), 0)
	return int(math.Ceil(scale.Unscale(width)))
}

// Lines uses the same font metrics as the actual draw, keeping hard breaks.
func Lines(value string, width int, size float64) []string {
	face := faceAt(size)
	var out []string
	for _, paragraph := range strings.Split(value, "\n") {
		line := ""
		for _, word := range strings.Fields(paragraph) {
			next := strings.TrimSpace(line + " " + word)
			w, _ := text.Measure(next, face, 0)
			if line != "" && w > float64(scale.Scale(width)) {
				out = append(out, line)
				line = word
			} else {
				line = next
			}
		}
		out = append(out, line)
	}
	return out
}

type Insignia int

const (
	Blade Insignia = iota
	Bow
	Armor
	Ward
	Heart
	Medal
	TowerShield
	Wings
	Staff
	Oak
	Alliance
	Charter
)

var badges = sync.OnceValue(func() [12]*ebiten.Image {
	src := sheet("orders")
	var out [12]*ebiten.Image
	for i := range out {
		x, y := i%4*362, i/4*362
		out[i] = src.SubImage(image.Rect(x, y, x+362, y+362)).(*ebiten.Image)
	}
	return out
})

func Treaty(treaty data.TreatyType) *ebiten.Image {
	if treaty == data.TreatyNone {
		return nil
	}
	badge := Alliance
	if treaty == data.TreatyWar {
		badge = Blade
	}
	if treaty == data.TreatyPact {
		badge = Charter
	}
	return Badge(badge)
}

func Badge(i Insignia) *ebiten.Image { return badges()[i] }

var charms = atlas("charms", 4, 4, 3)
var charmName = map[string]int{
	"high prayer": 0, "prayer": 1, "true light": 2, "call lightning": 3,
	"entangle": 4, "blur": 5, "counter magic": 6, "mass invisibility": 7,
	"metal fires": 8, "warp reality": 9, "black prayer": 10, "darkness": 11,
	"mana leak": 12, "terror": 13, "wrack": 14, "cracks call": 15,
}

// Use one icon from the casting page through the announcement and the
// persistent battlefield effects list. Unrecognized mod spells retain their school mark.
func Charm(name string, fallback *ebiten.Image) *ebiten.Image {
	key := strings.ToLower(strings.TrimSpace(name))
	if alias, ok := iconAliases[key]; ok {
		key = alias
	}
	if source := grimoire[key]; source != nil {
		return source()
	}
	if i, ok := wardSlot[key]; ok {
		return wards()[i]
	}
	if i, ok := charmName[key]; ok {
		return charms()[i]
	}
	return fallback
}

var passage = atlas("passage", 4, 3, 3)
var talents = atlas("talents", 4, 3, 4)
var powers = atlas("powers", 4, 3, 5)

// Resolve the effect from the display text of an ability or item power.
// The label itself keeps the amount, rank or spell charge count.
func effectName(name string) string {
	k := strings.ToLower(strings.TrimSpace(name))
	k, _, _ = strings.Cut(k, ", as ")
	if _, spell, ok := strings.Cut(k, " charges of "); ok {
		k = spell
	}
	if n, effect, ok := strings.Cut(k, " "); ok && (strings.HasPrefix(n, "+") || strings.HasPrefix(n, "-")) {
		if _, err := strconv.Atoi(n); err == nil {
			k = effect
		}
	}
	for _, effect := range []string{"death gaze", "stoning gaze", "stoning touch", "fire breath", "lightning breath"} {
		if strings.HasPrefix(k, effect+" ") {
			return effect
		}
	}
	if k != "super hero" {
		k = strings.TrimPrefix(k, "super ")
	}
	return k
}

// Share the picture between the inspectable row and its help heading.
func Symbol(name string) *ebiten.Image {
	k := lookupName(name)
	trimmed := strings.TrimSpace(name)
	if upgraded := honors[k]; upgraded != nil && len(trimmed) >= 6 && strings.EqualFold(trimmed[:6], "super ") {
		return upgraded()
	}
	if pic := Charm(k, nil); pic != nil {
		return pic
	}
	if src := insignia[k]; src != nil {
		return src()
	}
	switch k {
	case "game":
		return Emblem(0)
	case "spells", "research", "spell research":
		return Emblem(1)
	case "armies":
		return Emblem(2)
	case "cities":
		return Emblem(3)
	case "magic", "enchantments":
		return Emblem(4)
	case "information":
		return Emblem(5)
	case "plane":
		return Emblem(6)
	case "gold", "gold pieces", "gold reserve", "wealth":
		return Emblem(7)
	case "mana", "magic power", "mana reserve", "mana crystals":
		return Emblem(8)
	case "food", "farming", "food production":
		return Emblem(9)
	case "movement", "movement points", "moves":
		return Emblem(10)
	case "noble":
		return Relic(99)
	case "lucky":
		return Relic(80)
	case "transport":
		return passage()[1]
	case "lightning breath":
		return charms()[3]
	case "experience":
		return Badge(Medal)
	case "large shield":
		return Badge(TowerShield)
	case "defense", "armor":
		return Badge(Armor)
	case "attack", "melee", "melee attack", "sword", "martial arts":
		return Badge(Blade)
	case "ranged", "ranged attack", "long range", "archery", "archer", "bow":
		return Badge(Bow)
	case "noncorporeal":
		return denizens()[3]
	case "resistance":
		return Badge(Ward)
	case "hits", "hit points":
		return Badge(Heart)
	case "diplomacy", "charismatic":
		return Badge(Alliance)
	case "sword slot":
		return Heirloom(0)
	case "bow slot":
		return Heirloom(3)
	case "stave slot":
		return Heirloom(4)
	case "armor slot":
		return Heirloom(9)
	}
	return Badge(Staff)
}
