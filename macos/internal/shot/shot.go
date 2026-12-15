// Package shot decodes the local QA captures. The game has no JPEG XL dependency.
package shot

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
)

func Decode(path string) (image.Image, error) {
	switch filepath.Ext(path) {
	case ".png":
		f, err := os.Open(path)
		if err != nil {
			return nil, err
		}
		defer f.Close()
		return png.Decode(f)
	case ".jxl":
		// Decode straight alpha, including the colors of fully transparent pixels.
		data, err := exec.Command("djxl", path, "-", "--output_format=png", "--num_threads=0", "--quiet").Output()
		if err != nil {
			return nil, fmt.Errorf("decoding %s: %w", path, err)
		}
		return png.Decode(bytes.NewReader(data))
	}
	return nil, fmt.Errorf("unknown screenshot format: %s", path)
}

// WritePNG uses the same encoder as the Metal readback and campaign recorder.
// A lossless pixel round trip alone would not reproduce the recorded checksums.
func WritePNG(w io.Writer, path string) error {
	img, err := Decode(path)
	if err != nil {
		return err
	}
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	return enc.Encode(w, img)
}
