// Package hdart supplies the reverse-angle actors of the conquest scene.
package hdart

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"golang.org/x/image/webp"
)

// Each plate is a 4 by 4 grid. Keep the GPU textures local to the
// performance, so switching wizards never decodes the entire cast.
type Reel []*ebiten.Image

func Load(role string, count int) (Reel, error) {
	var r Reel
	for i := range count {
		name := fmt.Sprintf("banish-%s-%d.webp", role, i)
		art, err := decode(name)
		if err != nil {
			r.Close()
			return nil, fmt.Errorf("banishment actor %s: %w", name, err)
		}
		r = append(r, ebiten.NewImageFromImage(art))
	}
	return r, nil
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

func (r Reel) Frame(n int) *ebiten.Image {
	img := r[n/16]
	w, h := img.Bounds().Dx()/4, img.Bounds().Dy()/4
	bounds := image.Rect(0, 0, w, h).Add(image.Pt((n%4)*w, (n/4%4)*h))
	return img.SubImage(bounds).(*ebiten.Image)
}

func (r Reel) Close() {
	for _, img := range r {
		img.Deallocate()
	}
}
