//go:build darwin && !ios && cgo

package hdresources

import (
	"encoding/json"
	"image"
	"image/draw"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"
)

func TestMalformedJXL(t *testing.T) {
	for _, data := range [][]byte{nil, {0xff, 0x0a}, {0x89, 0x50, 0x4e, 0x47}} {
		if _, err := nativeImage(data); err == nil {
			t.Fatal("accepted malformed JPEG XL")
		}
	}
}

func straight(im image.Image) *image.NRGBA {
	if v, ok := im.(*image.NRGBA); ok {
		return v
	}
	dst := image.NewNRGBA(im.Bounds())
	draw.Draw(dst, dst.Bounds(), im, image.Point{}, draw.Src)
	return dst
}

// Run on the finished app, using the same image reader as the game.
func TestPackagedImages(t *testing.T) {
	root := os.Getenv("MOM_RELEASE_ART")
	if root == "" {
		t.Skip("set MOM_RELEASE_ART to the absolute Contents/Resources/Art directory")
	}
	var index struct {
		Assets map[string]struct{ Recipe string }
	}
	data, err := os.ReadFile(filepath.Join(root, "..", "Art.json"))
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &index); err != nil {
		t.Fatal(err)
	}
	masters := os.DirFS("../..")
	release := os.DirFS(root)
	var old, new []time.Duration
	var exact, paintings int
	var total, channels int64
	for key, entry := range index.Assets {
		if filepath.Ext(key) == ".reel" {
			continue
		}
		start := time.Now()
		original, err := Image(masters, key)
		if err != nil {
			t.Fatalf("%s source: %v", key, err)
		}
		elapsed := time.Since(start)
		start = time.Now()
		decoded, err := Image(release, key)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if original.Bounds().Dx() == 1120 && original.Bounds().Dy() == 420 {
			old = append(old, elapsed)
			new = append(new, time.Since(start))
		}
		if original.Bounds() != decoded.Bounds() {
			t.Fatalf("%s dimensions changed", key)
		}
		a, b := straight(original), straight(decoded)
		exactImage := entry.Recipe != "painting"
		var delta int64
		for i := 0; i < len(a.Pix); i += 4 {
			if a.Pix[i+3] != b.Pix[i+3] {
				t.Fatalf("%s alpha at %d: %d -> %d", key, i/4, a.Pix[i+3], b.Pix[i+3])
			}
			if a.Pix[i+3] == 0 {
				continue
			}
			for j := i; j < i+3; j++ {
				d := int64(a.Pix[j]) - int64(b.Pix[j])
				if exactImage && d != 0 {
					t.Fatalf("%s channel %d: %d -> %d", key, j, a.Pix[j], b.Pix[j])
				}
				delta += max(d, -d)
			}
		}
		if exactImage {
			exact++
		} else {
			paintings++
			samples := int64(a.Bounds().Dx() * a.Bounds().Dy() * 3)
			if delta > samples*10 {
				t.Errorf("%s excessive mean RGB error %.2f", key, float64(delta)/float64(samples))
			}
			total += delta
			channels += samples
		}
	}
	if len(new) != 2352 || paintings == 0 {
		t.Fatal("incomplete HD inventory")
	}
	for _, v := range [][]time.Duration{old, new} {
		sort.Slice(v, func(i, j int) bool { return v[i] < v[j] })
	}
	t.Logf("%d lossless, %d paintings (mean RGB error %.3f). Sprite median / p95 before %v / %v, after %v / %v", exact, paintings, float64(total)/float64(channels), old[len(old)/2], old[len(old)*95/100], new[len(new)/2], new[len(new)*95/100])
}
