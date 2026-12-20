package game

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/camera"
	citylib "github.com/kazzmir/master-of-magic/game/magic/city"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/inputmanager"
	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/lib/coroutine"
)

// Keep the same origin as the Cartographer. Fit the actual plane (including
// older saves) to the sidebar with the overworld's 20:18 tile proportions.
type planeInset struct {
	rect  image.Rectangle
	world OverworldMap
}

func (v *hdView) insetLayout(world OverworldMap) planeInset {
	slot := v.miniRect()
	w, h := float64(world.Width()*20), float64(world.Height()*18)
	fit := min(float64(slot.Dx())/w, float64(slot.Dy())/h)
	size := image.Pt(min(slot.Dx(), int(math.Ceil(w*fit))), min(slot.Dy(), int(math.Ceil(h*fit))))
	start := slot.Min.Add(slot.Size().Sub(size).Div(2))
	return planeInset{image.Rectangle{Min: start, Max: start.Add(size)}, world}
}

// The viewport can straddle longitude zero. Draw and hit-test the same two
// copies, letting the image clip them so there is no false edge at the seam.
func (i planeInset) focus(cam camera.Camera) [2]image.Rectangle {
	w, h := i.rect.Dx(), i.rect.Dy()
	sx, sy := float64(w)/float64(i.world.Width()), float64(h)/float64(i.world.Height())
	left, top := cam.GetZoomedX(), cam.GetZoomedY()
	right := left + float64(cam.SizeX)/cam.GetZoom()
	bottom := top + float64(cam.SizeY)/cam.GetZoom()
	x0, x1 := int(math.Round(left*sx)), int(math.Round(right*sx))
	x := (x0%w + w) % w
	y0, y1 := max(0, int(math.Round(top*sy))), min(h, int(math.Round(bottom*sy)))
	box := image.Rect(x, y0, x+x1-x0, y1)
	var extra image.Rectangle
	if box.Dx() >= w {
		box.Min.X, box.Max.X = 0, w
	} else if box.Max.X > w {
		extra = box.Sub(image.Pt(w, 0))
	}
	return [2]image.Rectangle{box, extra}
}

// Pick an absolute tile, or preserve the grab point inside the focus box.
// Measure every drag from the initial projected camera, including at a pole.
func (i planeInset) target(cam camera.Camera, down, now image.Point, grabbed bool) image.Point {
	r := i.rect
	now.X = min(r.Max.X-1, max(r.Min.X, now.X))
	now.Y = min(r.Max.Y-1, max(r.Min.Y, now.Y))
	w, h := i.world.Width(), i.world.Height()
	if !grabbed {
		p := now.Sub(r.Min)
		return image.Pt((2*p.X+1)*w/(2*r.Dx()), (2*p.Y+1)*h/(2*r.Dy()))
	}
	dx := int(math.Round(float64((now.X-down.X)*w) / float64(r.Dx())))
	dy := int(math.Round(float64((now.Y-down.Y)*h) / float64(r.Dy())))
	// A horizontal drag at a pole must keep the original target for zoom-in.
	y := cam.Y
	if dy != 0 {
		y = int(math.Floor(cam.GetOffsetY())) + dy
	}
	return image.Pt(i.world.WrapX(cam.X+dx), max(0, min(h-1, y)))
}

