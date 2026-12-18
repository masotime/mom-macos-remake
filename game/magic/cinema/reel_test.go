package cinema

import (
	"bytes"
	"image"
	"testing"
	"testing/fstest"

	"github.com/kazzmir/master-of-magic/game/magic/data"
)

func TestExposure(t *testing.T) {
	for _, role := range []Role{Study, Cast, Defend, Surrender, Summon} {
		tl := role.Timeline()
		end := map[Role]int{Study: 424, Cast: 447, Defend: 342, Surrender: 446, Summon: 400}[role]
		if tl.Index(-1) != 0 || tl.Index(tl.Start) != 0 || tl.Index(end) != tl.Count-1 || tl.Index(500) != tl.Count-1 {
			t.Fatalf("%v: wrong exposure range %+v", role, tl)
		}
		for i := 0; i < tl.Count; i++ {
			n := tl.Start + i*2
			if tl.Index(n) != i || tl.Index(n+1) != i {
				t.Fatalf("%v: slipped at %d", role, n)
			}
		}
	}
}

func TestVideoLevels(t *testing.T) {
	p := image.NewNYCbCrA(image.Rect(0, 0, 4, 2), image.YCbCrSubsampleRatio420)
	for i := range p.Cb {
		p.Cb[i], p.Cr[i] = 128, 128
	}
	for i, v := range []uint8{16, 235, 235, 235, 63, 45, 16, 16} {
		p.Y[i], p.A[i] = v, []uint8{255, 255, 127, 0}[i%4]
	}
	b := bytes.Repeat([]byte{255}, 32)
	premultiply(p, b)
	if !bytes.Equal(b[:16], []byte{0, 0, 0, 255, 255, 255, 255, 255, 127, 127, 127, 127, 0, 0, 0, 0}) {
		t.Errorf("black, white, half alpha, invisible: %v", b[:16])
	}
}

func TestMalformed(t *testing.T) {
	f := fstest.MapFS{"study-00.reel": &fstest.MapFile{Data: []byte("short")}}
	for _, wizard := range []data.WizardBase{data.WizardMerlin, -1, data.WizardKali + 1} {
		if _, err := readReel(f, Study, wizard); err == nil {
			t.Fatal("accepted malformed take")
		}
	}
}

func TestScrub(t *testing.T) {
	a, err := Open(Study, data.WizardMerlin)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	var x, y float64
	for i, tick := range []int{400, 14, 16, 17, 298, 296, 295, 424, 400} {
		im, px, py := a.At(tick)
		if im.Bounds() != image.Rect(0, 0, 672, 672) || a.current != a.reel.Index(tick) {
			t.Fatalf("wrong pose at %d", tick)
		}
		if i == 0 {
			x, y = px, py
		}
		if tick == 400 && (x != px || y != py) {
			t.Fatal("seek changed spark")
		}
		if tick == 14 && py-y < .18 {
			t.Fatal("hand never lifted")
		}
	}
	a.Close()
	if a.image != nil || a.reel != nil || a.upload != nil {
		t.Fatal("scene retained actor after closing")
	}
}
