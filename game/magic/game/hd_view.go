package game

import (
	"fmt"
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/kazzmir/master-of-magic/game/magic/camera"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	uilib "github.com/kazzmir/master-of-magic/game/magic/ui"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// One map surface and one set of hit regions for every zoom level. At full
// zoom a 20×18 tile takes 150×135 pixels. The default shows 28×20 tiles.
const (
	hdMapWidth    = 2100
	hdMapTop      = 90
	hdColumns     = 14
	hdRows        = 10
	hdDefaultZoom = 6
	hdMinZoom     = 4
)

// A map task can itself open a modal or run another map effect.
type hdMapLayer struct {
	depth int
	ui    *uilib.UI
	film  bool
}

type hdView struct {
	pending                    *travelOrder
	portrait                   *portraitClick
	site                       hoverSite
	restored                   bool
	level                      int
	draggingInset              bool
	insetAnchor                image.Point
	fraction                   float64
	world, mini, listMap, turn *ebiten.Image
	fog, miniFog, listFog      hdFog
	// While a centered overlay draws, the world still has a full-size target.
	backdrop *ebiten.Image
	drewMap  bool
	layers   []hdMapLayer
}

func (v *hdView) zoomLevel() int {
	if v.level == 0 {
		return hdDefaultZoom
	}
	return v.level
}

func (v *hdView) setZoom(n int) {
	v.level = max(hdMinZoom, min(camera.ZoomMax, n))
	v.fraction = 0
}

func (v *hdView) cycleZoom() {
	switch n := v.zoomLevel(); {
	case n < hdDefaultZoom:
		v.setZoom(hdDefaultZoom)
	case n < 8:
		v.setZoom(8)
	case n < camera.ZoomMax:
		v.setZoom(camera.ZoomMax)
	default:
		v.setZoom(hdDefaultZoom)
	}
}

// Preserve the player's view when the loader swaps campaign models. Rendering
// buffers, cameras and fog always belong to the new campaign.
func (game *Game) InheritMapView(old *Game) {
	if !game.hd.restored {
		game.hd.setZoom(old.hd.zoomLevel())
	}
}

func (v *hdView) project(cam camera.Camera, height int) camera.Camera {
	cam = cam.UpdateSize(hdColumns, hdRows)
	cam.Zoom, cam.AnimatedZoom = v.zoomLevel(), v.fraction
	// Offset only the projected camera at the poles. A subsequent zoom-in
	// should still be centered on the player's actual tile.
	half := float64(cam.SizeY) / 2 / cam.GetZoom()
	y := max(half, min(float64(height)-half, cam.GetOffsetY()))
	cam.DY = y - float64(cam.Y)
	return cam
}

func (v *hdView) mapRect() image.Rectangle {
	return image.Rect(0, hdMapTop, hdMapWidth, scale.HDHeight)
}
func (v *hdView) tileSize(cam camera.Camera) (float64, float64) {
	r := v.mapRect()
	return float64(r.Dx()) * cam.GetZoom() / float64(cam.SizeX), float64(r.Dy()) * cam.GetZoom() / float64(cam.SizeY)
}
func (v *hdView) pick(cam camera.Camera, x, y float64) image.Point {
	w, h := v.tileSize(cam)
	// Fractional zoom and camera motion can put the mathematical edge a
	// fraction of a pixel beyond the painted edge. Use the same inclusive
	// minimum and exclusive maximum for clicks, hover, and spell targeting.
	tx := int(math.Floor(x/w + cam.GetZoomedX()))
	ty := int(math.Floor((y-hdMapTop)/h + cam.GetZoomedY()))
	r := v.tileRect(cam, tx, ty)
	if x < float64(r.Min.X) {
		tx--
	} else if x >= float64(r.Max.X) {
		tx++
	}
	if y < float64(r.Min.Y) {
		ty--
	} else if y >= float64(r.Max.Y) {
		ty++
	}
	return image.Pt(tx, ty)
}
func (v *hdView) tileRect(cam camera.Camera, tx, ty int) image.Rectangle {
	w, h := v.tileSize(cam)
	left, top := cam.GetZoomedX(), cam.GetZoomedY()
	// Calculate a shared edge from the same tile index on both sides,
	// even at half-pixel ties on the edge of the wrapping map.
	x := func(i int) int { return int(math.Round((float64(i) - left) * w)) }
	y := func(j int) int { return int(math.Round((float64(j)-top)*h + hdMapTop)) }
	return image.Rect(x(tx), y(ty), x(tx+1), y(ty+1))
}

func (v *hdView) sizeLabel() string {
	z := float64(v.zoomLevel()) / camera.ZoomMax
	return fmt.Sprintf("%d × %d", int(hdColumns/z), int(hdRows/z))
}
func (v *hdView) adjustZoom(steps int, yield coroutine.YieldFunc) {
	old := v.zoomLevel()
	v.setZoom(old + steps)
	if old == v.level {
		return
	}
	defer func() { v.fraction = 0 }()
	for i := 1; i <= 7; i++ {
		v.fraction = float64(old-v.level) * (1 - math.Sin(float64(i)*math.Pi/14))
		if yield() != nil {
			return
		}
		if _, y := ebiten.Wheel(); y != 0 {
			return
		}
	}
}
func (game *Game) hdShortcut(k ebiten.Key) bool {
	if !inpututil.IsKeyJustPressed(k) {
		return false
	}
	_, bound := game.Settings.Keybindings.ConflictingActionForKey(k)
	return !bound
}
func (game *Game) zoomControls(yield coroutine.YieldFunc) bool {
	v := &game.hd
	p := image.Pt(inputmanager.MousePosition())
	switch {
	case game.hdShortcut(ebiten.KeyV) || inputmanager.LeftClick() && p.In(v.zoom()):
		v.cycleZoom()
	case inputmanager.LeftClick() && p.In(v.plus()):
		v.adjustZoom(1, yield)
	case inputmanager.LeftClick() && p.In(v.minus()):
		v.adjustZoom(-1, yield)
	default:
		return false
	}
	return true
}
