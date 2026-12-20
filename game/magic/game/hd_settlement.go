package game

import (
	"image/color"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	citylib "github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/maplib/hdart"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/game/magic/util"
)

// Read placement from the actual transform. It differs between the world
// and the city production inset and during an animated zoom.
func mapMarkerScale(geom ebiten.GeoM) float64 {
	return scale.Scale(geom.Element(0, 0)*20) / 150
}

func drawSettlement(dst *ebiten.Image, geom ebiten.GeoM, x, y int, c *citylib.City, counter uint64) {
	px, py := mapCenter(geom, float64(x), float64(y))
	zoom := mapMarkerScale(geom)
	size := int(c.GetSize())
	w := int(math.Round(zoom * float64(130+size*10)))
	if c.Outpost {
		w = int(zoom * 114)
	}
	base := py + int(48*zoom)
	if w <= 0 || !bounds(px-w, base-w*2, 2*w, 2*w+45).Overlaps(dst.Bounds()) {
		return
	}
	art, island, padding := hdart.MapSettlement(c.Race, size, c.Outpost, c.HasWall(), c.HasEnchantment(data.CityEnchantmentFlyingFortress))
	// Grow the outline outwards so walls, flags and the plaque stay aligned.
	draw := func(pic *ebiten.Image, top, width int) {
		cell := pic.Bounds().Inset(padding)
		dx := int(math.Round(float64(padding*width) / float64(cell.Dx())))
		dy := int(math.Round(float64(padding*width) / float64(cell.Dy())))
		paint(dst, pic, bounds(px-width/2-dx, top-dy, width+2*dx, width+2*dy))
	}
	flag := c.GetBanner().Color()
	top := base - w
	if island != nil {
		lift := float64(w) * (.035*math.Sin(float64(counter)/32.) + .23)
		w = int(float64(w) * .90)
		draw(island, base-w, w)
		top = base - w - int(lift)
	}
	// A field pennon always identifies ownership. The second gilt point
	// distinguishes the wizard's fortress even when labels are hidden.
	poleX := px - int(float64(w)*.26)
	poleY := top + w/9
	drawPennon(dst, poleX, poleY, zoom, flag, c.HasFortress(), counter)
	draw(art, top, w)
	if zoom >= .32 {
		lines, width, n := settlementTitle(c.Name, zoom)
		h := (n+3)*len(lines) + 4
		plaque := bounds(px-width/2, base-6, width, h)
		fill(dst, plaque, ink)
		rim := brass
		if c.HasFortress() {
			rim = gold
		}
		frame(dst, plaque, rim, 2)
		fill(dst, bounds(plaque.Min.X+2, plaque.Min.Y+2, 5, h-4), flag)
		for i, line := range lines {
			label(dst, line, px+3, plaque.Min.Y+2+i*(n+3)+(n+3)/2, n, width-14, false, cream)
		}
	}
}

// Keep names legible as the camera moves. Split a long name at the
// best word boundary. The HUD always shows the full name on hover.
func settlementTitle(name string, zoom float64) ([]string, int, int) {
	n := int(13 + 16*zoom)
	face := labelFace(n, false)
	width := func(s string) int { w, _ := text.Measure(s, face, 0); return int(math.Ceil(w)) + 14 }
	minW, maxW := max(96, int(154*zoom)), max(136, int(261*zoom))
	// At 42 by 30 limit the overlap with the next row. Hover for the full name.
	compact := zoom < .49
	if compact {
		minW, maxW = 64, int(300*zoom)
	}
	lines := []string{name}
	best := width(name)
	if best > maxW {
		for i, r := range name {
			if !compact && r == ' ' && i > 0 && i+1 < len(name) {
				a, b := name[:i], name[i+1:]
				if w := max(width(a), width(b)); w < best {
					best = w
					lines = []string{a, b}
				}
			}
		}
		for i, s := range lines {
			if width(s)*4 > maxW*5 {
				for len(s) > 0 && width(s+"…") > maxW {
					_, sz := utf8.DecodeLastRuneInString(s)
					s = s[:len(s)-sz]
				}
				lines[i] = strings.TrimSpace(s) + "…"
			}
		}
	}
	return lines, max(minW, min(best, maxW)), n
}

func drawPennon(dst *ebiten.Image, px, py int, zoom float64, flag color.RGBA, fortress bool, tick uint64) {
	x, y := float32(px), float32(py)
	z := float32(zoom)
	length := 38 * z
	height := 24 * z
	if fortress {
		length *= 1.24
		height *= 1.27
	}
	line := max(float32(1), z*2.1)
	wave := float32(math.Sin(float64(tick)/14)) * height * .12
	vector.StrokeLine(dst, x, y-height*.5, x, y+height*1.55, line*1.8, ink, true)
	vector.StrokeLine(dst, x, y-height*.5, x, y+height*1.55, line, gold, true)
	vector.FillCircle(dst, x, y-height*.5, 2*line, gold, true)
	for pass, paint := range []color.Color{ink, gold, flag} {
		d := float32(pass) * line
		a := x - length + d
		b := y - height*.37 + d
		h := height - 2*d
		var path vector.Path
		path.MoveTo(x-d*.5, b)
		path.LineTo(a, b+wave)
		if fortress {
			path.LineTo(a+length*.24, b+wave+h*.5)
			path.LineTo(a, b+wave+h)
		} else {
			path.LineTo(a+length*.29, b+wave+h)
		}
		path.LineTo(x-d*.5, b+h)
		path.Close()
		op := vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(paint)
		vector.FillPath(dst, &path, nil, &op)
	}
	if fortress {
		vector.FillCircle(dst, x-length*.43, y+height*.14+wave*.4, height*.165, gold, true)
	}
}

// Offer the destructive action on the left, preserving the classic
// callback positions while naming both choices explicitly.
func razeOptions(group ui.UIContainer, city *citylib.City, destroy, occupy func()) []*ui.UIElement {
	town, _ := hdart.Settlement(city.Race, int(city.GetSize()), city.Outpost, city.HasWall(), false)
	return ui.MakeHDDecision(group, 1, "You have captured "+city.Name+". Will you raze the city or occupy it?", true, util.MakeAnimation([]*ebiten.Image{town}, true), ui.Selection{Name: "Raze", Action: destroy}, ui.Selection{Name: "Occupy", Action: occupy})
}
