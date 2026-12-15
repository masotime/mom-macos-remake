package shot

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestRecorderRoundTrip(t *testing.T) {
	for _, tool := range []string{"cjxl", "djxl"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s is required to test JPEG XL", tool)
		}
	}
	for _, alpha := range []bool{false, true} {
		img := image.NewNRGBA(image.Rect(0, 0, 256, 24))
		for y := range 24 {
			for x := range 256 {
				c := color.NRGBA{R: 218, G: uint8(x + y), B: uint8(7 * y), A: 255}
				if alpha {
					c.A = uint8(x) // Include nonblack pixels hidden by zero alpha.
				}
				img.SetNRGBA(x, y, c)
			}
		}
		var original, got bytes.Buffer
		enc := png.Encoder{CompressionLevel: png.BestSpeed}
		if err := enc.Encode(&original, img); err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		input := filepath.Join(dir, "shot.png")
		output := filepath.Join(dir, "shot.jxl")
		if err := os.WriteFile(input, original.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		cmd := exec.Command("cjxl", input, output, "-d", "0", "-e", "3", "--strip_alpha=0", "--keep_invisible=1", "--num_threads=0")
		if log, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%s: %v", log, err)
		}
		if err := WritePNG(&got, output); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got.Bytes(), original.Bytes()) {
			t.Fatalf("PNG changed after JPEG XL round trip (alpha=%t)", alpha)
		}
	}
}
