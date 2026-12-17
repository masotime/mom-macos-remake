package intro

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"os"
	"testing"
	"testing/fstest"
	"time"

	"github.com/kazzmir/master-of-magic/game/magic/scale"
	"github.com/kazzmir/master-of-magic/lib/lbx"
)

func TestFrameSelection(t *testing.T) {
	src := image.NewPaletted(image.Rect(0, 0, 2, 1), color.Palette{color.Black, color.White})
	src.Pix[1] = 1
	key := FrameKey(src)
	hd := image.NewRGBA(image.Rect(0, 0, 8, 4))
	for i := range hd.Pix {
		hd.Pix[i] = 255
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, hd); err != nil {
		t.Fatal(err)
	}
	path := "IntroHD/" + key + ".png"
	files := fstest.MapFS{path: &fstest.MapFile{Data: buf.Bytes()}}
	if got, ok := decode(files, src, key, true); !ok || !bytes.Equal(got.Pix, hd.Pix) {
		t.Fatal("matching restoration not used")
	}
	if got, ok := decode(files, src, key, false); ok || got.Bounds() != src.Bounds() {
		t.Fatal("Classic changed")
	}
	assertFallback := func() {
		t.Helper()
		got, ok := decode(files, src, FrameKey(src), true)
		if ok || got.Bounds() != hd.Bounds() || got.Pix[3*4] == 0 || got.Pix[3*4] == 255 {
			t.Fatal("expected filtered 4x fallback")
		}
	}
	src.Palette[1] = color.Gray{Y: 190}
	if FrameKey(src) == key {
		t.Fatal("different palettes share a restoration")
	}
	assertFallback()
	src.Palette[1] = color.White
	files[path].Data = []byte("truncated")
	assertFallback()
	buf.Reset()
	if err := png.Encode(&buf, src); err != nil {
		t.Fatal(err)
	}
	files[path].Data = buf.Bytes()
	assertFallback()
	delete(files, path)
	assertFallback()
}

func TestInvalidOpening(t *testing.T) {
	file := &lbx.LbxFile{}
	cache := lbx.MakeCacheFromLbxFiles(map[string]*lbx.LbxFile{"intro.lbx": file})
	if _, err := MakeIntro(cache, 10); err == nil {
		t.Fatal("empty movie accepted")
	}
	file.Data = [][]byte{nil, {1, 0}}
	if _, err := MakeIntro(cache, 0); err == nil {
		t.Fatal("zero animation speed accepted")
	}
	movie, err := MakeIntro(cache, 10)
	if err != nil {
		t.Fatal(err)
	}
	defer movie.Close()
	if movie.Update() != IntroStateDone || movie.FramesShown != 0 {
		t.Fatal("an unreadable movie should return to the menu")
	}
}

func TestPlaybackClock(t *testing.T) {
	_, cancel := context.WithCancel(context.Background())
	ch := make(chan frame, 3)
	for i := range 3 {
		ch <- frame{picture: image.NewRGBA(image.Rect(0, 0, 4, 4)), index: i, count: 3, restored: true}
	}
	close(ch)
	m := &Intro{frames: ch, MaxScene: 1, AnimationSpeed: DefaultAnimationSpeed, cancel: cancel, Muted: true}
	defer m.Close()
	for _, test := range []struct {
		at    time.Duration
		shown int
		done  bool
	}{
		{0, 1, false}, {0, 1, false}, {166 * time.Millisecond, 1, false},
		{167 * time.Millisecond, 2, false}, {334 * time.Millisecond, 3, false},
		{499 * time.Millisecond, 3, false}, {500 * time.Millisecond, 3, true},
	} {
		state := m.Advance(test.at)
		if m.FramesShown != test.shown || m.Restored != test.shown || (state == IntroStateDone) != test.done {
			t.Fatalf("at %s got state %v and %d exposures", test.at, state, m.FramesShown)
		}
		if !test.done && (m.brightness() <= 0 || m.brightness() > 1) {
			t.Fatal("bad fade")
		}
	}
	if m.image != nil || m.cancel != nil || m.Advance(0) != IntroStateDone {
		t.Fatal("finished movie retained resources or restarted")
	}
}

func TestGOGOpening(t *testing.T) {
	dir := os.Getenv("MOM_DATA")
	if dir == "" {
		t.Skip("set MOM_DATA to check the GOG movie")
	}
	cache := lbx.MakeLbxCache(os.DirFS(dir))
	// The HD Metal run checks restored frames. Use the Classic frame size
	// here to verify timing and the sound indices without a graphics loop.
	wasHD := scale.HD
	scale.HD = false
	defer func() { scale.HD = wasHD }()
	m, err := MakeIntro(cache, DefaultAnimationSpeed)
	if err != nil {
		t.Fatal(err)
	}
	m.Muted = true
	defer m.Close()
	lengths := [...]int{15, 12, 30, 18, 25, 32, 24, 32, 30, 37, 30, 13, 32}
	if int(m.MaxScene) != len(lengths) {
		t.Fatalf("scene count %d", m.MaxScene)
	}
	for scene, count := range lengths {
		if len(cut.Shots[scene].Exposures) != count {
			t.Fatalf("wrong exposure count for scene %d", scene)
		}
		for i := range count {
			for range DefaultAnimationSpeed {
				if m.Update() != IntroStateRunning || int(m.CurrentScene) != scene || m.CurrentIndex != i {
					t.Fatalf("bad timing at scene %d exposure %d", scene, i)
				}
			}
		}
	}
	if m.Update() != IntroStateDone || m.FramesShown != 330 {
		t.Fatalf("wrong movie duration: %d frames", m.FramesShown)
	}
	fx, err := cache.GetLbxFile("soundfx.lbx")
	if err != nil {
		t.Fatal(err)
	}
	for at, id := range sounds {
		if data, err := fx.RawData(id); err != nil || len(data) <= 16 || at.index >= lengths[at.scene] {
			t.Errorf("bad cue %v sound %d", at, id)
		}
	}

	// Skipping during a long stall must not wait for the whole film.
	skip, err := MakeIntro(cache, DefaultAnimationSpeed)
	if err != nil {
		t.Fatal(err)
	}
	skip.Muted = true
	skip.Advance(time.Hour)
	skip.Close()
	if skip.FramesShown != 1 || skip.Update() != IntroStateDone || skip.image != nil {
		t.Fatal("skip did not cancel the active scene")
	}
	timeout := time.After(3 * time.Second)
	for {
		select {
		case _, ok := <-skip.frames:
			if !ok {
				return
			}
		case <-timeout:
			t.Fatal("decoder did not stop after skip")
		}
	}
}
