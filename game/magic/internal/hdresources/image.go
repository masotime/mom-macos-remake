// Package hdresources decodes logical HD images from development and release assets.
package hdresources

import (
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"path"
	"strings"

	_ "golang.org/x/image/webp"
)

// The native decoder is registered only on macOS. Source builds and other
// targets can keep using the artists' images and the ordinary Go decoders.
var decodeJXL func([]byte) (*image.NRGBA, error)

func Image(art fs.FS, name string) (image.Image, error) {
	f, err := art.Open(name)
	if errors.Is(err, fs.ErrNotExist) && decodeJXL != nil {
		packed := strings.TrimSuffix(name, path.Ext(name)) + ".jxl"
		data, e := fs.ReadFile(art, packed)
		if e != nil {
			return nil, e
		}
		img, e := decodeJXL(data)
		if e != nil {
			return nil, fmt.Errorf("%s: %w", packed, e)
		}
		return img, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}
