package mastery

import (
	"github.com/hajimehoshi/ebiten/v2"
	"image"
	"math"
	"testing"
)

func TestFinaleShaders(t *testing.T) {
	for name, code := range map[string][]byte{"portal": spiralSource, "world": globeSource} {
		t.Run(name, func(t *testing.T) {
			shader, err := ebiten.NewShader(code)
			if err != nil {
				t.Fatal(err)
			}
			shader.Deallocate()
		})
	}
}

func TestRivalsClearCasterAndViewport(t *testing.T) {
	const rim = 4
	for rival := range 4 {
		for i := 0; i <= 1000; i++ {
			center, radius := orbit(rival, float64(i)/1000)
			if radius < 3 {
				continue
			}
			if !center.In(image.Rect(0, 0, 365, 205).Inset(radius + rim + 7)) {
				t.Fatalf("rival %d grazes the viewport at %d: %v", rival, i, center)
			}
			d := center.Sub(casterCenter)
			if math.Hypot(float64(d.X), float64(d.Y)) < float64(radius+casterRadius+2*rim+8) {
				t.Fatalf("rival %d crosses the caster at %d: %v", rival, i, center)
			}
		}
	}
}
