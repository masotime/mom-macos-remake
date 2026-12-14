package game

import (
	"context"
	"fmt"
	"image"
	"image/color"
	"math"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/camera"
	"github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/keybinds"
	playerlib "github.com/kazzmir/master-of-magic/game/magic/player"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// Keep blue and purple banners legible on the dark field.
func chartColor(b data.BannerType) color.NRGBA {
	c := b.Color()
	tone := func(v uint8) uint8 { return uint8(83 + int(v)*172/255) }
	return color.NRGBA{tone(c.R), tone(c.G), tone(c.B), 255}
}

func (game *Game) chartPlayers(history bool) []*playerlib.Player {
	p := game.Model.GetHumanPlayer()
	players := []*playerlib.Player{p}
	for _, other := range p.GetKnownPlayers() {
		if !other.IsNeutral() && other != p && (history || !other.Defeated) {
			players = append(players, other)
		}
	}
	return players
}

func (game *Game) hdAdvisor(yield coroutine.YieldFunc, history bool) {
	group := uilib.MakeGroup()
	quit, cancel := context.WithCancel(context.Background())
	defer cancel()
	fade := group.MakeFadeIn(7)
	players := game.chartPlayers(history)
	title := "Status of wizards"
	if history {
		title = "History of wizard power"
	}
	// The graph and its labels are static until the next turn. Rasterize
	// once on a full-resolution surface, then fade it as a single layer.
	surface := ebiten.NewImage(scale.Scale(320), scale.Scale(200))
	defer surface.Deallocate()
	uilib.DrawHDPanel(surface, image.Rect(4, 3, 316, 197), 1)
	skin.Center(surface, title, image.Rect(53, 7, 267, 26), 13, skin.Gold, 1)
	skin.Center(surface, game.TurnDate(), image.Rect(249, 10, 309, 23), 7.6, skin.Quiet, 1)
	skin.Line(surface, 14, 28, 292, 1)
	if history {
		historyPlot(surface, players)
	} else {
		powerBars(surface, players)
	}
	skin.Center(surface, "Click or Esc to return", image.Rect(86, 179, 234, 194), 7.6, skin.Quiet, 1)
	dismiss := func(*uilib.UIElement) {
		fade = group.MakeFadeOut(7)
		group.AddDelay(7, cancel)
	}
	group.AddElement(&uilib.UIElement{Layer: 1, Rect: image.Rect(0, 0, 320, 200),
		LeftClick: dismiss, Escape: dismiss,
		Draw: func(_ *uilib.UIElement, dst *ebiten.Image) {
			var opts ebiten.DrawImageOptions
			opts.ColorScale.ScaleAlpha(fade())
			dst.DrawImage(surface, &opts)
		},
	})
	game.doRunUI(yield, group, quit)
}

func powerBars(dst *ebiten.Image, players []*playerlib.Player) {
	var peak [3]int
	var scores [][3]int
	for _, p := range players {
		power := p.LatestWizardPower()
		entry := [3]int{power.Army, power.Magic, power.SpellResearch}
		scores = append(scores, entry)
		for i, v := range entry {
			peak[i] = max(peak[i], v)
		}
	}
	// Separate scales preserve the advisor's three independent comparisons.
	for i, name := range []string{"Army strength", "Magic power", "Spell research"} {
		top := 32 + i*49
		skin.Icon(dst, skin.Emblem([]int{2, 8, 1}[i]), 16, top, 13, 1)
		skin.Text(dst, name, image.Rect(32, top, 194, top+13), 9.4, skin.Gold, 1)
		h := min(15, 34/max(len(players), 1))
		for j, p := range players {
			y := top + 14 + j*h
			tint := chartColor(p.GetBanner())
			value := scores[j][i]
			size := min(8.3, float64(h)+.2)
			skin.Text(dst, p.Wizard.Name, image.Rect(20, y, 83, y+h), size, skin.Cream, 1)
			bar := image.Rect(85, y+h/2-2, 273, y+h/2+2)
			skin.Inset(dst, bar, false, 1)
			if value > 0 {
				bar.Max.X = bar.Min.X + max(1, bar.Dx()*value/max(peak[i], 1))
				skin.Fill(dst, bar, tint, 1)
			}
			skin.Center(dst, fmt.Sprint(value), image.Rect(274, y, 306, y+h), size, tint, 1)
		}
	}
}

// Size the time axis to the recorded months. Draw a marker even for the
// first observation and stop each series at its own last known sample.
func historyPlot(dst *ebiten.Image, players []*playerlib.Player) {
	count, top := 0, 1
	for _, p := range players {
		count = max(count, len(p.PowerHistory))
	}
	const limit = 288
	first := max(0, count-limit)
	count -= first
	for _, p := range players {
		for _, v := range p.PowerHistory[min(first, len(p.PowerHistory)):] {
			top = max(top, v.HistoryValue())
		}
	}
	tick := int(math.Ceil(float64(top) / 4))
	for i, p := range players {
		x := 16 + i*(288/max(1, len(players)))
		c := chartColor(p.GetBanner())
		skin.Fill(dst, image.Rect(x, 37, x+6, 43), c, 1)
		latest := p.LatestWizardPower()
		skin.Text(dst, fmt.Sprintf("%s   %d", p.Wizard.Name, latest.HistoryValue()), image.Rect(x+9, 32, x+288/len(players)-2, 47), 8.4, skin.Cream, 1)
	}
	const x0, x1, y0, y1 = 37, 300, 54, 158
	skin.Inset(dst, image.Rect(x0, y0, x1, y1), false, 1)
	for j := range 5 {
		y := y1 - j*(y1-y0)/4
		skin.Line(dst, x0, y, x1-x0, .4)
		skin.Center(dst, fmt.Sprint(tick*j), image.Rect(11, y-6, x0-2, y+6), 7.2, skin.Quiet, 1)
	}
	if count == 0 {
		skin.Center(dst, "Power is recorded at the end of each month.", image.Rect(42, 86, 295, 128), 9, skin.Quiet, 1)
		return
	}
	months := max(1, count-1)
	steps := min(6, months)
	for i := 0; i <= steps; i++ {
		month := i * months / steps
		if month >= count {
			break
		}
		x := x0 + (x1-x0)*month/months
		label := fmt.Sprintf("%02d · %d", (first+month)%12+1, 1400+(first+month)/12)
		skin.Center(dst, label, image.Rect(x-16, 160, x+16, 174), 7.1, skin.Quiet, 1)
	}
	for _, p := range players {
		c := chartColor(p.GetBanner())
		var px, py float32
		visible := p.PowerHistory[min(first, len(p.PowerHistory)):]
		for i, v := range visible {
			x := scale.Scale(float32(x0) + float32(x1-x0)*float32(i)/float32(months))
			y := scale.Scale(float32(y1) - float32(y1-y0)*float32(max(0, v.HistoryValue()))/float32(tick*4))
			if i > 0 {
				vector.StrokeLine(dst, px, py, x, y, 4, c, true)
			}
			if i == len(visible)-1 || count <= 24 {
				vector.FillCircle(dst, x, y, 6, c, true)
			}
			px, py = x, y
		}
	}
}

var atlasBox = image.Rect(10, 30, 239, 187)
var atlasSwitch = image.Rect(245, 144, 308, 162)
var atlasClose = image.Rect(245, 169, 308, 187)

// Keep the known world at the same scale on both planes. Hit testing uses
// the actual scaled canvas. The map's width and height need not be equal.
func atlasTile(cursor image.Point, w, h int) (image.Point, bool) {
	rect := scale.ScaleRect(atlasBox)
	if !cursor.In(rect) {
		return image.Point{}, false
	}
	d := cursor.Sub(rect.Min)
	return image.Pt(d.X*w/rect.Dx(), d.Y*h/rect.Dy()), true
}

// Integer inverse of atlasTile. Ceil at both ends gives every screen
// pixel to the same tile in the hover outline and the click handler.
func atlasCell(pt image.Point, w, h int) image.Rectangle {
	b := scale.ScaleRect(atlasBox)
	corner := func(p image.Point) image.Point {
		return b.Min.Add(image.Pt((p.X*b.Dx()+w-1)/w, (p.Y*b.Dy()+h-1)/h))
	}
	return image.Rectangle{Min: corner(pt), Max: corner(pt.Add(image.Pt(1, 1)))}
}

func (game *Game) hdAtlas(yield coroutine.YieldFunc) {
	p := game.Model.GetHumanPlayer()
	plane := game.Model.Plane
	players := game.chartPlayers(true)
	var page *ebiten.Image
	explored := 0
	defer func() {
		if page != nil {
			page.Deallocate()
		}
	}()
	old := game.LastDrawer()
	game.PushDrawer(func(dst *ebiten.Image) {
		old(dst)
		uilib.DrawHDPanel(dst, image.Rect(1, 1, 319, 199), 1)
		skin.Text(dst, plane.String(), image.Rect(11, 5, 100, 28), 14, skin.Gold, 1)
		skin.Center(dst, "Select a tile to center the map", image.Rect(102, 5, 238, 28), 8, skin.Cream, 1)
		m := game.GetMap(plane)
		w, h := m.Width(), m.Height()
		fog := p.GetFog(plane)
		b := scale.ScaleRect(atlasBox)
		if page == nil {
			page = ebiten.NewImage(b.Dx(), b.Dy())
			explored = 0
			world := Overworld{Camera: camera.MakeCameraAt(w/2, h/2), Map: m, Fog: fog, ImageCache: &game.ImageCache, Counter: game.Counter}
			for _, c := range game.Model.AllCities() {
				if c.Plane == plane {
					world.Cities = append(world.Cities, c)
				}
			}
			drawInsetTerrain(page, &world, w, h, &hdFog{})
			for x := range w {
				for y := range h {
					if fog.GetFog(x, y) != data.FogTypeUnexplored {
						explored++
					}
				}
			}
			for _, other := range game.Model.Players {
				if other.Defeated {
					continue
				}
				for _, stack := range other.Stacks {
					if !other.PresentOn(stack, plane) || (other != p && p.ObserveEnemyOn(stack, plane) == nil) {
						continue
					}
					x := (float32(stack.X()) + .5) * float32(b.Dx()) / float32(w)
					y := (float32(stack.Y()) + .5) * float32(b.Dy()) / float32(h)
					vector.StrokeCircle(page, x, y, 9, 3, chartColor(stack.GetBanner()), true)
				}
			}
		}
		paint(dst, page, b)
		skin.Outline(dst, atlasBox, skin.Brass, 1)
		if explored == 0 {
			skin.Center(dst, "No territory explored", atlasBox, 12, skin.Quiet, 1)
		}
		skin.Icon(dst, skin.Emblem(6), 263, 8, 25, 1)
		skin.Center(dst, fmt.Sprintf("%.1f%% explored", float64(explored)*100/float64(w*h)), image.Rect(243, 33, 309, 45), 8, skin.Quiet, 1)
		for i, other := range players {
			y := 48 + 11*i
			skin.Fill(dst, image.Rect(248, y+2, 254, y+8), chartColor(other.GetBanner()), 1)
			skin.Text(dst, other.Wizard.Name, image.Rect(257, y, 309, y+10), 8, skin.Cream, 1)
		}
		if pt, ok := atlasTile(image.Pt(inputmanager.MousePosition()), w, h); ok {
			mark := atlasCell(pt, w, h)
			frame(dst, mark, ink, 4)
			frame(dst, mark.Inset(1), gold, 2)
			name := "Unexplored"
			if fog.GetFog(pt.X, pt.Y) != data.FogTypeUnexplored {
				tile := m.GetTile(pt.X, pt.Y)
				name = tile.Name(m)
				for _, c := range game.Model.AllCities() {
					if c.Plane == plane && c.X == pt.X && c.Y == pt.Y {
						name = c.Name
						break
					}
				}
			}
			skin.Center(dst, name, image.Rect(244, 112, 309, 125), 9, skin.Gold, 1)
			skin.Center(dst, fmt.Sprintf("%d, %d", pt.X, pt.Y), image.Rect(245, 126, 308, 137), 7.5, skin.Quiet, 1)
		}
		uilib.DrawHDButton(dst, atlasSwitch, plane.Opposite().String(), false, 1)
		uilib.DrawHDButton(dst, atlasClose, "Close", false, 1)
	})
	defer game.PopDrawer()
	for yield() == nil {
		if inputmanager.RightClick() || inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
			return
		}
		if inputmanager.LeftClick() {
			cursor := image.Pt(inputmanager.MousePosition())
			m := game.GetMap(plane)
			if pt, ok := atlasTile(cursor, m.Width(), m.Height()); ok {
				// Center the view only. The Plane command can send a stack
				// through a tower, which would be wrong for a map click.
				game.Model.Plane = plane
				game.Camera.Center(pt.X, pt.Y)
				return
			}
			if !cursor.In(scale.ScaleRect(atlasSwitch)) {
				return
			}
			plane = plane.Opposite()
			if page != nil {
				page.Deallocate()
				page = nil
			}
		}
	}
}

