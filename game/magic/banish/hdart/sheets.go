// Package hdart supplies the foreground guards of the conquest scene.
package hdart

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/webp"
)

// Each guard has fifteen approach poses and one lightning exposure.
type Plate struct{ image *ebiten.Image }

func Load(role string) (*Plate, error) {
	name := fmt.Sprintf("banish-%s-0.webp", role)
	art, err := decode(name)
	if err != nil {
		return nil, fmt.Errorf("guard %s: %w", name, err)
	}
	return &Plate{ebiten.NewImageFromImage(art)}, nil
}

func decode(name string) (image.Image, error) {
	src, err := files.Open(name)
	if err != nil {
		return nil, err
	}
	defer src.Close()
	im, err := webp.Decode(src)
	if err == nil && (im.Bounds().Dx()%4 != 0 || im.Bounds().Dy()%4 != 0) {
		return nil, fmt.Errorf("invalid frame grid %v", im.Bounds())
	}
	return im, err
}

func (p *Plate) Frame(n int) *ebiten.Image {
	img := p.image
	w, h := img.Bounds().Dx()/4, img.Bounds().Dy()/4
	bounds := image.Rect(0, 0, w, h).Add(image.Pt((n%4)*w, (n/4)*h))
	return img.SubImage(bounds).(*ebiten.Image)
}

func (p *Plate) Close() {
	if p != nil && p.image != nil {
		p.image.Deallocate()
		p.image = nil
	}
}
