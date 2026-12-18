package hdart

import (
	"image"
	"testing"
)

func TestGuardPlates(t *testing.T) {
	for _, role := range []string{"axe", "spear"} {
		t.Run(role, func(t *testing.T) {
			source, err := decode("banish-" + role + "-0.webp")
			if err != nil {
				t.Fatal(err)
			}
			p, err := Load(role)
			if err != nil {
				t.Fatal(err)
			}
			defer p.Close()
			w, h := source.Bounds().Dx()/4, source.Bounds().Dy()/4
			for n := range 16 {
				box := image.Rect(0, 0, w, h).Add(image.Pt(n%4*w, n/4*h))
				if got := p.Frame(n).Bounds(); got != box {
					t.Fatalf("frame %d bounds %v, want %v", n, got, box)
				}
				opaque, clear := false, false
				for y := box.Min.Y; y < box.Max.Y; y += 4 {
					for x := box.Min.X; x < box.Max.X; x += 4 {
						_, _, _, a := source.At(x, y).RGBA()
						opaque = opaque || a >= 0xe000
						clear = clear || a <= 0x100
					}
				}
				if !opaque || !clear {
					t.Errorf("missing artwork or transparency in pose %d", n)
				}
			}
		})
	}
}
