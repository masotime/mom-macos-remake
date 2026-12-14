package combat

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/skin"
)

// Texture keys include the four touching edges so roads join seamlessly.
// Only allocate the combinations actually used by the campaign.
type groundKey struct {
	links  int
	island bool
}

var groundTextures = map[groundKey]*ebiten.Image{}

func (k groundKey) texture() *ebiten.Image {
	if t := groundTextures[k]; t != nil {
		return t
	}
	const density = 160
	rng := rand.New(rand.NewPCG(155, 36))
	im := image.NewNRGBA(image.Rect(0, 0, density, density))
	for j := range density {
		y := (float64(j)+.5)/density - .5
		for i := range density {
			x := (float64(i)+.5)/density - .5
			d := math.Hypot(x, y)
			rim := .5
			for n, h := range headings {
				along := float64(h.X)*x + float64(h.Y)*y
				if (k.links>>n)&1 == 0 {
					rim = min(rim, .5-along)
				} else if along > 0 {
					d = min(d, math.Abs(float64(h.Y)*x-float64(h.X)*y))
				}
			}
			noise := (rng.Float64()-.5)*.04 + math.Sin(86*x+19*y)*.007 + math.Cos(30*x+33*y)*.014
			if k.island {
				// A soft shoreline, light breakers and stone ledge break
				// up the straight edges at the boundary of the deck.
				edge := rim + noise + .04*math.Sin(12*x+18*y) + .02*math.Sin(22*x-32*y)
				grain := int(36*rng.Float64() + 7*math.Sin(9*x+4*y) + 10*math.Cos(10*x-13*y) + 9*math.Cos(23*y))
				var pixel color.NRGBA
				switch {
				case edge < .02:
					continue
				case edge < .042:
					pixel = color.NRGBA{124, 217, 216, 151}
				case edge < .068:
					pixel = color.NRGBA{210, 249, 245, 219}
				case edge < .16:
					shade := uint8(40 + grain + int(380*(edge-.06)))
					pixel = color.NRGBA{shade + 12, shade + 6, shade, 251}
				case edge < .18:
					pixel = color.NRGBA{uint8(165 + grain), uint8(146 + grain), uint8(72 + grain), 255}
				default:
					pixel = color.NRGBA{uint8(76 + grain), uint8(113 + grain), uint8(28 + grain), 255}
				}
				im.SetNRGBA(i, j, pixel)
			} else {
				a := min(1, max(0, (.177-d+noise)*13))
				if a == 0 {
					continue
				}
				tone := int(24*rng.Float64() + 15*math.Cos(d*61) + 8*math.Sin((x+y)*45) + a*18)
				im.SetNRGBA(i, j, color.NRGBA{uint8(129 + tone), uint8(83 + tone), uint8(48 + tone), uint8(a * 225)})
			}
		}
	}
	t := ebiten.NewImageFromImage(im)
	groundTextures[k] = t
	return t
}

// Draw only playable squares over the larger panning backdrop.
func drawSite(dst *ebiten.Image, camera ebiten.GeoM, m *CombatModel) {
	var grid, shade, edge vector.Path
	corner := func(x, y float64) (float32, float32) { px, py := camera.Apply(x, y); return float32(px), float32(py) }
	for y, row := range m.Tiles {
		for x := range row {
			tile := &row[x]
			fx, fy := float64(x), float64(y)
			if !m.IsInsideMap(x, y) {
				shade.MoveTo(corner(fx-.5, fy-.5))
				shade.LineTo(corner(fx+.5, fy-.5))
				shade.LineTo(corner(fx+.5, fy+.5))
				shade.LineTo(corner(fx-.5, fy+.5))
				shade.Close()
				continue
			}
			key := groundKey{island: tile.Island}
			for i, h := range headings {
				next := m.GetTile(x+h.X, y+h.Y)
				if next != nil && (next.Road && tile.Road || next.Island && tile.Island) {
					key.links |= 1 << i
				}
				if next != nil && i >= 2 {
					continue
				}
				path := &grid
				if next == nil {
					path = &edge
				}
				a, b := float64(h.X)*.5, float64(h.Y)*.5
				path.MoveTo(corner(fx+a-b, fy+b+a))
				path.LineTo(corner(fx+a+b, fy+b-a))
			}
			if (tile.Road || tile.Island) && !tile.Mud {
				tex := key.texture()
				op := ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
				op.GeoM.Scale(1/float64(tex.Bounds().Dx()), 1/float64(tex.Bounds().Dy()))
				op.GeoM.Translate(fx-.5, fy-.5)
				op.GeoM.Concat(camera)
				dst.DrawImage(tex, &op)
			}
		}
	}
	op := vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(color.NRGBA{6, 24, 28, 88})
	vector.FillPath(dst, &shade, nil, &op)
	op.ColorScale.Reset()
	op.ColorScale.ScaleWithColor(color.NRGBA{20, 32, 21, 58})
	vector.StrokePath(dst, &grid, &vector.StrokeOptions{Width: 1.7}, &op)
	op.ColorScale.Reset()
	op.ColorScale.ScaleWithColor(color.NRGBA{255, 212, 119, 119})
	vector.StrokePath(dst, &edge, &vector.StrokeOptions{Width: 2.1}, &op)
}

func (c *CombatScreen) groundHint(dst *ebiten.Image) {
	m, u := c.Model, c.Model.SelectedUnit
	x, y := c.MouseTileX, c.MouseTileY
	t := m.GetTile(x, y)
	if m.Zone.Site == nil || u == nil || t == nil || !m.canOccupy(x, y) {
		return
	}
	label := ""
	switch {
	case t.Mud:
		label = "Mud"
	case t.Rough:
		label = "Rough"
	case t.Road:
		label = "Road"
	case t.Island:
		label = "Island"
	default:
		return
	}
	cost := u.travel().terrain(t)
	if cost == 0 || u.IsIslandBound() {
		label += "  ·  Blocked"
	} else if !u.CanTeleport() {
		label += fmt.Sprintf("  ·  %g MP", float64(cost)/2)
	}
	r := image.Rect(4, 4, 61, 15)
	skin.Fill(dst, r, color.NRGBA{1, 23, 24, 216}, 1)
	skin.Outline(dst, r, skin.Brass, 1)
	skin.Center(dst, label, r, 6, skin.Gold, 1)
}