func (game *Game) decorateAdvisors(menu []uilib.Selection) {
	actions := [...]keybinds.Action{
		keybinds.ActionSurveyor, keybinds.ActionCartographer, keybinds.ActionApprentice,
		keybinds.ActionHistorian, keybinds.ActionAstrologer, keybinds.ActionChancellor,
		keybinds.ActionTaxCollector, keybinds.ActionGrandVizier, keybinds.ActionMirror,
	}
	for i, action := range actions {
		menu[i].Icon = skin.Advisor(i)
		menu[i].Hotkey = strings.Trim(menu[i].Hotkey, "()")
		if game.Settings != nil && game.Settings.Keybindings != nil {
			menu[i].Hotkey = ""
			if k := game.Settings.Keybindings.Get(action); k != keybinds.Unbound {
				menu[i].Hotkey = k.String()
			}
		}
	}
}

func taxPreview(name string, towns []city.Unrest, percent int) string {
	rebels := 0
	for _, town := range towns {
		town.TaxPercent = percent
		rebels += town.Rebels()
	}
	if rebels == 1 {
		return name + " · 1 rebel"
	}
	return fmt.Sprintf("%s · %d rebels", name, rebels)
}

func decorateRates(menu []uilib.Selection) {
	for i := range menu {
		m := &menu[i]
		m.Name, m.Selected = strings.CutSuffix(m.Name, "*")
		m.Icon = skin.Advisor(6)
	}
}
