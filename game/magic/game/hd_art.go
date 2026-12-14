package game

import (
	"bytes"
	"embed"
	"image"
	"image/color"
	"math"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
	"github.com/kazzmir/master-of-magic/game/magic/units"
	"github.com/kazzmir/master-of-magic/lib/font"
)

// The sheets have separate source and on-screen sizes. All visual sizes for
// the HUD below are in 1440p pixels. Unit keys match the original LBX files.
//
//go:embed hdart/Cinzel.ttf
var hdFiles embed.FS

type atlas struct {
	leather *ebiten.Image
	ui      [12]*ebiten.Image
	title   *text.GoTextFaceSource
}

var art atlas
var gold = color.RGBA{239, 197, 117, 255}
var cream = color.RGBA{255, 237, 197, 255}
var brass = color.RGBA{153, 114, 54, 255}
var celadon = color.RGBA{164, 213, 195, 255}
var ink = color.RGBA{7, 20, 24, 255}

func ensureArt() {
	if art.leather != nil {
		return
	}
	art.leather = skin.Leather()
	for i := range art.ui {
		art.ui[i] = skin.Emblem(i)
	}
	f, _ := hdFiles.ReadFile("hdart/Cinzel.ttf")
	src, err := text.NewGoTextFaceSource(bytes.NewReader(f))
	if err != nil {
		panic(err)
	}
	art.title = src
}

var unitPortrait = skin.UnitPortrait

func bounds(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }
func paint(dst, src *ebiten.Image, r image.Rectangle) {
	if src == nil || r.Empty() {
		return
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(r.Dx())/float64(src.Bounds().Dx()), float64(r.Dy())/float64(src.Bounds().Dy()))
	op.GeoM.Translate(float64(r.Min.X), float64(r.Min.Y))
	op.Filter = ebiten.FilterLinear
	dst.DrawImage(src, &op)
}
func fill(dst *ebiten.Image, r image.Rectangle, c color.Color) {
	vector.FillRect(dst, float32(r.Min.X), float32(r.Min.Y), float32(r.Dx()), float32(r.Dy()), c, false)
}
func frame(dst *ebiten.Image, r image.Rectangle, c color.Color, w float32) {
	vector.StrokeRect(dst, float32(r.Min.X)+w/2, float32(r.Min.Y)+w/2, float32(r.Dx())-w, float32(r.Dy())-w, w, c, false)
}
func headingWidth(s string, px int) int {
	face := &text.GoTextFace{Source: art.title, Size: float64(px)}
	face.SetVariation(text.MustParseTag("wght"), 600)
	w, _ := text.Measure(s, face, 0)
	return int(math.Ceil(w))
}
func labelFace(n int, heading bool) *text.GoTextFace {
	face := &text.GoTextFace{Source: font.Alegreya(), Size: float64(n)}
	if heading {
		face.Source = art.title
	}
	face.SetVariation(text.MustParseTag("wght"), 600)
	return face
}

func label(dst *ebiten.Image, s string, x, y, n, maxWidth int, heading bool, inkColor color.Color) {
	if s == "" {
		return
	}
	face := labelFace(n, heading)
	w, h := text.Measure(s, face, 0)
	ratio := math.Min(1, float64(maxWidth)/math.Max(1, w))
	op := &text.DrawOptions{}
	op.GeoM.Scale(ratio, ratio)
	op.GeoM.Translate(math.Round(float64(x)-w*ratio/2), math.Round(float64(y)-h*ratio/2)+2)
	op.ColorScale.ScaleWithColor(color.Black)
	text.Draw(dst, s, face, op)
	op.GeoM.Translate(0, -2)
	op.ColorScale.Reset()
	op.ColorScale.ScaleWithColor(inkColor)
	text.Draw(dst, s, face, op)
}
func FramePanel(screen, panel *ebiten.Image) {
	ensureArt()
	paint(screen, art.leather, screen.Bounds())
	r := bounds(scale.PanelX, scale.PanelY, panel.Bounds().Dx(), panel.Bounds().Dy())
	frame(screen, r.Inset(-4), brass, 4)
	paint(screen, panel, r)
}
func hdBattleLabel(dst *ebiten.Image) {
	ensureArt()
	fill(dst, bounds(20, 16, 514, 66), color.RGBA{4, 18, 22, 225})
	frame(dst, bounds(20, 16, 514, 66), brass, 2)
	label(dst, "Training   ·   Esc to return", 277, 49, 34, 478, true, cream)
}
func badge(dst *ebiten.Image, rect image.Rectangle, img *ebiten.Image, edge color.Color, active bool) {
	fill(dst, rect.Add(image.Pt(0, 4)), color.RGBA{0, 0, 0, 145})
	fill(dst, rect, ink)
	if rect.Dx() < 80 {
		paint(dst, img, rect.Inset(2))
		frame(dst, rect, gold, 1)
		frame(dst, rect.Inset(1), edge, 2)
		return
	}
	paint(dst, img, rect.Inset(6))
	if active {
		frame(dst, rect, gold, 3)
		frame(dst, rect.Inset(4), edge, 3)
	} else {
		fill(dst, rect, color.RGBA{0, 0, 0, 141})
		frame(dst, rect, brass, 2)
	}
}
func mapCenter(geom ebiten.GeoM, x, y float64) (int, int) {
	px, py := geom.Apply(x+10, y+9)
	return int(math.Round(scale.Scale(px))), int(math.Round(scale.Scale(py)))
}