func (game *Game) panInset(yield coroutine.YieldFunc) bool {
	v := &game.hd
	down := image.Pt(inputmanager.MousePosition())
	if !inputmanager.LeftClick() && !inputmanager.RightClick() {
		return false
	}
	world := game.Model.CurrentMap()
	inset := v.insetLayout(world)
	if !down.In(inset.rect) {
		return false
	}
	cam := v.project(game.Camera, world.Height())
	if inputmanager.LeftClick() {
		p := down.Sub(inset.rect.Min)
		boxes := inset.focus(cam)
		grabbed := p.In(boxes[0]) || p.In(boxes[1])
		dx, dy := 0.5, 0.5
		if grabbed {
			dx, dy = game.Camera.DX, game.Camera.DY
		}
		defer func() { v.draggingInset = false }()
		for {
			released := inputmanager.LeftClickReleased()
			now := image.Pt(inputmanager.MousePosition())
			if released {
				now = image.Pt(inputmanager.LeftReleasePosition())
			}
			if v.draggingInset || absHD(now.X-down.X) >= 4 || absHD(now.Y-down.Y) >= 4 {
				v.draggingInset = true
				target := inset.target(cam, down, now, grabbed)
				game.Camera.Center(target.X, target.Y)
				game.Camera.SetOffset(dx, dy)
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
	target := inset.target(cam, down, down, false)
	game.moveCamera(yield, GameEventMoveCamera{Plane: game.Model.Plane, X: target.X, Y: target.Y, CenterTile: true})
	return true
}

func (v *hdView) drawInset(dst *ebiten.Image, world *Overworld) {
	inset := v.insetLayout(world.Map)
	m := inset.rect
	// Filter the detailed coastline and relief down to a few pixels per
	// square. Keep town markers and the draggable frame at display scale.
	size := m.Size().Mul(2)
	if v.mini == nil || v.mini.Bounds().Size() != size {
		v.mini = ebiten.NewImage(size.X, size.Y)
	}
	tiles := image.Rect(0, 0, world.Map.Width(), world.Map.Height())
	drawInsetTerrain(v.mini, world, tiles, &v.miniFog, world.Map.DrawHDMinimap)
	paint(dst, v.mini, m)
	overlay := dst.SubImage(m).(*ebiten.Image)
	drawInsetCities(overlay, world, tiles)
	c := cream
	if v.draggingInset {
		c = gold
	}
	for _, viewport := range inset.focus(world.Camera) {
		if !viewport.Empty() {
			viewport = viewport.Add(m.Min)
			frame(overlay, viewport.Inset(-1), color.RGBA{2, 6, 8, 135}, 4)
			frame(overlay, viewport, c, 2)
		}
	}
	frame(dst, m.Inset(-3), brass, 3)
}

// The city and army lists share the map's terrain and fog. Use odd dimensions
// in these smaller panels to put the selected tile exactly in the middle.
func (game *Game) drawListMap(dst *ebiten.Image, x, y int, plane data.Plane, fog data.FogMap, counter uint64, cities []*citylib.City) {
	v := &game.hd
	if v.listMap == nil || v.listMap.Bounds().Size() != dst.Bounds().Size() {
		v.listMap = ebiten.NewImage(dst.Bounds().Dx(), dst.Bounds().Dy())
	}
	world := Overworld{Map: game.GetMap(plane), Fog: fog, Counter: counter}
	for _, c := range cities {
		if c.Plane == plane {
			world.Cities = append(world.Cities, c)
		}
	}
	tiles := bounds(x-10, y-7, 21, 15)
	drawInsetTerrain(v.listMap, &world, tiles, &v.listFog, world.Map.DrawHDLandscape)
	drawInsetCities(v.listMap, &world, tiles)
	paint(dst, v.listMap, dst.Bounds())
	frame(dst, dst.Bounds(), brass, 2)
	vector.StrokeCircle(dst, float32(dst.Bounds().Min.X+dst.Bounds().Dx()/2), float32(dst.Bounds().Min.Y+dst.Bounds().Dy()/2), 11, 2, cream, true)
}
func (world *Overworld) knowsCity(c *citylib.City) bool {
	return world.Fog == nil || world.Fog.GetFog(c.X, c.Y) != data.FogTypeUnexplored
}

// Only the sidebar has a fixed projection that repeats every frame. The
// atlas and scrolling list maps share its projection math and fog pass.
type insetPainter func(*ebiten.Image, ebiten.GeoM, uint64, data.FogMap)

func drawInsetTerrain(mini *ebiten.Image, world *Overworld, tiles image.Rectangle, mist *hdFog, draw insetPainter) {
	m := mini.Bounds()
	mini.Fill(ink)
	sx, sy := float64(m.Dx())/float64(tiles.Dx()), float64(m.Dy())/float64(tiles.Dy())
	tw, th := float64(world.Map.TileWidth()), float64(world.Map.TileHeight())
	var geo ebiten.GeoM
	geo.Translate(-float64(tiles.Min.X)*tw, -float64(tiles.Min.Y)*th)
	geo.Scale(sx/scale.Scale(tw), sy/scale.Scale(th))
	draw(mini, geo, world.Counter, world.Fog)
	// Fog must cover every unseen pixel before any town marker is drawn.
	if world.Fog != nil {
		mist.paint(mini, world, geo, tiles.Min.X, tiles.Min.Y, tiles.Dx(), tiles.Dy())
	}
}

func drawInsetCities(dst *ebiten.Image, world *Overworld, tiles image.Rectangle) {
	m := dst.Bounds()
	sx, sy := float64(m.Dx())/float64(tiles.Dx()), float64(m.Dy())/float64(tiles.Dy())
	// Nearby towns can be only a few pixels apart on older 200×150 planes.
	radius := float32(max(3, min(6, .9*min(sx, sy))))
	for _, c := range world.Cities {
		y := c.Y - tiles.Min.Y
		if y < 0 || y >= tiles.Dy() || !world.knowsCity(c) {
			continue
		}
		for x := world.Map.WrapX(c.X - tiles.Min.X); x < tiles.Dx(); x += world.Map.Width() {
			px := float32(float64(m.Min.X) + (float64(x)+.5)*sx)
			py := float32(float64(m.Min.Y) + (float64(y)+.5)*sy)
			vector.FillCircle(dst, px, py, radius+1, ink, true)
			vector.FillCircle(dst, px, py, radius, cream, true)
			vector.FillCircle(dst, px, py, radius*2/3, c.GetBanner().Color(), true)
		}
	}
}
