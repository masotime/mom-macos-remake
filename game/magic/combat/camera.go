package combat

import (
	"math"

	"github.com/kazzmir/master-of-magic/game/magic/scale"
)

// Reserve the lower 34 logical pixels for orders. At the default zoom even
// the last row of diamonds must be clickable without moving the camera.
func (c *CombatScreen) resetCamera() {
	c.Coordinates, c.CameraScale = c.initialCamera, 1
	if !scale.HD || c.Model.Zone.Site == nil {
		return
	}
	c.fitSite()
}

func (c *CombatScreen) fitSite() {
	// Midpoint of the two playable axes after boardPoint's rotation.
	cx, cy := c.Coordinates.Apply(11.5, 13.5)
	ex, ey := c.Coordinates.Apply(11.5+5+5.5, 13.5+5-5.5)
	z := min(154/math.Abs(ex-cx), 76/math.Abs(ey-cy))
	c.Coordinates.Translate(-cx, -cy)
	c.Coordinates.Scale(z, z)
	c.Coordinates.Translate(160, 85)
	c.CameraScale = z
}

// Zoom about a fixed point in screen space. A rapid trackpad gesture must
// never take the camera through zero and leave an uninvertible mouse map.
func (c *CombatScreen) zoom(factor, x, y float64) {
	z := max(.5, min(3, c.CameraScale*factor))
	c.Coordinates.Translate(-x, -y)
	c.Coordinates.Scale(z/c.CameraScale, z/c.CameraScale)
	c.Coordinates.Translate(x, y)
	c.CameraScale = z
}
