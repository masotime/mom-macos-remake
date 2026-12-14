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
	// A unit can be centered at (x+.5, y+.5). Keep its own tile under the
	// pointer when the player grabs the minimap.
	return image.Pt(int(math.Floor(cam.GetOffsetX())), int(math.Floor(cam.GetOffsetY())))
}

// Return the fixed terrain origin and the movable focus outline in local
// inset pixels. Follow the focus only when it would leave the inset.
func (v *hdView) insetLayout(cam camera.Camera, m OverworldMap) (image.Point, image.Rectangle) {
	center := insetCenter(cam)
	if v.draggingInset {
		halfX := int(math.Ceil(float64(cam.SizeX) / cam.GetZoom() / 2))
		halfY := int(math.Ceil(float64(cam.SizeY) / cam.GetZoom() / 2))
		limitX, limitY := max(0, miniCols/2-halfX), max(0, miniRows/2-halfY)
		dx := m.XDistance(m.WrapX(center.X), m.WrapX(v.insetAnchor.X))
		center.X += min(limitX, max(-limitX, dx))
		center.Y += min(limitY, max(-limitY, v.insetAnchor.Y-center.Y))
	}
	box := v.miniRect()
	sx, sy := float64(box.Dx())/miniCols, float64(box.Dy())/miniRows
	left, top := center.X-miniCols/2, center.Y-miniRows/2
	x, y := cam.GetZoomedX()-float64(left), cam.GetZoomedY()-float64(top)
	w, h := float64(cam.SizeX)/cam.GetZoom(), float64(cam.SizeY)/cam.GetZoom()
	// At maximum extent a fractional origin can put an edge just outside.
	x = max(0, min(x, miniCols-w))
	y = max(0, min(y, miniRows-h))
	return center, image.Rect(int(math.Round(x*sx)), int(math.Round(y*sy)), int(math.Round((x+w)*sx)), int(math.Round((y+h)*sy)))
}

// Grab inside the focus box without snapping its center to the pointer.
// A press elsewhere moves to that square. Always measure from the initial
// camera, so a stationary mouse can never cause repeated movement.
func (v *hdView) insetTarget(origin, down, now image.Point, grabbed bool, world OverworldMap) image.Point {
	m := v.miniRect()
	now.X = min(m.Max.X-1, max(m.Min.X, now.X))
	now.Y = min(m.Max.Y-1, max(m.Min.Y, now.Y))
	delta := v.miniOffset(now)
	if grabbed {
		delta = image.Pt(int(math.Round(float64((now.X-down.X)*miniCols)/float64(m.Dx()))),
			int(math.Round(float64((now.Y-down.Y)*miniRows)/float64(m.Dy()))))
	}
	return image.Pt(world.WrapX(origin.X+delta.X), max(0, min(world.Height()-1, origin.Y+delta.Y)))
}

func (game *Game) panInset(yield coroutine.YieldFunc) bool {
	v := &game.hd
	down := image.Pt(inputmanager.MousePosition())
	if !down.In(v.miniRect()) || !(inputmanager.LeftClick() || inputmanager.RightClick()) {
		return false
	}
	world := game.Model.CurrentMap()
	cam := v.project(game.Camera, world.Height())
	origin, view := v.insetLayout(cam, world)
	if inputmanager.LeftClick() {
		grabbed := down.Sub(v.miniRect().Min).In(view)
		dx, dy := game.Camera.DX, game.Camera.DY
		defer func() { v.draggingInset = false }()
		for {
			released := inputmanager.LeftClickReleased()
			now := image.Pt(inputmanager.MousePosition())
			if released {
				now = image.Pt(inputmanager.LeftReleasePosition())
			}
			if v.draggingInset || absHD(now.X-down.X) >= 4 || absHD(now.Y-down.Y) >= 4 {
				v.draggingInset, v.insetAnchor = true, origin
				target := v.insetTarget(origin, down, now, grabbed, world)
				game.Camera.Center(target.X, target.Y)
				if grabbed {
					game.Camera.SetOffset(dx, dy)
				}
			}
			if released || !ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
				break
			}
			if yield() != nil || !scale.Wide {
				return true
			}
		}
		if v.draggingInset {
			return true
		}
	}
	target := origin.Add(v.miniOffset(down))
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
	center, viewport := v.insetLayout(world.Camera, world.Map)
	local := *world
	local.Camera = camera.MakeCameraAt(center.X, center.Y)
	drawInsetTerrain(mini, &local, miniCols, miniRows, &v.miniFog)
	frame(mini, viewport.Inset(-1), color.RGBA{2, 6, 8, 135}, 4)
	c := cream
	if v.draggingInset {
		c = gold
	}
	frame(mini, viewport, c, 2)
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
func (world *Overworld) knowsCity(c *citylib.City) bool {
	return world.Fog == nil || world.Fog.GetFog(c.X, c.Y) != data.FogTypeUnexplored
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
	for _, c := range world.Cities {
		y := c.Y - top
		if y < 0 || y >= rows || !world.knowsCity(c) {
			continue
		}
		for x := world.Map.WrapX(c.X - left); x < cols; x += world.Map.Width() {
			px, py := float32((float64(x)+.5)*sx), float32((float64(y)+.5)*sy)
			vector.FillCircle(mini, px, py, 7, ink, true)
			vector.FillCircle(mini, px, py, 6, cream, true)
			vector.FillCircle(mini, px, py, 4, c.GetBanner().Color(), true)
		}
	}
}