func mapBadge(dst *ebiten.Image, geom ebiten.GeoM, x, y float64, leader units.StackUnit, selected, garrison bool, counter uint64) {
	zoom := mapMarkerScale(geom)
	px, py := mapCenter(geom, x, y)
	w := int(109 * zoom)
	if garrison {
		// Leave the castle and its name legible when the garrison is selected.
		w = int(68 * zoom)
		px += int(39 * zoom)
		py -= int(31 * zoom)
	}
	r := bounds(px-w/2, py-w/2, w, w)
	if !r.Overlaps(dst.Bounds()) {
		return
	}
	img := unitPortrait(leader)
	if img == nil {
		img = art.ui[2] // An army standard for an unregistered mod unit.
	}
	badge(dst, r, img, leader.GetBanner().Color(), true)
	if selected {
		drawSelectionBorder(dst, r, counter)
	}
	// The classic grayscale portrait signaled that the leader had orders.
	// Keep the banner visible and distinguish the individual orders.
	if name := orderLabel(leader.GetBusy()); name != "" {
		h := max(12, min(25, w*3/10))
		box := bounds(r.Min.X+1, r.Max.Y-h-1, r.Dx()-2, h)
		fill(dst, box, color.RGBA{4, 16, 18, 229})
		frame(dst, box, brass, 1)
		label(dst, name, px, box.Min.Y+h/2-2, h-2, box.Dx()-4, false, cream)
	}
}

//go:embed hd_selection.kage
var selectionSource []byte

var selectionShader = sync.OnceValue(func() *ebiten.Shader {
	shader, err := ebiten.NewShader(selectionSource)
	if err != nil {
		panic(err)
	}
	return shader
})

// Only the map marker gets the moving rim. Use its final pixel bounds so
// the border follows the army through zoom, movement and garrison offsets.
func drawSelectionBorder(dst *ebiten.Image, badge image.Rectangle, counter uint64) {
	const period = 150 // Two opposite glints trade places every 2.5 seconds.
	rect := badge.Inset(-14)
	var op ebiten.DrawRectShaderOptions
	op.GeoM.Translate(float64(rect.Min.X), float64(rect.Min.Y))
	op.Uniforms = map[string]any{
		"Center": float32(rect.Dx()) / 2,
		"Half":   float32(badge.Dx()) / 2,
		"Phase":  float32(counter%period) / period,
	}
	dst.DrawRectShader(rect.Dx(), rect.Dy(), selectionShader(), &op)
}

func orderLabel(status units.BusyStatus) string {
	switch status {
	case units.BusyStatusPatrol:
		return "Patrol"
	case units.BusyStatusBuildRoad:
		return "Road"
	case units.BusyStatusPurify:
		return "Purify"
	case units.BusyStatusStasis:
		return "Stasis"
	}
	return ""
}

// drawSharedYield marks a square whose income is split with another city.
func drawSharedYield(dst *ebiten.Image, x, y int) {
	cx, cy := float32(x), float32(y)
	vector.FillCircle(dst, cx, cy+2, 29, color.NRGBA{12, 12, 9, 198}, true)
	vector.FillCircle(dst, cx, cy, 27, color.NRGBA{92, 19, 20, 242}, true)
	vector.StrokeCircle(dst, cx, cy, 26, 2, gold, true)
	label(dst, "½", x, y-2, 45, 39, false, cream)
}
