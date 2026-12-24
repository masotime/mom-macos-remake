package combat

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/kazzmir/master-of-magic/game/magic/data"
	"github.com/kazzmir/master-of-magic/game/magic/dice"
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
			rimX, rimY := .5, .5
			for n, h := range headings {
				along := float64(h.X)*x + float64(h.Y)*y
				if (k.links>>n)&1 == 0 {
					if h.X != 0 {
						rimX = min(rimX, .5-along)
					} else {
						rimY = min(rimY, .5-along)
					}
				} else if along > 0 {
					d = min(d, math.Abs(float64(h.Y)*x-float64(h.X)*y))
				}
			}
			noise := (rng.Float64()-.5)*.04 + math.Sin(86*x+19*y)*.007 + math.Cos(30*x+33*y)*.014
			if k.island {
				// Round exposed corners only. Integer frequencies keep the
				// shore continuous across tile edges, even at close zoom.
				rim := .5 - math.Hypot(.5-rimX, .5-rimY)
				u, v := x*2*math.Pi, y*2*math.Pi
				edge := rim + .045*math.Sin(u+2*v) + .028*math.Cos(3*u+v) + .016*math.Sin(6*u-7*v) + .018*(rng.Float64()-.5)
				grain := int(45*rng.Float64() + 6*math.Sin(3*u+5*v+2*math.Cos(7*v)) + 4*math.Cos(13*u-5*v+4*math.Sin(6*u)))
				var pixel color.NRGBA
				switch {
				case edge < .016:
					continue
				case edge < .056:
					pixel = color.NRGBA{124, 217, 216, 151}
				case edge < .082:
					pixel = color.NRGBA{210, 249, 245, 219}
				case edge < .18:
					shade := uint8(40 + grain + int(510*(edge-.08)))
					pixel = color.NRGBA{shade + 12, shade + 6, shade, 251}
				case edge < .22:
					pixel = color.NRGBA{uint8(165 + grain), uint8(146 + grain), uint8(72 + grain), 255}
				default:
					sun := int(45 * math.Max(0, 1-4*(edge-.22)))
					pixel = color.NRGBA{uint8(44 + grain + sun), uint8(103 + grain + sun/2), uint8(37 + grain), 255}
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

// The tower occupies the whole corner square even though its artwork
// stands on one vertex. Mark actual entry squares over the masonry.
func (c *CombatScreen) wallHint(dst *ebiten.Image, u *ArmyUnit, x, y int) bool {
	m := c.Model
	if !m.ContainsWall(x, y) || m.GetUnit(x, y) != nil {
		return false
	}
	ghost := u.HasAbility(data.AbilityNonCorporeal)
	if ghost {
		for _, p := range m.WallTiles() {
			if !m.ContainsWall(p.X, p.Y) || !m.canOccupy(p.X, p.Y) || !m.CanMoveTo(u, p.X, p.Y, c.ExtraControl) {
				continue
			}
			c.drawHDHighlight(dst, c.GetCameraMatrix(), p.X, p.Y, x == p.X && y == p.Y)
		}
	}
	label, ink := "", skin.Gold
	switch {
	case m.ContainsWallTower(x, y):
		label, ink = "Corner tower  ·  Impassable", skin.Negative
	case m.IsCityWallGate(x, y):
		label = "City gate"
	case ghost && c.MouseState == CombatMoveOk:
		label, ink = "Pass through wall", skin.Positive
	case ghost && !m.ContainsMagicVortex(x, y):
		label = "Wall passable  ·  Out of reach"
	default:
		return false
	}
	r := image.Rect(4, 4, 105, 15)
	skin.Fill(dst, r, color.NRGBA{1, 23, 24, 225}, 1)
	skin.Outline(dst, r, skin.Brass, 1)
	skin.Center(dst, label, r, 6, ink, 1)
	return true
}

func (c *CombatScreen) groundHint(dst *ebiten.Image) {
	m, u := c.Model, c.Model.SelectedUnit
	x, y := c.MouseTileX, c.MouseTileY
	t := m.GetTile(x, y)
	if u == nil || t == nil {
		return
	}
	if c.MouseState == CombatMeleeAttackOk || c.MouseState == CombatRangeAttackOk {
		if target := m.GetUnit(x, y); target != nil && !c.IsUnitVisible(target) {
			return
		}
		if threshold := m.breachThreshold(u, x, y); threshold != 0 {
			action := "Strike"
			if c.MouseState == CombatRangeAttackOk {
				action = "Shoot"
			}
			r := image.Rect(4, 4, 80, 15)
			skin.Fill(dst, r, color.NRGBA{1, 23, 24, 216}, 1)
			skin.Outline(dst, r, skin.Brass, 1)
			skin.Center(dst, fmt.Sprintf("%s  ·  Breach %.0f%%", action, dice.PercentChance(threshold)), r, 6, skin.Gold, 1)
		}
		return
	}
	if c.wallHint(dst, u, x, y) || m.Zone.Site == nil || !m.canOccupy(x, y) {
		return
	}
	label := ""
	switch {
	case t.Mud:
		label = "Mud"
	case t.Rough:
		label = "Rough"
	case t.Obstacles > 0:
		label = "Obstacle"
	case t.Road:
		label = "Road"
	case t.Island:
		label = "Island"
	default:
		return
	}
	cost := u.travel().terrain(t)
	if cost == 0 {
		label += "  ·  Blocked"
	} else if !u.CanTeleport() {
		label += fmt.Sprintf("  ·  %g MP", float64(cost)/2)
	}
	r := image.Rect(4, 4, 61, 15)
	skin.Fill(dst, r, color.NRGBA{1, 23, 24, 216}, 1)
	skin.Outline(dst, r, skin.Brass, 1)
	skin.Center(dst, label, r, 6, skin.Gold, 1)
}
