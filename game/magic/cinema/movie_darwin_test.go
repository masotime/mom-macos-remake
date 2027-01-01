//go:build darwin && !ios && cgo

package cinema

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

// Read every timestamp through the shipping decoder. Sample the corresponding
// development frames in premultiplied space, including partially covered hair,
// cloth and shadows. Background pixels must not dilute the error estimate.
func TestPackagedMovies(t *testing.T) {
	root := os.Getenv("MOM_RELEASE_ART")
	if root == "" {
		t.Skip("set MOM_RELEASE_ART to the absolute Contents/Resources/Art directory")
	}
	art := os.DirFS(filepath.Join(root, "cinema"))
	var frames, takes, samples int
	var rgb, alpha, visible int64
	var before, after, seek []time.Duration
	take := func(role Role, id int) {
		name := fmt.Sprintf("%s-%02d", role, id)
		r, err := readTake(art, role, id)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		defer r.src.Close()
		src, err := readTake(os.DirFS("."), role, id)
		if err != nil {
			t.Fatal(err)
		}
		defer src.src.Close()
		if _, ok := r.src.(movie); !ok || !slices.Equal(src.hand, r.hand) {
			t.Fatalf("%s missing native movie or changed cues", name)
		}
		frame := make([]byte, r.Width*r.Height*4)
		orig := make([]byte, len(frame))
		var middle []byte
		takes++
		for n := range r.Count {
			start := time.Now()
			if err := r.read(n, frame); err != nil {
				t.Fatalf("%s frame %d: %v", name, n, err)
			}
			elapsed := time.Since(start)
			frames++
			if n == r.Count/2 {
				middle = bytes.Clone(frame)
			}
			if n != 0 && n != r.Count/2 && n != r.Count-1 && n%45 != 0 {
				continue
			}
			start = time.Now()
			if err := src.read(n, orig); err != nil {
				t.Fatal(err)
			}
			if n > 0 && role != familiar {
				before = append(before, time.Since(start))
				after = append(after, elapsed)
			}
			var c, a, v int64
			for i := 0; i < len(frame); i += 4 {
				if frame[i+3]|orig[i+3] == 0 {
					continue
				}
				v++
				d := int64(frame[i+3]) - int64(orig[i+3])
				a += max(d, -d)
				for j := i; j < i+3; j++ {
					d := int64(frame[j]) - int64(orig[j])
					c += max(d, -d)
				}
			}
			if v == 0 || a > v || c > 3*v*7 {
				t.Errorf("%s exposure %d: %d visible pixels, total RGB error %d, alpha %d", name, n, v, c, a)
			}
			rgb += c
			alpha += a
			visible += v
			samples++
		}
		start := time.Now()
		if err := r.read(r.Count/2, frame); err != nil || !bytes.Equal(frame, middle) {
			t.Fatalf("%s seek mismatch: %v", name, err)
		}
		seek = append(seek, time.Since(start))
	}
	for w := data.WizardMerlin; w <= data.WizardKali; w++ {
		for _, role := range []Role{Study, Cast, Defend, Surrender, Vision, Reply, Vortex, Summon} {
			take(role, int(w))
		}
	}
	for m := data.LifeMagic; m <= data.ChaosMagic; m++ {
		take(familiar, int(m))
	}
	t.Logf("%d takes, %d frames, %d comparisons. Mean absolute RGB error %.3f, alpha %.3f (total %d)", takes, frames, samples, float64(rgb)/float64(3*visible), float64(alpha)/float64(visible), alpha)
	for label, values := range map[string][]time.Duration{"WebP": before, "HEVC": after, "seek": seek} {
		slices.Sort(values)
		t.Logf("%s median %v, p95 %v", label, values[len(values)/2], values[len(values)*95/100])
	}
}
