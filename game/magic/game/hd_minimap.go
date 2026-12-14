package game

import (
	"image"
	"image/color"
	"math"

	"github.com/kazzmir/master-of-magic/game/magic/camera"
	citylib "github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/lib/coroutine"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

// The inset uses the same projected terrain as the world, at a fixed scale.
// Its center tracks the map camera even as the main view zooms in or out.
const miniCols, miniRows = 54, 30

func (v *hdView) miniOffset(q image.Point) image.Point {
	m := v.miniRect()
	return image.Pt((q.X-m.Min.X)*miniCols/m.Dx()-miniCols/2, (q.Y-m.Min.Y)*miniRows/m.Dy()-miniRows/2)
}

func insetCenter(cam camera.Camera) image.Point {
	return image.Pt(int(math.Round(cam.GetOffsetX())), int(math.Round(cam.GetOffsetY())))
}

func (game *Game) panInset(yield coroutine.YieldFunc) bool {
	q := image.Pt(inputmanager.MousePosition())
	if !q.In(game.hd.miniRect()) || !(inputmanager.LeftClick() || inputmanager.RightClick()) {
		return false
	}
	world := game.Model.CurrentMap()
	cam := game.hd.project(game.Camera, world.Height())
	target := insetCenter(cam).Add(game.hd.miniOffset(q))
	if target.Y >= 0 && target.Y < world.Height() {
		game.doMoveCamera(yield, world.WrapX(target.X), target.Y)
	}
	return true
}

func (v *hdView) drawInset(dst *ebiten.Image, world *Overworld) {
	m := v.miniRect()
	if v.mini == nil {
		v.mini = ebiten.NewImage(m.Dx(), m.Dy())
	}
	mini := v.mini
	drawInsetTerrain(mini, world, miniCols, miniRows, &v.miniFog)
	cam := world.Camera
	center := insetCenter(cam)
	left, top := center.X-miniCols/2, center.Y-miniRows/2
	sx, sy := float64(m.Dx())/miniCols, float64(m.Dy())/miniRows
	w, h := int(float64(cam.SizeX)*sx/cam.GetZoom()), int(float64(cam.SizeY)*sy/cam.GetZoom())
	viewport := bounds(int(math.Round((cam.GetZoomedX()-float64(left))*sx)), int(math.Round((cam.GetZoomedY()-float64(top))*sy)), w, h)
	frame(mini, viewport.Inset(-1), color.RGBA{2, 6, 8, 135}, 4)
	frame(mini, viewport, cream, 2)
	paint(dst, mini, m)
	frame(dst, m.Inset(-3), brass, 3)
}

// The city and army lists share the map's terrain and fog. Use odd dimensions
// in these smaller panels to put the selected tile exactly in the middle.
func (game *Game) drawListMap(dst *ebiten.Image, x, y int, plane data.Plane, fog data.FogMap, counter uint64, cities []*citylib.City) {
	v := &game.hd
	if v.listMap == nil || v.listMap.Bounds().Size() != dst.Bounds().Size() {
		v.listMap = ebiten.NewImage(dst.Bounds().Dx(), dst.Bounds().Dy())
	}
	world := Overworld{Camera: camera.MakeCameraAt(x, y), Map: game.GetMap(plane), Fog: fog, Counter: counter, ImageCache: &game.ImageCache}
	for _, c := range cities {
		if c.Plane == plane {
			world.Cities = append(world.Cities, c)
		}
	}
	drawInsetTerrain(v.listMap, &world, 21, 15, &v.listFog)
	paint(dst, v.listMap, dst.Bounds())
	frame(dst, dst.Bounds(), brass, 2)
	vector.StrokeCircle(dst, float32(dst.Bounds().Min.X+dst.Bounds().Dx()/2), float32(dst.Bounds().Min.Y+dst.Bounds().Dy()/2), 11, 2, cream, true)
}
func drawInsetTerrain(mini *ebiten.Image, world *Overworld, cols, rows int, mist *hdFog) {
	m := mini.Bounds()
	mini.Fill(ink)
	cam := world.Camera
	center := insetCenter(cam)
	left, top := center.X-cols/2, center.Y-rows/2
	sx, sy := float64(m.Dx())/float64(cols), float64(m.Dy())/float64(rows)
	tw, th := float64(world.Map.TileWidth()), float64(world.Map.TileHeight())
	var geo ebiten.GeoM
	geo.Translate(-float64(left)*tw, -float64(top)*th)
	geo.Scale(sx/scale.Scale(tw), sy/scale.Scale(th))
	world.Map.DrawLayer1(cam, world.Counter, world.ImageCache, mini, geo)
	// Fog must cover every unseen pixel before any town marker is drawn.
	mist.paint(mini, world, geo, left, top, cols, rows)
	fogAt := func(x, y int) data.FogType { return world.Fog.GetFog(world.Map.WrapX(left+x), top+y) }
	for _, c := range world.Cities {
		x, y := world.Map.XDistance(world.Map.WrapX(center.X), c.X)+cols/2, c.Y-top
		if x < 0 || x >= cols || y < 0 || y >= rows || fogAt(x, y) == data.FogTypeUnexplored {
			continue
		}
		px, py := float32((float64(x)+.5)*sx), float32((float64(y)+.5)*sy)
		vector.FillCircle(mini, px, py, 7, ink, true)
		vector.FillCircle(mini, px, py, 6, cream, true)
		vector.FillCircle(mini, px, py, 4, c.GetBanner().Color(), true)
	}
}
